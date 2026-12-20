package modelcheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Embedded fixtures for TestTemplateConformance (TASK-0097). A complete
// brief, report and review; every negative fixture is a single edit of one
// of them (replaceOnce / dropLine assert the target occurs exactly once).

const briefComplete = `# Implementer brief — TASK-9999

## Task card (verbatim)
TASK-9999 — Example task. Acceptance: the example is refused when it lacks a spec excerpt.

## Spec excerpt
Source: docs/plans/example.html §4
> Acceptance: the example is refused when it lacks a spec excerpt.

## Anchor
Feature class: INTERNAL
Fixture anchor: eval/model/example

## Eval
Eval id: eval/model/example
Eval path: go test ./internal/modelcheck -run TestExample

## Independently stated RED reason
The stub accepts a brief missing its spec excerpt.

## Domain-model check
The task touches no glossary term, invariant or context boundary.

## Library skills
Pack: skills/aep/lib/test-driven-development/SKILL.md (RED/GREEN discipline).

## Run budget
Run 1 of at most 4.
`

// A non-INTERNAL feature: the story anchor is mandatory.
func briefStory() string {
	b := replaceOnceNoT(briefComplete, "Feature class: INTERNAL\nFixture anchor: eval/model/example", "Feature class: USER-FACING\nStory: US-2.1")
	return b
}

func replaceOnceNoT(s, old, new string) string { return strings.Replace(s, old, new, 1) }

const reportComplete = `# TASK-9999 report

## Domain-model check
The task touches no glossary term, invariant or context boundary.

## RED record
Command: go test ./internal/modelcheck -run TestExample
` + "```" + `
--- FAIL: TestExample (0.00s)
    example_test.go:10: accepted a brief missing its spec excerpt
FAIL
` + "```" + `
Reason-match verdict: MATCH — the stub accepted the brief; not a compile error.

## GREEN record
GREEN command: go test -count=1 ./internal/modelcheck
Full-suite command: bash scripts/eval/bootstrap.sh
Full-suite result: 75 passed, 1 failed (pre-existing, uid 0)
` + "```" + `
ok  	example/internal/modelcheck	0.2s
` + "```" + `

## Commits
RED commit: @RED@
GREEN commits: @GREEN@
- @RED@ test(modelcheck): failing eval
- @GREEN@ feat(modelcheck): validators

## Not verified
- The validators check presence and form, not truth.
`

const reviewComplete = `# Review 1 of TASK-9999

## Identity
Reviewer: reviewer-b
Reviewer model family: Sonnet 5.5
Implementer: implementer-a

## Verdicts
Spec-compliance verdict: APPROVE
Code-quality verdict: APPROVE WITH CORRECTIONS

## Domain-model check
Result: no glossary term, invariant or context boundary touched; confirmed.

## Findings
- Minor: example naming nit.

## Not verified
- Behaviour on a case-insensitive filesystem.
`

// section replaces the body of "## <heading>" (heading may be a prefix of
// the full heading line) with body.
func setBody(t *testing.T, doc, heading, body string) string {
	t.Helper()
	marker := "\n## " + heading
	if strings.Count(doc, marker) != 1 {
		t.Fatalf("heading %q occurs %d times, want 1", heading, strings.Count(doc, marker))
	}
	i := strings.Index(doc, marker) + 1
	nl := strings.Index(doc[i:], "\n")
	start := i + nl + 1
	end := len(doc)
	if j := strings.Index(doc[start:], "\n## "); j >= 0 {
		end = start + j + 1
	}
	return doc[:start] + body + "\n" + doc[end:]
}

// dropSection removes "## <heading>" and its body.
func dropSection(t *testing.T, doc, heading string) string {
	t.Helper()
	marker := "\n## " + heading
	if strings.Count(doc, marker) != 1 {
		t.Fatalf("heading %q occurs %d times, want 1", heading, strings.Count(doc, marker))
	}
	i := strings.Index(doc, marker) + 1
	end := len(doc)
	if j := strings.Index(doc[i+3:], "\n## "); j >= 0 {
		end = i + 3 + j + 1
	}
	return doc[:i] + doc[end:]
}

// placeholders are the forms a mandatory field must refuse.
var placeholders = []string{"", "TODO", "todo", "TBD", "<...>", "<paste the card>", "...", "…", "N/A", "n/a"}

// testRepo is a temporary git repository built by the test (never the real
// history): base -> red -> green on main, plus an unrelated root commit.
type testRepo struct {
	Dir                                      string
	Base, Red, Green, Unrelated, Later, Side string
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "commit.gpgsign=false", "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newTestRepo(t *testing.T) testRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("git not installed: the eval of record requires git")
	}
	dir := t.TempDir()
	r := testRepo{Dir: dir}
	gitIn(t, dir, "init", "-q", "-b", "main")
	commit := func(name string) string {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
		gitIn(t, dir, "add", name)
		gitIn(t, dir, "commit", "-q", "-m", name)
		return gitIn(t, dir, "rev-parse", "HEAD")
	}
	r.Base = commit("base")
	r.Red = commit("red")
	r.Green = commit("green")
	r.Later = commit("later")
	gitIn(t, dir, "checkout", "-q", "-b", "side", r.Red)
	r.Side = commit("side")
	gitIn(t, dir, "checkout", "-q", "main")
	gitIn(t, dir, "checkout", "-q", "--orphan", "other")
	r.Unrelated = commit("unrelated")
	gitIn(t, dir, "checkout", "-q", "main")
	return r
}

// report fills the @RED@ and @GREEN@ markers of reportComplete.
func (r testRepo) report(red, green string) string {
	s := strings.ReplaceAll(reportComplete, "@RED@", red)
	return strings.ReplaceAll(s, "@GREEN@", green)
}

func (r testRepo) goodReport() string { return r.report(r.Red[:12], r.Green[:12]) }
