package projectsync

import (
	"context"
	"strings"
	"testing"
)

// projectPayload mirrors the repositoryOwner shape: the owner may be a user or
// an organization, and the tool never needs to know which.
func projectPayload(title string, fields []any, fieldPages ...map[string]any) map[string]any {
	fieldsConn := map[string]any{
		"pageInfo": map[string]any{"hasNextPage": len(fieldPages) > 0, "endCursor": nil},
		"nodes":    fields,
	}
	if len(fieldPages) > 0 {
		fieldsConn["pageInfo"] = map[string]any{"hasNextPage": true, "endCursor": "fc1"}
	}
	return map[string]any{
		"repositoryOwner": map[string]any{
			"__typename": "User",
			"projectV2": map[string]any{
				"id":     "PVT_x",
				"title":  title,
				"fields": fieldsConn,
			},
		},
	}
}

func singleSelect(id, name string, opts ...string) map[string]any {
	var os []any
	for i := 0; i < len(opts); i += 2 {
		os = append(os, map[string]any{"id": opts[i+1], "name": opts[i]})
	}
	return map[string]any{"__typename": "ProjectV2SingleSelectField", "id": id, "name": name, "options": os}
}

func TestFetchProject(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		// Page 1: Status, plus a non-single-select field that must be ignored.
		if n == 1 {
			return gqlReply{Data: projectPayload("Planning",
				[]any{singleSelect("F_status", "Status", "Todo", "o_todo", "Done", "o_done"),
					map[string]any{"__typename": "ProjectV2Field", "id": "F_title", "name": "Title"}},
				map[string]any{})}, true
		}
		// Page 2: Release.
		return gqlReply{Data: map[string]any{
			"repositoryOwner": map[string]any{"projectV2": map[string]any{
				"id": "PVT_x", "title": "Planning",
				"fields": map[string]any{
					"pageInfo": map[string]any{"hasNextPage": false, "endCursor": nil},
					"nodes":    []any{singleSelect("F_release", "Release", "R0", "r0")},
				},
			}},
		}}, true
	})
	c := clientFor(t, f.URL())
	v, err := c.FetchProject(context.Background(), "pratik-saptarshi", 6)
	if err != nil {
		t.Fatalf("FetchProject: %v", err)
	}
	if v.ID != "PVT_x" || v.Title != "Planning" {
		t.Errorf("project = %+v", v)
	}
	if got := v.Fields["Status"].Options["Done"]; got != "o_done" {
		t.Errorf("Status.Done = %q", got)
	}
	if got := v.Fields["Release"].ID; got != "F_release" {
		t.Errorf("Release id = %q (second page not merged?)", got)
	}
	if _, ok := v.Fields["Title"]; ok {
		t.Error("non-single-select field Title must be ignored")
	}
	if c.Calls() != 2 {
		t.Errorf("calls = %d, want 2", c.Calls())
	}
	// The query must be owner-type agnostic: a user-owned board is the live case.
	q := f.Requests()[0].Query
	if !strings.Contains(q, "repositoryOwner") || !strings.Contains(q, "ProjectV2Owner") {
		t.Errorf("project query is not repositoryOwner/ProjectV2Owner based:\n%s", q)
	}
}

func TestFetchProjectUserOwned(t *testing.T) {
	var ownerVar any
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		ownerVar = r.Variables["owner"]
		return gqlReply{Data: map[string]any{
			"repositoryOwner": map[string]any{"projectV2": map[string]any{
				"id": "PVT_u", "title": "P",
				"fields": map[string]any{"pageInfo": map[string]any{"hasNextPage": false}, "nodes": []any{}},
			}},
		}}, true
	})
	c := clientFor(t, f.URL())
	v, err := c.FetchProject(context.Background(), "someone", 6)
	if err != nil || v.ID != "PVT_u" {
		t.Fatalf("v = %+v, err = %v", v, err)
	}
	if ownerVar != "someone" {
		t.Errorf("owner variable = %v, want someone", ownerVar)
	}
}

func TestFetchProjectOrganizationOwned(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		return gqlReply{Data: map[string]any{
			"repositoryOwner": map[string]any{"__typename": "Organization", "projectV2": map[string]any{
				"id": "PVT_o", "title": "P",
				"fields": map[string]any{"pageInfo": map[string]any{"hasNextPage": false}, "nodes": []any{}},
			}},
		}}, true
	})
	c := clientFor(t, f.URL())
	v, err := c.FetchProject(context.Background(), "an-org", 6)
	if err != nil || v.ID != "PVT_o" {
		t.Fatalf("v = %+v, err = %v", v, err)
	}
}

func TestFetchProjectFailsClosed(t *testing.T) {
	cases := []struct {
		name string
		data map[string]any
		want string
	}{
		{"not found", map[string]any{"repositoryOwner": nil}, "not found"},
		{"project missing", map[string]any{"repositoryOwner": map[string]any{"projectV2": nil}}, "not found"},
		{"missing project id", map[string]any{
			"repositoryOwner": map[string]any{"projectV2": map[string]any{"id": "", "title": "a", "fields": map[string]any{"pageInfo": map[string]any{}, "nodes": []any{}}}},
		}, "id"},
		{"missing title", map[string]any{
			"repositoryOwner": map[string]any{"projectV2": map[string]any{"id": "A", "title": "", "fields": map[string]any{"pageInfo": map[string]any{}, "nodes": []any{}}}},
		}, "title"},
		{"duplicate field name", map[string]any{
			"repositoryOwner": map[string]any{"projectV2": map[string]any{"id": "A", "title": "a", "fields": map[string]any{
				"pageInfo": map[string]any{},
				"nodes":    []any{singleSelect("F1", "Status", "Todo", "t"), singleSelect("F2", "status", "Todo", "t")},
			}}},
		}, "duplicate"},
		{"page without cursor", map[string]any{
			"repositoryOwner": map[string]any{"projectV2": map[string]any{"id": "A", "title": "a", "fields": map[string]any{
				"pageInfo": map[string]any{"hasNextPage": true, "endCursor": nil},
				"nodes":    []any{},
			}}},
		}, "cursor"},
		{"fields connection missing", map[string]any{
			"repositoryOwner": map[string]any{"projectV2": map[string]any{"id": "A", "title": "a"}},
		}, "fields"},
		{"fields pageInfo missing", map[string]any{
			"repositoryOwner": map[string]any{"projectV2": map[string]any{"id": "A", "title": "a", "fields": map[string]any{"nodes": []any{}}}},
		}, "pageInfo"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := c.data
			f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) { return gqlReply{Data: data}, true })
			cl := clientFor(t, f.URL())
			_, err := cl.FetchProject(context.Background(), "o", 6)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(c.want)) {
				t.Fatalf("error = %v, want it to mention %q", err, c.want)
			}
		})
	}
}

func itemNode(id, title string, values ...any) map[string]any {
	return map[string]any{
		"id":          id,
		"content":     map[string]any{"__typename": "DraftIssue", "title": title},
		"fieldValues": map[string]any{"pageInfo": map[string]any{"hasNextPage": false}, "nodes": values},
	}
}

func singleValue(field, name string) map[string]any {
	return map[string]any{
		"__typename": "ProjectV2ItemFieldSingleSelectValue",
		"name":       name,
		"field":      map[string]any{"__typename": "ProjectV2SingleSelectField", "name": field},
	}
}

func itemsPage(nodes []any, hasNext bool, cursor any) map[string]any {
	return map[string]any{
		"node": map[string]any{
			"items": map[string]any{
				"pageInfo": map[string]any{"hasNextPage": hasNext, "endCursor": cursor},
				"nodes":    nodes,
			},
		},
	}
}

func TestFetchItemsPaginates(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		switch n {
		case 1:
			return gqlReply{Data: itemsPage([]any{
				itemNode("I_1", "TASK-0001", singleValue("Status", "Done")),
				itemNode("I_2", "TASK-0002"),
			}, true, "c1")}, true
		case 2:
			if r.Variables["after"] != "c1" {
				t.Errorf("page 2 after = %v, want c1", r.Variables["after"])
			}
			return gqlReply{Data: itemsPage([]any{
				itemNode("I_3", "TASK-0003", singleValue("Status", "In Progress")),
			}, false, nil)}, true
		}
		return gqlReply{}, false
	})
	c := clientFor(t, f.URL())
	v := &ProjectView{ID: "PVT_x"}
	if err := c.FetchItems(context.Background(), v); err != nil {
		t.Fatalf("FetchItems: %v", err)
	}
	if len(v.Items) != 3 {
		t.Fatalf("items = %d, want 3", len(v.Items))
	}
	if v.Items[0].Values["Status"] != "Done" || v.Items[2].Values["Status"] != "In Progress" {
		t.Errorf("values = %+v", v.Items)
	}
}

func TestFetchItemsFailsClosed(t *testing.T) {
	cases := []struct {
		name string
		data map[string]any
		want string
	}{
		{"node missing", map[string]any{"node": nil}, "project"},
		{"unknown item without id", itemsPage([]any{map[string]any{"id": "", "content": map[string]any{"title": "x"}}}, false, nil), "unknown item"},
		{"unknown item without title", itemsPage([]any{map[string]any{"id": "I", "content": nil}}, false, nil), "unknown item"},
		{"partial page without cursor", itemsPage([]any{itemNode("I_1", "T")}, true, nil), "cursor"},
		{"empty page claims more", itemsPage([]any{}, true, "c"), "partial"},
		// An omitted connection is not an empty one: partial data must fail
		// closed, never read as "the board has nothing".
		{"items connection missing", map[string]any{"node": map[string]any{}}, "items"},
		{"items pageInfo missing", map[string]any{"node": map[string]any{"items": map[string]any{"nodes": []any{}}}}, "pageInfo"},
		{"fieldValues missing", itemsPage([]any{map[string]any{"id": "I_1", "content": map[string]any{"title": "TASK-0001"}}}, false, nil), "fieldValues"},
		{"fieldValues pageInfo missing", itemsPage([]any{map[string]any{
			"id": "I_1", "content": map[string]any{"title": "TASK-0001"},
			"fieldValues": map[string]any{"nodes": []any{}},
		}}, false, nil), "pageInfo"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := c.data
			f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) { return gqlReply{Data: data}, true })
			cl := clientFor(t, f.URL())
			err := cl.FetchItems(context.Background(), &ProjectView{ID: "PVT_x"})
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(c.want)) {
				t.Fatalf("error = %v, want it to mention %q", err, c.want)
			}
		})
	}
}

func TestFetchItemsFieldValuesTruncated(t *testing.T) {
	node := itemNode("I_1", "TASK-0001", singleValue("Status", "Done"))
	node["fieldValues"] = map[string]any{
		"pageInfo": map[string]any{"hasNextPage": true},
		"nodes":    []any{singleValue("Status", "Done")},
	}
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		return gqlReply{Data: itemsPage([]any{node}, false, nil)}, true
	})
	c := clientFor(t, f.URL())
	err := c.FetchItems(context.Background(), &ProjectView{ID: "PVT_x"})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "truncat") {
		t.Fatalf("error = %v, want a truncation refusal", err)
	}
}

func TestFetchItemsCeiling(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		return gqlReply{Data: itemsPage([]any{itemNode("I", "T")}, true, "c")}, true
	})
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "t", MaxCalls: 3})
	if err != nil {
		t.Fatal(err)
	}
	err = c.FetchItems(context.Background(), &ProjectView{ID: "PVT_x"})
	if err == nil || !strings.Contains(err.Error(), "ceiling") {
		t.Fatalf("error = %v, want a ceiling error", err)
	}
	if n := len(f.Requests()); n != 3 {
		t.Fatalf("server saw %d requests, want 3", n)
	}
}
