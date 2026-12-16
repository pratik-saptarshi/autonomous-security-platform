package projectsync

import (
	"context"
	"regexp"
	"strings"
	"testing"
)

func planForApply(t *testing.T) (*Client, *fakeServer, *ProjectView, *SyncPlan) {
	t.Helper()
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		switch {
		case strings.Contains(r.Query, "addProjectV2DraftIssue"):
			title, _ := r.Variables["title"].(string)
			return gqlReply{Data: map[string]any{"addProjectV2DraftIssue": map[string]any{
				"projectItem": map[string]any{"id": "I_new_" + title},
			}}}, true
		case strings.Contains(r.Query, "updateProjectV2ItemFieldValue"):
			return gqlReply{Data: map[string]any{"updateProjectV2ItemFieldValue": map[string]any{
				"projectV2Item": map[string]any{"id": r.Variables["itemId"]},
			}}}, true
		}
		return gqlReply{}, false
	})
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 60})
	if err != nil {
		t.Fatal(err)
	}
	p := mustProjection(t, repoFixture(t))
	v := viewFixture()
	// Drop TASK-0003 so the plan holds one create with one field, as well as updates.
	var kept []Node
	for _, it := range v.Items {
		if it.ID != "I_3" {
			kept = append(kept, it)
		}
	}
	v.Items = kept
	sp, err := MakePlan(p, v)
	if err != nil {
		t.Fatal(err)
	}
	return c, f, v, sp
}

func TestApplyRefusesOverBudgetBeforeMutation(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		return gqlReply{Data: map[string]any{}}, true
	})
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 3})
	if err != nil {
		t.Fatal(err)
	}
	// One call is already spent on the board reads; three mutations are left
	// but only two calls remain under the ceiling.
	var out map[string]any
	if err := c.Do(context.Background(), "query { x }", nil, &out); err != nil {
		t.Fatal(err)
	}
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeUpdate, Title: "TASK-0002", Field: "Status", From: "Todo", To: "Done", ItemID: "I_2"},
		{Kind: ChangeUpdate, Title: "TASK-0004", Field: "Status", From: "Todo", To: "Done", ItemID: "I_4"},
		{Kind: ChangeUpdate, Title: "TASK-0005", Field: "Status", From: "Todo", To: "Done", ItemID: "I_5"},
	}}
	v := &ProjectView{ID: "PVT_x", Fields: map[string]Field{
		"Status": {ID: "F_status", Options: map[string]string{"Todo": "o_todo", "Done": "o_done"}},
	}}
	res, err := Apply(context.Background(), c, v, sp)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "ceiling") {
		t.Fatalf("error = %v, want a ceiling refusal before any mutation", err)
	}
	if res.Mutations != 0 {
		t.Errorf("applied %d mutations, want 0", res.Mutations)
	}
	if got := len(f.Requests()); got != 1 {
		t.Fatalf("server saw %d requests, want 1 (the earlier read) and no mutation", got)
	}
}

func TestApplyEmptyPlanMakesNoRequest(t *testing.T) {
	c, f, v, sp := planForApply(t)
	empty := &SyncPlan{Foreign: sp.Foreign}
	res, err := Apply(context.Background(), c, v, empty)
	if err != nil || res.Mutations != 0 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if len(f.Requests()) != 0 {
		t.Fatalf("server saw %d requests for an empty plan", len(f.Requests()))
	}
}

func TestApplyUpdatesThenCreates(t *testing.T) {
	c, f, v, sp := planForApply(t)
	res, err := Apply(context.Background(), c, v, sp)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	wantN := len(sp.Updates()) + len(sp.Creates())
	for i := 0; i < len(sp.Creates()); i++ {
		wantN += len(sp.Creates()[i].Fields) // each new item's fields are set one by one
	}
	if res.Mutations != wantN {
		t.Errorf("applied %d mutations, want %d", res.Mutations, wantN)
	}
	if len(res.Applied) != wantN {
		t.Errorf("the report lists %d change(s), want %d (one per mutation)", len(res.Applied), wantN)
	}
	if len(res.Incomplete) != 0 {
		t.Errorf("incomplete = %v, want none", res.Incomplete)
	}
	var updates, creates int
	for _, r := range f.Requests() {
		switch {
		case strings.Contains(r.Query, "updateProjectV2ItemFieldValue"):
			updates++
		case strings.Contains(r.Query, "addProjectV2DraftIssue"):
			creates++
		default:
			t.Errorf("unexpected mutation: %s", r.Query)
		}
	}
	if updates != wantN-len(sp.Creates()) || creates != len(sp.Creates()) {
		t.Errorf("updates %d creates %d, want %d and %d", updates, creates, wantN-len(sp.Creates()), len(sp.Creates()))
	}
	// A create carries the title; fields of a new item are set afterwards.
	var afterCreate bool
	for _, r := range f.Requests() {
		if strings.Contains(r.Query, "addProjectV2DraftIssue") {
			if title, _ := r.Variables["title"].(string); title == "" {
				t.Errorf("create without a title: %v", r.Variables)
			}
			afterCreate = true
			continue
		}
		if afterCreate {
			if id, _ := r.Variables["itemId"].(string); !strings.HasPrefix(id, "I_new_") {
				t.Errorf("field update after create targets %q, want the new item", id)
			}
		}
	}
}

func TestApplyStopsOnFirstError(t *testing.T) {
	sent := 0
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		sent++
		if sent == 2 {
			return gqlReply{Errors: []map[string]any{{"message": "server said no"}}}, true
		}
		return gqlReply{Data: map[string]any{"updateProjectV2ItemFieldValue": map[string]any{
			"projectV2Item": map[string]any{"id": r.Variables["itemId"]},
		}}}, true
	})
	c := clientFor(t, f.URL())
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeUpdate, ID: "TASK-0002", Title: "TASK-0002", Field: "Status", From: "Todo", To: "Done", ItemID: "I_2"},
		{Kind: ChangeUpdate, ID: "TASK-0004", Title: "TASK-0004", Field: "Status", From: "Todo", To: "Done", ItemID: "I_4"},
		{Kind: ChangeUpdate, ID: "TASK-0005", Title: "TASK-0005", Field: "Status", From: "Todo", To: "Done", ItemID: "I_5"},
	}}
	v := &ProjectView{ID: "PVT_x", Fields: map[string]Field{
		"Status": {ID: "F_status", Options: map[string]string{"Todo": "o_todo", "Done": "o_done"}},
	}}
	res, err := Apply(context.Background(), c, v, sp)
	if err == nil || !strings.Contains(err.Error(), "server said no") {
		t.Fatalf("error = %v, want the server error", err)
	}
	if res.Mutations != 1 {
		t.Errorf("applied %d, want 1 (the change before the failure)", res.Mutations)
	}
	if len(res.Applied) != 1 || res.Applied[0].ID != "TASK-0002" || res.Applied[0].Field != "Status" || res.Applied[0].From != "Todo" || res.Applied[0].To != "Done" {
		t.Errorf("report = %+v, want the one applied change TASK-0002 Status Todo->Done", res.Applied)
	}
	if len(f.Requests()) != 2 {
		t.Errorf("server saw %d requests, want 2 (nothing after the failure)", len(f.Requests()))
	}
}

func TestApplyMutationSetIsClosed(t *testing.T) {
	// The only mutation names the code may ever send.
	allowed := map[string]bool{"addProjectV2DraftIssue": true, "updateProjectV2ItemFieldValue": true}
	forbidden := []string{"deleteProjectV2Item", "archiveProjectV2Item", "updateProjectV2ItemPosition",
		"convertProjectV2DraftIssueItemToIssue", "createProjectV2Field", "clearProjectV2ItemFieldValue",
		"updateProjectV2Visibility", "unarchiveProjectV2Item"}
	for _, name := range forbidden {
		if allowed[name] {
			t.Errorf("%s is in the allowed mutation set", name)
		}
		if strings.Contains(sourceOfPackage(t), name) {
			t.Errorf("package source mentions the forbidden mutation %s", name)
		}
	}
	// Every mutation name the source contains must be one of the two allowed.
	for _, m := range regexp.MustCompile(`\b[a-zA-Z]+ProjectV2[A-Za-z]*`).FindAllString(sourceOfPackage(t), -1) {
		if strings.HasPrefix(m, "ProjectV2") || strings.HasPrefix(m, "on ProjectV2") || m == "ProjectV2SingleSelectField" || m == "ProjectV2ItemFieldSingleSelectValue" || m == "ProjectV2Field" {
			continue
		}
		if !allowed[m] {
			t.Errorf("package source names %q, which is not in the allowed mutation set", m)
		}
	}
}

// mutationServer records every mutation and can fail the one at index failAt
// (0-based, counting all requests; negative never fails).
func mutationServer(t *testing.T, failAt int) *fakeServer {
	t.Helper()
	sent := 0
	return newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		fail := sent
		sent++
		if fail == failAt {
			return gqlReply{Errors: []map[string]any{{"message": "server said no"}}}, true
		}
		switch {
		case strings.Contains(r.Query, "addProjectV2DraftIssue"):
			title, _ := r.Variables["title"].(string)
			return gqlReply{Data: map[string]any{"addProjectV2DraftIssue": map[string]any{
				"projectItem": map[string]any{"id": "I_new_" + title},
			}}}, true
		case strings.Contains(r.Query, "updateProjectV2ItemFieldValue"):
			return gqlReply{Data: map[string]any{"updateProjectV2ItemFieldValue": map[string]any{
				"projectV2Item": map[string]any{"id": r.Variables["itemId"]},
			}}}, true
		}
		return gqlReply{}, false
	})
}

func applyView() *ProjectView {
	return &ProjectView{ID: "PVT_x", Fields: map[string]Field{
		"Status":  {ID: "F_status", Options: map[string]string{"Todo": "o_todo", "Done": "o_done"}},
		"Release": {ID: "F_release", Options: map[string]string{"R0": "r0"}},
	}}
}

// TestApplyReportsEachChange pins the per-change report: every applied change is
// listed by kind, ID, field, old and new value, and no item body ever appears.
func TestApplyReportsEachChange(t *testing.T) {
	f := mutationServer(t, -1)
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 20})
	if err != nil {
		t.Fatal(err)
	}
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeUpdate, ID: "TASK-0002", Title: "TASK-0002", Field: "Status", From: "Todo", To: "Done", ItemID: "I_2"},
		{Kind: ChangeCreate, ID: "TASK-0003", Title: "TASK-0003 — Golden-file harness",
			Fields: map[string]string{"Status": "Todo", "Release": "R0"}},
	}}
	res, err := Apply(context.Background(), c, applyView(), sp)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := []AppliedChange{
		{Kind: ChangeUpdate, ID: "TASK-0002", Field: "Status", From: "Todo", To: "Done", ItemID: "I_2"},
		{Kind: ChangeCreate, ID: "TASK-0003", ItemID: "I_new_TASK-0003 — Golden-file harness"},
		{Kind: ChangeUpdate, ID: "TASK-0003", Field: "Release", From: "", To: "R0", ItemID: "I_new_TASK-0003 — Golden-file harness"},
		{Kind: ChangeUpdate, ID: "TASK-0003", Field: "Status", From: "", To: "Todo", ItemID: "I_new_TASK-0003 — Golden-file harness"},
	}
	if len(res.Applied) != len(want) {
		t.Fatalf("applied = %+v, want %d entries", res.Applied, len(want))
	}
	for i := range want {
		if res.Applied[i] != want[i] {
			t.Errorf("applied[%d] = %+v, want %+v", i, res.Applied[i], want[i])
		}
	}
	if res.Incomplete != nil {
		t.Errorf("incomplete = %+v, want none", res.Incomplete)
	}
	out := FormatApplyResult(res)
	for _, s := range []string{"TASK-0002", "TASK-0003", "Status", `"Todo" -> "Done"`, "Release", `"" -> "R0"`} {
		if !strings.Contains(out, s) {
			t.Errorf("report lacks %q:\n%s", s, out)
		}
	}
}

// TestApplyReportsPartialStop: when apply stops part way, the report still lists
// exactly what was applied, and a create whose fields were not all set is named.
func TestApplyReportsPartialStop(t *testing.T) {
	// Requests: 0 update, 1 create, 2 Release, 3 Status -> fail on 3.
	f := mutationServer(t, 3)
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 20})
	if err != nil {
		t.Fatal(err)
	}
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeUpdate, ID: "TASK-0002", Title: "TASK-0002", Field: "Status", From: "Todo", To: "Done", ItemID: "I_2"},
		{Kind: ChangeCreate, ID: "TASK-0003", Title: "TASK-0003 — Golden-file harness",
			Fields: map[string]string{"Status": "Todo", "Release": "R0"}},
	}}
	res, err := Apply(context.Background(), c, applyView(), sp)
	if err == nil || !strings.Contains(err.Error(), "server said no") {
		t.Fatalf("error = %v, want the server error", err)
	}
	if res.Mutations != 3 {
		t.Errorf("mutations = %d, want 3", res.Mutations)
	}
	if len(res.Applied) != 3 {
		t.Fatalf("applied = %+v, want 3 entries", res.Applied)
	}
	if len(res.Incomplete) != 1 || res.Incomplete[0] != "TASK-0003" {
		t.Errorf("incomplete = %v, want [TASK-0003]", res.Incomplete)
	}
	out := FormatApplyResult(res)
	if !strings.Contains(out, "INCOMPLETE") || !strings.Contains(out, "TASK-0003") {
		t.Errorf("report does not say TASK-0003 was created incompletely:\n%s", out)
	}
}

// TestApplyRerunDoesNotRecreate proves the report is enough to see the state and
// that a re-run planned from the board no longer creates the item: the created
// item is now live, so the second plan is empty for it.
// TestApplyReportsFailedCreate: a create that fails after an earlier one
// succeeded is named as not created, and the earlier one is reported truthfully
// (created, with the fields it really got) instead of as incomplete.
func TestApplyReportsFailedCreate(t *testing.T) {
	// Requests: 0 create TASK-0003, 1 its Status, 2 create TASK-0004 (fails).
	f := mutationServer(t, 2)
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 20})
	if err != nil {
		t.Fatal(err)
	}
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeCreate, ID: "TASK-0003", Title: "TASK-0003 — Golden-file harness",
			Fields: map[string]string{"Status": "Todo"}},
		{Kind: ChangeCreate, ID: "TASK-0004", Title: "TASK-0004 — Second",
			Fields: map[string]string{"Status": "Todo"}},
	}}
	res, err := Apply(context.Background(), c, applyView(), sp)
	if err == nil || !strings.Contains(err.Error(), "server said no") {
		t.Fatalf("error = %v, want the server error", err)
	}
	if len(res.Incomplete) != 0 {
		t.Errorf("incomplete = %v, want none: TASK-0003 was fully created", res.Incomplete)
	}
	var created []string
	for _, a := range res.Applied {
		if a.Kind == ChangeCreate {
			created = append(created, a.ID)
		}
	}
	if len(created) != 1 || created[0] != "TASK-0003" {
		t.Errorf("created = %v, want exactly TASK-0003", created)
	}
	out := FormatApplyResult(res)
	if !strings.Contains(out, "UNCONFIRMED TASK-0004") {
		t.Errorf("report does not name the failed create TASK-0004:\n%s", out)
	}
	if !strings.Contains(out, "CREATED   TASK-0003") {
		t.Errorf("report does not name the earlier create TASK-0003 truthfully:\n%s", out)
	}
	if strings.Contains(out, "INCOMPLETE TASK-0003") {
		t.Errorf("report marks the fully created TASK-0003 incomplete:\n%s", out)
	}
}

// TestApplyRejectsMismatchedFieldAck: a field write on a created draft counts
// as applied only when the reply names that item; a different id is an error.
func TestApplyRejectsMismatchedFieldAck(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		switch {
		case strings.Contains(r.Query, "addProjectV2DraftIssue"):
			return gqlReply{Data: map[string]any{"addProjectV2DraftIssue": map[string]any{
				"projectItem": map[string]any{"id": "I_new"},
			}}}, true
		case strings.Contains(r.Query, "updateProjectV2ItemFieldValue"):
			return gqlReply{Data: map[string]any{"updateProjectV2ItemFieldValue": map[string]any{
				"projectV2Item": map[string]any{"id": "I_other"},
			}}}, true
		}
		return gqlReply{}, false
	})
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 20})
	if err != nil {
		t.Fatal(err)
	}
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeCreate, ID: "TASK-0003", Title: "TASK-0003", Fields: map[string]string{"Status": "Todo"}},
	}}
	res, err := Apply(context.Background(), c, applyView(), sp)
	if err == nil || !strings.Contains(err.Error(), "I_other") {
		t.Fatalf("error = %v, want it to name the mismatched reply item", err)
	}
	if len(res.Incomplete) != 1 || res.Incomplete[0] != "TASK-0003" {
		t.Errorf("incomplete = %v, want TASK-0003 (it exists, its field may be unset)", res.Incomplete)
	}
	for _, a := range res.Applied {
		if a.Kind == ChangeUpdate {
			t.Errorf("an unconfirmed field write was reported applied: %+v", a)
		}
	}
}

// TestApplyCreateFailureIsUnconfirmed: a failed create request does not prove
// the item was not created, so the report must not assert absence.
func TestApplyCreateFailureIsUnconfirmed(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		if strings.Contains(r.Query, "addProjectV2DraftIssue") {
			return gqlReply{Errors: []map[string]any{{"message": "server said no"}}}, true
		}
		return gqlReply{}, false
	})
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 20})
	if err != nil {
		t.Fatal(err)
	}
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeCreate, ID: "TASK-0003", Title: "TASK-0003", Fields: map[string]string{}},
	}}
	res, err := Apply(context.Background(), c, applyView(), sp)
	if err == nil {
		t.Fatal("Apply succeeded, want the server error")
	}
	out := FormatApplyResult(res)
	if !strings.Contains(out, "UNCONFIRMED TASK-0003") {
		t.Errorf("report does not mark the create unconfirmed:\n%s", out)
	}
	if strings.Contains(out, "does not exist") {
		t.Errorf("report asserts absence it cannot know:\n%s", out)
	}
}

// TestApplyRerunDoesNotRecreate: after Apply, the view rebuilt from what the
// server actually received yields a second plan that creates nothing.
func TestApplyRerunDoesNotRecreate(t *testing.T) {
	f := mutationServer(t, -1)
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 20})
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{"Status": "Todo", "Release": "R0"}
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeCreate, ID: "TASK-0003", Title: "TASK-0003 — Golden-file harness", Fields: fields},
	}}
	res, err := Apply(context.Background(), c, applyView(), sp)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(res.Incomplete) != 0 {
		t.Fatalf("incomplete = %v, want none", res.Incomplete)
	}
	// Rebuild the view from what the fake server received: each added draft
	// issue, titled as sent, with the field values its updates set on it.
	view := applyView()
	view.Title = "Planning"
	byItem := map[string]*Node{}
	for _, r := range f.Requests() {
		switch {
		case strings.Contains(r.Query, "addProjectV2DraftIssue"):
			title, _ := r.Variables["title"].(string)
			node := &Node{ID: "I_new_" + title, Title: title, Values: map[string]string{}}
			byItem[node.ID] = node
			view.Items = append(view.Items, *node)
		case strings.Contains(r.Query, "updateProjectV2ItemFieldValue"):
			itemID, _ := r.Variables["itemId"].(string)
			node, ok := byItem[itemID]
			if !ok {
				t.Fatalf("field update targeted %q, which no create of this run returned", itemID)
			}
			fieldID, _ := r.Variables["fieldId"].(string)
			optionID, _ := r.Variables["optionId"].(string)
			var field, value string
			for name, fl := range applyView().Fields {
				if fl.ID == fieldID {
					field = name
					for o, oid := range fl.Options {
						if oid == optionID {
							value = o
						}
					}
				}
			}
			if field == "" || value == "" {
				t.Fatalf("update set unknown field %q to unknown option %q", fieldID, optionID)
			}
			node.Values[field] = value
		}
	}
	if len(view.Items) != 1 || !strings.HasPrefix(view.Items[0].Title, "TASK-0003 — ") {
		t.Fatalf("the server received creates %+v, want the one TASK-0003 item", view.Items)
	}
	if got := view.Items[0].Values; got["Status"] != "Todo" || got["Release"] != "R0" {
		t.Fatalf("rebuilt item values = %v, want Status=Todo Release=R0", got)
	}
	p := Projection{Items: []Item{{Title: "TASK-0003", CreateTitle: "TASK-0003 — Golden-file harness",
		Kind: KindTask, Fields: fields}}}
	again, err := MakePlan(p, view)
	if err != nil {
		t.Fatalf("MakePlan: %v", err)
	}
	if creates := again.Creates(); len(creates) != 0 {
		t.Fatalf("a re-run plans %+v, want no create for an item that already exists", creates)
	}
}

// TestApplyRefusesDuplicateCreates: two creates for the same ID are refused
// before the first mutation.
func TestApplyRefusesDuplicateCreates(t *testing.T) {
	f := mutationServer(t, -1)
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 20})
	if err != nil {
		t.Fatal(err)
	}
	sp := &SyncPlan{Changes: []Change{
		{Kind: ChangeCreate, ID: "TASK-0003", Title: "TASK-0003 — Golden-file harness", Fields: map[string]string{}},
		{Kind: ChangeCreate, ID: "TASK-0003", Title: "TASK-0003 — a second item for the same id", Fields: map[string]string{}},
	}}
	res, err := Apply(context.Background(), c, applyView(), sp)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "duplicate") {
		t.Fatalf("error = %v, want a duplicate-create refusal", err)
	}
	if res.Mutations != 0 {
		t.Errorf("%d mutation(s) sent, want 0", res.Mutations)
	}
	if n := len(f.Requests()); n != 0 {
		t.Errorf("server saw %d requests, want none before the refusal", n)
	}
}

// TestApplyRefusesNonTaskCreate: apply itself refuses a create whose title ID is
// not a TASK ID, before any mutation is sent.
func TestApplyRefusesNonTaskCreate(t *testing.T) {
	f := mutationServer(t, -1)
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "tok-secret", MaxCalls: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []Change{
		{Kind: ChangeCreate, ID: "EVAL TASK-0001 eval/x", Title: "EVAL TASK-0001 eval/x", Fields: map[string]string{}},
		{Kind: ChangeCreate, ID: "SUB-0001.1", Title: "SUB-0001.1 — a subtask", Fields: map[string]string{}},
		{Kind: ChangeCreate, ID: "PLAN p", Title: "PLAN p", Fields: map[string]string{}},
	} {
		sp := &SyncPlan{Changes: []Change{change}}
		res, err := Apply(context.Background(), c, applyView(), sp)
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "task") {
			t.Fatalf("create %q: error = %v, want a refusal naming the TASK-ID rule", change.Title, err)
		}
		if res.Mutations != 0 {
			t.Errorf("create %q: %d mutation(s) sent, want 0", change.Title, res.Mutations)
		}
	}
	if n := len(f.Requests()); n != 0 {
		t.Errorf("server saw %d requests, want none for refused creates", n)
	}
}
