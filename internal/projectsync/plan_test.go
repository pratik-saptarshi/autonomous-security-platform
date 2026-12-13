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
	// TASK-0003: a human value outside the tool's vocabulary is never overwritten.
	for _, c := range sp.Changes {
		if c.Title == "TASK-0003" && c.Kind == ChangeUpdate {
			t.Errorf("TASK-0003 must not be overwritten: %+v", c)
		}
	}
	// Missing items are created, with all fields.
	var created []string
	for _, c := range sp.Creates() {
		created = append(created, c.Title)
		if c.Fields == nil {
			t.Errorf("%s: create carries no field values", c.Title)
		}
	}
	sort.Strings(created)
	want := []string{"EVAL TASK-0001 eval/repo/a", "EVAL TASK-0002 eval/corpus/b", "EVAL TASK-0004 eval/harness/c", "PLAN 2026-01-01-plan-a", "PLAN 2026-01-02-plan-b"}
	if !reflect.DeepEqual(created, want) {
		t.Errorf("creates = %q, want %q", created, want)
	}
	// Foreign items are reported, never changed.
	sort.Strings(sp.Foreign)
	wantForeign := []string{
		"Finding: ci-required aggregate may accept an empty needs",
		"Finding: eval registry promotions are not CI-checked",
	}
	if !reflect.DeepEqual(sp.Foreign, wantForeign) {
		t.Errorf("foreign = %q, want %q", sp.Foreign, wantForeign)
	}
	for _, c := range sp.Changes {
		if strings.HasPrefix(c.Title, "Finding:") {
			t.Errorf("foreign item appears in changes: %+v", c)
		}
	}
}

func TestMakePlanCreateFieldsMatchProjection(t *testing.T) {
	sp, p, _ := planFor(t)
	want := map[string]map[string]string{}
	for _, it := range p.Items {
		want[it.Title] = it.Fields
	}
	for _, c := range sp.Creates() {
		if !reflect.DeepEqual(c.Fields, want[c.Title]) {
			t.Errorf("%s: create fields = %v, want %v", c.Title, c.Fields, want[c.Title])
		}
	}
}

func TestMakePlanDrift(t *testing.T) {
	sp, _, _ := planFor(t)
	if !sp.Drift() {
		t.Error("Drift() = false, want true (one update and creates pending)")
	}
}

func TestMakePlanFailsClosed(t *testing.T) {
	p := mustProjection(t, repoFixture(t))

	cases := []struct {
		name   string
		mutate func(*ProjectView)
		want   string
	}{
		{"ambiguous duplicate title", func(v *ProjectView) {
			v.Items = append(v.Items, Node{ID: "I_dup", Title: "TASK-0001", Values: map[string]string{"Status": "Done"}})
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
	for _, want := range []string{"CREATE", "UPDATE", "UNCHANGED", "FOREIGN", "TASK-0002", "Todo -> Done"} {
		if !strings.Contains(out, want) {
			t.Errorf("FormatPlan output lacks %q:\n%s", want, out)
		}
	}
}
