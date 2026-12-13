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
	sp, err := MakePlan(p, v)
	if err != nil {
		t.Fatal(err)
	}
	return c, f, v, sp
}

func TestApplyEmptyPlanMakesNoRequest(t *testing.T) {
	c, f, v, sp := planForApply(t)
	empty := &SyncPlan{Foreign: sp.Foreign}
	n, err := Apply(context.Background(), c, v, empty)
	if err != nil || n != 0 {
		t.Fatalf("Apply = %d, %v", n, err)
	}
	if len(f.Requests()) != 0 {
		t.Fatalf("server saw %d requests for an empty plan", len(f.Requests()))
	}
}

func TestApplyUpdatesThenCreates(t *testing.T) {
	c, f, v, sp := planForApply(t)
	n, err := Apply(context.Background(), c, v, sp)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	wantN := len(sp.Updates()) + len(sp.Creates())
	for i := 0; i < len(sp.Creates()); i++ {
		wantN += len(sp.Creates()[i].Fields) // each new item's fields are set one by one
	}
	if n != wantN {
		t.Errorf("applied %d mutations, want %d", n, wantN)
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
		{Kind: ChangeUpdate, Title: "TASK-0002", Field: "Status", From: "Todo", To: "Done", ItemID: "I_2"},
		{Kind: ChangeUpdate, Title: "TASK-0004", Field: "Status", From: "Todo", To: "Done", ItemID: "I_4"},
		{Kind: ChangeUpdate, Title: "TASK-0005", Field: "Status", From: "Todo", To: "Done", ItemID: "I_5"},
	}}
	v := &ProjectView{ID: "PVT_x", Fields: map[string]Field{
		"Status": {ID: "F_status", Options: map[string]string{"Todo": "o_todo", "Done": "o_done"}},
	}}
	n, err := Apply(context.Background(), c, v, sp)
	if err == nil || !strings.Contains(err.Error(), "server said no") {
		t.Fatalf("error = %v, want the server error", err)
	}
	if n != 1 {
		t.Errorf("applied %d, want 1 (the change before the failure)", n)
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
