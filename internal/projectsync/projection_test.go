package projectsync

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadProjectionTitles(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	want := []string{
		"EVAL TASK-0001 eval/repo/a",
		"EVAL TASK-0002 eval/corpus/b",
		"EVAL TASK-0004 eval/harness/c",
		"PLAN 2026-01-01-plan-a",
		"PLAN 2026-01-02-plan-b",
		"TASK-0001",
		"TASK-0002",
		"TASK-0003",
	}
	if got := titles(p); !reflect.DeepEqual(got, want) {
		t.Fatalf("titles = %q, want %q", got, want)
	}
}

func TestLoadProjectionFields(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	byTitle := map[string]Item{}
	for _, it := range p.Items {
		byTitle[it.Title] = it
	}
	cases := []struct {
		title string
		kind  Kind
		field map[string]string
	}{
		{"TASK-0001", KindTask, map[string]string{"Status": "Done"}},
		{"TASK-0003", KindTask, map[string]string{"Status": "Todo"}}, // an explicit "open" row
		{"EVAL TASK-0001 eval/repo/a", KindEval, map[string]string{"Release": "R0", "Status": "Done"}},
		{"EVAL TASK-0004 eval/harness/c", KindEval, map[string]string{"Release": "R1", "Status": "Todo"}},
		{"PLAN 2026-01-02-plan-b", KindPlan, map[string]string{}},
	}
	for _, c := range cases {
		it, ok := byTitle[c.title]
		if !ok {
			t.Errorf("%s: missing from projection", c.title)
			continue
		}
		if it.Kind != c.kind {
			t.Errorf("%s: kind = %q, want %q", c.title, it.Kind, c.kind)
		}
		if !reflect.DeepEqual(it.Fields, c.field) {
			t.Errorf("%s: fields = %v, want %v", c.title, it.Fields, c.field)
		}
	}
}

func TestLoadProjectionTaskWithoutLedgerRowHasNoStatus(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md":         "## Tasks\n| Task | Status |\n|---|---|\n",
		"docs/sdd/TASK-0009/report.md": "x\n",
		"eval/index.json":              `{"schema_version":1,"entries":[]}`,
	})
	p := mustProjection(t, dir)
	if len(p.Items) != 1 || p.Items[0].Title != "TASK-0009" {
		t.Fatalf("items = %+v, want one TASK-0009", p.Items)
	}
	// R2: silence in the ledger is not a statement that the task is open.
	if _, ok := p.Items[0].Fields["Status"]; ok {
		t.Fatalf("fields = %v, want no Status for a task the ledger does not mention", p.Items[0].Fields)
	}
}

func TestLoadProjectionTaskCreateTitle(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	byTitle := map[string]Item{}
	for _, it := range p.Items {
		byTitle[it.Title] = it
	}
	if got := byTitle["TASK-0001"].CreateTitle; got != "TASK-0001 — Repository skeleton: Go + Rust workspaces" {
		t.Errorf("TASK-0001 CreateTitle = %q", got)
	}
	if got := byTitle["TASK-0003"].CreateTitle; got != "TASK-0003 — Golden-file harness" {
		t.Errorf("TASK-0003 CreateTitle = %q", got)
	}
}

func TestLoadProjectionIgnoresHiddenPlanEntries(t *testing.T) {
	dir := repoFixture(t)
	writeTree(t, dir, map[string]string{"docs/plans/.DS_Store": "junk"})
	if p := mustProjection(t, dir); len(p.Items) != 8 {
		t.Fatalf("items = %d, want 8 (a hidden file is not a plan document)", len(p.Items))
	}
}

func TestParseEvalIndexRejectsTrailingData(t *testing.T) {
	for _, doc := range []string{
		`{"schema_version":1,"entries":[]}}`,
		`{"schema_version":1,"entries":[]}]`,
		`{"schema_version":1,"entries":[]} x`,
	} {
		if _, err := ParseEvalIndex([]byte(doc)); err == nil {
			t.Errorf("ParseEvalIndex(%q) = nil error; trailing data must be refused", doc)
		}
	}
}

func TestLoadProjectionEmptyPlanDir(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md": "## Tasks\n",
		"eval/index.json":      `{"schema_version":1,"entries":[]}`,
	})
	if p := mustProjection(t, dir); len(p.Items) != 0 {
		t.Fatalf("items = %+v, want none", p.Items)
	}
}

func TestLoadProjectionFailsClosed(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"missing ledger", map[string]string{"eval/index.json": `{"schema_version":1,"entries":[]}`}, "progress.md"},
		{"missing eval index", map[string]string{"docs/sdd/progress.md": "## Tasks\n"}, "index.json"},
		{"unknown eval status", map[string]string{
			"docs/sdd/progress.md": "## Tasks\n",
			"eval/index.json":      `{"schema_version":1,"entries":[{"task":"TASK-0001","path":"p","release":"R0","status":"done"}]}`,
		}, "status"},
		{"unknown eval release", map[string]string{
			"docs/sdd/progress.md": "## Tasks\n",
			"eval/index.json":      `{"schema_version":1,"entries":[{"task":"TASK-0001","path":"p","release":"R9","status":"passing"}]}`,
		}, "release"},
		{"duplicate eval path", map[string]string{
			"docs/sdd/progress.md": "## Tasks\n",
			"eval/index.json":      `{"schema_version":1,"entries":[{"task":"TASK-0001","path":"p","release":"R0","status":"passing"},{"task":"TASK-0002","path":"p","release":"R0","status":"passing"}]}`,
		}, "duplicate"},
		{"malformed eval index", map[string]string{
			"docs/sdd/progress.md": "## Tasks\n",
			"eval/index.json":      `{"schema_version":1,"entries":[`,
		}, "index.json"},
		{"wrong schema version", map[string]string{
			"docs/sdd/progress.md": "## Tasks\n",
			"eval/index.json":      `{"schema_version":2,"entries":[]}`,
		}, "schema_version"},
		{"duplicate task row", map[string]string{
			"docs/sdd/progress.md": "## Tasks\n| Task | Status |\n|---|---|\n| TASK-0001 | **complete** |\n| TASK-0001 | **complete** |\n",
			"eval/index.json":      `{"schema_version":1,"entries":[]}`,
		}, "duplicate"},
		{"non-regular plan doc", map[string]string{
			"docs/plans/README.md/notes.txt": "", // a directory named like a plan doc
			"docs/sdd/progress.md":           "## Tasks\n",
			"eval/index.json":                `{"schema_version":1,"entries":[]}`,
		}, "README.md"},
		{"unexpected plan entry", map[string]string{
			"docs/plans/notes.txt": "x", // a visible stray file is still an error
			"docs/sdd/progress.md": "## Tasks\n",
			"eval/index.json":      `{"schema_version":1,"entries":[]}`,
		}, "unexpected"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, c.files)
			_, err := LoadProjection(dir)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(c.want)) {
				t.Fatalf("LoadProjection error = %v, want it to mention %q", err, c.want)
			}
		})
	}
}

func TestLoadProjectionRejectsSymlinkedPlanDoc(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md": "## Tasks\n",
		"eval/index.json":      `{"schema_version":1,"entries":[]}`,
		"docs/plans/real.md":   "x",
	})
	if err := os.Symlink(filepath.Join(dir, "docs/plans/real.md"), filepath.Join(dir, "docs/plans/link.md")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	_, err := LoadProjection(dir)
	if err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("error = %v, want a symlink refusal", err)
	}
}

func TestParseLedger(t *testing.T) {
	got, err := ParseLedger([]byte(ledgerFixture))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"TASK-0001": "Done", "TASK-0002": "Done", "TASK-0003": "Todo"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseLedger = %v, want %v", got, want)
	}
}

// TestLedgerStatusVocabulary pins the closed status vocabulary end to end: a
// ledger word the tool does not understand (including an empty cell) states no
// status at all, so the live field is left untouched. Only "complete" is done,
// "in progress" and "blocked" are In Progress, and only an explicit not-started
// word is Todo.
func TestLedgerStatusVocabulary(t *testing.T) {
	cases := []struct {
		name string
		word string
		want string // "" means the item carries no Status
	}{
		{"complete", "**complete**", "Done"},
		{"complete uppercase", "COMPLETE", "Done"},
		{"open", "open", "Todo"},
		{"todo", "Todo", "Todo"},
		{"not started", "not started", "Todo"},
		{"not started mixed case", "Not Started", "Todo"},
		{"in progress", "in progress", "In Progress"},
		{"in progress bold", "**in progress**", "In Progress"},
		{"in progress mixed case", "In Progress", "In Progress"},
		{"blocked", "blocked", "In Progress"},
		{"fix round", "fix round 1", ""},
		{"empty", "", ""},
		{"done is outside the vocabulary", "done", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{
				"docs/sdd/progress.md": "## Tasks\n| Task | Status |\n|---|---|\n| TASK-0001 | " + c.word + " |\n",
				"eval/index.json":      `{"schema_version":1,"entries":[]}`,
			})
			p := mustProjection(t, dir)
			if len(p.Items) != 1 || p.Items[0].Title != "TASK-0001" {
				t.Fatalf("items = %+v, want one TASK-0001", p.Items)
			}
			got, ok := p.Items[0].Fields["Status"]
			if c.want == "" {
				if ok {
					t.Fatalf("fields = %v, want no Status for the word %q", p.Items[0].Fields, c.word)
				}
				return
			}
			if got != c.want {
				t.Fatalf("Status = %q (ok=%v) for the word %q, want %q", got, ok, c.word, c.want)
			}
		})
	}
}

func TestParseLedgerMalformedRow(t *testing.T) {
	_, err := ParseLedger([]byte("## Tasks\n| Task | Status |\n|---|---|\n| TASK-abc | **complete** |\n"))
	if err == nil || !strings.Contains(err.Error(), "TASK-abc") {
		t.Fatalf("error = %v, want it to name the malformed id", err)
	}
}

func TestParseEvalIndexUnknownStatus(t *testing.T) {
	_, err := ParseEvalIndex([]byte(`{"schema_version":1,"entries":[{"task":"TASK-0001","path":"p","release":"R0","status":"done"}]}`))
	if err == nil || !strings.Contains(err.Error(), "status") {
		t.Fatalf("error = %v, want an unknown-status error", err)
	}
}

// TestParseEvalIndexAcceptsImplemented: "implemented" is a valid registry state
// (evalcorpus: planned -> implemented -> passing), so it must not abort a run.
func TestParseEvalIndexAcceptsImplemented(t *testing.T) {
	items, err := ParseEvalIndex([]byte(`{"schema_version":1,"entries":[{"task":"TASK-0001","path":"p","release":"R0","status":"implemented"}]}`))
	if err != nil {
		t.Fatalf("implemented entry rejected: %v", err)
	}
	if len(items) != 1 || items[0].Fields["Status"] != StatusTodo {
		t.Fatalf("items = %+v, want one item with Status Todo (not passing)", items)
	}
}

func TestMarshalProjectionDeterministic(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	a, err := MarshalProjection(p)
	if err != nil {
		t.Fatal(err)
	}
	p2 := mustProjection(t, repoFixture(t))
	b, err := MarshalProjection(p2)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatalf("two runs differ:\n%s\n%s", a, b)
	}
	if !strings.HasSuffix(string(a), "\n") {
		t.Error("output lacks a trailing newline")
	}
	if strings.Contains(string(a), "secret") {
		t.Error("output mentions a token")
	}
}
