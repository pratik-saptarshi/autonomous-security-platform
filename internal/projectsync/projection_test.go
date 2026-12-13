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
		{"TASK-0003", KindTask, map[string]string{"Status": "Todo"}}, // "in progress" is not complete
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

func TestLoadProjectionTaskWithoutLedgerRowIsTodo(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md":         "## Tasks\n| Task | Status |\n|---|---|\n",
		"docs/sdd/TASK-0009/report.md": "x\n",
		"eval/index.json":              `{"schema_version":1,"entries":[]}`,
	})
	p := mustProjection(t, dir)
	if len(p.Items) != 1 || p.Items[0].Title != "TASK-0009" || p.Items[0].Fields["Status"] != "Todo" {
		t.Fatalf("items = %+v, want one TASK-0009 Todo", p.Items)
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
	want := map[string]bool{"TASK-0001": true, "TASK-0002": true, "TASK-0003": false}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseLedger = %v, want %v", got, want)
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
