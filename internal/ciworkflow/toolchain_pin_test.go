package ciworkflow

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Toolchain pin checks (T7). Same discipline as ciworkflow_test.go: stdlib only,
// text shape only. A pass here means the repository *declares* one Go and one Rust
// version and that no file disagrees. It does not prove that a build ran on those
// versions: only a build, on this machine and on a runner, shows that.
//
// The Rust pin lives at the repository root on purpose. rustup resolves the
// toolchain from the working directory and searches upward, so every documented
// Cargo command (from the root or from rust/) finds it, and a second pin under
// rust/ could disagree with it.
const (
	pinnedGoVersion   = "1.27.5"
	pinnedRustChannel = "1.100.1"
)

// moduleFiles is every file that must declare the Go pin. TestEveryGoModuleIsPinned
// fails if a go.mod exists on disk that is not listed here, so a new module cannot
// arrive unpinned.
var moduleFiles = []string{"go.work", "go.mod", "kernel/go.mod", "control-plane/go.mod", "gateway/go.mod"}

var (
	goChannelLine   = regexp.MustCompile(`^channel\s*=\s*"([^"]*)"$`)
	setupGoStep     = regexp.MustCompile(`^(\s*)-\s*uses:\s*actions/setup-go@v5\s*$`)
	goVersionKey    = regexp.MustCompile(`^\s*go-version(-file)?:\s*(.+?)\s*$`)
	goRunCommand    = regexp.MustCompile(`(^|[\s"'])go (build|run|vet|test|version)\b`)
	excludedGoDirs  = map[string]bool{".git": true, "skills": true, "testdata": true, "eval": true, "docs": true, ".github": true, "bin": true, "dist": true}
	goDirectiveLine = "go " + pinnedGoVersion
	goToolchainLine = "toolchain go" + pinnedGoVersion
)

type toolchainInputs struct {
	goWork     string
	mods       map[string]string
	workflow   string
	rustPin    string
	rustDirPin bool
}

// ---- checks ----

// checkGoPin fails unless every module file declares both the go directive and the
// toolchain directive at the pinned version, exactly once each.
func checkGoPin(goWork string, mods map[string]string) []string {
	var problems []string
	files := map[string]string{"go.work": goWork}
	for name, text := range mods {
		files[name] = text
	}
	// Every pinned module must be present: a go.mod dropped from the input is a
	// missing pin, not a pass.
	for _, name := range moduleFiles {
		if files[name] == "" {
			problems = append(problems, fmt.Sprintf("%s: missing or empty", name))
			delete(files, name)
		}
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		text := files[name]
		var goLine, toolchainLine string
		for _, l := range strings.Split(text, "\n") {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "//") {
				continue
			}
			if strings.HasPrefix(t, "go ") && goLine == "" {
				goLine = t
			}
			if strings.HasPrefix(t, "toolchain ") && toolchainLine == "" {
				toolchainLine = t
			}
		}
		switch goLine {
		case "":
			problems = append(problems, fmt.Sprintf("%s: go directive missing (want %q)", name, goDirectiveLine))
		case goDirectiveLine:
		default:
			problems = append(problems, fmt.Sprintf("%s: go directive is %q, want %q", name, goLine, goDirectiveLine))
		}
		switch toolchainLine {
		case "":
			problems = append(problems, fmt.Sprintf("%s: toolchain directive missing (want %q)", name, goToolchainLine))
		case goToolchainLine:
		default:
			problems = append(problems, fmt.Sprintf("%s: toolchain directive is %q, want %q", name, toolchainLine, goToolchainLine))
		}
	}
	return problems
}

// setupGoBlocks returns the body of each `- uses: actions/setup-go@v5` step in a job.
func setupGoBlocks(body string) []string {
	lines := strings.Split(body, "\n")
	var blocks []string
	for i := 0; i < len(lines); i++ {
		m := setupGoStep.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		indent := len(m[1])
		var blk []string
		for j := i + 1; j < len(lines); j++ {
			l := lines[j]
			if strings.TrimSpace(l) == "" {
				blk = append(blk, l)
				continue
			}
			if len(l)-len(strings.TrimLeft(l, " ")) <= indent {
				break
			}
			blk = append(blk, l)
		}
		blocks = append(blocks, strings.Join(blk, "\n"))
	}
	return blocks
}

// checkSetupGoPin fails unless every setup-go step resolves to the pinned Go
// version, and unless every job that runs Go has one.
func checkSetupGoPin(workflow string) []string {
	jobs, problems := parseJobs(workflow)
	total := 0
	for _, j := range jobs {
		blocks := setupGoBlocks(j.body)
		total += len(blocks)
		for _, blk := range blocks {
			found := false
			var file, val string
			for _, l := range strings.Split(blk, "\n") {
				m := goVersionKey.FindStringSubmatch(l)
				if m == nil || found {
					continue
				}
				found = true
				file = m[1]
				val = strings.Trim(strings.TrimSpace(m[2]), `"'`)
			}
			switch {
			case !found:
				problems = append(problems, fmt.Sprintf("job %s: setup-go has no go-version or go-version-file", j.id))
			case file == "-file":
				if val != "go.mod" {
					problems = append(problems, fmt.Sprintf("job %s: setup-go go-version-file is %q, want go.mod (whose pin checkGoPin enforces)", j.id, val))
				}
			case val != pinnedGoVersion:
				problems = append(problems, fmt.Sprintf("job %s: setup-go go-version is %q, want %q", j.id, val, pinnedGoVersion))
			}
		}
		if goRunCommand.MatchString(j.body) && len(blocks) == 0 {
			problems = append(problems, fmt.Sprintf("job %s: runs Go without actions/setup-go, so the Go version is whatever the runner has", j.id))
		}
	}
	if total == 0 {
		problems = append(problems, "no actions/setup-go step anywhere in the workflow")
	}
	return problems
}

// checkRustPin fails unless rust-toolchain.toml at the root pins the channel, and
// unless no pin file sits under rust/ where rustup would not read it.
func checkRustPin(toml string, rustDirFile bool) []string {
	var problems []string
	if rustDirFile {
		problems = append(problems, "rust/rust-toolchain.toml is a second pin: rustup searches upward from rust/ and finds the root pin, so this one is redundant and could disagree with it")
	}
	if toml == "" {
		return append(problems, "rust-toolchain.toml: missing or empty at the repo root")
	}
	section, found, channel := "", false, ""
	for _, l := range strings.Split(toml, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasPrefix(t, "[") {
			section = t
			found = found || t == "[toolchain]"
			continue
		}
		if section != "[toolchain]" {
			continue
		}
		if m := goChannelLine.FindStringSubmatch(t); m != nil {
			channel = m[1]
		}
	}
	switch {
	case !found:
		problems = append(problems, "rust-toolchain.toml: no [toolchain] table")
	case channel == "":
		problems = append(problems, "rust-toolchain.toml: no channel line in [toolchain]")
	case channel != pinnedRustChannel:
		problems = append(problems, fmt.Sprintf("rust-toolchain.toml: channel is %q, want %q", channel, pinnedRustChannel))
	}
	return problems
}

// checkRustChecksPin fails unless the rust-checks job asserts, at run time, that the
// rustc actually in use is the pinned one. The pin file is the mechanism; this step
// is the evidence, because a missing or ignored pin file would otherwise fail open
// on whatever toolchain the runner happens to have.
func checkRustChecksPin(workflow string) []string {
	jobs, problems := parseJobs(workflow)
	for _, j := range jobs {
		if j.id != "rust-checks" {
			continue
		}
		// A commented-out line runs nothing, so it cannot satisfy the check.
		var live []string
		for _, line := range strings.Split(j.body, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") {
				live = append(live, line)
			}
		}
		body := strings.Join(live, "\n")
		if !strings.Contains(body, "rustc --version") {
			problems = append(problems, "job rust-checks: must run rustc --version so the pin is checked at run time")
		}
		if !strings.Contains(body, "rustc "+pinnedRustChannel+" ") {
			problems = append(problems, fmt.Sprintf("job rust-checks: must reject any rustc other than %s", pinnedRustChannel))
		}
	}
	return problems
}

func checkToolchainPins(in toolchainInputs) []string {
	if in.goWork == "" && len(in.mods) == 0 {
		return []string{"no toolchain inputs: a checker that passes nothing proves nothing"}
	}
	problems := checkGoPin(in.goWork, in.mods)
	problems = append(problems, checkSetupGoPin(in.workflow)...)
	problems = append(problems, checkRustPin(in.rustPin, in.rustDirPin)...)
	problems = append(problems, checkRustChecksPin(in.workflow)...)
	return problems
}

// ---- real files ----

// readRepoFile reads a file under the repository root, refusing symlinks on the
// path. ok is false when the file is missing or not a regular file, so a missing
// pin shows up as a named problem rather than a test error.
func readRepoFile(t *testing.T, rel string) (string, bool) {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cur := root
	parts := strings.Split(rel, "/")
	for i, c := range parts {
		cur = filepath.Join(cur, c)
		fi, err := os.Lstat(cur)
		if err != nil {
			return "", false
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			t.Errorf("%s is a symlink", cur)
			return "", false
		}
		if i == len(parts)-1 && !fi.Mode().IsRegular() {
			return "", false
		}
	}
	b, err := os.ReadFile(cur)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), true
}

func mustReadRepoFile(t *testing.T, rel string) string {
	t.Helper()
	text, ok := readRepoFile(t, rel)
	if !ok {
		t.Fatalf("%s: missing, empty or not a regular file", rel)
	}
	return text
}

func realToolchainInputs(t *testing.T) toolchainInputs {
	t.Helper()
	in := toolchainInputs{
		goWork:   mustReadRepoFile(t, "go.work"),
		mods:     map[string]string{},
		workflow: realWorkflow(t),
	}
	for _, name := range moduleFiles[1:] {
		in.mods[name] = mustReadRepoFile(t, name)
	}
	// These two are expected to be present, but a missing file is reported by the
	// checks below, not fatal here, so the failure names the pin instead of the setup.
	in.rustPin, _ = readRepoFile(t, "rust-toolchain.toml")
	_, in.rustDirPin = readRepoFile(t, "rust/rust-toolchain.toml")
	return in
}

func TestToolchainPins(t *testing.T) {
	if p := checkToolchainPins(realToolchainInputs(t)); len(p) != 0 {
		t.Fatalf("toolchain pins: %s", strings.Join(p, "\n  "))
	}
}

// goModsOnDisk returns every go.mod in the repository, root-relative and sorted,
// skipping vendored and fixture trees.
func goModsOnDisk(t *testing.T) []string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && excludedGoDirs[d.Name()] {
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() != "go.mod" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		found = append(found, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(found)
	return found
}

// TestEveryGoModuleIsPinned keeps "every go.mod" true: a module added without a
// line in moduleFiles fails here rather than slipping past the pin check.
func TestEveryGoModuleIsPinned(t *testing.T) {
	want := append([]string(nil), moduleFiles[1:]...)
	sort.Strings(want)
	got := goModsOnDisk(t)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("go.mod files on disk %v do not match the pinned set %v", got, want)
	}
}

// ---- mutation fixture: each mutant is a wrong pin the check must name ----

func TestToolchainPinCheckerCatchesMutants(t *testing.T) {
	base := realToolchainInputs(t)
	if p := checkToolchainPins(base); len(p) != 0 {
		t.Fatalf("mutation tests need a clean base: %v", p)
	}
	rep := mutator(t)
	cases := []struct {
		name   string
		mutate func(*toolchainInputs)
		want   string
	}{
		{"go.work go directive on an old version",
			func(in *toolchainInputs) { in.goWork = rep("go 1.27.5", "go 1.24")(in.goWork) },
			"go.work: go directive is"},
		{"go.work toolchain directive dropped",
			func(in *toolchainInputs) { in.goWork = rep("toolchain go1.27.5\n", "")(in.goWork) },
			"go.work: toolchain directive missing"},
		{"module go directive on an old version",
			func(in *toolchainInputs) {
				in.mods["kernel/go.mod"] = rep("go 1.27.5", "go 1.24")(in.mods["kernel/go.mod"])
			},
			"kernel/go.mod: go directive is"},
		{"module toolchain directive on another version",
			func(in *toolchainInputs) {
				in.mods["kernel/go.mod"] = rep("toolchain go1.27.5", "toolchain go1.26.0")(in.mods["kernel/go.mod"])
			},
			"kernel/go.mod: toolchain directive is"},
		{"a module missing from the pin",
			func(in *toolchainInputs) { delete(in.mods, "gateway/go.mod") },
			"gateway/go.mod: missing or empty"},
		{"setup-go floats",
			func(in *toolchainInputs) {
				in.workflow = rep(`go-version: "1.27.5"`, `go-version: "stable"`)(in.workflow)
			},
			"setup-go go-version is"},
		{"setup-go on an old version",
			func(in *toolchainInputs) {
				in.workflow = rep(`go-version: "1.27.5"`, `go-version: "1.24"`)(in.workflow)
			},
			"setup-go go-version is"},
		{"setup-go with no version at all",
			func(in *toolchainInputs) {
				in.workflow = rep("      - uses: actions/setup-go@v5\n        with:\n          go-version: \"1.27.5\"\n      - run: go run ./cmd/doclint",
					"      - uses: actions/setup-go@v5\n      - run: go run ./cmd/doclint")(in.workflow)
			},
			"job docs-lint: setup-go has no go-version"},
		{"setup-go removed from a job that runs Go",
			func(in *toolchainInputs) {
				in.workflow = rep("      - uses: actions/setup-go@v5\n        with:\n          go-version: \"1.27.5\"\n      - run: go run ./cmd/doclint",
					"      - run: go run ./cmd/doclint")(in.workflow)
			},
			"job docs-lint: runs Go without actions/setup-go"},
		{"go-version-file points at the wrong module",
			func(in *toolchainInputs) {
				in.workflow = rep(`go-version: "1.27.5"`, `go-version-file: kernel/go.mod`)(in.workflow)
			},
			"go-version-file is"},
		{"rust channel floats",
			func(in *toolchainInputs) { in.rustPin = rep(`channel = "1.100.1"`, `channel = "stable"`)(in.rustPin) },
			"rust-toolchain.toml: channel is"},
		{"rust pin under rust/ (a second pin that could disagree)",
			func(in *toolchainInputs) { in.rustDirPin = true },
			"rust/rust-toolchain.toml is a second pin"},
		{"rust pin file with no [toolchain] table",
			func(in *toolchainInputs) { in.rustPin = rep("[toolchain]", "[profile]")(in.rustPin) },
			"no [toolchain] table"},
		{"rust-checks stops asserting the rustc version",
			func(in *toolchainInputs) { in.workflow = rep(`'rustc 1.100.1 '`, `'rustc '`)(in.workflow) },
			"job rust-checks: must run exactly"},
		{"rust-checks version assertion commented out",
			func(in *toolchainInputs) {
				l := "run: rustc --version | grep -F 'rustc 1.100.1 '"
				in.workflow = rep(l, "run: true # "+l)(in.workflow)
			},
			"job rust-checks: must run exactly"},
		{"rust-checks version assertion only echoed",
			func(in *toolchainInputs) {
				in.workflow = rep("run: rustc --version | grep", "run: echo rustc --version | grep")(in.workflow)
			},
			"job rust-checks: must run exactly"},
		{"workflow with no setup-go at all",
			func(in *toolchainInputs) {
				in.workflow = strings.ReplaceAll(in.workflow, "actions/setup-go@v5", "actions/cache@v4")
			},
			"no actions/setup-go step anywhere"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := toolchainInputs{
				goWork:     base.goWork,
				mods:       map[string]string{},
				workflow:   base.workflow,
				rustPin:    base.rustPin,
				rustDirPin: base.rustDirPin,
			}
			for k, v := range base.mods {
				in.mods[k] = v
			}
			c.mutate(&in)
			got := checkToolchainPins(in)
			for _, p := range got {
				if strings.Contains(p, c.want) {
					return
				}
			}
			t.Fatalf("no problem containing %q; got %q", c.want, got)
		})
	}
}

// TestToolchainPinCheckerAcceptsPermittedForms keeps the mutants above from being
// satisfied by blanket rejection.
func TestToolchainPinCheckerAcceptsPermittedForms(t *testing.T) {
	base := realToolchainInputs(t)
	rep := mutator(t)
	for name, m := range map[string]func(*toolchainInputs){
		"unchanged": func(*toolchainInputs) {},
		"setup-go reads the pin from go.mod": func(in *toolchainInputs) {
			in.workflow = rep(`go-version: "1.27.5"`, `go-version-file: go.mod`)(in.workflow)
		},
		"rust pin with a comment and a component list": func(in *toolchainInputs) {
			in.rustPin = "# pinned\n" + in.rustPin + "\ncomponents = [\"clippy\", \"rustfmt\"]\n"
		},
	} {
		in := toolchainInputs{
			goWork:     base.goWork,
			mods:       map[string]string{},
			workflow:   base.workflow,
			rustPin:    base.rustPin,
			rustDirPin: base.rustDirPin,
		}
		for k, v := range base.mods {
			in.mods[k] = v
		}
		m(&in)
		if p := checkToolchainPins(in); len(p) != 0 {
			t.Errorf("%s: wrongly rejected: %v", name, p)
		}
	}
}
