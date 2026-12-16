package projectsync

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args []string, d Deps) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := RunWith(context.Background(), args, &out, &errb, d)
	return code, out.String(), errb.String()
}

func noTokenDeps() Deps {
	return Deps{
		Getenv: func(string) string { return "" },
		GH:     func(context.Context) (string, error) { return "", context.DeadlineExceeded },
	}
}

func TestRunUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"nonsense"},
		{"plan", "extra"},
		{"plan", "-nope"},
		{"diff"},   // needs -owner and -project
		{"apply"},  // same
		{"verify"}, // same
		{"export"}, // needs -out
		{"plan", "-root", ""},
		// -out belongs to export only.
		{"diff", "-owner", "o", "-project", "6", "-out", "x"},
		{"verify", "-owner", "o", "-project", "6", "-out", "x"},
		{"apply", "-owner", "o", "-project", "6", "-out", "x"},
	} {
		code, _, errOut := runCLI(t, args, noTokenDeps())
		if code != 2 {
			t.Errorf("%q: exit = %d, want 2 (stderr %q)", args, code, errOut)
		}
	}
}

func TestRunPlanOffline(t *testing.T) {
	root := repoFixture(t)
	code, out, errOut := runCLI(t, []string{"plan", "-root", root}, noTokenDeps())
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, errOut)
	}
	for _, want := range []string{"TASK-0001", "TASK-0002", "TASK-0003", "PLAN 2026-01-02-plan-b", "EVAL TASK-0004 eval/harness/c"} {
		if !strings.Contains(out, want) {
			t.Errorf("plan output lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "8 items") {
		t.Errorf("plan output lacks the item count:\n%s", out)
	}
}

func TestRunPlanJSON(t *testing.T) {
	root := repoFixture(t)
	code, out, _ := runCLI(t, []string{"plan", "-root", root, "-json"}, noTokenDeps())
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "{") || !strings.Contains(out, `"items"`) {
		t.Errorf("plan -json output is not the JSON document:\n%s", out)
	}
}

func TestRunPlanFailsClosed(t *testing.T) {
	code, _, errOut := runCLI(t, []string{"plan", "-root", t.TempDir()}, noTokenDeps())
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(errOut, "progress.md") {
		t.Errorf("stderr = %q, want it to name the missing source", errOut)
	}
}

func TestRunExport(t *testing.T) {
	root := repoFixture(t)
	out := filepath.Join(t.TempDir(), "x")
	code, stdout, errOut := runCLI(t, []string{"export", "-root", root, "-out", out}, noTokenDeps())
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, errOut)
	}
	if !strings.Contains(stdout, "plan.json") {
		t.Errorf("stdout = %q, want the written path", stdout)
	}
	// Inside the repository: refused, exit 1.
	code, _, _ = runCLI(t, []string{"export", "-root", root, "-out", filepath.Join(root, "x")}, noTokenDeps())
	if code != 1 {
		t.Errorf("export into the repo: exit = %d, want 1", code)
	}
}

// TestRunOutFlagBelongsToExport: -out on diff, verify or apply is a usage error
// (exit 2), refused before any repository read or network call.
func TestRunOutFlagBelongsToExport(t *testing.T) {
	called := false
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		called = true
		return gqlReply{Data: map[string]any{}}, true
	})
	for _, cmd := range []string{"diff", "verify", "apply"} {
		code, _, _ := runCLI(t, []string{cmd, "-root", t.TempDir(), "-owner", "o", "-project", "6", "-endpoint", f.URL(), "-out", "x"}, boardDeps(f.URL()))
		if code != 2 {
			t.Errorf("%s -out: exit = %d, want 2", cmd, code)
		}
	}
	if called || len(f.Requests()) != 0 {
		t.Error("-out on a board command still reached the endpoint")
	}
}

func TestRunDiffNeedsToken(t *testing.T) {
	root := repoFixture(t)
	code, _, errOut := runCLI(t, []string{"diff", "-root", root, "-owner", "o", "-project", "6"}, noTokenDeps())
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(errOut, "token") {
		t.Errorf("stderr = %q, want a token error", errOut)
	}
}

// fakeBoard matches the requests diff/verify/apply make against viewFixture.
func fakeBoard(t *testing.T) func(r gqlRequest, n int) (gqlReply, bool) {
	projectDone := false
	return func(r gqlRequest, n int) (gqlReply, bool) {
		switch {
		case strings.Contains(r.Query, "fields("):
			projectDone = true
			return gqlReply{Data: projectPayload("Autonomous Security Platform — Planning", []any{
				singleSelect("F_status", "Status", "Todo", "o_todo", "In Progress", "o_prog", "Done", "o_done"),
				singleSelect("F_release", "Release", "R0", "r0", "R1", "r1"),
			})}, true
		case strings.Contains(r.Query, "items("):
			if !projectDone {
				t.Error("items queried before the project was fetched")
			}
			var nodes []any
			for _, it := range viewFixture().Items {
				node := itemNode(it.ID, it.Title)
				for k, v := range it.Values {
					node["fieldValues"] = map[string]any{"pageInfo": map[string]any{"hasNextPage": false}, "nodes": []any{singleValue(k, v)}}
				}
				nodes = append(nodes, node)
			}
			return gqlReply{Data: itemsPage(nodes, false, nil)}, true
		case strings.Contains(r.Query, "mutation"):
			// Echo the item the mutation targeted, as GitHub does.
			return gqlReply{Data: map[string]any{
				"addProjectV2DraftIssue":        map[string]any{"projectItem": map[string]any{"id": "I_new"}},
				"updateProjectV2ItemFieldValue": map[string]any{"projectV2Item": map[string]any{"id": r.Variables["itemId"]}},
			}}, true
		}
		return gqlReply{}, false
	}
}

func boardDeps(url string) Deps {
	return Deps{
		Getenv: func(k string) string {
			if k == "ASP_PROJECTSYNC_TOKEN" {
				return "tok-secret"
			}
			return ""
		},
		GH: func(context.Context) (string, error) { return "", context.DeadlineExceeded },
	}
}

func TestRunDiffVerifyApply(t *testing.T) {
	root := repoFixture(t)
	f := newFakeServer(t, fakeBoard(t))
	base := []string{"-root", root, "-owner", "o", "-project", "6", "-endpoint", f.URL()}

	code, out, errOut := runCLI(t, append([]string{"diff"}, base...), boardDeps(f.URL()))
	if code != 0 {
		t.Fatalf("diff exit = %d, stderr = %s", code, errOut)
	}
	for _, want := range []string{"UPDATE", "UNCHANGED", "UNMANAGED"} {
		if !strings.Contains(out, want) {
			t.Errorf("diff output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "CREATE") {
		t.Errorf("diff plans a create although every task exists and PLAN/EVAL items are never created:\n%s", out)
	}

	code, _, _ = runCLI(t, append([]string{"verify"}, base...), boardDeps(f.URL()))
	if code != 1 {
		t.Errorf("verify on a drifted board: exit = %d, want 1", code)
	}

	// apply without -apply prints the plan and mutates nothing.
	before := len(f.Requests())
	code, out, errOut = runCLI(t, append([]string{"apply"}, base...), boardDeps(f.URL()))
	if code != 0 {
		t.Fatalf("apply (dry run) exit = %d, stderr = %s", code, errOut)
	}
	if !strings.Contains(out, "dry run") || !strings.Contains(out, "UPDATE") {
		t.Errorf("apply dry run printed no plan:\n%s", out)
	}
	for _, r := range f.Requests()[before:] {
		if strings.Contains(r.Query, "mutation") {
			t.Errorf("dry run sent a mutation: %s", r.Query)
		}
	}
}

func TestRunApplyWithFlagApplies(t *testing.T) {
	root := repoFixture(t)
	f := newFakeServer(t, fakeBoard(t))
	args := []string{"apply", "-root", root, "-owner", "o", "-project", "6", "-endpoint", f.URL(), "-apply"}
	code, out, errOut := runCLI(t, args, boardDeps(f.URL()))
	if code != 0 {
		t.Fatalf("apply exit = %d, stderr = %s", code, errOut)
	}
	if !strings.Contains(out, "applied") {
		t.Errorf("apply printed no summary:\n%s", out)
	}
	// The fixture plans exactly two Status updates: TASK-0002 Todo->Done on I_2
	// and TASK-0003 In Progress->Todo on I_3. Each mutation must target its own
	// item with the option the plan chose.
	type target struct{ item, option string }
	var got []target
	for _, r := range f.Requests() {
		if strings.Contains(r.Query, "updateProjectV2ItemFieldValue") {
			item, _ := r.Variables["itemId"].(string)
			option, _ := r.Variables["optionId"].(string)
			got = append(got, target{item, option})
		}
	}
	want := []target{{"I_2", "o_done"}, {"I_3", "o_todo"}}
	if len(got) != len(want) {
		t.Fatalf("mutations = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("mutation %d = %v, want %v", i, got[i], want[i])
		}
	}
}

// TestRunApplyReportsChanges: the CLI output lists each applied change and says
// when a created item did not get all its fields.
func TestRunApplyReportsChanges(t *testing.T) {
	root := repoFixture(t)
	sent := 0
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		switch {
		case strings.Contains(r.Query, "fields("):
			return gqlReply{Data: projectPayload("Planning", []any{
				singleSelect("F_status", "Status", "Todo", "o_todo", "In Progress", "o_prog", "Done", "o_done"),
				singleSelect("F_release", "Release", "R0", "r0", "R1", "r1"),
			})}, true
		case strings.Contains(r.Query, "items("):
			var nodes []any
			for _, it := range viewFixture().Items {
				if it.ID == "I_3" {
					continue // TASK-0003 is missing: apply must create it
				}
				node := itemNode(it.ID, it.Title)
				for k, v := range it.Values {
					node["fieldValues"] = map[string]any{"pageInfo": map[string]any{"hasNextPage": false}, "nodes": []any{singleValue(k, v)}}
				}
				nodes = append(nodes, node)
			}
			return gqlReply{Data: itemsPage(nodes, false, nil)}, true
		case strings.Contains(r.Query, "addProjectV2DraftIssue"):
			title, _ := r.Variables["title"].(string)
			return gqlReply{Data: map[string]any{"addProjectV2DraftIssue": map[string]any{
				"projectItem": map[string]any{"id": "I_new_" + title},
			}}}, true
		case strings.Contains(r.Query, "updateProjectV2ItemFieldValue"):
			sent++
			if sent == 2 {
				// Fail on the second mutation: the create succeeded, its Status did not.
				return gqlReply{Errors: []map[string]any{{"message": "server said no"}}}, true
			}
			return gqlReply{Data: map[string]any{"updateProjectV2ItemFieldValue": map[string]any{
				"projectV2Item": map[string]any{"id": r.Variables["itemId"]},
			}}}, true
		}
		return gqlReply{}, false
	})
	args := []string{"apply", "-root", root, "-owner", "o", "-project", "6", "-endpoint", f.URL(), "-apply"}
	code, out, errOut := runCLI(t, args, boardDeps(f.URL()))
	if code != 1 {
		t.Fatalf("exit = %d, want 1 after a mid-apply failure (stderr %s)", code, errOut)
	}
	for _, want := range []string{"TASK-0002", "Status", `"Todo" -> "Done"`, "TASK-0003", "INCOMPLETE"} {
		if !strings.Contains(out, want) {
			t.Errorf("apply report lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "body") {
		t.Errorf("apply report mentions an item body:\n%s", out)
	}
}

func TestRunVerifyCleanBoard(t *testing.T) {
	root := repoFixture(t)
	p := mustProjection(t, root)
	v := viewFixture()
	// Build a board that already matches the projection exactly.
	v.Items = nil
	for _, it := range p.Items {
		v.Items = append(v.Items, Node{ID: "I_" + it.Title, Title: it.Title, Values: it.Fields})
	}
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		switch {
		case strings.Contains(r.Query, "fields("):
			return gqlReply{Data: projectPayload("P", []any{
				singleSelect("F_status", "Status", "Todo", "o_todo", "In Progress", "o_prog", "Done", "o_done"),
				singleSelect("F_release", "Release", "R0", "r0", "R1", "r1"),
			})}, true
		case strings.Contains(r.Query, "items("):
			var nodes []any
			for _, it := range v.Items {
				node := itemNode(it.ID, it.Title)
				var vals []any
				for k, val := range it.Values {
					vals = append(vals, singleValue(k, val))
				}
				node["fieldValues"] = map[string]any{"pageInfo": map[string]any{"hasNextPage": false}, "nodes": vals}
				nodes = append(nodes, node)
			}
			return gqlReply{Data: itemsPage(nodes, false, nil)}, true
		}
		return gqlReply{}, false
	})
	code, out, errOut := runCLI(t, []string{"verify", "-root", root, "-owner", "o", "-project", "6", "-endpoint", f.URL()}, boardDeps(f.URL()))
	if code != 0 {
		t.Fatalf("verify exit = %d, stderr = %s stdout = %s", code, errOut, out)
	}
}

// untitledRoot is a repository with one live-able task and two tasks the board
// lacks, registered by their directories alone, so they have no title.
func untitledRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/sdd/progress.md":         "## Tasks\n| Task | Status |\n|---|---|\n| TASK-0002 | complete |\n| TASK-0113 | open |\n",
		"docs/sdd/TASK-0002/brief.md":  " TASK-0002 Fixture corpus layout\n",
		"docs/sdd/TASK-0113/report.md": "x\n",
		"docs/sdd/TASK-0114/report.md": "x\n",
		"eval/index.json":              `{"schema_version":1,"entries":[]}`,
	})
	return dir
}

// TestRunVerifyFailsOnUntitledTask: verify keeps planning, prints the untitled
// line, and still exits non-zero while such a task is missing on the board.
func TestRunVerifyFailsOnUntitledTask(t *testing.T) {
	root := untitledRoot(t)
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		switch {
		case strings.Contains(r.Query, "fields("):
			return gqlReply{Data: projectPayload("P", []any{
				singleSelect("F_status", "Status", "Todo", "o_todo", "Done", "o_done"),
			})}, true
		case strings.Contains(r.Query, "items("):
			nodes := []any{itemNode("I_2", "TASK-0002 — Fixture corpus layout", singleValue("Status", "Done"))}
			return gqlReply{Data: itemsPage(nodes, false, nil)}, true
		}
		return gqlReply{}, false
	})
	code, out, _ := runCLI(t, []string{"verify", "-root", root, "-owner", "o", "-project", "6", "-endpoint", f.URL()}, boardDeps(f.URL()))
	if code != 1 {
		t.Fatalf("verify exit = %d, want 1 while an untitled task is missing on the board", code)
	}
	for _, want := range []string{
		"UNTITLED TASK-0113: missing on the board, not created",
		"UNTITLED TASK-0114: missing on the board, not created",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("verify output lacks %q:\n%s", want, out)
		}
	}
}

// TestRunApplyRepeatsUntitledLine: apply applies the other changes and repeats
// the untitled line, without creating anything for the untitled tasks.
func TestRunApplyRepeatsUntitledLine(t *testing.T) {
	root := untitledRoot(t)
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		switch {
		case strings.Contains(r.Query, "fields("):
			return gqlReply{Data: projectPayload("P", []any{
				singleSelect("F_status", "Status", "Todo", "o_todo", "Done", "o_done"),
			})}, true
		case strings.Contains(r.Query, "items("):
			nodes := []any{itemNode("I_2", "TASK-0002 — Fixture corpus layout", singleValue("Status", "Todo"))}
			return gqlReply{Data: itemsPage(nodes, false, nil)}, true
		case strings.Contains(r.Query, "updateProjectV2ItemFieldValue"):
			return gqlReply{Data: map[string]any{"updateProjectV2ItemFieldValue": map[string]any{
				"projectV2Item": map[string]any{"id": r.Variables["itemId"]},
			}}}, true
		}
		return gqlReply{}, false
	})
	args := []string{"apply", "-root", root, "-owner", "o", "-project", "6", "-endpoint", f.URL(), "-apply"}
	code, out, errOut := runCLI(t, args, boardDeps(f.URL()))
	if code != 0 {
		t.Fatalf("apply exit = %d, stderr = %s", code, errOut)
	}
	for _, want := range []string{
		"UNTITLED TASK-0113: missing on the board, not created",
		"UNTITLED TASK-0114: missing on the board, not created",
		"APPLIED   TASK-0002",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("apply output lacks %q:\n%s", want, out)
		}
	}
	for _, r := range f.Requests() {
		if strings.Contains(r.Query, "addProjectV2DraftIssue") {
			t.Errorf("apply created an item: %v", r.Variables)
		}
	}
}

func TestRunNeverPrintsToken(t *testing.T) {
	root := repoFixture(t)
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		return gqlReply{Errors: []map[string]any{{"message": "auth failed: tok-secret"}}}, true
	})
	code, out, errOut := runCLI(t, []string{"diff", "-root", root, "-owner", "o", "-project", "6", "-endpoint", f.URL()}, boardDeps(f.URL()))
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	for _, s := range []string{out, errOut} {
		if strings.Contains(s, "tok-secret") {
			t.Fatalf("output leaks the token: %q", s)
		}
	}
}

func TestRunDiffMaxCalls(t *testing.T) {
	root := repoFixture(t)
	f := newFakeServer(t, fakeBoard(t))
	code, _, errOut := runCLI(t, []string{"diff", "-root", root, "-owner", "o", "-project", "6", "-endpoint", f.URL(), "-max-calls", "1"}, boardDeps(f.URL()))
	if code != 1 {
		t.Fatalf("exit = %d, want 1 with a ceiling of 1 call", code)
	}
	if !strings.Contains(errOut, "ceiling") {
		t.Errorf("stderr = %q, want a ceiling error", errOut)
	}
}
