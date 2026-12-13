package projectsync

// Test helpers shared by the package's tests: a fake GraphQL server and small
// repository fixtures. Nothing here talks to a real GitHub endpoint.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// gqlRequest is one GraphQL POST body.
type gqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

// gqlReply is one canned reply: either a data value or a list of GraphQL
// errors.
type gqlReply struct {
	Data   any
	Errors []map[string]any
	Status int
	Raw    string // when set, sent verbatim instead of Data/Errors
}

// fakeServer is a scripted GraphQL endpoint. match returns the reply for a
// request, or false to fail the server (an unexpected request must be loud).
type fakeServer struct {
	t     *testing.T
	srv   *httptest.Server
	mu    sync.Mutex
	reqs  []gqlRequest
	auth  []string
	match func(r gqlRequest, n int) (gqlReply, bool)
}

func newFakeServer(t *testing.T, match func(r gqlRequest, n int) (gqlReply, bool)) *fakeServer {
	f := &fakeServer{t: t, match: match}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeServer) URL() string { return f.srv.URL }

func (f *fakeServer) Requests() []gqlRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]gqlRequest(nil), f.reqs...)
}

// AuthHeaders returns the Authorization header of every received request.
func (f *fakeServer) AuthHeaders() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.auth...)
}

func (f *fakeServer) handle(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read", http.StatusBadRequest)
		return
	}
	var req gqlRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	f.reqs = append(f.reqs, req)
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	n := len(f.reqs)
	f.mu.Unlock()
	rep, ok := f.match(req, n)
	if !ok {
		f.t.Errorf("unexpected GraphQL request #%d: %s", n, req.Query)
		http.Error(w, "unexpected request", http.StatusInternalServerError)
		return
	}
	if rep.Raw != "" {
		if rep.Status != 0 {
			w.WriteHeader(rep.Status)
		}
		io.WriteString(w, rep.Raw)
		return
	}
	if rep.Status != 0 {
		w.WriteHeader(rep.Status)
	}
	payload := map[string]any{}
	if rep.Data != nil {
		payload["data"] = rep.Data
	} else {
		payload["data"] = nil
	}
	if len(rep.Errors) > 0 {
		payload["errors"] = rep.Errors
	}
	json.NewEncoder(w).Encode(payload)
}

// writeTree writes files (slash paths -> content) below dir.
func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Ledger fixture: the shape of docs/sdd/progress.md the parser consumes.
const ledgerFixture = `# SDD ledger

Prose with a table-like line | that is not in the Tasks section | ignore me |

## Tasks
| Task | Status | Runs used | Notes |
|---|---|---|---|
| TASK-0001 | **complete** | 4 | done |
| TASK-0002 | **complete** | 4 | done |
| TASK-0003 | in progress | 1 | not done |

## Findings register
| TASK-9999 | **complete** | 1 | not a task row |
`

// Eval index fixture: two passing, one planned, one unknown status, and one
// entry with an unknown release.
const evalIndexFixture = `{
  "schema_version": 1,
  "entries": [
    {"task":"TASK-0001","path":"eval/repo/a","runner":"r","asserts":"a","release":"R0","status":"passing"},
    {"task":"TASK-0002","path":"eval/corpus/b","runner":"r","asserts":"a","release":"R0","status":"passing"},
    {"task":"TASK-0004","path":"eval/harness/c","runner":"r","asserts":"a","release":"R1","status":"planned"}
  ]
}
`

// repoFixture is a minimal repository root: plan documents, the ledger, task
// briefs (the source of task titles) and the eval index.
func repoFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"docs/plans/2026-01-01-plan-a.html":     "<html></html>",
		"docs/plans/2026-01-02-plan-b.md":       "# b\n",
		"docs/sdd/progress.md":                  ledgerFixture,
		"docs/sdd/TASK-0001/brief.md":           " TASK-0001 Repository skeleton: Go + Rust workspaces\n",
		"docs/sdd/TASK-0002/brief.md":           " TASK-0002 Fixture corpus layout\n",
		"docs/sdd/TASK-0003/brief.md":           "\n TASK-0003 Golden-file harness\n",
		"eval/index.json":                       evalIndexFixture,
	})
	return dir
}

func mustProjection(t *testing.T, root string) Projection {
	t.Helper()
	p, err := LoadProjection(root)
	if err != nil {
		t.Fatalf("LoadProjection: %v", err)
	}
	return p
}

// titles lists a projection's titles.
func titles(p Projection) []string {
	var out []string
	for _, it := range p.Items {
		out = append(out, it.Title)
	}
	return out
}

// viewFixture is a live board matching repoFixture partially. Titles carry the
// real board shape ("ID — text"): TASK-0001 is Done, TASK-0002 is Todo (drift),
// TASK-0003 carries a human value the tool must never overwrite, SUB-0001.1 is a
// subtask the tool owns but does not manage, and two foreign items exist.
func viewFixture() *ProjectView {
	return &ProjectView{
		ID:    "PVT_kw",
		Title: "Autonomous Security Platform — Planning",
		Fields: map[string]Field{
			"Status":  {ID: "F_status", Options: map[string]string{"Todo": "o_todo", "In progress": "o_prog", "Done": "o_done"}},
			"Release": {ID: "F_release", Options: map[string]string{"R0": "r0", "R1": "r1"}},
		},
		Items: []Node{
			{ID: "I_1", Title: "TASK-0001 — Repository skeleton: Go + Rust workspaces", Values: map[string]string{"Status": "Done"}},
			{ID: "I_2", Title: "TASK-0002 — Fixture corpus layout", Values: map[string]string{"Status": "Todo"}},
			{ID: "I_3", Title: "TASK-0003 — Golden-file harness", Values: map[string]string{"Status": "In progress"}},
			{ID: "I_s1", Title: "SUB-0001.1 — Go workspace layout", Values: map[string]string{"Status": "Done"}},
			{ID: "I_f1", Title: "Foreign item alpha", Values: map[string]string{"Status": "Todo"}},
			{ID: "I_f2", Title: "[P1] Foreign bracket item", Values: map[string]string{"Status": "In progress"}},
		},
	}
}

func findChange(sp *SyncPlan, title, field string) (Change, bool) {
	for _, c := range sp.Changes {
		if c.Title == title && c.Field == field {
			return c, true
		}
	}
	return Change{}, false
}

var _ = fmt.Sprintf
var _ = strings.Contains

// sourceOfPackage returns the concatenated non-test Go source of this package,
// for tests that pin what the code can and cannot contain.
func sourceOfPackage(t *testing.T) string {
	t.Helper()
	ents, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		data, err := os.ReadFile(n)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(data)
		b.WriteByte('\n')
	}
	return b.String()
}
