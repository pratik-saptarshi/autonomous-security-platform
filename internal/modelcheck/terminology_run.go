package modelcheck

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// Outcomes of a lint run. Gate convention (control-plane/cmd/bootgate): the
// tokens are PASS, SKIP and FAIL; PASS and SKIP exit 0, FAIL exits 1, a usage
// or execution error exits 2. SKIP is never PASS: a lint that scanned nothing
// says SKIP.
const (
	TermPass = "PASS"
	TermSkip = "SKIP"
	TermFail = "FAIL"
)

// TermOutcome is the result of one run.
type TermOutcome struct {
	Status      string
	Reason      string
	Findings    []string // one line per violation, sorted by file and line
	Identifiers int      // identifiers and names scanned
	Files       int      // files scanned
}

const (
	defaultTermConfig = "eval/model/terminology-lint/config.json"

	repoPlanPath      = "docs/plans/2026-12-08-execution-plan-v2.html"
	repoBreakdownPath = "docs/plans/2026-12-08-execution-breakdown.html"
	repoMapPath       = "GLOSSARY-MAP.md"
)

// readRepoFile reads a repository file through the filesystem guards: no
// symlink on any directory above it or on the file, regular files only, 1 MiB.
// exists is false when the file or one of its directories is absent.
func readRepoFile(root, rel string) (b []byte, exists bool, err error) {
	parts := strings.Split(rel, "/")
	ok, err := checkDirChain(root, parts[:len(parts)-1]...)
	if err != nil || !ok {
		return nil, false, err
	}
	b, err = readRegular(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, true, err
	}
	return b, true, nil
}

// LoadRepoTermCatalog derives the catalogue from the plan (section 2.2: the
// nine canonical terms and their "Not this" cells), the glossary map and the
// per-context glossaries (their context terms) under root, on every call.
func LoadRepoTermCatalog(root string) (*TermCatalog, error) {
	need := func(rel string) ([]byte, error) {
		b, ok, err := readRepoFile(root, rel)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%s: file missing", rel)
		}
		return b, nil
	}
	plan, err := need(repoPlanPath)
	if err != nil {
		return nil, err
	}
	bd, err := need(repoBreakdownPath)
	if err != nil {
		return nil, err
	}
	mp, err := need(repoMapPath)
	if err != nil {
		return nil, err
	}
	spec, err := LoadGlossarySpec(plan, bd, mp)
	if err != nil {
		return nil, err
	}
	var ts []TermInfo
	for _, c := range spec.Canonical {
		ts = append(ts, TermInfo{Name: c.Name, Path: spec.Contexts[0].Path, NotThis: c.NotThis, Canonical: true})
	}
	for _, c := range spec.Contexts {
		src, err := need(c.Path)
		if err != nil {
			return nil, err
		}
		if t, n := sectionTable(src, "Context terms"); n == 1 {
			ti, ni := t.Col("Term"), t.Col("Not this")
			if ti < 0 || ni < 0 {
				return nil, fmt.Errorf(`%s: "Context terms" table needs columns Term and Not this`, c.Path)
			}
			for _, r := range t.Rows {
				ts = append(ts, TermInfo{Name: NormalizeText(cell(r, ti)), Path: c.Path, NotThis: NormalizeText(cell(r, ni))})
			}
		}
		if t, n := sectionTable(src, "Sharpening notes"); n == 1 {
			if ti := t.Col("Term"); ti >= 0 {
				for _, r := range t.Rows {
					ts = append(ts, TermInfo{Name: NormalizeText(cell(r, ti)), Path: c.Path, Sharpening: true})
				}
			}
		}
	}
	return NewTermCatalog(ts), nil
}

// skipDir names directories the scan never enters (Go tooling conventions).
func skipDir(name string) bool {
	return name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// RunTerminologyLint runs the lint over the tree at root with the
// configuration at configRel (a clean relative path); catalog is called only
// once a table exists. Not configured (no configuration, no table, no target
// files, or targets that declare no identifier) is SKIP; any violation or any
// malformed, unreadable, symlinked, oversize or unparsable input is FAIL.
func RunTerminologyLint(root, configRel string, catalog func() (*TermCatalog, error)) TermOutcome {
	fail := func(f string, a ...any) TermOutcome {
		return TermOutcome{Status: TermFail, Reason: fmt.Sprintf(f, a...)}
	}
	skip := func(f string, a ...any) TermOutcome {
		return TermOutcome{Status: TermSkip, Reason: fmt.Sprintf(f, a...)}
	}
	if !cleanRel(configRel) {
		return fail("configuration path %q must be a clean relative path inside the repository", configRel)
	}
	src, ok, err := readRepoFile(root, configRel)
	switch {
	case err != nil:
		return fail("configuration %s: %v", configRel, err)
	case !ok:
		return skip("no configuration file at %s: the terminology lint is not configured", configRel)
	}
	cfg, err := ParseTermConfig(src)
	if err != nil {
		return fail("%v", err)
	}
	tsv, ok, err := readRepoFile(root, cfg.Table)
	switch {
	case err != nil:
		return fail("table %s: %v", cfg.Table, err)
	case !ok:
		return skip("no table at %s: nothing is banned yet", cfg.Table)
	}
	cat, err := catalog()
	if err != nil {
		return fail("cannot derive the glossary terms the table is checked against: %v", err)
	}
	table, err := ParseTermTable(tsv, cat)
	if err != nil {
		return fail("%s: %v", cfg.Table, err)
	}
	if err := cfg.CheckAgainst(table); err != nil {
		return fail("%v", err)
	}

	var all []TermFinding
	files, idents := 0, 0
	excluded := func(rel string) bool {
		for _, e := range cfg.Exclude {
			if rel == e.Path || strings.HasPrefix(rel, e.Path+"/") {
				return true
			}
		}
		return false
	}
	scanBytes := func(rel string, b []byte, lint func(string, []byte, *TermTable, *TermConfig) (int, []TermFinding)) {
		n, fs := lint(rel, b, table, cfg)
		files++
		idents += n
		all = append(all, fs...)
	}
	scan := func(rel string, lint func(string, []byte, *TermTable, *TermConfig) (int, []TermFinding)) {
		b, err := readRegular(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			msg := "unreadable: " + err.Error()
			if r, ok := asRefusal(err); ok {
				msg = "refused: " + r.msg
			}
			all = append(all, TermFinding{File: rel, Message: msg})
			return
		}
		scanBytes(rel, b, lint)
	}
	var missing []string
	for _, r := range cfg.Roots {
		abs := filepath.Join(root, filepath.FromSlash(r))
		rp := strings.Split(r, "/")
		if _, cerr := checkDirChain(root, rp[:len(rp)-1]...); cerr != nil {
			all = append(all, TermFinding{File: r, Message: "refused: " + cerr.Error()})
			continue
		}
		fi, err := os.Lstat(abs)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			missing = append(missing, r)
			continue
		case err != nil:
			all = append(all, TermFinding{File: r, Message: "unreadable: " + err.Error()})
			continue
		case fi.Mode()&os.ModeSymlink != 0:
			all = append(all, TermFinding{File: r, Message: "refused: root is a symlink; symlinks are refused"})
			continue
		case !fi.IsDir():
			all = append(all, TermFinding{File: r, Message: "refused: root is not a directory"})
			continue
		}
		werr := filepath.WalkDir(abs, func(p string, d fs.DirEntry, werr error) error {
			rel, rerr := filepath.Rel(root, p)
			if rerr != nil {
				return rerr
			}
			rel = filepath.ToSlash(rel)
			if werr != nil {
				all = append(all, TermFinding{File: rel, Message: "unreadable: " + werr.Error()})
				return nil
			}
			if excluded(rel) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			name := d.Name()
			isGo, isSchema := strings.HasSuffix(name, ".go"), strings.HasSuffix(name, ".schema.json")
			switch {
			case d.Type()&fs.ModeSymlink != 0:
				all = append(all, TermFinding{File: rel, Message: "refused: symlink; symlinks are refused"})
			case d.IsDir():
				if p != abs && skipDir(name) {
					return filepath.SkipDir
				}
			case isGo:
				scan(rel, LintGo)
			case isSchema:
				scan(rel, LintSchema)
			}
			return nil
		})
		if werr != nil {
			all = append(all, TermFinding{File: r, Message: "unreadable: " + werr.Error()})
		}
	}
	for _, rel := range cfg.EventCatalogues {
		if excluded(rel) {
			continue
		}
		// The ancestor-guarded read decides: absent is not a target yet; any
		// error (symlinked directory, not a regular file, oversize, unreadable)
		// is a finding and the catalogue is not scanned.
		b, ok, err := readRepoFile(root, rel)
		switch {
		case err != nil:
			msg := "unreadable: " + err.Error()
			if r, isRef := asRefusal(err); isRef {
				msg = "refused: " + r.msg
			}
			all = append(all, TermFinding{File: rel, Message: msg})
		case ok:
			scanBytes(rel, b, LintEvents)
		}
	}

	sort.SliceStable(all, func(i, j int) bool {
		if all[i].File != all[j].File {
			return all[i].File < all[j].File
		}
		if all[i].Line != all[j].Line {
			return all[i].Line < all[j].Line
		}
		return all[i].Message < all[j].Message
	})
	out := TermOutcome{Identifiers: idents, Files: files}
	for _, f := range all {
		out.Findings = append(out.Findings, f.String())
	}
	switch {
	case len(all) > 0:
		out.Status, out.Reason = TermFail, fmt.Sprintf("%d violation(s)", len(all))
	case files == 0:
		out.Status = TermSkip
		out.Reason = fmt.Sprintf("no Go, schema or event-catalogue files under the configured roots %v", cfg.Roots)
		if len(missing) > 0 {
			out.Reason += fmt.Sprintf(" (absent: %v)", missing)
		}
	case idents == 0:
		out.Status = TermSkip
		out.Reason = fmt.Sprintf("no identifiers declared in %d file(s) under the configured roots %v: stubs and empty packages scan nothing", files, cfg.Roots)
	default:
		out.Status, out.Reason = TermPass, fmt.Sprintf("scanned %d identifiers and names in %d file(s)", idents, files)
	}
	return out
}

// escapeCtl makes untrusted text safe inside a token line: control and
// separator characters become visible \uXXXX escapes, so a file name can never
// start a line of its own (the same rule as bootgate's clean).
func escapeCtl(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' || r == '\u0085' {
			fmt.Fprintf(&b, "\\u%04x", r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

const termlintUsage = `usage: termlint [-root DIR] [-config PATH]
  -root DIR      repository root (default ".")
  -config PATH   configuration, relative to the root (default "eval/model/terminology-lint/config.json")
output: PASS, SKIP or FAIL token lines on stdout; exit codes: 0 PASS or SKIP, 1 FAIL, 2 usage or execution error
`

// RunTermlint is the cmd/termlint entry point. Automation branches on the exit
// code; the text is for humans.
func RunTermlint(args []string, stdout, stderr io.Writer) int {
	fset := flag.NewFlagSet("termlint", flag.ContinueOnError)
	fset.SetOutput(io.Discard)
	root := fset.String("root", ".", "")
	cfgRel := fset.String("config", defaultTermConfig, "")
	if err := fset.Parse(args); err != nil || fset.NArg() != 0 {
		fmt.Fprint(stderr, termlintUsage)
		return 2
	}
	if fi, err := os.Stat(*root); err != nil || !fi.IsDir() {
		fmt.Fprintf(stderr, "termlint: -root %q is not a directory\n", *root)
		return 2
	}
	if !cleanRel(*cfgRel) {
		fmt.Fprintf(stderr, "termlint: -config %q must be a clean relative path inside -root\n", *cfgRel)
		return 2
	}
	out := RunTerminologyLint(*root, *cfgRel, func() (*TermCatalog, error) { return LoadRepoTermCatalog(*root) })
	for _, f := range out.Findings {
		fmt.Fprintln(stdout, escapeCtl(f))
	}
	switch out.Status {
	case TermPass:
		fmt.Fprintf(stdout, "PASS: terminology-lint: %s\n", escapeCtl(out.Reason))
		return 0
	case TermSkip:
		fmt.Fprintf(stdout, "SKIP: terminology-lint: %s\n", escapeCtl(out.Reason))
		return 0
	}
	fmt.Fprintf(stdout, "FAIL: terminology-lint: %s\n", escapeCtl(out.Reason))
	return 1
}
