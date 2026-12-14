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
// does not stop it from running. Fail closed: an unreadable
// input, an empty command set, an unsupported go test flag, an unrecognised
// runner form, a pattern that matches nothing, or a test file whose build
// constraints may exclude it from CI's build is a problem, never a pass.

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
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
	if !runsScript(wf, BootstrapEval) {
		addf("runner ties: ci.yml: does not invoke %s (the eval chain is broken)", BootstrapEval)
	}
	for _, e := range idx.Entries {
		if e.Status != StatusPassing {
			continue
		}
		problems = append(problems, entryTieProblems(root, e, wf, bs, ciInvs)...)
	}
	return problems
}

// entryTieProblems reports why one passing entry's runner is not tied to CI.
func entryTieProblems(root string, e IndexEntry, wf, bs string, ciInvs []goTestInvocation) []error {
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
