package projectsync

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func planFor(t *testing.T) (*SyncPlan, Projection, *ProjectView) {
	t.Helper()
	p := mustProjection(t, repoFixture(t))
	v := viewFixture()
	sp, err := MakePlan(p, v)
	if err != nil {
		t.Fatalf("MakePlan: %v", err)
	}
	return sp, p, v
}

func TestMakePlanClassifiesItems(t *testing.T) {
	sp, _, _ := planFor(t)
	// TASK-0001: identical -> unchanged.
	if c, ok := findChange(sp, "TASK-0001", "Status"); !ok || c.Kind != ChangeUnchanged {
		t.Errorf("TASK-0001 Status = %+v (ok=%v), want unchanged", c, ok)
	}
	// TASK-0002: Todo -> Done.
	if c, ok := findChange(sp, "TASK-0002", "Status"); !ok || c.Kind != ChangeUpdate || c.From != "Todo" || c.To != "Done" || c.ItemID != "I_2" {
		t.Errorf("TASK-0002 Status = %+v (ok=%v), want update Todo->Done on I_2", c, ok)
	}
	// TASK-0003: the ledger says open, so a live In Progress is a managed value
	// and is updated to Todo; the downgrade flag is only for Done -> Todo.
	if c, ok := findChange(sp, "TASK-0003", "Status"); !ok || c.Kind != ChangeUpdate || c.From != "In Progress" || c.To != "Todo" || c.ItemID != "I_3" || c.Downgrade {
		t.Errorf("TASK-0003 Status = %+v (ok=%v), want update In Progress->Todo on I_3", c, ok)
	}
	// R1: no PLAN or EVAL item is ever created.
	if creates := sp.Creates(); len(creates) != 0 {
		t.Errorf("creates = %+v, want none (every task exists and PLAN/EVAL items are never created)", creates)
	}
	// SUB-0001.1 is owned but unmanaged: reported, never touched.
	if !contains(sp.Unmanaged, "SUB-0001.1") {
		t.Errorf("unmanaged = %q, want SUB-0001.1", sp.Unmanaged)
	}
	for _, c := range sp.Changes {
		if strings.HasPrefix(c.Title, "SUB-0001.1") {
			t.Errorf("subtask appears in changes: %+v", c)
		}
	}
	// Foreign items are reported, never changed.
	sort.Strings(sp.Foreign)
	wantForeign := []string{"Foreign item alpha", "[P1] Foreign bracket item"}
	if !reflect.DeepEqual(sp.Foreign, wantForeign) {
		t.Errorf("foreign = %q, want %q", sp.Foreign, wantForeign)
	}
	for _, c := range sp.Changes {
		if strings.HasPrefix(c.Title, "Foreign") || strings.HasPrefix(c.Title, "[") {
			t.Errorf("foreign item appears in changes: %+v", c)
		}
	}
}

func TestMakePlanCreatesMissingTaskWithDashTitle(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	v := viewFixture()
	// Drop TASK-0003 from the board: it must be recreated, titled "ID — title".
	var kept []Node
	for _, it := range v.Items {
		if it.ID != "I_3" {
			kept = append(kept, it)
		}
	}
	v.Items = kept
	sp, err := MakePlan(p, v)
	if err != nil {
		t.Fatalf("MakePlan: %v", err)
	}
	var found bool
	for _, c := range sp.Creates() {
		if c.ID == "TASK-0003" {
			found = true
			if c.Title != "TASK-0003 — Golden-file harness" {
				t.Errorf("create title = %q", c.Title)
			}
			if c.Fields["Status"] != "Todo" {
				t.Errorf("create fields = %v", c.Fields)
			}
		}
	}
	if !found {
		t.Errorf("no create for TASK-0003: %+v", sp.Creates())
	}
}

// TestMakePlanReportsUntitledTaskAndKeepsPlanning: a TASK the board lacks and
// the repository gives no title must not abort the plan. Nothing is created for
// it, it is reported on its own line, every other change is still planned, and
// the plan still counts as drift so verify exits non-zero.
func TestMakePlanReportsUntitledTaskAndKeepsPlanning(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md":         "## Tasks\n| Task | Status |\n|---|---|\n| TASK-0002 | complete |\n| TASK-0009 | open |\n",
		"docs/sdd/TASK-0002/brief.md":  " TASK-0002 Fixture corpus layout\n",
		"docs/sdd/TASK-0009/report.md": "x\n", // registered by its directory only, no brief
		"docs/sdd/TASK-0010/report.md": "x\n", // likewise: more than one must behave the same
		"docs/sdd/TASK-0011/brief.md":  " TASK-0011 Titled task\n",
		"eval/index.json":              `{"schema_version":1,"entries":[]}`,
	})
	p := mustProjection(t, dir)

	sp, err := MakePlan(p, viewFixture()) // TASK-0002 is live; 0009, 0010 and 0011 are not
	if err != nil {
		t.Fatalf("MakePlan: %v (an untitled task missing on the board must not abort the plan)", err)
	}
	for _, c := range sp.Creates() {
		if c.ID == "TASK-0009" || c.ID == "TASK-0010" {
			t.Errorf("planned a create for %s although the repository defines no title for it: %+v", c.ID, c)
		}
	}
	var titled bool
	for _, c := range sp.Creates() {
		if c.ID == "TASK-0011" {
			titled = true
			if c.Title != "TASK-0011 — Titled task" {
				t.Errorf("TASK-0011 create title = %q", c.Title)
			}
		}
	}
	if !titled {
		t.Errorf("the titled missing task TASK-0011 was not planned: %+v", sp.Creates())
	}
	out := FormatPlan(sp)
	for _, want := range []string{
		"UNTITLED TASK-0009: missing on the board, not created",
		"UNTITLED TASK-0010: missing on the board, not created",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("plan output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "UNTITLED TASK-0011") {
		t.Errorf("TASK-0011 has a repository title and must not be reported untitled:\n%s", out)
	}

	// With everything else in order, the untitled task alone is still drift.
	clean := &ProjectView{
		ID: "PVT_x", Title: "Planning", Fields: viewFixture().Fields,
		Items: []Node{
			{ID: "I_2", Title: "TASK-0002 — Fixture corpus layout", Values: map[string]string{"Status": "Done"}},
			{ID: "I_11", Title: "TASK-0011 — Titled task", Values: map[string]string{}},
		},
	}
	sp, err = MakePlan(p, clean)
	if err != nil {
		t.Fatalf("MakePlan: %v", err)
	}
	if len(sp.Creates()) != 0 || len(sp.Updates()) != 0 {
		t.Fatalf("plan = %+v, want no creates or updates for this board", sp)
	}
	if !sp.Drift() {
		t.Error("Drift() = false while an untitled task is missing on the board; verify would exit 0")
	}
}

func TestMakePlanNeverDowngradesOnSilence(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md":         "## Tasks\n| Task | Status |\n|---|---|\n",
		"docs/sdd/TASK-0009/report.md": "x\n",
		"eval/index.json":              `{"schema_version":1,"entries":[]}`,
	})
	p := mustProjection(t, dir)
	v := viewFixture()
	v.Items = append(v.Items, Node{ID: "I_9", Title: "TASK-0009 — Unledgered", Values: map[string]string{"Status": "Done"}})
	sp, err := MakePlan(p, v)
	if err != nil {
		t.Fatalf("MakePlan: %v", err)
	}
	for _, c := range sp.Changes {
		if c.Title == "TASK-0009" && c.Kind == ChangeUpdate {
			t.Errorf("silence in the ledger downgraded TASK-0009: %+v", c)
		}
	}
}

func TestMakePlanMarksDowngrade(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	v := viewFixture()
	// TASK-0003 has an explicit open row in the ledger; the board says Done.
	for i := range v.Items {
		if v.Items[i].ID == "I_3" {
			v.Items[i].Values = map[string]string{"Status": "Done"}
		}
	}
	sp, err := MakePlan(p, v)
	if err != nil {
		t.Fatalf("MakePlan: %v", err)
	}
	c, ok := findChange(sp, "TASK-0003", "Status")
	if !ok || c.Kind != ChangeUpdate || c.From != "Done" || c.To != "Todo" || !c.Downgrade {
		t.Fatalf("TASK-0003 = %+v (ok=%v), want a marked Done->Todo downgrade", c, ok)
	}
	if out := FormatPlan(sp); !strings.Contains(out, "DOWNGRADE") {
		t.Errorf("FormatPlan does not show the downgrade distinctly:\n%s", out)
	}
}

func TestMakePlanLeavesUnknownLiveStatus(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md":         "## Tasks\n| Task | Status |\n|---|---|\n| TASK-0001 | in progress |\n",
		"docs/sdd/TASK-0001/report.md": "x\n",
		"eval/index.json":              `{"schema_version":1,"entries":[]}`,
	})
	p := mustProjection(t, dir)
	v := viewFixture()
	for i := range v.Items {
		if v.Items[i].ID == "I_1" {
			// A value the tool does not manage (a human's own status word).
			v.Items[i].Values = map[string]string{"Status": "Paused"}
		}
	}
	sp, err := MakePlan(p, v)
	if err != nil {
		t.Fatalf("MakePlan: %v", err)
	}
	c, ok := findChange(sp, "TASK-0001", "Status")
	if !ok || c.Kind != ChangeUnchanged || c.From != "Paused" || c.To != "Paused" {
		t.Fatalf("TASK-0001 = %+v (ok=%v), want Paused left unchanged", c, ok)
	}
}

func TestMakePlanInProgressIsNotADowngrade(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md":         "## Tasks\n| Task | Status |\n|---|---|\n| TASK-0001 | in progress |\n",
		"docs/sdd/TASK-0001/report.md": "x\n",
		"eval/index.json":              `{"schema_version":1,"entries":[]}`,
	})
	p := mustProjection(t, dir)
	// viewFixture's TASK-0001 is Done on the board; the ledger now says in progress.
	sp, err := MakePlan(p, viewFixture())
	if err != nil {
		t.Fatalf("MakePlan: %v", err)
	}
	c, ok := findChange(sp, "TASK-0001", "Status")
	if !ok || c.Kind != ChangeUpdate || c.From != "Done" || c.To != "In Progress" || c.Downgrade {
		t.Fatalf("TASK-0001 = %+v (ok=%v), want a plain Done->In Progress update", c, ok)
	}
}

func TestMakePlanDuplicateLeadingIDFails(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	v := viewFixture()
	v.Items = append(v.Items, Node{ID: "I_dup", Title: "TASK-0001 — a second item for the same id", Values: map[string]string{"Status": "Done"}})
	if _, err := MakePlan(p, v); err == nil || !strings.Contains(strings.ToLower(err.Error()), "duplicate") {
		t.Fatalf("error = %v, want a duplicate-identity refusal", err)
	}
}

func TestMakePlanNearMissBlocks(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	v := viewFixture()
	v.Items = append(v.Items, Node{ID: "I_nm", Title: "TASK-0001: Repository skeleton", Values: map[string]string{"Status": "Done"}})
	_, err := MakePlan(p, v)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "near-miss") {
		t.Fatalf("error = %v, want a near-miss refusal (never a duplicate create)", err)
	}
}

func TestMakePlanDrift(t *testing.T) {
	sp, _, _ := planFor(t)
	if !sp.Drift() {
		t.Error("Drift() = false, want true (one update pending)")
	}
}

func TestMakePlanFailsClosed(t *testing.T) {
	p := mustProjection(t, repoFixture(t))

	cases := []struct {
		name   string
		mutate func(*ProjectView)
		want   string
	}{
		{"duplicate leading id", func(v *ProjectView) {
			v.Items = append(v.Items, Node{ID: "I_dup", Title: "TASK-0002 — duplicate", Values: map[string]string{"Status": "Done"}})
		}, "duplicate"},
		{"duplicate field name", func(v *ProjectView) {
			v.Fields["status"] = Field{ID: "F_dup", Options: map[string]string{"Todo": "x"}}
			// Case-folded duplicate names are the same field to a human reader.
			v.Fields["Status"] = Field{ID: "F_status", Options: map[string]string{"Todo": "o_todo", "Done": "o_done"}}
		}, "duplicate"},
		{"unknown option", func(v *ProjectView) {
			v.Fields["Status"] = Field{ID: "F_status", Options: map[string]string{"Todo": "o_todo"}}
		}, "option"},
		{"missing field", func(v *ProjectView) { delete(v.Fields, "Status") }, "Status"},
		{"unknown item", func(v *ProjectView) {
			v.Items = append(v.Items, Node{ID: "", Title: "x"})
		}, "unknown item"},
		{"empty project id", func(v *ProjectView) { v.ID = "" }, "project"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := viewFixture()
			c.mutate(v)
			_, err := MakePlan(p, v)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(c.want)) {
				t.Fatalf("error = %v, want it to mention %q", err, c.want)
			}
		})
	}
}

func TestMakePlanRefusesNilView(t *testing.T) {
	p := mustProjection(t, repoFixture(t))
	if _, err := MakePlan(p, nil); err == nil {
		t.Fatal("MakePlan(nil view) = nil error")
	}
}

func TestFormatPlan(t *testing.T) {
	sp, _, _ := planFor(t)
	out := FormatPlan(sp)
	for _, want := range []string{"UPDATE", "UNCHANGED", "FOREIGN", "UNMANAGED", "TASK-0002", `Todo" -> "Done`} {
		if !strings.Contains(out, want) {
			t.Errorf("FormatPlan output lacks %q:\n%s", want, out)
		}
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want || strings.HasPrefix(s, want) {
			return true
		}
	}
	return false
}
