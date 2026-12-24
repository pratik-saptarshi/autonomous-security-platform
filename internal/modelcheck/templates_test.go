package modelcheck

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TASK-0097 eval of record: go test ./internal/modelcheck -run TestTemplateConformance
// Every test name starts with TestTemplateConformance.

func hasFinding(fs []string, sub string) bool {
	for _, f := range fs {
		if strings.Contains(f, sub) {
			return true
		}
	}
	return false
}

func wantRefused(t *testing.T, fs []string, sub string) {
	t.Helper()
	if len(fs) == 0 {
		t.Fatalf("accepted a document that must be refused (want a finding containing %q)", sub)
	}
	if !hasFinding(fs, sub) {
		t.Fatalf("refused, but not for %q: %v", sub, fs)
	}
}

func wantClean(t *testing.T, fs []string) {
	t.Helper()
	if len(fs) != 0 {
		t.Fatalf("complete fixture refused: %v", fs)
	}
}

// ---- briefs -------------------------------------------------------------

func TestTemplateConformance(t *testing.T) {
	// The eval of record's anchor case: a brief missing its spec excerpt is
	// refused, the complete brief is accepted.
	wantClean(t, CheckBrief([]byte(briefComplete)))
	wantRefused(t, CheckBrief([]byte(dropSection(t, briefComplete, "Spec excerpt"))), "Spec excerpt")
	// ...and the generator refuses to write one.
	_, refusals := GenerateBrief(genTemplate, BriefParams{Task: "TASK-9999", SpecSource: "plan §4", Internal: true, FixtureAnchor: "eval/x"})
	wantRefused(t, refusals, "spec excerpt")
}

func TestTemplateConformanceBriefSections(t *testing.T) {
	wantClean(t, CheckBrief([]byte(briefStory())))
	for _, h := range []string{"Task card", "Spec excerpt", "Anchor", "Eval", "Independently stated RED reason", "Domain-model check", "Library skills", "Run budget"} {
		t.Run("missing "+h, func(t *testing.T) {
			wantRefused(t, CheckBrief([]byte(dropSection(t, briefComplete, h))), h)
		})
		for _, p := range placeholders {
			t.Run("placeholder "+h+" "+p, func(t *testing.T) {
				wantRefused(t, CheckBrief([]byte(setBody(t, briefComplete, h, p))), h)
			})
		}
	}
}

func TestTemplateConformanceBriefKeys(t *testing.T) {
	keys := []struct{ line, key string }{
		{"Source: docs/plans/example.html §4", "Source:"},
		{"Fixture anchor: eval/model/example", "Fixture anchor:"},
		{"Feature class: INTERNAL", "Feature class:"},
		{"Eval id: eval/model/example", "Eval id:"},
		{"Eval path: go test ./internal/modelcheck -run TestExample", "Eval path:"},
	}
	for _, k := range keys {
		t.Run("drop "+k.key, func(t *testing.T) {
			wantRefused(t, CheckBrief([]byte(dropLine(t, briefComplete, k.line[:len(k.key)+1]))), k.key)
		})
		for _, p := range placeholders {
			t.Run("placeholder "+k.key+" "+p, func(t *testing.T) {
				wantRefused(t, CheckBrief([]byte(replaceOnce(t, briefComplete, k.line, k.key+" "+p))), k.key)
			})
		}
	}
	t.Run("spec excerpt with a source and no text", func(t *testing.T) {
		wantRefused(t, CheckBrief([]byte(replaceOnce(t, briefComplete, "> Acceptance: the example is refused when it lacks a spec excerpt.\n\n## Anchor", "\n## Anchor"))), "Spec excerpt")
	})
	t.Run("angle placeholder inside a line", func(t *testing.T) {
		wantRefused(t, CheckBrief([]byte(replaceOnce(t, briefComplete, "Run 1 of at most 4.", "Run <n> of at most 4."))), "Run budget")
	})
	t.Run("N/A with a reason is content", func(t *testing.T) {
		wantClean(t, CheckBrief([]byte(replaceOnce(t, briefComplete, "Run 1 of at most 4.", "N/A: the owner set no cap for this task."))))
	})
	t.Run("html comment guidance is not content", func(t *testing.T) {
		wantRefused(t, CheckBrief([]byte(setBody(t, briefComplete, "Run budget", "<!-- fill this in -->"))), "Run budget")
	})
}

func TestTemplateConformanceBriefAnchor(t *testing.T) {
	t.Run("INTERNAL feature with a fixture anchor passes", func(t *testing.T) {
		wantClean(t, CheckBrief([]byte(briefComplete)))
	})
	t.Run("non-INTERNAL feature with only a fixture anchor is refused", func(t *testing.T) {
		b := replaceOnce(t, briefComplete, "Feature class: INTERNAL", "Feature class: USER-FACING")
		wantRefused(t, CheckBrief([]byte(b)), "story")
	})
	t.Run("non-INTERNAL feature with a story passes", func(t *testing.T) {
		wantClean(t, CheckBrief([]byte(briefStory())))
	})
	t.Run("story anchor without a feature class is refused", func(t *testing.T) {
		b := dropLine(t, briefStory(), "Feature class:")
		wantRefused(t, CheckBrief([]byte(b)), "Feature class:")
	})
	t.Run("malformed story id", func(t *testing.T) {
		for _, bad := range []string{"US-2", "us-2.1x", "STORY-2.1", "2.1", "US-2.1.4"} {
			wantRefused(t, CheckBrief([]byte(replaceOnce(t, briefStory(), "Story: US-2.1", "Story: "+bad))), "Story")
		}
	})
	t.Run("INTERNAL feature with neither anchor", func(t *testing.T) {
		wantRefused(t, CheckBrief([]byte(dropLine(t, briefComplete, "Fixture anchor:"))), "anchor")
	})
	t.Run("INTERNAL with a story and no fixture anchor passes", func(t *testing.T) {
		b := replaceOnce(t, briefComplete, "Fixture anchor: eval/model/example", "Story: US-1.1")
		wantClean(t, CheckBrief([]byte(b)))
	})
}

// ---- generator -----------------------------------------------------------

const genTemplate = `# Implementer brief — {{TASK}}

## Task card
{{CARD}}

## Spec excerpt
Source: {{SPEC_SOURCE}}
{{SPEC_EXCERPT}}

## Anchor
{{ANCHOR}}

## Eval
Eval id: {{EVAL_ID}}
Eval path: {{EVAL_PATH}}

## Independently stated RED reason
{{RED_REASON}}

## Domain-model check
{{DOMAIN_CHECK}}

## Library skills
{{SKILLS}}

## Run budget
{{BUDGET}}
`

func fullParams() BriefParams {
	return BriefParams{
		Task: "TASK-9999", Card: "TASK-9999 — Example.", SpecExcerpt: "> Acceptance: it works.", SpecSource: "docs/plans/example.html §4",
		Internal: true, FixtureAnchor: "eval/model/example", EvalID: "eval/model/example", EvalPath: "go test ./x -run TestExample",
		RedReason: "The stub accepts a brief missing its spec excerpt.", DomainCheck: "Touches no glossary term.",
		Skills: "Pack: tdd.", Budget: "Run 1 of 4.",
	}
}

func TestTemplateConformanceGenerator(t *testing.T) {
	out, refusals := GenerateBrief(genTemplate, fullParams())
	wantClean(t, refusals)
	wantClean(t, CheckBrief([]byte(out)))
	if !strings.Contains(out, "Fixture anchor: eval/model/example") || !strings.Contains(out, "Feature class: INTERNAL") {
		t.Fatalf("anchor not rendered:\n%s", out)
	}

	cases := []struct {
		name   string
		mut    func(*BriefParams)
		refuse string
	}{
		{"no spec excerpt", func(p *BriefParams) { p.SpecExcerpt = "" }, "spec excerpt"},
		{"placeholder spec excerpt", func(p *BriefParams) { p.SpecExcerpt = "TBD" }, "spec excerpt"},
		{"no spec source", func(p *BriefParams) { p.SpecSource = "" }, "spec source"},
		{"no anchor at all", func(p *BriefParams) { p.Internal = false; p.FixtureAnchor = "" }, "anchor"},
		{"fixture anchor without INTERNAL", func(p *BriefParams) { p.Internal = false }, "anchor"},
		{"INTERNAL without a fixture anchor", func(p *BriefParams) { p.FixtureAnchor = "" }, "anchor"},
		{"malformed story", func(p *BriefParams) { p.Internal = false; p.FixtureAnchor = ""; p.Story = "US-x" }, "story"},
		{"bad task id", func(p *BriefParams) { p.Task = "task-9" }, "task id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := fullParams()
			c.mut(&p)
			_, refusals := GenerateBrief(genTemplate, p)
			wantRefused(t, refusals, c.refuse)
		})
	}

	t.Run("a story brief is generated for a non-INTERNAL feature", func(t *testing.T) {
		p := fullParams()
		p.Internal, p.FixtureAnchor, p.Story = false, "", "US-3.2"
		out, refusals := GenerateBrief(genTemplate, p)
		wantClean(t, refusals)
		wantClean(t, CheckBrief([]byte(out)))
	})

	t.Run("optional fields left out leave the brief non-conforming, never silently complete", func(t *testing.T) {
		p := fullParams()
		p.RedReason, p.Budget = "", ""
		out, refusals := GenerateBrief(genTemplate, p)
		wantClean(t, refusals)
		fs := CheckBrief([]byte(out))
		wantRefused(t, fs, "RED reason")
		wantRefused(t, fs, "Run budget")
	})
}

// ---- reports -------------------------------------------------------------

func mustReport(t *testing.T, src string, g Git) []string {
	t.Helper()
	fs, err := CheckReport([]byte(src), g)
	if err != nil {
		t.Fatalf("CheckReport execution error: %v", err)
	}
	return fs
}

func TestTemplateConformanceReports(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}
	good := r.goodReport()
	wantClean(t, mustReport(t, good, g))

	for _, h := range []string{"Domain-model check", "RED record", "GREEN record", "Commits", "Not verified"} {
		t.Run("missing "+h, func(t *testing.T) {
			wantRefused(t, mustReport(t, dropSection(t, good, h), g), h)
		})
		for _, p := range placeholders {
			t.Run("placeholder "+h+" "+p, func(t *testing.T) {
				wantRefused(t, mustReport(t, setBody(t, good, h, p), g), h)
			})
		}
	}

	keys := []struct{ line, key string }{
		{"Command: go test ./internal/modelcheck -run TestExample", "Command:"},
		{"Reason-match verdict: MATCH — the stub accepted the brief; not a compile error.", "Reason-match verdict:"},
		{"GREEN command: go test -count=1 ./internal/modelcheck", "GREEN command:"},
		{"Full-suite command: bash scripts/eval/bootstrap.sh", "Full-suite command:"},
		{"Full-suite result: 75 passed, 1 failed (pre-existing, uid 0)", "Full-suite result:"},
		{"RED commit: " + r.Red[:12], "RED commit:"},
		{"GREEN commits: " + r.Green[:12], "GREEN commits:"},
	}
	for _, k := range keys {
		t.Run("drop "+k.key, func(t *testing.T) {
			wantRefused(t, mustReport(t, dropLine(t, good, k.key), g), k.key)
		})
		for _, p := range placeholders {
			t.Run("placeholder "+k.key+" "+p, func(t *testing.T) {
				wantRefused(t, mustReport(t, replaceOnce(t, good, k.line, k.key+" "+p), g), k.key)
			})
		}
	}

	t.Run("failing-run record without its output block", func(t *testing.T) {
		wantRefused(t, mustReport(t, replaceOnce(t, good, "--- FAIL: TestExample (0.00s)\n    example_test.go:10: accepted a brief missing its spec excerpt\nFAIL\n", "\n"), g), "RED record")
	})
	t.Run("GREEN record without its output block", func(t *testing.T) {
		wantRefused(t, mustReport(t, replaceOnce(t, good, "ok  \texample/internal/modelcheck\t0.2s\n", "\n"), g), "GREEN record")
	})
	t.Run("reason-match verdict MISMATCH is refused", func(t *testing.T) {
		wantRefused(t, mustReport(t, replaceOnce(t, good, "MATCH — the stub", "MISMATCH — the stub"), g), "MISMATCH")
	})
	t.Run("reason-match verdict that is neither", func(t *testing.T) {
		wantRefused(t, mustReport(t, replaceOnce(t, good, "MATCH — the stub", "Probably fine, the stub"), g), "Reason-match verdict:")
	})
	t.Run("report with the failing-run record but no RED hash", func(t *testing.T) {
		wantRefused(t, mustReport(t, dropLine(t, good, "RED commit:"), g), "RED commit:")
	})
	t.Run("hash that is not hex", func(t *testing.T) {
		wantRefused(t, mustReport(t, r.report("not-a-hash", r.Green[:12]), g), "RED commit")
	})
	t.Run("unknown RED hash", func(t *testing.T) {
		wantRefused(t, mustReport(t, r.report("deadbeefdeadbeef", r.Green[:12]), g), "unknown")
	})
	t.Run("unknown GREEN hash", func(t *testing.T) {
		wantRefused(t, mustReport(t, r.report(r.Red[:12], "deadbeefdeadbeef"), g), "unknown")
	})
	t.Run("one unknown among several GREEN hashes", func(t *testing.T) {
		wantRefused(t, mustReport(t, r.report(r.Red[:12], r.Green[:12]+", deadbeefdeadbeef"), g), "unknown")
	})
	t.Run("several GREEN hashes, all descendants of RED", func(t *testing.T) {
		wantClean(t, mustReport(t, r.report(r.Red[:12], r.Green[:12]+", "+r.Later[:12]), g))
	})
	t.Run("RED is not an ancestor of GREEN (unrelated history)", func(t *testing.T) {
		wantRefused(t, mustReport(t, r.report(r.Unrelated[:12], r.Green[:12]), g), "ancestor")
	})
	t.Run("RED after GREEN", func(t *testing.T) {
		wantRefused(t, mustReport(t, r.report(r.Green[:12], r.Red[:12]), g), "ancestor")
	})
	t.Run("RED equals GREEN", func(t *testing.T) {
		wantRefused(t, mustReport(t, r.report(r.Red[:12], r.Red[:12]), g), "ancestor")
	})
	t.Run("RED is an ancestor of one GREEN but not another", func(t *testing.T) {
		wantRefused(t, mustReport(t, r.report(r.Red[:12], r.Green[:12]+", "+r.Unrelated[:12]), g), "ancestor")
	})
	t.Run("full-length hashes work", func(t *testing.T) {
		wantClean(t, mustReport(t, r.report(r.Red, r.Green), g))
	})
}

func TestTemplateConformanceReportGitFailures(t *testing.T) {
	r := newTestRepo(t)
	good := r.goodReport()
	t.Run("git unavailable fails closed with an execution error", func(t *testing.T) {
		fs, err := CheckReport([]byte(good), Git{Dir: r.Dir, Bin: "git-does-not-exist-0097"})
		if err == nil {
			t.Fatalf("accepted with git unavailable (findings %v)", fs)
		}
		if !strings.Contains(err.Error(), "git") {
			t.Fatalf("error does not name git: %v", err)
		}
	})
	t.Run("not a repository", func(t *testing.T) {
		if fs, err := CheckReport([]byte(good), Git{Dir: t.TempDir()}); err == nil {
			t.Fatalf("accepted outside a repository (findings %v)", fs)
		}
	})
	t.Run("shallow repository", func(t *testing.T) {
		shallow := filepath.Join(t.TempDir(), "s")
		gitIn(t, r.Dir, "clone", "-q", "--depth", "1", "file://"+r.Dir, shallow)
		fs, err := CheckReport([]byte(good), Git{Dir: shallow})
		if err == nil || !strings.Contains(err.Error(), "shallow") {
			t.Fatalf("want a shallow-repository error, got %v (findings %v)", err, fs)
		}
	})
}

// ---- reviews -------------------------------------------------------------

func TestTemplateConformanceReviews(t *testing.T) {
	wantClean(t, CheckReview([]byte(reviewComplete)))

	for _, h := range []string{"Identity", "Verdicts", "Domain-model check", "Findings", "Not verified"} {
		t.Run("missing "+h, func(t *testing.T) {
			wantRefused(t, CheckReview([]byte(dropSection(t, reviewComplete, h))), h)
		})
		for _, p := range placeholders {
			t.Run("placeholder "+h+" "+p, func(t *testing.T) {
				wantRefused(t, CheckReview([]byte(setBody(t, reviewComplete, h, p))), h)
			})
		}
	}
	keys := []struct{ line, key string }{
		{"Reviewer: reviewer-b", "Reviewer:"},
		{"Reviewer model family: Sonnet 5.5", "Reviewer model family:"},
		{"Implementer: implementer-a", "Implementer:"},
		{"Spec-compliance verdict: APPROVE", "Spec-compliance verdict:"},
		{"Code-quality verdict: APPROVE WITH CORRECTIONS", "Code-quality verdict:"},
	}
	for _, k := range keys {
		t.Run("drop "+k.key, func(t *testing.T) {
			wantRefused(t, CheckReview([]byte(dropLine(t, reviewComplete, k.key))), k.key)
		})
		for _, p := range placeholders {
			t.Run("placeholder "+k.key+" "+p, func(t *testing.T) {
				wantRefused(t, CheckReview([]byte(replaceOnce(t, reviewComplete, k.line, k.key+" "+p))), k.key)
			})
		}
	}

	t.Run("merged verdict", func(t *testing.T) {
		b := dropLine(t, reviewComplete, "Code-quality verdict:")
		b = replaceOnce(t, b, "Spec-compliance verdict: APPROVE", "Verdict: APPROVE — looks good")
		fs := CheckReview([]byte(b))
		wantRefused(t, fs, "Spec-compliance verdict:")
		wantRefused(t, fs, "Code-quality verdict:")
		wantRefused(t, fs, "merged")
	})
	t.Run("only the spec verdict", func(t *testing.T) {
		wantRefused(t, CheckReview([]byte(dropLine(t, reviewComplete, "Code-quality verdict:"))), "Code-quality verdict:")
	})
	t.Run("only the quality verdict", func(t *testing.T) {
		wantRefused(t, CheckReview([]byte(dropLine(t, reviewComplete, "Spec-compliance verdict:"))), "Spec-compliance verdict:")
	})
	t.Run("verdict outside the three allowed", func(t *testing.T) {
		for _, bad := range []string{"LGTM", "approve-ish", "APPROVED", "PASS", "APPROVE, looks good", "REJECTED"} {
			wantRefused(t, CheckReview([]byte(replaceOnce(t, reviewComplete, "Spec-compliance verdict: APPROVE", "Spec-compliance verdict: "+bad))), "Spec-compliance verdict:")
		}
	})
	t.Run("each allowed verdict is accepted, case-insensitively", func(t *testing.T) {
		for _, v := range []string{"APPROVE", "approve with corrections", "Reject"} {
			wantClean(t, CheckReview([]byte(replaceOnce(t, reviewComplete, "Spec-compliance verdict: APPROVE", "Spec-compliance verdict: "+v))))
		}
	})
	t.Run("quality verdict before spec verdict", func(t *testing.T) {
		b := strings.Replace(reviewComplete, "Spec-compliance verdict: APPROVE\nCode-quality verdict: APPROVE WITH CORRECTIONS", "Code-quality verdict: APPROVE WITH CORRECTIONS\nSpec-compliance verdict: APPROVE", 1)
		if b == reviewComplete {
			t.Fatal("vacuous mutation")
		}
		wantRefused(t, CheckReview([]byte(b)), "before")
	})
	t.Run("reviewer equals implementer", func(t *testing.T) {
		wantRefused(t, CheckReview([]byte(replaceOnce(t, reviewComplete, "Reviewer: reviewer-b", "Reviewer: implementer-a"))), "differ")
	})
	t.Run("reviewer equals implementer, case and spacing", func(t *testing.T) {
		wantRefused(t, CheckReview([]byte(replaceOnce(t, reviewComplete, "Reviewer: reviewer-b", "Reviewer:   IMPLEMENTER-A "))), "differ")
	})
	t.Run("review without the domain-model-check result", func(t *testing.T) {
		wantRefused(t, CheckReview([]byte(dropSection(t, reviewComplete, "Domain-model check"))), "Domain-model check")
	})
	t.Run("findings without a severity", func(t *testing.T) {
		wantRefused(t, CheckReview([]byte(replaceOnce(t, reviewComplete, "- Minor: example naming nit.", "- example naming nit."))), "severity")
	})
	t.Run("no findings stated explicitly", func(t *testing.T) {
		wantClean(t, CheckReview([]byte(replaceOnce(t, reviewComplete, "- Minor: example naming nit.", "None. Checked X, Y and Z."))))
	})
}

// ---- completion helper --------------------------------------------------

func writeArtifacts(t *testing.T, root, task string, files map[string]string) {
	t.Helper()
	d := filepath.Join(root, "docs", "sdd", task)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	for n, c := range files {
		if err := os.WriteFile(filepath.Join(d, n), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTemplateConformanceCompletion(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}
	all := func() map[string]string {
		return map[string]string{"brief.md": briefComplete, "report.md": r.goodReport(), "review-1.md": reviewComplete}
	}
	run := func(t *testing.T, files map[string]string, base, head string) (string, []string, error) {
		root := t.TempDir()
		writeArtifacts(t, root, "TASK-9999", files)
		return CompleteTask(root, "TASK-9999", base, head, g)
	}
	t.Run("all three artifacts conform", func(t *testing.T) {
		line, refusals, err := run(t, all(), r.Base, r.Later)
		if err != nil {
			t.Fatal(err)
		}
		wantClean(t, refusals)
		want := "Task 9999: complete (commits " + r.Base[:7] + ".." + r.Later[:7] + ", "
		if !strings.HasPrefix(line, want) {
			t.Fatalf("completion line %q does not start with %q", line, want)
		}
	})
	t.Run("clean wording only when both verdicts are APPROVE", func(t *testing.T) {
		f := all()
		f["review-1.md"] = replaceOnce(t, reviewComplete, "Code-quality verdict: APPROVE WITH CORRECTIONS", "Code-quality verdict: APPROVE")
		line, refusals, err := run(t, f, r.Base, r.Later)
		if err != nil {
			t.Fatal(err)
		}
		wantClean(t, refusals)
		if !strings.HasSuffix(line, ", review clean)") {
			t.Fatalf("both APPROVE must read 'review clean': %q", line)
		}
		line, _, _ = run(t, all(), r.Base, r.Later)
		if strings.Contains(line, "review clean") {
			t.Fatalf("APPROVE WITH CORRECTIONS must not read 'review clean': %q", line)
		}
	})
	for _, missing := range []string{"brief.md", "report.md", "review-1.md"} {
		t.Run("missing "+missing, func(t *testing.T) {
			f := all()
			delete(f, missing)
			line, refusals, err := run(t, f, r.Base, r.Later)
			if err != nil {
				t.Fatal(err)
			}
			wantRefused(t, refusals, missing)
			if line != "" {
				t.Fatalf("printed a completion line %q despite refusing", line)
			}
		})
	}
	t.Run("non-conforming brief", func(t *testing.T) {
		f := all()
		f["brief.md"] = dropSection(t, briefComplete, "Spec excerpt")
		_, refusals, err := run(t, f, r.Base, r.Later)
		if err != nil {
			t.Fatal(err)
		}
		wantRefused(t, refusals, "Spec excerpt")
	})
	t.Run("non-conforming report", func(t *testing.T) {
		f := all()
		f["report.md"] = dropSection(t, r.goodReport(), "RED record")
		_, refusals, err := run(t, f, r.Base, r.Later)
		if err != nil {
			t.Fatal(err)
		}
		wantRefused(t, refusals, "RED record")
	})
	t.Run("non-conforming review", func(t *testing.T) {
		f := all()
		f["review-1.md"] = dropLine(t, reviewComplete, "Code-quality verdict:")
		_, refusals, err := run(t, f, r.Base, r.Later)
		if err != nil {
			t.Fatal(err)
		}
		wantRefused(t, refusals, "Code-quality verdict:")
	})
	t.Run("REJECT spec verdict", func(t *testing.T) {
		f := all()
		f["review-1.md"] = replaceOnce(t, reviewComplete, "Spec-compliance verdict: APPROVE", "Spec-compliance verdict: REJECT")
		_, refusals, _ := run(t, f, r.Base, r.Later)
		wantRefused(t, refusals, "REJECT")
	})
	t.Run("REJECT quality verdict", func(t *testing.T) {
		f := all()
		f["review-1.md"] = replaceOnce(t, reviewComplete, "Code-quality verdict: APPROVE WITH CORRECTIONS", "Code-quality verdict: REJECT")
		_, refusals, _ := run(t, f, r.Base, r.Later)
		wantRefused(t, refusals, "REJECT")
	})
	t.Run("the latest review decides: a REJECT is superseded by a later clean review", func(t *testing.T) {
		f := all()
		f["review-1.md"] = replaceOnce(t, reviewComplete, "Code-quality verdict: APPROVE WITH CORRECTIONS", "Code-quality verdict: REJECT")
		f["review-2.md"] = reviewComplete
		_, refusals, err := run(t, f, r.Base, r.Later)
		if err != nil {
			t.Fatal(err)
		}
		wantClean(t, refusals)
	})
	t.Run("the latest review decides: a later REJECT refuses an earlier clean review", func(t *testing.T) {
		f := all()
		f["review-2.md"] = replaceOnce(t, reviewComplete, "Code-quality verdict: APPROVE WITH CORRECTIONS", "Code-quality verdict: REJECT")
		_, refusals, _ := run(t, f, r.Base, r.Later)
		wantRefused(t, refusals, "REJECT")
	})
	t.Run("review-10 is later than review-2 (numeric order)", func(t *testing.T) {
		f := all()
		f["review-2.md"] = reviewComplete
		f["review-10.md"] = replaceOnce(t, reviewComplete, "Code-quality verdict: APPROVE WITH CORRECTIONS", "Code-quality verdict: REJECT")
		_, refusals, _ := run(t, f, r.Base, r.Later)
		wantRefused(t, refusals, "REJECT")
	})
	t.Run("every review file must conform, not only the latest", func(t *testing.T) {
		f := all()
		f["review-2.md"] = reviewComplete
		f["review-1.md"] = dropLine(t, reviewComplete, "Code-quality verdict:")
		_, refusals, _ := run(t, f, r.Base, r.Later)
		wantRefused(t, refusals, "review-1.md")
	})
	t.Run("base equals head is not a range", func(t *testing.T) {
		_, refusals, _ := run(t, all(), r.Later, r.Later)
		wantRefused(t, refusals, "strict ancestor")
	})
	t.Run("unknown base", func(t *testing.T) {
		_, refusals, _ := run(t, all(), "deadbeefdeadbeef", r.Later)
		wantRefused(t, refusals, "commit range")
	})
	t.Run("unknown head", func(t *testing.T) {
		_, refusals, _ := run(t, all(), r.Base, "deadbeefdeadbeef")
		wantRefused(t, refusals, "commit range")
	})
	t.Run("base is not an ancestor of head", func(t *testing.T) {
		_, refusals, _ := run(t, all(), r.Later, r.Base)
		wantRefused(t, refusals, "commit range")
	})
	t.Run("unrelated histories", func(t *testing.T) {
		_, refusals, _ := run(t, all(), r.Unrelated, r.Later)
		wantRefused(t, refusals, "commit range")
	})
	t.Run("report commits outside the range", func(t *testing.T) {
		_, refusals, _ := run(t, all(), r.Green, r.Later)
		wantRefused(t, refusals, "range")
	})
	t.Run("bad task id", func(t *testing.T) {
		root := t.TempDir()
		_, refusals, err := CompleteTask(root, "../TASK-9999", r.Base, r.Later, g)
		if err == nil && len(refusals) == 0 {
			t.Fatal("accepted a path-like task id")
		}
	})
	t.Run("the helper does not edit the ledger", func(t *testing.T) {
		root := t.TempDir()
		writeArtifacts(t, root, "TASK-9999", all())
		before := snapshotTree(t, root)
		if _, _, err := CompleteTask(root, "TASK-9999", r.Base, r.Later, g); err != nil {
			t.Fatal(err)
		}
		if after := snapshotTree(t, root); after != before {
			t.Fatalf("CompleteTask modified the tree:\nbefore %s\nafter  %s", before, after)
		}
	})
}

func snapshotTree(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			c, _ := os.ReadFile(p)
			b.WriteString(p + ":" + string(c) + "\n")
		}
		return nil
	})
	return b.String()
}

// ---- CLI ------------------------------------------------------------------

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var o, e bytes.Buffer
	code := RunSDDGate(args, &o, &e)
	return code, o.String(), e.String()
}

func TestTemplateConformanceCLI(t *testing.T) {
	r := newTestRepo(t)
	root := t.TempDir()
	writeArtifacts(t, root, "TASK-9999", map[string]string{"brief.md": briefComplete, "report.md": r.goodReport(), "review-1.md": reviewComplete})
	d := filepath.Join(root, "docs", "sdd", "TASK-9999")

	if code, _, errs := runCLI(t, "check-brief", filepath.Join(d, "brief.md")); code != 0 {
		t.Fatalf("check-brief on a good brief: exit %d %s", code, errs)
	}
	if code, _, errs := runCLI(t, "check-review", filepath.Join(d, "review-1.md")); code != 0 {
		t.Fatalf("check-review on a good review: exit %d %s", code, errs)
	}
	if code, _, errs := runCLI(t, "check-report", "-repo", r.Dir, filepath.Join(d, "report.md")); code != 0 {
		t.Fatalf("check-report on a good report: exit %d %s", code, errs)
	}
	bad := filepath.Join(root, "bad.md")
	os.WriteFile(bad, []byte(dropSection(t, briefComplete, "Spec excerpt")), 0o644)
	code, _, errs := runCLI(t, "check-brief", bad)
	if code != 1 || !strings.Contains(errs, "Spec excerpt") {
		t.Fatalf("check-brief on a bad brief: exit %d (want 1), stderr %q", code, errs)
	}
	for name, args := range map[string][]string{
		"no subcommand":     {},
		"unknown":           {"frobnicate"},
		"missing file":      {"check-brief", filepath.Join(root, "nope.md")},
		"no path":           {"check-brief"},
		"complete no flags": {"complete"},
		"brief no flags":    {"brief"},
	} {
		if code, _, _ := runCLI(t, args...); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}

	// complete: refusal is 1, success prints the line and exits 0.
	code, out, errs := runCLI(t, "complete", "-root", root, "-repo", r.Dir, "-task", "TASK-9999", "-base", r.Base, "-head", r.Later)
	if code != 0 || !strings.HasPrefix(out, "Task 9999: complete (commits ") {
		t.Fatalf("complete: exit %d out %q err %q", code, out, errs)
	}
	os.Remove(filepath.Join(d, "review-1.md"))
	code, out, errs = runCLI(t, "complete", "-root", root, "-repo", r.Dir, "-task", "TASK-9999", "-base", r.Base, "-head", r.Later)
	if code != 1 || out != "" || !strings.Contains(errs, "review") {
		t.Fatalf("complete without a review: exit %d out %q err %q", code, out, errs)
	}

	// brief generation: refused without spec/anchor (exit 1), written with them,
	// never overwrites.
	os.MkdirAll(filepath.Join(root, "docs", "sdd", "templates"), 0o755)
	os.WriteFile(filepath.Join(root, "docs", "sdd", "templates", "brief.md"), []byte(genTemplate), 0o644)
	spec := filepath.Join(root, "spec.txt")
	os.WriteFile(spec, []byte("> Acceptance: it works."), 0o644)
	code, _, errs = runCLI(t, "brief", "-root", root, "-task", "TASK-9998", "-spec-source", "plan §4", "-internal", "-fixture-anchor", "eval/x")
	if code != 1 || !strings.Contains(errs, "spec excerpt") {
		t.Fatalf("brief without a spec excerpt: exit %d err %q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "sdd", "TASK-9998", "brief.md")); err == nil {
		t.Fatal("a refused brief was written")
	}
	args := []string{"brief", "-root", root, "-task", "TASK-9998", "-spec-file", spec, "-spec-source", "plan §4", "-internal", "-fixture-anchor", "eval/x"}
	if code, _, errs = runCLI(t, args...); code != 0 {
		t.Fatalf("brief with spec and anchor: exit %d err %q", code, errs)
	}
	written, err := os.ReadFile(filepath.Join(root, "docs", "sdd", "TASK-9998", "brief.md"))
	if err != nil || !strings.Contains(string(written), "> Acceptance: it works.") {
		t.Fatalf("brief not written correctly: %v\n%s", err, written)
	}
	if code, _, _ = runCLI(t, args...); code == 0 {
		t.Fatal("brief overwrote an existing brief")
	}
	// A missing template directory is an error, never a skip-as-pass.
	os.Remove(filepath.Join(root, "docs", "sdd", "templates", "brief.md"))
	args[4] = "TASK-9997"
	if code, _, _ = runCLI(t, args...); code != 2 {
		t.Fatalf("brief with no template: exit %d, want 2", code)
	}
}

// Git is required for the eval of record: a missing git must fail the eval
// rather than silently skip the ancestry cases.
func TestTemplateConformanceGitRequired(t *testing.T) {
	r := newTestRepo(t)
	if r.Dir == "" {
		t.Fatal("no test repository")
	}
}

// ---- the real repository -------------------------------------------------

// The real templates carry every mandatory field as a heading and, left
// unfilled, are themselves refused (so a blank template is never a passing
// artifact).
func TestTemplateConformanceRealTemplates(t *testing.T) {
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("..", "..", "docs", "sdd", "templates", name))
		if err != nil {
			t.Fatalf("template %s: %v", name, err)
		}
		return b
	}
	for _, c := range []struct {
		file    string
		heads   []string
		refused func([]byte) []string
	}{
		{"brief.md", []string{"Task card", "Spec excerpt", "Anchor", "Eval", "Independently stated RED reason", "Domain-model check", "Library skills", "Run budget"}, CheckBrief},
		{"report.md", []string{"Domain-model check", "RED record", "GREEN record", "Commits", "Not verified"}, func(b []byte) []string { fs, _ := CheckReport(b, Git{}); return fs }},
		{"review.md", []string{"Identity", "Verdicts", "Domain-model check", "Findings", "Not verified"}, CheckReview},
	} {
		src := read(c.file)
		for _, h := range c.heads {
			if !strings.Contains(string(src), "\n## "+h) {
				t.Errorf("%s lacks the mandatory heading %q", c.file, h)
			}
		}
		if len(c.refused(src)) == 0 {
			t.Errorf("blank %s template is accepted as a conforming artifact", c.file)
		}
	}
	if b := read("ledger-line.md"); !strings.Contains(string(b), "Task <N>: complete (commits <base7>..<head7>, review clean)") {
		t.Errorf("ledger-line.md does not state the completion line form")
	}
	// The generator fills the real brief template into a conforming brief.
	tpl := string(read("brief.md"))
	out, refusals := GenerateBrief(tpl, fullParams())
	wantClean(t, refusals)
	wantClean(t, CheckBrief([]byte(out)))
	// ...and with only the two mandatory inputs the brief is still refused for the rest.
	p := BriefParams{Task: "TASK-9999", SpecExcerpt: "> x", SpecSource: "s", Internal: true, FixtureAnchor: "f"}
	out, refusals = GenerateBrief(tpl, p)
	wantClean(t, refusals)
	if len(CheckBrief([]byte(out))) == 0 {
		t.Error("a brief generated from only a spec excerpt and an anchor passes as complete")
	}
}

// Dogfood: TASK-0097's own brief conforms to the brief template.
func TestTemplateConformanceOwnBrief(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "sdd", "TASK-0097", "brief.md"))
	if err != nil {
		t.Fatal(err)
	}
	wantClean(t, CheckBrief(b))
}
