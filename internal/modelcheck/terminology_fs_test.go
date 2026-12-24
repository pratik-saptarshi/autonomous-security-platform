package modelcheck

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TASK-0096 file-system level tests of the terminology lint. Names start with
// TestTerminologyLint so the registered runner runs them.

const cfgRel = "eval/model/terminology-lint/config.json"

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		mustWrite(t, filepath.Join(root, filepath.FromSlash(rel)), content)
	}
}

// baseTree is a repository holding the configuration, the table and a stub
// kernel (no declared identifiers).
func baseTree() map[string]string {
	return map[string]string{
		cfgRel:                      allowCfg,
		"contexts/terminology.tsv":  cleanTSV(),
		"kernel/cmd/kernel/main.go": "// Command kernel is a stub.\npackage main\n\nfunc main() {}\n",
	}
}

func with(base map[string]string, extra map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		if v == "\x00delete" {
			delete(out, k)
			continue
		}
		out[k] = v
	}
	return out
}

func runTree(t *testing.T, files map[string]string) TermOutcome {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, files)
	return RunTerminologyLint(root, cfgRel, func() (*TermCatalog, error) { return testCatalog(), nil })
}

func TestTerminologyLintRun(t *testing.T) {
	const violating = "package kernel\n\ntype AlertBox struct{}\n"
	const clean = "package kernel\n\ntype FindingBox struct{}\n"
	t.Run("a stub that declares no identifiers is SKIP, not PASS", func(t *testing.T) {
		out := runTree(t, baseTree())
		if out.Status != TermSkip || out.Identifiers != 0 || out.Files != 1 || !strings.Contains(out.Reason, "no identifiers") {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("no files under the configured roots is SKIP", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"kernel/cmd/kernel/main.go": "\x00delete"}))
		if out.Status != TermSkip || out.Files != 0 || !strings.Contains(out.Reason, "no Go, schema or event-catalogue files") {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("no configuration file is SKIP", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{cfgRel: "\x00delete"}))
		if out.Status != TermSkip || !strings.Contains(out.Reason, "configuration") {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("a configuration without its table is SKIP", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"contexts/terminology.tsv": "\x00delete", "kernel/x.go": violating}))
		if out.Status != TermSkip || !strings.Contains(out.Reason, "table") || len(out.Findings) != 0 {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("a clean scan of real declarations is PASS", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"kernel/x.go": clean}))
		if out.Status != TermPass || out.Identifiers == 0 || len(out.Findings) != 0 {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("a violation is FAIL with file:line and the glossary term", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"kernel/x.go": violating}))
		want := `kernel/x.go:3: identifier "AlertBox" uses "alert"; use the glossary term "Finding" (` + findingPath + `)`
		if out.Status != TermFail || len(out.Findings) != 1 || out.Findings[0] != want {
			t.Fatalf("%+v\nwant finding %q", out, want)
		}
	})
	t.Run("findings are sorted by path, then line", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{
			"kernel/z.go": violating, "kernel/a.go": violating + "type MuteBox struct{}\n", "gateway/m.go": "package gateway\n\ntype AlertM struct{}\n",
		}))
		var got []string
		for _, f := range out.Findings {
			got = append(got, f[:strings.Index(f, ": ")])
		}
		want := []string{"gateway/m.go:3", "kernel/a.go:3", "kernel/a.go:4", "kernel/z.go:3"}
		if out.Status != TermFail || strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("%v\n%+v", got, out)
		}
	})
	t.Run("unparsable Go is FAIL, not a skip", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"kernel/x.go": "package kernel\n\nfunc (\n"}))
		if out.Status != TermFail || len(out.Findings) != 1 || !strings.Contains(out.Findings[0], "unparsable Go") {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("the allowlist exempts an ACL package and nothing else", func(t *testing.T) {
		inACL := runTree(t, with(baseTree(), map[string]string{"gateway/acl/trivy/x.go": "package trivy\n\ntype AlertRow struct{}\n"}))
		if inACL.Status != TermPass {
			t.Fatalf("%+v", inACL)
		}
		outside := runTree(t, with(baseTree(), map[string]string{"gateway/alerts/x.go": "package alerts\n\ntype AlertRow struct{}\n"}))
		if outside.Status != TermFail || len(outside.Findings) < 1 {
			t.Fatalf("%+v", outside)
		}
	})
	t.Run("excluded paths are neither scanned nor counted", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"gateway/tools/x.go": violating}))
		if out.Status != TermSkip || out.Files != 1 {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("testdata, vendor, dot and underscore directories and non-Go files are not scanned", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{
			"kernel/testdata/x.go": violating, "kernel/vendor/x.go": violating, "kernel/.hidden/x.go": violating,
			"kernel/_old/x.go": violating, "kernel/notes.md": "type AlertBox", "kernel/data.json": `{"alert": 1}`,
		}))
		if out.Status != TermSkip || out.Files != 1 {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("test files are scanned", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"kernel/x_test.go": "package kernel\n\nfunc TestMuteAll() {}\n"}))
		if out.Status != TermFail {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("schemas are scanned by suffix only", func(t *testing.T) {
		ok := runTree(t, with(baseTree(), map[string]string{"gateway/c/finding.schema.json": `{"properties":{"finding_id":{}}}`, "gateway/c/other.json": `{"properties":{"alert":{}}}`}))
		if ok.Status != TermPass || ok.Files != 2 {
			t.Fatalf("%+v", ok)
		}
		bad := runTree(t, with(baseTree(), map[string]string{"gateway/c/finding.schema.json": `{"properties":{"alert_id":{}}}`}))
		if bad.Status != TermFail || !strings.HasPrefix(bad.Findings[0], "gateway/c/finding.schema.json:1: schema name") {
			t.Fatalf("%+v", bad)
		}
	})
	t.Run("a configured event catalogue is scanned when present and ignored when absent", func(t *testing.T) {
		if out := runTree(t, baseTree()); out.Status != TermSkip {
			t.Fatalf("absent catalogue: %+v", out)
		}
		bad := runTree(t, with(baseTree(), map[string]string{"contracts/events.txt": "ExceptionGranted\nAlertRaised\n"}))
		if bad.Status != TermFail || !strings.HasPrefix(bad.Findings[0], "contracts/events.txt:2: event name") {
			t.Fatalf("%+v", bad)
		}
		good := runTree(t, with(baseTree(), map[string]string{"contracts/events.txt": "ExceptionGranted\n"}))
		if good.Status != TermPass {
			t.Fatalf("%+v", good)
		}
	})
	t.Run("an oversize file is FAIL", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"kernel/big.go": "package kernel\n// " + strings.Repeat("x", 1<<20) + "\n"}))
		if out.Status != TermFail || !strings.Contains(strings.Join(out.Findings, "\n"), "1 MiB") {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("a directory named like a Go file is not a file", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"kernel/dir.go/x.txt": "x"}))
		if out.Status != TermSkip {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("a missing root is skipped, a present one still scanned", func(t *testing.T) {
		out := runTree(t, with(baseTree(), map[string]string{"kernel/x.go": violating}))
		if out.Status != TermFail { // gateway does not exist in this tree
			t.Fatalf("%+v", out)
		}
	})
}

func TestTerminologyLintRunFailsClosed(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		cat   func() (*TermCatalog, error)
		want  string
	}{
		{"malformed configuration", map[string]string{cfgRel: `{"version": 1,`}, nil, "config"},
		{"allowlist entry outside an ACL package", map[string]string{cfgRel: strings.Replace(allowCfg, `"gateway/acl/trivy"`, `"gateway/trivy"`, 1)}, nil, "not an ACL package"},
		{"allowlisted word the table does not ban", map[string]string{cfgRel: strings.Replace(allowCfg, `"words": ["alert"]`, `"words": ["nothing"]`, 1)}, nil, `"nothing"`},
		{"table with a bad header", map[string]string{"contexts/terminology.tsv": strings.Replace(cleanTSV(), "banned\tterm", "word\tterm", 1)}, nil, "header"},
		{"table row for a term no glossary defines", map[string]string{"contexts/terminology.tsv": strings.Replace(cleanTSV(), "alert\tFinding", "alert\tNoSuchTerm", 1)}, nil, "not defined in any glossary"},
		{"catalogue that cannot be derived", nil, func() (*TermCatalog, error) { return nil, errors.New("plan section 2.2 not found") }, "plan section 2.2 not found"},
		{"table path escaping the repository", map[string]string{cfgRel: strings.Replace(allowCfg, `"contexts/terminology.tsv"`, `"../terminology.tsv"`, 1)}, nil, "table"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, with(baseTree(), c.files))
			cat := c.cat
			if cat == nil {
				cat = func() (*TermCatalog, error) { return testCatalog(), nil }
			}
			out := RunTerminologyLint(root, cfgRel, cat)
			joined := out.Reason + "\n" + strings.Join(out.Findings, "\n")
			if out.Status != TermFail || !strings.Contains(joined, c.want) {
				t.Fatalf("%+v, want FAIL mentioning %q", out, c.want)
			}
		})
	}
}

// ---- the command ---------------------------------------------------------------

func runCmd(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var o, e bytes.Buffer
	code := RunTermlint(args, &o, &e)
	return code, o.String(), e.String()
}

// copyCatalogSources copies the real plan, breakdown, map, glossaries and
// banned-synonym table into root, so the command derives its catalogue the
// way it does in the repository.
func copyCatalogSources(t *testing.T, root string) {
	t.Helper()
	rels := []string{planPath, breakdownPath, mapPath, "contexts/terminology.tsv"}
	spec, err := LoadGlossarySpec(repoFile(t, planPath), repoFile(t, breakdownPath), repoFile(t, mapPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range spec.Contexts {
		rels = append(rels, c.Path)
	}
	for _, rel := range rels {
		mustWrite(t, filepath.Join(root, filepath.FromSlash(rel)), string(repoFile(t, rel)))
	}
}

func TestTerminologyLintCommand(t *testing.T) {
	t.Run("not configured: SKIP line, exit 0, never PASS", func(t *testing.T) {
		code, out, errs := runCmd(t, "-root", t.TempDir())
		if code != 0 || !strings.HasPrefix(out, "SKIP: terminology-lint: ") || strings.Contains(out+errs, "PASS") {
			t.Fatalf("exit %d out %q err %q", code, out, errs)
		}
	})
	root := t.TempDir()
	copyCatalogSources(t, root)
	writeTree(t, root, map[string]string{cfgRel: allowCfg, "kernel/cmd/kernel/main.go": "package main\n\nfunc main() {}\n"})
	t.Run("a stub tree: SKIP, exit 0", func(t *testing.T) {
		code, out, _ := runCmd(t, "-root", root)
		if code != 0 || !strings.HasPrefix(out, "SKIP: terminology-lint: ") || strings.Contains(out, "PASS") {
			t.Fatalf("exit %d out %q", code, out)
		}
	})
	t.Run("a clean tree: PASS, exit 0", func(t *testing.T) {
		writeTree(t, root, map[string]string{"kernel/x.go": "package kernel\n\ntype FindingBox struct{}\n"})
		defer os.Remove(filepath.Join(root, "kernel", "x.go"))
		code, out, _ := runCmd(t, "-root", root)
		if code != 0 || !strings.HasPrefix(out, "PASS: terminology-lint: ") || strings.Contains(out, "SKIP") {
			t.Fatalf("exit %d out %q", code, out)
		}
	})
	t.Run("a violation: finding lines, FAIL line, exit 1", func(t *testing.T) {
		writeTree(t, root, map[string]string{"kernel/x.go": "package kernel\n\ntype AlertBox struct{}\n"})
		defer os.Remove(filepath.Join(root, "kernel", "x.go"))
		code, out, _ := runCmd(t, "-root", root)
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if code != 1 || len(lines) != 2 || !strings.HasPrefix(lines[0], `kernel/x.go:3: identifier "AlertBox" uses "alert"; use the glossary term "Finding" (contexts/`) ||
			!strings.HasPrefix(lines[1], "FAIL: terminology-lint: 1 violation") || strings.Contains(out, "PASS") {
			t.Fatalf("exit %d out %q", code, out)
		}
	})
	t.Run("usage and execution errors are exit 2", func(t *testing.T) {
		for _, args := range [][]string{
			{"-bogus"}, {"extra"}, {"-root", filepath.Join(root, "does-not-exist")}, {"-root", filepath.Join(root, "kernel", "cmd", "kernel", "main.go")},
			{"-root", root, "-config", "../outside.json"}, {"-root", root, "-config", "/abs/config.json"}, {"-root", root, "-config", ""},
		} {
			if code, out, _ := runCmd(t, args...); code != 2 || strings.Contains(out, "PASS") {
				t.Errorf("%v: exit %d out %q, want 2", args, code, out)
			}
		}
	})
}

// ---- the real repository ----------------------------------------------------------

func TestTerminologyLintRealRepo(t *testing.T) {
	root := filepath.Join("..", "..")
	cat, err := LoadRepoTermCatalog(root)
	if err != nil {
		t.Fatalf("catalogue not derivable from the plan and glossaries: %v", err)
	}
	table, err := ParseTermTable(repoFile(t, "contexts/terminology.tsv"), cat)
	if err != nil {
		t.Fatalf("contexts/terminology.tsv rejected: %v", err)
	}
	have := map[string]string{}
	for _, r := range table.Rows {
		have[r.Key()] = r.Term
	}
	for word, term := range map[string]string{
		"alert": "Finding", "mute": "Exception", "ignore flag": "Exception", "database dump": "Snapshot",
		"signing hash": "Signature", "signing checksum": "Signature",
	} {
		if have[word] != term {
			t.Errorf("the table does not map %q to %q (has %q)", word, term, have[word])
		}
	}
	if len(table.Rows) != 6 {
		t.Errorf("the table has %d rows, want the 6 grounded ones", len(table.Rows))
	}
	cfg, err := ParseTermConfig(repoFile(t, cfgRel))
	if err != nil {
		t.Fatalf("%s rejected: %v", cfgRel, err)
	}
	if err := cfg.CheckAgainst(table); err != nil {
		t.Fatalf("%s rejected against the table: %v", cfgRel, err)
	}
	t.Run("the configured roots are platform roots only", func(t *testing.T) {
		if strings.Join(cfg.Roots, ",") != "kernel,control-plane,gateway" {
			t.Fatalf("roots = %v", cfg.Roots)
		}
		for _, r := range cfg.Roots {
			if strings.HasPrefix(r, "internal") || strings.HasPrefix(r, "cmd") || strings.HasPrefix(r, "scripts") {
				t.Errorf("build-lane tooling %q is configured as a scan root", r)
			}
		}
		if !sameExcludes(cfg.Exclude, "control-plane/cmd/bootgate", "control-plane/cmd/ciguard", "control-plane/cmd/securityscan") {
			t.Errorf("exactly the three CI gate helper directories must be excluded, each with a reason (not all of control-plane/cmd): %+v", cfg.Exclude)
		}
		if len(cfg.Allowlist) != 0 {
			t.Errorf("no ACL package exists yet, so the allowlist must be empty: %+v", cfg.Allowlist)
		}
	})
	t.Run("the real run is not a FAIL, and a SKIP scanned nothing", func(t *testing.T) {
		out := RunTerminologyLint(root, cfgRel, func() (*TermCatalog, error) { return cat, nil })
		if out.Status == TermFail {
			t.Fatalf("%+v", out)
		}
		if out.Status == TermSkip && out.Identifiers != 0 {
			t.Fatalf("a SKIP that scanned %d identifiers: %+v", out.Identifiers, out)
		}
		if out.Status == TermPass && out.Identifiers == 0 {
			t.Fatalf("a PASS that scanned nothing: %+v", out)
		}
		t.Logf("real run: %s (%s); %d files, %d identifiers", out.Status, out.Reason, out.Files, out.Identifiers)
	})
	t.Run("the catalogue is derived from the plan and the glossaries", func(t *testing.T) {
		f, ok := cat.Lookup("Finding")
		if !ok || !f.Canonical || !strings.Contains(f.NotThis, `"alert"`) {
			t.Fatalf("Finding = %+v", f)
		}
		s, ok := cat.Lookup("signature")
		if !ok || s.Canonical || s.Path != "contexts/evidence-domain/GLOSSARY.md" || !strings.Contains(s.NotThis, "hash") {
			t.Fatalf("Signature = %+v", s)
		}
	})
	t.Run("a broken source stops the derivation", func(t *testing.T) {
		tmp := t.TempDir()
		copyCatalogSources(t, tmp)
		if _, err := LoadRepoTermCatalog(tmp); err != nil {
			t.Fatalf("copy of the real sources rejected: %v", err)
		}
		if err := os.Remove(filepath.Join(tmp, "contexts", "evidence-domain", "GLOSSARY.md")); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadRepoTermCatalog(tmp); err == nil {
			t.Fatal("a missing glossary was accepted")
		}
		if _, err := LoadRepoTermCatalog(t.TempDir()); err == nil {
			t.Fatal("an empty tree was accepted")
		}
	})
}

// A file name is untrusted text: control characters in it must never let the
// output start a line of its own (a forged PASS line).
func TestTerminologyLintOutputEscapesControlCharacters(t *testing.T) {
	root := t.TempDir()
	copyCatalogSources(t, root)
	hostile := "kernel/a\nPASS: terminology-lint: forged.go"
	writeTree(t, root, map[string]string{cfgRel: allowCfg, hostile: "package kernel\n\ntype AlertBox struct{}\n"})
	code, out, errs := runCmd(t, "-root", root)
	if code != 1 {
		t.Fatalf("exit %d out %q err %q, want 1", code, out, errs)
	}
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "PASS:") || strings.HasPrefix(l, "SKIP:") {
			t.Fatalf("a file name forged the line %q in\n%s", l, out)
		}
	}
	if !strings.Contains(out, `\u000a`) || !strings.Contains(out, "FAIL: terminology-lint:") {
		t.Fatalf("the newline in the file name is not visibly escaped, or there is no FAIL line:\n%s", out)
	}
}
