package evalcorpus

// Runner-tie guard (T10).
//
// SUB-0008.3 says an entry may move planned -> passing only in the PR that
// implements it, and TASK-0008 recorded that 'passing' is the author's claim:
// nothing mechanically tied it to a runner. This guard is that tie in its
// closest static form: a 'passing' entry's runner must be a command CI
// executes - directly in .github/workflows/ci.yml, or in scripts/eval/
// bootstrap.sh, which ci.yml runs.
//
// It is a text check, not a proof of execution: it does not run the eval and
// cannot show that a `go test -run` pattern matches a real test. Fail closed:
// an unreadable input, an empty command set, an unsupported go test flag or an
// unrecognised runner form is a problem, never a pass.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	// CIWorkflow is the workflow a passing runner is tied to.
	CIWorkflow = ".github/workflows/ci.yml"
	// BootstrapEval is the all-family eval that runs the other eval scripts.
	BootstrapEval = "scripts/eval/bootstrap.sh"
)

var (
	ciGoTest = regexp.MustCompile(`(?m)^\s*(?:-\s*)?run:\s*go test\s+(.+)$`)
	evalSh   = regexp.MustCompile(`^scripts/eval/[A-Za-z0-9_.-]+\.sh$`)
)

// readRepoText reads a regular file below root, refusing a symlink on the path.
func readRepoText(root, rel string) (string, error) {
	fi, err := lstatUnder(root, rel)
	if err != nil {
		return "", err
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", rel)
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// runsScript reports whether text invokes script, rather than only mentioning
// it: "bash <script>", "sh <script>", "run: <script>", or a line whose first
// word is <script> / ./<script>. It is still a text check: a comment written
// exactly like an invocation would count.
func runsScript(text, script string) bool {
	for _, prefix := range []string{"bash ", "sh ", "run: "} {
		if strings.Contains(text, prefix+script) {
			return true
		}
	}
	for _, l := range strings.Split(text, "\n") {
		if f := strings.Fields(l); len(f) > 0 && (f[0] == script || f[0] == "./"+script) {
			return true
		}
	}
	return false
}

// CheckRunnerTies reports every 'passing' entry whose runner is not a command
// CI executes. Planned and implemented entries make no run claim and are not
// checked.
func CheckRunnerTies(root string, idx *Index) []error {
	if idx == nil {
		return []error{errors.New("runner ties: nil index")}
	}
	wf, err := readRepoText(root, CIWorkflow)
	if err != nil {
		return []error{fmt.Errorf("runner ties: ci.yml: %v", err)}
	}
	bs, err := readRepoText(root, BootstrapEval)
	if err != nil {
		return []error{fmt.Errorf("runner ties: bootstrap.sh: %v", err)}
	}
	var problems []error
	addf := func(f string, a ...any) { problems = append(problems, fmt.Errorf(f, a...)) }

	var patterns []string
	for _, m := range ciGoTest.FindAllStringSubmatch(wf, -1) {
		pkgs, err := goTestPackages(m[1])
		if err != nil {
			addf("runner ties: ci.yml: go test %s: %v", strings.TrimSpace(m[1]), err)
			continue
		}
		patterns = append(patterns, pkgs...)
	}
	if len(patterns) == 0 {
		addf("runner ties: ci.yml: no go test invocation found (cannot tie go test runners)")
	}
	if !runsScript(wf, BootstrapEval) {
		addf("runner ties: ci.yml: does not invoke %s (the eval chain is broken)", BootstrapEval)
	}
	for _, e := range idx.Entries {
		if e.Status != StatusPassing {
			continue
		}
		problems = append(problems, entryTieProblems(e, wf, bs, patterns)...)
	}
	return problems
}

// entryTieProblems reports why one passing entry's runner is not tied to CI.
func entryTieProblems(e IndexEntry, wf, bs string, patterns []string) []error {
	addf := func(f string, a ...any) []error {
		return []error{fmt.Errorf("%s: "+f, append([]any{e.Path}, a...)...)}
	}
	switch {
	case strings.HasPrefix(e.Runner, "go test "):
		pkgs, err := goTestPackages(strings.TrimPrefix(e.Runner, "go test "))
		if err != nil {
			return addf("%v", err)
		}
		var problems []error
		for _, pkg := range pkgs {
			covered := false
			for _, p := range patterns {
				if patternCovers(p, pkg) {
					covered = true
					break
				}
			}
			if !covered {
				problems = append(problems, fmt.Errorf(
					"%s: go test package %s is not covered by any ci.yml go test invocation (%s)",
					e.Path, pkg, strings.Join(patterns, " ")))
			}
		}
		return problems
	case strings.HasPrefix(e.Runner, "scripts/eval/"):
		fields := strings.Fields(e.Runner)
		script := fields[0]
		if !evalSh.MatchString(script) {
			return addf("runner %q is not a clean scripts/eval/<name>.sh path", script)
		}
		if len(fields) > 1 {
			return addf("runner %q carries arguments this guard does not parse", e.Runner)
		}
		if script == BootstrapEval {
			if !runsScript(wf, script) {
				return addf("ci.yml does not invoke %s", script)
			}
			return nil
		}
		if !runsScript(bs, script) {
			return addf("%s does not invoke %s", BootstrapEval, script)
		}
		return nil
	default:
		return addf("runner %q is not a form this guard can tie to CI (only go test <pkgs> and scripts/eval/<script>.sh)", e.Runner)
	}
}

// valueGoTestFlags take a separate argument; booleanGoTestFlags do not. Any
// other flag is refused rather than guessed, so a new form must be added here
// deliberately.
var (
	valueGoTestFlags = map[string]bool{
		"-run": true, "-bench": true, "-timeout": true, "-tags": true, "-coverprofile": true,
		"-count": true, "-covermode": true, "-parallel": true, "-cpu": true,
	}
	booleanGoTestFlags = map[string]bool{"-v": true, "-short": true, "-race": true}
)

// goTestPackages returns the package patterns of one go test argument list.
func goTestPackages(args string) ([]string, error) {
	fields := strings.Fields(args)
	var pkgs []string
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if !strings.HasPrefix(f, "-") {
			pkgs = append(pkgs, f)
			continue
		}
		switch {
		case strings.Contains(f, "="):
			// -count=1 and friends carry their value inline.
		case valueGoTestFlags[f]:
			i++
		case booleanGoTestFlags[f]:
		default:
			return nil, fmt.Errorf("unsupported go test flag %q (extend the guard deliberately)", f)
		}
	}
	if len(pkgs) == 0 {
		return nil, errors.New("go test names no package")
	}
	for _, p := range pkgs {
		if !strings.HasPrefix(p, "./") {
			return nil, fmt.Errorf("go test package %q is not repo-relative (./...)", p)
		}
	}
	return pkgs, nil
}

// patternCovers reports whether a CI package pattern runs pkg: an exact match,
// "./..." (the root module), or "DIR/..." for a package under DIR.
func patternCovers(ciPattern, pkg string) bool {
	if ciPattern == pkg {
		return true
	}
	if !strings.HasSuffix(ciPattern, "/...") {
		return false
	}
	base := strings.TrimSuffix(ciPattern, "/...")
	if base == "." {
		return strings.HasPrefix(pkg, "./")
	}
	return pkg == base || strings.HasPrefix(pkg, base+"/")
}
