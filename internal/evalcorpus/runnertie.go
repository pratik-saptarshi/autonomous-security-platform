package evalcorpus

// Runner-tie guard (T10).
//
// SUB-0008.3 says an entry may move planned -> passing only in the PR that
// implements it, and TASK-0008 recorded that 'passing' is the author's claim:
// nothing mechanically tied it to a runner. This guard is that tie in its
// closest static form: a 'passing' entry's runner must be a command CI
// executes - directly in .github/workflows/ci.yml, or in scripts/eval/
// bootstrap.sh, which ci.yml runs - and a `go test -run` pattern must match a
// real top-level Test function in the named package's _test.go files.
//
// It is a static check, not a proof of execution: it never runs the eval or the
// test, so it cannot show that the test passes, or that a TestMain or t.Skip
// does not stop it from running. It also matches command text only: it does not
// evaluate GitHub Actions job/step `if:` conditions or continue-on-error, so a
// conditionally skipped command still counts here. internal/ciworkflow pins
// the shape and conditions of ci.yml separately, including the rust-checks
// commands. Fail closed: an unreadable input, an empty command set, an
// unsupported flag, an unrecognised runner form, a pattern that matches
// nothing, or a test file whose build constraints may exclude it from CI's
// build is a problem, never a pass.

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// CIWorkflow is the workflow a passing runner is tied to.
	CIWorkflow = ".github/workflows/ci.yml"
	// BootstrapEval is the all-family eval that runs the other eval scripts.
	BootstrapEval = "scripts/eval/bootstrap.sh"
	// CargoWorkspace is the Rust workspace manifest a Cargo runner is tied to.
	CargoWorkspace = "rust/Cargo.toml"
)

var (
	ciGoTest    = regexp.MustCompile(`(?m)^\s*(?:-\s*)?run:\s*go test\s+(.+)$`)
	ciCargoTest = regexp.MustCompile(`(?m)^\s*(?:-\s*)?run:\s*cargo test(?:\s+(.+))?$`)
	evalSh      = regexp.MustCompile(`^scripts/eval/[A-Za-z0-9_.-]+\.sh$`)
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

// evalInvocation matches a line that invokes a scripts/eval script as the
// command (optionally a workflow step, through bash/sh), not a mention in a
// comment, an argument or a quoted string.
var evalInvocation = regexp.MustCompile(`(?m)^\s*(?:-\s*)?(?:run:\s*)?(?:bash\s+|sh\s+)?(scripts/eval/[A-Za-z0-9_.-]+\.sh)(?:\s|$)`)

// evalInvoked reports whether text invokes script as a command, exactly.
func evalInvoked(text, script string) bool {
	for _, m := range evalInvocation.FindAllStringSubmatch(text, -1) {
		if m[1] == script {
			return true
		}
	}
	return false
}

// runsEvalHelperChain reports whether ci.yml invokes a scripts/eval helper
// that itself invokes script. One hop only; both hops require an exact command
// (not a comment or an argument), and the helper's content is read from the
// repository.
func runsEvalHelperChain(root, ciText, script string) bool {
	for _, m := range evalInvocation.FindAllStringSubmatch(ciText, -1) {
		helper := m[1]
		if helper == script {
			continue
		}
		text, err := readRepoText(root, helper)
		if err != nil {
			continue
		}
		if evalInvoked(text, script) {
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

	var ciInvs []goTestInvocation
	for _, m := range ciGoTest.FindAllStringSubmatch(wf, -1) {
		inv, err := parseGoTest(m[1])
		if err != nil {
			addf("runner ties: ci.yml: go test %s: %v", strings.TrimSpace(m[1]), err)
			continue
		}
		ciInvs = append(ciInvs, inv)
	}
	if len(ciInvs) == 0 {
		addf("runner ties: ci.yml: no go test invocation found (cannot tie go test runners)")
	}
	// Cargo invocations are only required when a Cargo runner is registered;
	// an unparsable one is always reported.
	var ciCargoInvs []cargoTestInvocation
	for _, m := range ciCargoTest.FindAllStringSubmatch(wf, -1) {
		inv, err := parseCargoTest(m[1])
		if err != nil {
			addf("runner ties: ci.yml: cargo test %s: %v", strings.TrimSpace(m[1]), err)
			continue
		}
		ciCargoInvs = append(ciCargoInvs, inv)
	}
	if !runsScript(wf, BootstrapEval) && !runsEvalHelperChain(root, wf, BootstrapEval) {
		addf("runner ties: ci.yml: does not invoke %s (the eval chain is broken)", BootstrapEval)
	}
	for _, e := range idx.Entries {
		if e.Status != StatusPassing {
			continue
		}
		problems = append(problems, entryTieProblems(root, e, wf, bs, ciInvs, ciCargoInvs)...)
	}
	return problems
}

// entryTieProblems reports why one passing entry's runner is not tied to CI.
func entryTieProblems(root string, e IndexEntry, wf, bs string, ciInvs []goTestInvocation, ciCargoInvs []cargoTestInvocation) []error {
	addf := func(f string, a ...any) []error {
		return []error{fmt.Errorf("%s: "+f, append([]any{e.Path}, a...)...)}
	}
	switch {
	case strings.HasPrefix(e.Runner, "go test "):
		inv, err := parseGoTest(strings.TrimPrefix(e.Runner, "go test "))
		if err != nil {
			return addf("%v", err)
		}
		var problems []error
		for _, pkg := range inv.packages {
			var covering []goTestInvocation
			for _, ci := range ciInvs {
				for _, cp := range ci.packages {
					if patternCovers(cp, pkg) {
						covering = append(covering, ci)
						break
					}
				}
			}
			if len(covering) == 0 {
				problems = append(problems, fmt.Errorf(
					"%s: go test package %s is not covered by any ci.yml go test invocation",
					e.Path, pkg))
				continue
			}
			// CI must run the whole package, or the eval's -run must be
			// selected by CI's: otherwise CI never runs the tests claimed.
			tied := false
			for _, ci := range covering {
				// An empty -run matches every test, so it is no filter.
				if !ci.hasRun || ci.run == "" {
					tied = true
					break
				}
				// Compare what each filter selects, whether or not the eval
				// names one: an omitted eval -run selects every test.
				{
					sel, err := runFilterSelects(root, pkg, ci.run, inv.run)
					if err != nil {
						problems = append(problems, fmt.Errorf("%s: go test package %s: %v", e.Path, pkg, err))
						continue
					}
					if sel {
						tied = true
						break
					}
				}
			}
			if !tied {
				var shown []string
				for _, ci := range covering {
					shown = append(shown, ci.run)
				}
				problems = append(problems, fmt.Errorf(
					"%s: go test package %s: ci.yml runs it only under a -run filter (%s) that does not select the eval's tests (%s)",
					e.Path, pkg, strings.Join(shown, ", "), inv.run))
			}
		}
		return append(problems, runPatternProblems(root, e.Path, inv)...)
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
			if !runsScript(wf, script) && !runsEvalHelperChain(root, wf, script) {
				return addf("ci.yml does not invoke %s", script)
			}
			return nil
		}
		if !runsScript(bs, script) {
			return addf("%s does not invoke %s", BootstrapEval, script)
		}
		return nil
	case e.Runner == "cargo test" || strings.HasPrefix(e.Runner, "cargo test "):
		inv, err := parseCargoTest(strings.TrimSpace(strings.TrimPrefix(e.Runner, "cargo test")))
		if err != nil {
			return addf("%v", err)
		}
		return cargoTieProblems(root, e.Path, inv, ciCargoInvs)
	default:
		return addf("runner %q is not a form this guard can tie to CI (only go test <pkgs>, cargo test and scripts/eval/<script>.sh)", e.Runner)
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

// goTestInvocation is one parsed go test argument list: the packages it names
// and the -run pattern, if any.
type goTestInvocation struct {
	packages []string
	run      string
	hasRun   bool
}

// splitArgs splits a command line into arguments with shell quoting rules and
// no expansions. A runner written as -run 'TestA|TestB' must yield the pattern,
// not the quotes; an expansion ($ or a backtick) is refused rather than guessed.
func splitArgs(s string) ([]string, error) {
	var out []string
	var cur strings.Builder
	inField := false
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '\'':
			if c == '\'' {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case quote == '"':
			switch {
			case c == '"':
				quote = 0
			case c == '\\' && i+1 < len(s) && strings.ContainsRune("$`\"\\", rune(s[i+1])):
				i++
				cur.WriteByte(s[i])
			case c == '$' || c == '`':
				return nil, fmt.Errorf("unsupported shell expansion in %q", s)
			default:
				cur.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote = c
			inField = true
		case c == '\\':
			if i+1 >= len(s) {
				return nil, fmt.Errorf("trailing backslash in %q", s)
			}
			i++
			cur.WriteByte(s[i])
			inField = true
		case c == ' ' || c == '\t' || c == '\n':
			if inField {
				out = append(out, cur.String())
				cur.Reset()
				inField = false
			}
		default:
			cur.WriteByte(c)
			inField = true
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote in %q", s)
	}
	if inField {
		out = append(out, cur.String())
	}
	return out, nil
}

// parseGoTest parses one go test argument list. Every package must be
// repo-relative; the -run pattern is kept for the static test-name check.
func parseGoTest(args string) (goTestInvocation, error) {
	var inv goTestInvocation
	fields, err := splitArgs(args)
	if err != nil {
		return inv, err
	}
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if !strings.HasPrefix(f, "-") {
			inv.packages = append(inv.packages, f)
			continue
		}
		switch {
		case f == "-run":
			if i+1 >= len(fields) {
				return inv, errors.New("-run needs a pattern")
			}
			i++
			inv.run, inv.hasRun = fields[i], true
		case strings.HasPrefix(f, "-run="):
			inv.run, inv.hasRun = strings.TrimPrefix(f, "-run="), true
		case strings.Contains(f, "="):
			// -count=1 and friends carry their value inline.
		case valueGoTestFlags[f]:
			if i+1 >= len(fields) {
				return inv, fmt.Errorf("go test flag %s needs a value", f)
			}
			i++
		case booleanGoTestFlags[f]:
		default:
			return inv, fmt.Errorf("unsupported go test flag %q (extend the guard deliberately)", f)
		}
	}
	if len(inv.packages) == 0 {
		return inv, errors.New("go test names no package")
	}
	for _, p := range inv.packages {
		if !strings.HasPrefix(p, "./") {
			return inv, fmt.Errorf("go test package %q is not repo-relative (./...)", p)
		}
	}
	return inv, nil
}

// runPatternProblems requires a -run pattern to match at least one real
// top-level Test function in every package the invocation names. It parses the
// _test.go files and never runs them. A file whose build constraints may
// exclude it from CI's build is not counted: a match that exists only there
// proves nothing.
// runFilterSelects reports whether every top-level test that evalRun selects
// is also selected by ciRun (Go's -run is an unanchored regexp per element, not
// a literal string).
func runFilterSelects(root, pkg, ciRun, evalRun string) (bool, error) {
	dir, err := packageDir(root, pkg)
	if err != nil {
		return false, err
	}
	names, _, err := topLevelTests(dir)
	if err != nil {
		return false, err
	}
	ciRes, err := topLevelRunRegexps(ciRun)
	if err != nil {
		return false, fmt.Errorf("invalid ci.yml -run pattern %q: %v", ciRun, err)
	}
	evalRes, err := topLevelRunRegexps(evalRun)
	if err != nil {
		return false, err
	}
	matches := func(res []*regexp.Regexp, name string) bool {
		for _, re := range res {
			if re.MatchString(name) {
				return true
			}
		}
		return false
	}
	for _, name := range names {
		if matches(evalRes, name) && !matches(ciRes, name) {
			return false, nil
		}
	}
	return true, nil
}

func runPatternProblems(root, path string, inv goTestInvocation) []error {
	if !inv.hasRun {
		return nil
	}
	res, err := topLevelRunRegexps(inv.run)
	if err != nil {
		return []error{fmt.Errorf("%s: invalid -run pattern %q: %v", path, inv.run, err)}
	}
	var problems []error
	for _, pkg := range inv.packages {
		dir, err := packageDir(root, pkg)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: go test package %s: %v", path, pkg, err))
			continue
		}
		names, constrained, err := topLevelTests(dir)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: go test package %s: %v", path, pkg, err))
			continue
		}
		matched := false
		for _, name := range names {
			for _, re := range res {
				if re.MatchString(name) {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if matched {
			continue
		}
		msg := fmt.Sprintf("%s: go test package %s: -run %q matches no top-level test function in its _test.go files", path, pkg, inv.run)
		if len(constrained) > 0 {
			msg += fmt.Sprintf(" (not counted because of build constraints: %s)", strings.Join(constrained, ", "))
		}
		problems = append(problems, errors.New(msg))
	}
	return problems
}

// splitRunPattern splits a -run pattern the way Go's testing matcher does:
// on unescaped '/' and '|' outside character classes and parentheses, keeping
// empty elements. Each returned slice is one alternation branch, in order.
func splitRunPattern(s string) [][]string {
	var branches [][]string
	var a []string
	cs, cp := 0, 0
	for i := 0; i < len(s); {
		switch s[i] {
		case '[':
			cs++
		case ']':
			if cs--; cs < 0 { // An unmatched ']' is legal.
				cs = 0
			}
		case '(':
			if cs == 0 {
				cp++
			}
		case ')':
			if cs == 0 {
				cp--
			}
		case '\\':
			i++
		case '/':
			if cs == 0 && cp == 0 {
				a = append(a, s[:i])
				s = s[i+1:]
				i = 0
				continue
			}
		case '|':
			if cs == 0 && cp == 0 {
				a = append(a, s[:i])
				s = s[i+1:]
				i = 0
				branches = append(branches, a)
				a = nil
				continue
			}
		}
		i++
	}
	return append(branches, append(a, s))
}

// topLevelRunRegexps returns the regexps that decide whether a top-level test
// runs under a -run pattern: the first element of every alternation branch.
// Every element is compiled first, so an invalid pattern anywhere fails closed.
func topLevelRunRegexps(pattern string) ([]*regexp.Regexp, error) {
	var res []*regexp.Regexp
	for _, branch := range splitRunPattern(pattern) {
		for _, elem := range branch {
			if _, err := regexp.Compile(elem); err != nil {
				return nil, fmt.Errorf("element %q is not a valid regexp: %v", elem, err)
			}
		}
		re, err := regexp.Compile(branch[0])
		if err != nil {
			return nil, err // unreachable: validated above
		}
		res = append(res, re)
	}
	return res, nil
}

// packageDir resolves one go test package argument to a directory under root.
// A recursive pattern is refused: which packages it expands to depends on the
// build, so a static tie cannot say.
func packageDir(root, pkg string) (string, error) {
	if strings.HasSuffix(pkg, "/...") {
		return "", fmt.Errorf("cannot statically tie -run to the recursive package pattern %s; name exact packages", pkg)
	}
	rel := strings.TrimPrefix(pkg, "./")
	dir := filepath.Join(root, filepath.FromSlash(rel))
	fi, err := os.Lstat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "", fmt.Errorf("package directory %s does not exist", rel)
	case err != nil:
		return "", err
	case fi.Mode()&os.ModeSymlink != 0:
		return "", fmt.Errorf("package directory %s is a symlink", rel)
	case !fi.IsDir():
		return "", fmt.Errorf("package path %s is not a directory", rel)
	}
	return dir, nil
}

// topLevelTests lists the top-level Test functions in dir's _test.go files and
// the files it refused to count because a build constraint may exclude them
// from CI's build.
func topLevelTests(dir string) (names, constrained []string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	fset := token.NewFileSet()
	for _, ent := range entries {
		name := ent.Name()
		// go test ignores files whose names start with '_' or '.', so their
		// tests never run and must not count.
		if !strings.HasSuffix(name, "_test.go") || name[0] == '_' || name[0] == '.' {
			continue
		}
		info, err := ent.Info()
		if err != nil {
			return nil, nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, nil, fmt.Errorf("%s is not a regular file", name)
		}
		if filenameConstrained(name) {
			constrained = append(constrained, name)
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, nil, fmt.Errorf("parse %s: %v", name, err)
		}
		if hasBuildConstraint(f) {
			constrained = append(constrained, name)
			continue
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil {
				continue
			}
			if isTopLevelTestName(fd.Name.Name) {
				names = append(names, fd.Name.Name)
			}
		}
	}
	return names, constrained, nil
}

// hasBuildConstraint reports whether f carries a //go:build or // +build line
// before its package clause.
func hasBuildConstraint(f *ast.File) bool {
	for _, g := range f.Comments {
		if g.Pos() >= f.Package {
			continue
		}
		for _, c := range g.List {
			t := strings.TrimSpace(c.Text)
			if strings.HasPrefix(t, "//go:build") || strings.HasPrefix(t, "// +build") {
				return true
			}
		}
	}
	return false
}

// isTopLevelTestName mirrors testing.isTest for the "Test" prefix: "Test", or
// "Test" followed by a rune that is not lowercase.
func isTopLevelTestName(name string) bool {
	if !strings.HasPrefix(name, "Test") {
		return false
	}
	rest := name[len("Test"):]
	if rest == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return !unicode.IsLower(r)
}

// knownGOOS and knownGOARCH are the filename suffixes Go treats as build
// constraints (go/build's goodOSArchFile).
var (
	knownGOOS = map[string]bool{
		"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true,
		"hurd": true, "illumos": true, "ios": true, "js": true, "linux": true, "nacl": true,
		"netbsd": true, "openbsd": true, "plan9": true, "solaris": true, "wasip1": true,
		"windows": true, "zos": true,
	}
	knownGOARCH = map[string]bool{
		"386": true, "amd64": true, "arm": true, "arm64": true, "loong64": true, "mips": true,
		"mips64": true, "mips64le": true, "mipsle": true, "ppc64": true, "ppc64le": true,
		"riscv64": true, "s390x": true, "sparc64": true, "wasm": true,
	}
)

// filenameConstrained reports whether name (a _test.go file) ends in a
// _GOOS, _GOARCH or _GOOS_GOARCH suffix, which excludes it on other targets.
func filenameConstrained(name string) bool {
	parts := strings.Split(strings.TrimSuffix(name, "_test.go"), "_")
	n := len(parts)
	if n < 2 {
		return false
	}
	last := parts[n-1]
	if knownGOOS[last] || knownGOARCH[last] {
		return true
	}
	return n >= 3 && knownGOOS[parts[n-2]] && knownGOARCH[last]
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

// ---- Cargo runner support ----
//
// A Cargo runner is tied in its closest static form: the package must be a
// workspace member, a CI cargo test invocation of the workspace must actually
// run it (honouring -p, --workspace and default-members), and the runner's
// filter must select at least one runnable #[test] function that CI's filter
// also selects. This is a text-level tie: it does not evaluate GitHub Actions
// job/step `if:` conditions or continue-on-error; internal/ciworkflow pins the
// shape and conditions of ci.yml separately, and this guard only reads the
// command lines. The Rust test scan is a deliberately narrow static model of
// Cargo's target discovery (auto-discovered lib and integration tests only):
// unsupported target configuration is an error, and a test behind an
// unevaluable cfg or cfg_attr is not counted as runnable. The model can still
// under-count (rejecting a valid tie); it cannot prove that every selected test
// runs.

// cargoTestInvocation is one parsed `cargo test` argument list.
type cargoTestInvocation struct {
	packages     []string
	manifestPath string
	hasManifest  bool
	workspace    bool
	filter       string
	hasFilter    bool
}

// parseCargoTest parses one cargo test argument list. Build-mode flags that
// cannot change which tests run are accepted; every other flag is refused
// rather than guessed, so a new form must be added deliberately.
func parseCargoTest(args string) (cargoTestInvocation, error) {
	var inv cargoTestInvocation
	fields, err := splitArgs(args)
	if err != nil {
		return inv, err
	}
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		switch {
		case f == "-p" || f == "--package":
			if i+1 >= len(fields) {
				return inv, fmt.Errorf("%s needs a package", f)
			}
			i++
			if fields[i] == "" {
				return inv, fmt.Errorf("%s package is empty", f)
			}
			inv.packages = append(inv.packages, fields[i])
		case strings.HasPrefix(f, "--package="):
			v := strings.TrimPrefix(f, "--package=")
			if v == "" {
				return inv, errors.New("--package value is empty")
			}
			inv.packages = append(inv.packages, v)
		case f == "--manifest-path":
			if i+1 >= len(fields) {
				return inv, errors.New("--manifest-path needs a value")
			}
			if inv.hasManifest {
				return inv, errors.New("--manifest-path given twice")
			}
			i++
			if fields[i] == "" {
				return inv, errors.New("--manifest-path value is empty")
			}
			inv.manifestPath, inv.hasManifest = fields[i], true
		case strings.HasPrefix(f, "--manifest-path="):
			if inv.hasManifest {
				return inv, errors.New("--manifest-path given twice")
			}
			v := strings.TrimPrefix(f, "--manifest-path=")
			if v == "" {
				return inv, errors.New("--manifest-path value is empty")
			}
			inv.manifestPath, inv.hasManifest = v, true
		case f == "--workspace" || f == "--all":
			inv.workspace = true
		case f == "--locked" || f == "--offline" || f == "--frozen":
			// build-mode flags: they do not change which tests run
		case strings.HasPrefix(f, "-"):
			return inv, fmt.Errorf("unsupported cargo test flag %q (extend the guard deliberately)", f)
		default:
			if inv.hasFilter {
				return inv, fmt.Errorf("cargo test takes at most one filter, got %q and %q", inv.filter, f)
			}
			inv.filter, inv.hasFilter = f, true
		}
	}
	if inv.workspace && len(inv.packages) > 0 {
		return inv, errors.New("cargo test --workspace conflicts with -p")
	}
	if inv.hasFilter && inv.filter == "" {
		return inv, errors.New("cargo test filter is empty")
	}
	return inv, nil
}

// tomlSectionValue returns the raw value of key inside [section] of a
// Cargo.toml. Minimal by design: no multi-line values; a value it cannot read
// exactly is an error at the caller.
func tomlSectionValue(text, section, key string) (string, bool) {
	cur := ""
	for _, line := range strings.Split(text, "\n") {
		l := strings.TrimSpace(line)
		if i := strings.IndexByte(l, '#'); i >= 0 {
			l = strings.TrimSpace(l[:i])
		}
		if l == "" {
			continue
		}
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			cur = strings.TrimSpace(strings.Trim(l, "[]"))
			continue
		}
		if cur != section {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v), true
		}
	}
	return "", false
}

// tomlStringArray parses a single-line TOML string array value.
func tomlStringArray(raw, key string) ([]string, error) {
	if !strings.HasPrefix(raw, "[") || !strings.HasSuffix(raw, "]") {
		return nil, fmt.Errorf("%s must be a single-line array (extend the guard deliberately)", key)
	}
	fields, err := splitArgs(strings.NewReplacer(",", " ").Replace(strings.TrimSuffix(strings.TrimPrefix(raw, "["), "]")))
	if err != nil {
		return nil, fmt.Errorf("%s: %v", key, err)
	}
	return fields, nil
}

// rustPackage is the narrowly modeled slice of a member's Cargo.toml. Anything
// that changes target discovery outside this model is refused by
// readRustPackage rather than guessed.
type rustPackage struct {
	dir       string
	name      string
	libTests  bool // the lib target's unit tests are built
	autotests bool // tests/ integration targets are auto-discovered
}

// rustWorkspace is the repository's Rust workspace: its member packages and
// the default-members selection an unqualified `cargo test` runs.
type rustWorkspace struct {
	packages       map[string]rustPackage
	memberPaths    map[string]string // raw members entry -> package name
	defaultMembers []string          // package names; empty means every member
}

func (w *rustWorkspace) allMembers() []string {
	all := make([]string, 0, len(w.packages))
	for p := range w.packages {
		all = append(all, p)
	}
	sort.Strings(all)
	return all
}

// packagesFor is the package set an invocation runs: -p names packages,
// --workspace means every member, and an unqualified cargo test runs
// default-members (or every member when the manifest does not restrict them).
func (w *rustWorkspace) packagesFor(inv cargoTestInvocation) []string {
	switch {
	case len(inv.packages) > 0:
		return inv.packages
	case inv.workspace:
		return w.allMembers()
	case len(w.defaultMembers) > 0:
		return w.defaultMembers
	default:
		return w.allMembers()
	}
}

func (w *rustWorkspace) runs(inv cargoTestInvocation, pkg string) bool {
	return contains(w.packagesFor(inv), pkg)
}

// readRustPackage reads one member manifest, modeling only the supported
// configuration: an auto-discovered lib target and tests/ integration targets.
func readRustPackage(root, dir string) (rustPackage, error) {
	manifest := path.Join(dir, "Cargo.toml")
	text, err := readRepoText(root, manifest)
	if err != nil {
		return rustPackage{}, err
	}
	pkg := rustPackage{dir: dir, libTests: true, autotests: true}
	section := ""
	for n, line := range strings.Split(text, "\n") {
		l := strings.TrimSpace(line)
		if i := strings.IndexByte(l, '#'); i >= 0 {
			l = strings.TrimSpace(l[:i])
		}
		if l == "" {
			continue
		}
		if strings.HasPrefix(l, "[[") {
			return pkg, fmt.Errorf("%s:%d: unsupported target table %q (the guard models only auto-discovered lib and integration tests)", manifest, n+1, l)
		}
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			section = strings.TrimSpace(strings.Trim(l, "[]"))
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			return pkg, fmt.Errorf("%s:%d: cannot parse %q", manifest, n+1, l)
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if strings.HasPrefix(k, `"`) || strings.HasPrefix(k, "'") {
			return pkg, fmt.Errorf("%s:%d: quoted TOML key %q is not supported (extend the guard deliberately)", manifest, n+1, k)
		}
		switch {
		case section == "package" && (k == "autolib" || k == "autobins" || k == "autoexamples" || k == "autobenches" || k == "default-run"):
			return pkg, fmt.Errorf("%s:%d: unsupported key %q (target selection is not modeled)", manifest, n+1, k)
		case k == "harness" || k == "required-features":
			return pkg, fmt.Errorf("%s:%d: unsupported key %q (target selection is not modeled)", manifest, n+1, k)
		case section == "package" && k == "name":
			if len(v) < 2 || !strings.HasPrefix(v, `"`) || !strings.HasSuffix(v, `"`) {
				return pkg, fmt.Errorf("%s:%d: package name is not a quoted string", manifest, n+1)
			}
			pkg.name = v[1 : len(v)-1]
		case section == "package" && k == "autotests":
			b, err := tomlBool(v)
			if err != nil {
				return pkg, fmt.Errorf("%s:%d: autotests: %v", manifest, n+1, err)
			}
			pkg.autotests = b
		case section == "lib" && k == "test":
			b, err := tomlBool(v)
			if err != nil {
				return pkg, fmt.Errorf("%s:%d: [lib] test: %v", manifest, n+1, err)
			}
			pkg.libTests = b
		case section == "lib":
			return pkg, fmt.Errorf("%s:%d: unsupported [lib] key %q (extend the guard deliberately)", manifest, n+1, k)
		}
	}
	if pkg.name == "" {
		return pkg, fmt.Errorf("%s: no [package] name", manifest)
	}
	return pkg, nil
}

func tomlBool(v string) (bool, error) {
	switch v {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, fmt.Errorf("%q is not a boolean literal", v)
}

// cargoWorkspace reads rust/Cargo.toml and every member manifest.
func cargoWorkspace(root string) (*rustWorkspace, error) {
	wsText, err := readRepoText(root, CargoWorkspace)
	if err != nil {
		return nil, err
	}
	// The guard models a virtual workspace manifest with a single bare
	// [workspace] table and bare selection keys. Any other table header (a root
	// package, a quoted ["package"], a [[bin]], a [workspace.metadata]) or a
	// top-level assignment is refused rather than read as "virtual".
	section := ""
	for n, line := range strings.Split(wsText, "\n") {
		l := strings.TrimSpace(line)
		if i := strings.IndexByte(l, '#'); i >= 0 {
			l = strings.TrimSpace(l[:i])
		}
		if l == "" {
			continue
		}
		if strings.HasPrefix(l, "[") {
			if !strings.HasSuffix(l, "]") || strings.HasPrefix(l, "[[") {
				return nil, fmt.Errorf("%s:%d: unsupported table header %q (extend the guard deliberately)", CargoWorkspace, n+1, l)
			}
			header := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(l, "["), "]"))
			if header != "workspace" {
				return nil, fmt.Errorf("%s:%d: unsupported root table %q (the guard models a virtual workspace with only [workspace])", CargoWorkspace, n+1, header)
			}
			section = header
			continue
		}
		if section == "" {
			return nil, fmt.Errorf("%s:%d: top-level assignment %q is not supported (the guard models a virtual workspace with only [workspace])", CargoWorkspace, n+1, l)
		}
		k, _, ok := strings.Cut(l, "=")
		if !ok {
			return nil, fmt.Errorf("%s:%d: cannot parse %q", CargoWorkspace, n+1, l)
		}
		k = strings.TrimSpace(k)
		if strings.HasPrefix(k, `"`) || strings.HasPrefix(k, "'") {
			return nil, fmt.Errorf("%s:%d: quoted TOML key %q is not supported (extend the guard deliberately)", CargoWorkspace, n+1, k)
		}
		switch k {
		case "resolver", "members", "default-members":
		default:
			return nil, fmt.Errorf("%s:%d: unsupported [workspace] key %q (extend the guard deliberately)", CargoWorkspace, n+1, k)
		}
	}
	raw, ok := tomlSectionValue(wsText, "workspace", "members")
	if !ok {
		return nil, fmt.Errorf("%s: no [workspace] members", CargoWorkspace)
	}
	members, err := tomlStringArray(raw, "members")
	if err != nil {
		return nil, fmt.Errorf("%s: %v", CargoWorkspace, err)
	}
	if len(members) == 0 {
		return nil, fmt.Errorf("%s: no workspace members", CargoWorkspace)
	}
	w := &rustWorkspace{packages: map[string]rustPackage{}, memberPaths: map[string]string{}}
	for _, m := range members {
		if !validRepoRel(m) {
			return nil, fmt.Errorf("%s: invalid member path %q", CargoWorkspace, m)
		}
		pkg, err := readRustPackage(root, path.Join("rust", m))
		if err != nil {
			return nil, err
		}
		if prev, dup := w.packages[pkg.name]; dup {
			return nil, fmt.Errorf("duplicate Rust package %q at %s and %s", pkg.name, prev.dir, pkg.dir)
		}
		w.packages[pkg.name] = pkg
		w.memberPaths[m] = pkg.name
	}
	if raw, ok := tomlSectionValue(wsText, "workspace", "default-members"); ok {
		dms, err := tomlStringArray(raw, "default-members")
		if err != nil {
			return nil, fmt.Errorf("%s: %v", CargoWorkspace, err)
		}
		for _, d := range dms {
			p, ok := w.memberPaths[d]
			if !ok {
				if _, isName := w.packages[d]; isName {
					p, ok = d, true
				}
			}
			if !ok {
				return nil, fmt.Errorf("%s: default-members entry %q is neither a member path nor a package name (extend the guard deliberately)", CargoWorkspace, d)
			}
			w.defaultMembers = append(w.defaultMembers, p)
		}
	}
	return w, nil
}

// maskRustNonCode blanks comments (line and nested block) and the contents of
// string, raw-string and char literals, preserving newlines and the surrounding
// code, so a later line scan cannot be fooled by non-code text.
func maskRustNonCode(src string) string {
	var out strings.Builder
	out.Grow(len(src))
	rs := []rune(src)
	var block, rawHashes int
	inString, inLine, inRaw := false, false, false
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		next := func(off int) rune {
			if i+off < len(rs) {
				return rs[i+off]
			}
			return 0
		}
		switch {
		case inLine:
			if c == '\n' {
				inLine = false
				out.WriteRune('\n')
			} else {
				out.WriteRune(' ')
			}
		case block > 0:
			switch {
			case c == '/' && next(1) == '*':
				block++
				i++
				out.WriteString("  ")
			case c == '*' && next(1) == '/':
				block--
				i++
				out.WriteString("  ")
			case c == '\n':
				out.WriteRune('\n')
			default:
				out.WriteRune(' ')
			}
		case inRaw:
			switch {
			case c == '"' && hasHashes(rs, i+1, rawHashes):
				out.WriteRune('"')
				for k := 0; k < rawHashes; k++ {
					out.WriteRune('#')
				}
				i += rawHashes
				inRaw = false
			case c == '\n':
				out.WriteRune('\n')
			default:
				out.WriteRune(' ')
			}
		case inString:
			switch c {
			case '\\':
				out.WriteRune(' ')
				if i+1 < len(rs) {
					i++
					if rs[i] == '\n' {
						out.WriteRune('\n')
					} else {
						out.WriteRune(' ')
					}
				}
			case '"':
				inString = false
				out.WriteRune('"')
			case '\n':
				out.WriteRune('\n') // a multiline string keeps its line structure
			default:
				out.WriteRune(' ')
			}
		case c == '/' && next(1) == '/':
			i++
			inLine = true
			out.WriteString("  ")
		case c == '/' && next(1) == '*':
			i++
			block = 1
			out.WriteString("  ")
		case c == '"':
			inString = true
			out.WriteRune('"')
		case c == '\'':
			if end := charLiteralEnd(rs, i); end > 0 {
				for j := i; j <= end; j++ {
					if rs[j] == '\n' {
						out.WriteRune('\n')
					} else {
						out.WriteRune(' ')
					}
				}
				i = end
			} else {
				out.WriteRune(c) // a lifetime or an unclosed quote: ordinary code
			}
		case c == 'r' || (c == 'b' || c == 'c') && next(1) == 'r':
			if !isRawStringStart(rs, i) {
				out.WriteRune(c)
				continue
			}
			j := i
			if rs[j] == 'b' || rs[j] == 'c' {
				out.WriteRune(rs[j])
				j++
			}
			out.WriteRune('r')
			j++
			n := 0
			for j < len(rs) && rs[j] == '#' {
				n++
				out.WriteRune('#')
				j++
			}
			out.WriteRune('"')
			i = j
			inRaw, rawHashes = true, n
		default:
			out.WriteRune(c)
		}
	}
	return out.String()
}

// hasHashes reports whether rs[i:] starts with n '#' characters.
func hasHashes(rs []rune, i, n int) bool {
	for k := 0; k < n; k++ {
		if i+k >= len(rs) || rs[i+k] != '#' {
			return false
		}
	}
	return true
}

// charLiteralEnd returns the index of the closing quote of a char literal
// starting at rs[i] == '\”, or -1 when it is not one (a lifetime, say).
func charLiteralEnd(rs []rune, i int) int {
	j := i + 1
	if j >= len(rs) {
		return -1
	}
	if rs[j] == '\\' {
		j++
		if j >= len(rs) {
			return -1
		}
		switch rs[j] {
		case 'u':
			j++
			if j < len(rs) && rs[j] == '{' {
				for j < len(rs) && rs[j] != '}' {
					j++
				}
				if j < len(rs) {
					j++ // past the closing '}'
				}
			}
		case 'x':
			j += 3
		default:
			j++
		}
	} else {
		j++
	}
	if j < len(rs) && rs[j] == '\'' {
		return j
	}
	return -1
}

// isRawStringStart reports whether rs[i] starts a raw string (r", br", cr",
// with any number of '#').
func isRawStringStart(rs []rune, i int) bool {
	j := i
	if rs[j] == 'b' || rs[j] == 'c' {
		j++
	}
	if j >= len(rs) || rs[j] != 'r' {
		return false
	}
	j++
	for j < len(rs) && rs[j] == '#' {
		j++
	}
	return j < len(rs) && rs[j] == '"'
}

// normalizeAttr removes whitespace from an attribute, so #[ ignore ], #[ignore]
// and #[ ignore = "why" ] compare alike.
func normalizeAttr(a string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, a)
}

// attrKind classifies a normalized attribute as "test", "ignore", "cfg",
// "cfg_attr" or "" for anything else.
func attrKind(a string) string {
	a = normalizeAttr(a)
	a = strings.TrimPrefix(a, "#![")
	a = strings.TrimPrefix(a, "#[")
	a = strings.TrimSuffix(a, "]")
	name, _, _ := strings.Cut(a, "(")
	name, _, _ = strings.Cut(name, "=")
	switch name {
	case "test", "ignore", "cfg", "cfg_attr":
		return name
	}
	return ""
}

// rustTest is one #[test] function found by the static scan. runnable is false
// when an attribute makes its execution unprovable (cfg other than cfg(test),
// cfg_attr); ignored is true for #[ignore].
type rustTest struct {
	name     string
	file     string
	ignored  bool
	runnable bool
}

// rustTests statically scans only the package's recognized compiled test
// targets: the crate roots src/lib.rs and src/main.rs (their own contents; tests
// in submodules are not followed), and the direct auto-discovered integration
// targets tests/*.rs. Every read goes through readRepoText/lstatUnder, so a
// symlink or non-regular file on the path is refused. It never runs them.
func rustTests(root string, pkg rustPackage) ([]rustTest, error) {
	var out []rustTest
	if pkg.libTests {
		for _, rel := range []string{"src/lib.rs", "src/main.rs"} {
			repoRel := path.Join(pkg.dir, rel)
			text, err := readRepoText(root, repoRel)
			if errors.Is(err, os.ErrNotExist) {
				continue
			} else if err != nil {
				return nil, err
			}
			tests, err := scanRustTests(text, repoRel)
			if err != nil {
				return nil, err
			}
			out = append(out, tests...)
		}
	}
	if pkg.autotests {
		dirRel := path.Join(pkg.dir, "tests")
		fi, err := lstatUnder(root, dirRel)
		if errors.Is(err, os.ErrNotExist) {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%s: is a symlink", dirRel)
		}
		if !fi.IsDir() {
			return nil, fmt.Errorf("%s: not a directory", dirRel)
		}
		ents, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dirRel)))
		if err != nil {
			return nil, err
		}
		for _, ent := range ents {
			rel := path.Join(dirRel, ent.Name())
			if ent.IsDir() {
				return nil, fmt.Errorf("%s: unsupported directory under tests/ (only direct tests/*.rs targets are modeled)", rel)
			}
			if !strings.HasSuffix(ent.Name(), ".rs") {
				continue
			}
			text, err := readRepoText(root, rel)
			if err != nil {
				return nil, err
			}
			tests, err := scanRustTests(text, rel)
			if err != nil {
				return nil, err
			}
			out = append(out, tests...)
		}
	}
	return out, nil
}

// scanRustTests finds #[test] functions in one Rust source file with their
// eligibility attributes. It is a line scan over masked source, not a Rust
// parser: a multi-line attribute, a crate-level cfg, or an unevaluable
// cfg/cfg_attr on a test is refused or marked not runnable, never assumed.
func scanRustTests(src, file string) ([]rustTest, error) {
	masked := maskRustNonCode(src)
	var out []rustTest
	var attrs []string
	for n, line := range strings.Split(masked, "\n") {
		l := strings.TrimSpace(line)
		for strings.HasPrefix(l, "#![") {
			end := strings.IndexByte(l, ']')
			if end < 0 {
				return nil, fmt.Errorf("%s:%d: multi-line inner attribute is not supported by the static scan", file, n+1)
			}
			a := l[:end+1]
			if k := attrKind(a); k == "cfg" || k == "cfg_attr" {
				return nil, fmt.Errorf("%s:%d: crate-level %s may disable the whole target", file, n+1, normalizeAttr(a))
			}
			l = strings.TrimSpace(l[end+1:])
		}
		for strings.HasPrefix(l, "#[") {
			end := strings.IndexByte(l, ']')
			if end < 0 {
				return nil, fmt.Errorf("%s:%d: multi-line attribute is not supported by the static scan", file, n+1)
			}
			attrs = append(attrs, l[:end+1])
			l = strings.TrimSpace(l[end+1:])
		}
		if l == "" {
			continue
		}
		if strings.HasPrefix(l, "mod ") || strings.HasPrefix(l, "pub mod ") || strings.HasPrefix(l, "pub(crate) mod ") {
			for _, a := range attrs {
				switch attrKind(a) {
				case "cfg":
					if normalizeAttr(a) != "#[cfg(test)]" {
						return nil, fmt.Errorf("%s:%d: module-level %s is not supported by the static scan", file, n+1, normalizeAttr(a))
					}
				case "cfg_attr":
					return nil, fmt.Errorf("%s:%d: module-level %s is not supported by the static scan", file, n+1, normalizeAttr(a))
				}
			}
		}
		if i := strings.Index(l, "fn "); i >= 0 {
			name := l[i+len("fn "):]
			if j := strings.IndexAny(name, "(<"); j >= 0 {
				name = name[:j]
			}
			name = strings.TrimSpace(name)
			isTest, ignored, runnable := false, false, true
			for _, a := range attrs {
				switch attrKind(a) {
				case "test":
					isTest = true
				case "ignore":
					ignored = true
				case "cfg":
					if normalizeAttr(a) != "#[cfg(test)]" {
						runnable = false
					}
				case "cfg_attr":
					runnable = false
				}
			}
			if isTest && name != "" {
				out = append(out, rustTest{name: name, file: file, ignored: ignored, runnable: runnable})
			}
		}
		attrs = nil
	}
	return out, nil
}

// cargoTieProblems reports why one Cargo runner is not tied to CI. Only a CI
// invocation that names the Rust workspace with --manifest-path is counted: a
// bare `cargo test` could run in any directory, so it cannot be tied.
func cargoTieProblems(root, evalPath string, inv cargoTestInvocation, ciInvs []cargoTestInvocation) []error {
	ws, err := cargoWorkspace(root)
	if err != nil {
		return []error{fmt.Errorf("%s: %v", evalPath, err)}
	}
	if inv.hasManifest && inv.manifestPath != CargoWorkspace {
		return []error{fmt.Errorf("%s: cargo test --manifest-path %q is not the Rust workspace %s", evalPath, inv.manifestPath, CargoWorkspace)}
	}
	var problems []error
	seen := map[string]bool{}
	for _, p := range ws.packagesFor(inv) {
		if seen[p] {
			continue
		}
		seen[p] = true
		pkg, ok := ws.packages[p]
		if !ok {
			problems = append(problems, fmt.Errorf("%s: cargo test package %q is not a member of the Rust workspace %s", evalPath, p, CargoWorkspace))
			continue
		}
		var covering []cargoTestInvocation
		for _, ci := range ciInvs {
			if ci.manifestPath == CargoWorkspace && ws.runs(ci, p) {
				covering = append(covering, ci)
			}
		}
		if len(covering) == 0 {
			problems = append(problems, fmt.Errorf("%s: cargo test package %s is not covered by any ci.yml cargo test invocation of %s", evalPath, p, CargoWorkspace))
			continue
		}
		tests, err := rustTests(root, pkg)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %v", evalPath, err))
			continue
		}
		var selected []rustTest
		for _, tst := range tests {
			if !inv.hasFilter || strings.Contains(tst.name, inv.filter) {
				selected = append(selected, tst)
			}
		}
		runnable := 0
		for _, tst := range selected {
			switch {
			case tst.ignored:
				problems = append(problems, fmt.Errorf("%s: cargo test filter %q selects the ignored test %s (%s), which does not run", evalPath, inv.filter, tst.name, tst.file))
			case !tst.runnable:
				problems = append(problems, fmt.Errorf("%s: cargo test filter %q selects %s (%s), which is behind an unevaluable cfg/cfg_attr and may not run", evalPath, inv.filter, tst.name, tst.file))
			default:
				runnable++
			}
		}
		if runnable == 0 {
			problems = append(problems, fmt.Errorf("%s: cargo test filter %q matches no runnable #[test] function in package %s", evalPath, inv.filter, p))
			continue
		}
		tied := false
		for _, ci := range covering {
			if !ci.hasFilter {
				tied = true
				break
			}
			all := true
			for _, tst := range selected {
				if !tst.runnable || tst.ignored {
					continue
				}
				if !strings.Contains(tst.name, ci.filter) {
					all = false
					break
				}
			}
			if all {
				tied = true
				break
			}
		}
		if !tied {
			problems = append(problems, fmt.Errorf("%s: cargo test package %s: ci.yml runs it only under a filter that does not select the eval's tests", evalPath, p))
		}
	}
	return problems
}
