package evalcorpus

import (
	"bufio"
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// repoRoot is the repository root relative to this package.
const repoRoot = "../.."

// validDoc is a minimal valid index document with one entry.
func validDoc(mut func(e map[string]any)) []byte {
	e := map[string]any{
		"task": "TASK-0099", "path": "eval/area/thing", "runner": "go test ./x",
		"asserts": "something", "release": "R0", "status": "planned",
	}
	if mut != nil {
		mut(e)
	}
	b, _ := json.Marshal(map[string]any{"schema_version": 1, "entries": []any{e}})
	return b
}

// a5r1CurrentRunner is the Rust harness selector after Amendment A5-R1: the
// workspace package is `parsers`, not the breakdown's `asp-parsers`.
const a5r1CurrentRunner = "cargo test -p parsers golden_selftest"

// a5r1SupersededRunner maps an eval path to the exact historical runner text
// A5-R1 superseded. The adopted plan HTML is not edited, so the source
// comparisons below substitute only when BOTH the eval identity and the
// historical runner match exactly; asserts text is never substituted and every
// other mismatch still fails.
var a5r1SupersededRunner = map[string]string{
	"eval/harness/rust-golden-selftest": "cargo test -p asp-parsers golden_selftest",
}

func a5r1Runner(evalPath, historical string) string {
	if want, ok := a5r1SupersededRunner[evalPath]; ok && historical == want {
		return a5r1CurrentRunner
	}
	return historical
}

// TestA5R1RunnerSubstitutionIsNarrow: the substitution applies to exactly one
// eval and one historical runner, and never to the already-current text.
func TestA5R1RunnerSubstitutionIsNarrow(t *testing.T) {
	for _, c := range []struct{ evalPath, historical, want string }{
		{"eval/harness/rust-golden-selftest", "cargo test -p asp-parsers golden_selftest", a5r1CurrentRunner},
		{"eval/harness/rust-golden-selftest", "cargo test -p asp-parsers sarif", "cargo test -p asp-parsers sarif"},
		{"eval/parsers/sarif-goldens", "cargo test -p asp-parsers golden_selftest", "cargo test -p asp-parsers golden_selftest"},
		{"eval/harness/rust-golden-selftest", a5r1CurrentRunner, a5r1CurrentRunner},
	} {
		if got := a5r1Runner(c.evalPath, c.historical); got != c.want {
			t.Errorf("a5r1Runner(%q, %q) = %q, want %q", c.evalPath, c.historical, got, c.want)
		}
	}
}

func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustIndex(t *testing.T, doc []byte) *Index {
	t.Helper()
	idx, err := ParseIndex(doc)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return idx
}

func emptyManifest() *Manifest { return &Manifest{SchemaVersion: SchemaVersion} }

// eval/registry/index-consistency (TASK-0008): the real repository's index,
// filesystem and corpus manifest agree, and every 'passing' eval's runner is a
// command CI executes (CheckRunnerTies; the tie is part of registry
// consistency, so the registered runner covers it).
func TestEvalIndex(t *testing.T) {
	idx, err := LoadIndex(filepath.Join(repoRoot, filepath.FromSlash(IndexFile)))
	if err != nil {
		t.Fatalf("load index: %v", err)
	}
	m := mustLoad(t, corpusRoot)
	if problems := CheckIndex(repoRoot, idx, m); len(problems) != 0 {
		t.Fatalf("index consistency failed: %v", problems)
	}
	if problems := CheckRunnerTies(repoRoot, idx); len(problems) != 0 {
		t.Fatalf("passing runners not tied to CI: %v", problems)
	}
}

// SUB-0008.1: strict loader, fail closed.
func TestEvalIndexLoaderRejects(t *testing.T) {
	cases := []struct {
		name string
		doc  []byte
		want string
	}{
		{"unknown status", validDoc(func(e map[string]any) { e["status"] = "done" }), "unknown status"},
		{"unknown status with files present", validDoc(func(e map[string]any) {
			e["status"] = "done"
			e["files"] = []string{"a/b.go"}
		}), "unknown status"},
		{"empty status", validDoc(func(e map[string]any) { e["status"] = "" }), "unknown status"},
		{"wrong case status", validDoc(func(e map[string]any) { e["status"] = "Planned" }), "unknown status"},
		{"asserts invalid utf-8", []byte("{\"schema_version\":1,\"entries\":[{\"task\":\"TASK-0099\",\"path\":\"eval/a/b\",\"runner\":\"r\",\"asserts\":\"bad\xff\",\"release\":\"R0\",\"status\":\"planned\"}]}"), "UTF-8"},
		{"runner invalid utf-8", []byte("{\"schema_version\":1,\"entries\":[{\"task\":\"TASK-0099\",\"path\":\"eval/a/b\",\"runner\":\"r\xc3\",\"asserts\":\"a\",\"release\":\"R0\",\"status\":\"planned\"}]}"), "UTF-8"},
		{"asserts escaped NUL", validDoc(func(e map[string]any) { e["asserts"] = "a\x00b" }), "control"},
		{"runner escaped NUL", validDoc(func(e map[string]any) { e["runner"] = "a\x00b" }), "control"},
		{"asserts newline", validDoc(func(e map[string]any) { e["asserts"] = "a\nb" }), "control"},
		{"asserts lone surrogate", []byte(`{"schema_version":1,"entries":[{"task":"TASK-0099","path":"eval/a/b","runner":"r","asserts":"x\ud800","release":"R0","status":"planned"}]}`), "control"},
		{"case-variant key", []byte(`{"schema_version":1,"entries":[{"TASK":"TASK-0099","path":"eval/a/b","runner":"r","asserts":"a","release":"R0","status":"planned"}]}`), "unknown field"},
		{"case-variant duplicate key", []byte(`{"schema_version":1,"entries":[{"task":"TASK-0099","TASK":"TASK-0098","path":"eval/a/b","runner":"r","asserts":"a","release":"R0","status":"planned"}]}`), "unknown field"},
		{"case-variant top-level key", []byte(`{"schema_version":1,"Entries":[]}`), "unknown field"},
		{"unknown field", validDoc(func(e map[string]any) { e["extra"] = 1 }), "unknown field"},
		{"bad task id", validDoc(func(e map[string]any) { e["task"] = "T-1" }), "task"},
		{"empty asserts", validDoc(func(e map[string]any) { e["asserts"] = "  " }), "asserts"},
		{"empty runner", validDoc(func(e map[string]any) { e["runner"] = "" }), "runner"},
		{"bad release", validDoc(func(e map[string]any) { e["release"] = "R9" }), "release"},
		{"path outside eval", validDoc(func(e map[string]any) { e["path"] = "scripts/x/y" }), "path"},
		{"path escape", validDoc(func(e map[string]any) { e["path"] = "eval/../x/y" }), "path"},
		{"path backslash", validDoc(func(e map[string]any) { e["path"] = `eval\a\b` }), "path"},
		{"path wrong depth", validDoc(func(e map[string]any) { e["path"] = "eval/a/b/c" }), "path"},
		{"path wrong depth short", validDoc(func(e map[string]any) { e["path"] = "eval/a" }), "path"},
		{"file escape", validDoc(func(e map[string]any) { e["files"] = []string{"../x"} }), "files"},
		{"file absolute", validDoc(func(e map[string]any) { e["files"] = []string{"/etc/passwd"} }), "files"},
		{"file backslash", validDoc(func(e map[string]any) { e["files"] = []string{`a\b`} }), "files"},
		{"file unclean", validDoc(func(e map[string]any) { e["files"] = []string{"a/./b"} }), "files"},
		{"implemented without files", validDoc(func(e map[string]any) { e["status"] = "implemented" }), "files"},
		{"passing without files", validDoc(func(e map[string]any) { e["status"] = "passing" }), "files"},
		{"empty fixture id", validDoc(func(e map[string]any) { e["fixtures"] = []string{""} }), "fixtures"},
		{"duplicate fixture id", validDoc(func(e map[string]any) { e["fixtures"] = []string{"a", "a"} }), "fixtures"},
		{"wrong schema version", []byte(`{"schema_version":2,"entries":[]}`), "schema_version"},
		{"malformed json", []byte(`{"schema_version":1,"entries":[`), "index"},
		{"empty input", []byte(``), "index"},
		{"trailing data", append(validDoc(nil), []byte(` {}`)...), "trailing"},
		{"duplicate json key", []byte(`{"schema_version":1,"schema_version":1,"entries":[]}`), "duplicate"},
		{"too large", []byte(strings.Repeat(" ", 1048576+1)), "too large"},
		{"duplicate task+path", func() []byte {
			e := map[string]any{"task": "TASK-0099", "path": "eval/a/b", "runner": "r", "asserts": "a", "release": "R0", "status": "planned"}
			b, _ := json.Marshal(map[string]any{"schema_version": 1, "entries": []any{e, e}})
			return b
		}(), "duplicate"},
		{"same path two tasks", func() []byte {
			e := map[string]any{"task": "TASK-0099", "path": "eval/a/b", "runner": "r", "asserts": "a", "release": "R0", "status": "planned"}
			f := map[string]any{"task": "TASK-0098", "path": "eval/A/B", "runner": "r", "asserts": "a", "release": "R0", "status": "planned"}
			b, _ := json.Marshal(map[string]any{"schema_version": 1, "entries": []any{e, f}})
			return b
		}(), "duplicate"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseIndex(c.doc)
			if err == nil {
				t.Fatalf("expected rejection containing %q, got nil", c.want)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q lacks %q", err, c.want)
			}
		})
	}
}

func TestEvalIndexSizeCapIsExactlyOneMiB(t *testing.T) {
	if MaxIndexBytes != 1048576 {
		t.Fatalf("MaxIndexBytes = %d, want 1048576", MaxIndexBytes)
	}
	doc := validDoc(nil)
	atCap := append(append([]byte{}, doc...), []byte(strings.Repeat(" ", 1048576-len(doc)))...)
	if len(atCap) != 1048576 {
		t.Fatalf("test setup: %d", len(atCap))
	}
	if _, err := ParseIndex(atCap); err != nil {
		t.Errorf("document of exactly 1048576 bytes rejected: %v", err)
	}
	if _, err := ParseIndex(append(atCap, ' ')); err == nil {
		t.Error("document of 1048577 bytes accepted")
	}
}

func TestEvalIndexLoaderAcceptsAllThreeStatuses(t *testing.T) {
	for _, s := range []string{"planned", "implemented", "passing"} {
		doc := validDoc(func(e map[string]any) {
			e["status"] = s
			if s != "planned" {
				e["files"] = []string{"a/b.go"}
			}
		})
		if _, err := ParseIndex(doc); err != nil {
			t.Errorf("status %q rejected: %v", s, err)
		}
	}
}

func TestEvalIndexLoadRejectsSymlinkAndMissing(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "real.json", string(validDoc(nil)))
	if err := os.Symlink(filepath.Join(dir, "real.json"), filepath.Join(dir, "link.json")); err != nil {
		t.Skip("symlink unsupported")
	}
	if _, err := LoadIndex(filepath.Join(dir, "link.json")); err == nil {
		t.Error("symlinked index accepted")
	}
	if _, err := LoadIndex(filepath.Join(dir, "nope.json")); err == nil {
		t.Error("missing index accepted")
	}
	if _, err := LoadIndex(filepath.Join(dir, "real.json")); err != nil {
		t.Errorf("valid index rejected: %v", err)
	}
}

// RED reason: an entry marked implemented whose file is absent is not detected.
func TestEvalIndexDanglingImplementedFails(t *testing.T) {
	root := t.TempDir()
	for _, status := range []string{"implemented", "passing"} {
		idx := mustIndex(t, validDoc(func(e map[string]any) {
			e["status"] = status
			e["files"] = []string{"internal/x/x_test.go"}
		}))
		expectProblem(t, CheckIndex(root, idx, emptyManifest()), "internal/x/x_test.go")
	}
}

// Mutation proof: consistent -> remove the file -> check fails.
func TestEvalIndexRemovedFixtureFileFailsCheck(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "internal/x/x_test.go", "package x")
	idx := mustIndex(t, validDoc(func(e map[string]any) {
		e["status"] = "passing"
		e["files"] = []string{"internal/x/x_test.go"}
	}))
	if p := CheckIndex(root, idx, emptyManifest()); len(p) != 0 {
		t.Fatalf("baseline should be consistent: %v", p)
	}
	if err := os.Remove(filepath.Join(root, "internal/x/x_test.go")); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, CheckIndex(root, idx, emptyManifest()), "internal/x/x_test.go")
}

func TestEvalIndexFileMustBeRegular(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dir.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	idx := mustIndex(t, validDoc(func(e map[string]any) {
		e["status"] = "implemented"
		e["files"] = []string{"dir.go"}
	}))
	expectProblem(t, CheckIndex(root, idx, emptyManifest()), "not a regular file")

	writeFile(t, root, "target.go", "x")
	if err := os.Symlink(filepath.Join(root, "target.go"), filepath.Join(root, "link.go")); err != nil {
		t.Skip("symlink unsupported")
	}
	idx = mustIndex(t, validDoc(func(e map[string]any) {
		e["status"] = "implemented"
		e["files"] = []string{"link.go"}
	}))
	expectProblem(t, CheckIndex(root, idx, emptyManifest()), "not a regular file")
}

func TestEvalIndexPlannedMayHaveNoFile(t *testing.T) {
	idx := mustIndex(t, validDoc(nil))
	if p := CheckIndex(t.TempDir(), idx, emptyManifest()); len(p) != 0 {
		t.Fatalf("planned entry with no file must pass: %v", p)
	}
}

// Corpus-side: an eval fixture directory with no index entry fails.
func TestEvalIndexEvalDirWithoutEntryFails(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "eval/area/thing/README.md", "x")
	writeFile(t, root, "eval/area/orphan/README.md", "x")
	idx := mustIndex(t, validDoc(nil)) // registers eval/area/thing only
	problems := CheckIndex(root, idx, emptyManifest())
	expectProblem(t, problems, "eval/area/orphan")
	for _, p := range problems {
		if strings.Contains(p.Error(), "eval/area/thing") {
			t.Errorf("registered dir wrongly reported: %v", p)
		}
	}
}

func TestEvalIndexStrayEvalFilesFail(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "eval/stray.txt", "x")
	writeFile(t, root, "eval/area/loose.txt", "x")
	idx := mustIndex(t, validDoc(nil))
	problems := CheckIndex(root, idx, emptyManifest())
	expectProblem(t, problems, "eval/stray.txt")
	expectProblem(t, problems, "eval/area/loose.txt")
}

func TestEvalIndexIndexFileItselfIsNotAFixture(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, IndexFile, string(validDoc(nil)))
	idx := mustIndex(t, validDoc(nil))
	if p := CheckIndex(root, idx, emptyManifest()); len(p) != 0 {
		t.Fatalf("index file must not be reported: %v", p)
	}
}

// Manifest-side: corpus fixture <-> index agreement.
func TestEvalIndexManifestFixtureWithoutEntryFails(t *testing.T) {
	m := &Manifest{SchemaVersion: 1, Fixtures: []Entry{{ID: "sarif-valid"}, {ID: "sarif-bad"}}}
	idx := mustIndex(t, validDoc(func(e map[string]any) { e["fixtures"] = []string{"sarif-valid"} }))
	problems := CheckIndex(t.TempDir(), idx, m)
	expectProblem(t, problems, "sarif-bad")
	for _, p := range problems {
		if strings.Contains(p.Error(), "sarif-valid") {
			t.Errorf("referenced fixture wrongly reported: %v", p)
		}
	}
	idx = mustIndex(t, validDoc(func(e map[string]any) { e["fixtures"] = []string{"sarif-valid", "sarif-bad"} }))
	if p := CheckIndex(t.TempDir(), idx, m); len(p) != 0 {
		t.Fatalf("all fixtures referenced should pass: %v", p)
	}
}

func TestEvalIndexUnknownFixtureIDFails(t *testing.T) {
	m := &Manifest{SchemaVersion: 1, Fixtures: []Entry{{ID: "a"}}}
	idx := mustIndex(t, validDoc(func(e map[string]any) { e["fixtures"] = []string{"a", "ghost"} }))
	expectProblem(t, CheckIndex(t.TempDir(), idx, m), "ghost")
}

// SUB-0008.3: promotion rule is forward-only.
func TestEvalIndexPromotionRule(t *testing.T) {
	ok := [][2]Status{
		{StatusPlanned, StatusPlanned}, {StatusPlanned, StatusImplemented}, {StatusPlanned, StatusPassing},
		{StatusImplemented, StatusImplemented}, {StatusImplemented, StatusPassing}, {StatusPassing, StatusPassing},
	}
	bad := [][2]Status{
		{StatusPassing, StatusImplemented}, {StatusPassing, StatusPlanned}, {StatusImplemented, StatusPlanned},
		{"", StatusPlanned}, {StatusPlanned, "done"}, {"bogus", "bogus"},
	}
	for _, c := range ok {
		if !CanPromote(c[0], c[1]) {
			t.Errorf("%s -> %s should be allowed", c[0], c[1])
		}
	}
	for _, c := range bad {
		if CanPromote(c[0], c[1]) {
			t.Errorf("%q -> %q should be refused", c[0], c[1])
		}
	}
}

// SUB-0008.2: every row of the controller's extract of the breakdown is
// pre-registered, with matching task, runner and release.
func TestEvalIndexPreRegistration(t *testing.T) {
	idx, err := LoadIndex(filepath.Join(repoRoot, filepath.FromSlash(IndexFile)))
	if err != nil {
		t.Fatalf("load index: %v", err)
	}
	byPath := map[string]IndexEntry{}
	for _, e := range idx.Entries {
		byPath[e.Path] = e
	}
	f, err := os.Open(filepath.Join(repoRoot, "docs", "sdd", "TASK-0008", "evals-extract.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, tasks := 0, map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		cols := strings.Split(sc.Text(), "\t")
		if len(cols) != 5 {
			t.Fatalf("extract row has %d columns: %q", len(cols), sc.Text())
		}
		rows++
		task, p, runner, release := "TASK-"+cols[0], cols[1], cols[2], cols[4]
		tasks[task] = true
		e, ok := byPath[p]
		if !ok {
			t.Errorf("%s: %s not registered", task, p)
			continue
		}
		if e.Task != task || e.Runner != a5r1Runner(p, runner) || e.Release != release || e.Asserts != strings.TrimSpace(cols[3]) {
			t.Errorf("%s: entry %+v disagrees with extract (%s, %q, %s)", p, e, task, a5r1Runner(p, runner), release)
		}
	}
	if rows != 78 || len(tasks) != 78 {
		t.Errorf("extract: %d rows, %d tasks; want 78/78", rows, len(tasks))
	}
	// Evals named inside the breakdown's TASK-0011/0012 cards.
	for _, p := range []string{"eval/fuzz/sarif-target", "eval/fuzz/cyclonedx-target"} {
		if _, ok := byPath[p]; !ok {
			t.Errorf("%s not registered", p)
		}
	}
}

// Statuses are evidence-backed: only evals that exist today are not 'planned'.
func TestEvalIndexSeedStatuses(t *testing.T) {
	idx, err := LoadIndex(filepath.Join(repoRoot, filepath.FromSlash(IndexFile)))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Status{
		"eval/repo/bootstrap-clean-clone":   StatusPassing,
		"eval/corpus/manifest-integrity":    StatusPassing,
		"eval/harness/golden-selftest":      StatusPassing,
		"eval/registry/index-consistency":   StatusPassing,
		"eval/harness/rust-golden-selftest": StatusPassing,
		"eval/fuzz/budget-run":              StatusPassing,
	}
	got := map[string]Status{}
	for _, e := range idx.Entries {
		got[e.Path] = e.Status
	}
	for p, s := range want {
		if got[p] != s {
			t.Errorf("%s: status %q, want %q", p, got[p], s)
		}
	}
}

// Symlinked path components: Lstat on a joined path resolves intermediate
// components, so every component under the root must be checked.
func implementedIdx(t *testing.T, file string) *Index {
	return mustIndex(t, validDoc(func(e map[string]any) {
		e["status"] = "passing"
		e["files"] = []string{file}
	}))
}

func TestEvalIndexSymlinkedParentInsideRepoFails(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "internal/real/x_test.go", "package x")
	if err := os.Symlink(filepath.Join(root, "internal", "real"), filepath.Join(root, "internal", "goldentest")); err != nil {
		t.Skip("symlink unsupported")
	}
	expectProblem(t, CheckIndex(root, implementedIdx(t, "internal/goldentest/x_test.go"), emptyManifest()), "symlink")
}

func TestEvalIndexSymlinkedParentOutsideRepoFails(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	writeFile(t, outside, "x_test.go", "package x")
	if err := os.MkdirAll(filepath.Join(root, "internal"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "internal", "goldentest")); err != nil {
		t.Skip("symlink unsupported")
	}
	expectProblem(t, CheckIndex(root, implementedIdx(t, "internal/goldentest/x_test.go"), emptyManifest()), "symlink")
}

func TestEvalIndexSymlinkedEvalDirFails(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "evalcopy/area/thing/README.md", "x")
	if err := os.Symlink(filepath.Join(root, "evalcopy"), filepath.Join(root, "eval")); err != nil {
		t.Skip("symlink unsupported")
	}
	idx := mustIndex(t, validDoc(nil)) // registers eval/area/thing
	expectProblem(t, CheckIndex(root, idx, emptyManifest()), "symlink")
}

func TestEvalIndexSymlinkedEvalAreaOrNameFails(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "elsewhere/thing/README.md", "x")
	if err := os.MkdirAll(filepath.Join(root, "eval"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "elsewhere"), filepath.Join(root, "eval", "area")); err != nil {
		t.Skip("symlink unsupported")
	}
	idx := mustIndex(t, validDoc(nil))
	expectProblem(t, CheckIndex(root, idx, emptyManifest()), "eval/area")
}

func TestEvalIndexFileUnderNonDirectoryComponentFails(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "internal/file", "x")
	p := CheckIndex(root, implementedIdx(t, "internal/file/x_test.go"), emptyManifest())
	if len(p) == 0 {
		t.Fatal("file under a regular-file component accepted")
	}
}

var breakdownLiRe = regexp.MustCompile(`(?s)<li><code>([^<]*)</code> · <span class="mut">(.*?)</span><br>Asserts: (.*?)</li>`)
var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

func plainText(s string) string {
	return strings.TrimSpace(html.UnescapeString(htmlTagRe.ReplaceAllString(s, "")))
}

// The breakdown's eval cards are the source of truth for runner and asserts.
func TestEvalIndexAssertsAndRunnersMatchBreakdown(t *testing.T) {
	idx, err := LoadIndex(filepath.Join(repoRoot, filepath.FromSlash(IndexFile)))
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]IndexEntry{}
	for _, e := range idx.Entries {
		byPath[e.Path] = e
	}
	src, err := os.ReadFile(filepath.Join(repoRoot, "docs", "plans", "2026-12-08-execution-breakdown.html"))
	if err != nil {
		t.Fatal(err)
	}
	cards := breakdownLiRe.FindAllStringSubmatch(string(src), -1)
	if len(cards) != 80 {
		t.Fatalf("breakdown eval cards: %d, want 80", len(cards))
	}
	inBreakdown := map[string]bool{}
	bad := 0
	for _, c := range cards {
		p, runner, asserts := plainText(c[1]), plainText(c[2]), plainText(c[3])
		inBreakdown[p] = true
		e, ok := byPath[p]
		if !ok {
			t.Errorf("%s: in breakdown but not in index", p)
			continue
		}
		if e.Runner != a5r1Runner(p, runner) {
			bad++
			t.Errorf("%s: runner %q != source %q (A5-R1 current %q)", p, e.Runner, runner, a5r1Runner(p, runner))
		}
		if e.Asserts != asserts {
			bad++
			t.Errorf("%s: asserts differ from source (index %d chars, source %d chars)", p, len(e.Asserts), len(asserts))
		}
	}
	// The breakdown is the source of truth for the TASK-0001-0078 slice only:
	// the index also registers the evals of the tasks added after it (plan v2
	// TASK-0079-0097 and amendments A1-A3), which have no card here and are
	// checked by evalregistration_test.go. That slice stays exactly the
	// breakdown: no v1 entry without a card, no card without an entry.
	v1 := 0
	for _, e := range idx.Entries {
		if e.Task > "TASK-0078" {
			continue
		}
		v1++
		if !inBreakdown[e.Path] {
			t.Errorf("%s: %s entry has no breakdown card and is not a post-breakdown eval", e.Path, e.Task)
		}
	}
	if v1 != len(cards) {
		t.Errorf("index has %d TASK-0001-0078 entries, breakdown %d cards", v1, len(cards))
	}
	t.Logf("mismatches: %d", bad)
}

func TestEvalIndexSymlinkedIndexFileFails(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "elsewhere.json", string(validDoc(nil)))
	if err := os.MkdirAll(filepath.Join(root, "eval"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "elsewhere.json"), filepath.Join(root, "eval", "index.json")); err != nil {
		t.Skip("symlink unsupported")
	}
	expectProblem(t, CheckIndex(root, mustIndex(t, validDoc(nil)), emptyManifest()), "eval/index.json")
}
