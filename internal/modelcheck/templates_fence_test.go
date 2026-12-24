package modelcheck

import (
	"strings"
	"testing"
)

// PR #32 fix round: a fenced block is content only if it holds a non-blank,
// non-placeholder line. Names start with TestTemplateConformance so the
// registered runner runs them.

func fenceOf(body string) string { return "```\n" + body + "\n```" }

func TestTemplateConformanceFenceIsNotContentWhenEmptyOrPlaceholder(t *testing.T) {
	const real = "> Acceptance: the example is refused when it lacks a spec excerpt."
	for _, body := range []string{"", "   ", "TODO", "TBD", "<paste excerpt>", "...", "\u2026", "TODO\n\n<paste excerpt>\n..."} {
		t.Run("spec excerpt fence "+strings.ReplaceAll(body, "\n", "|"), func(t *testing.T) {
			b := replaceOnce(t, briefComplete, real, fenceOf(body))
			wantRefused(t, CheckBrief([]byte(b)), "Spec excerpt")
		})
		t.Run("task card fence "+strings.ReplaceAll(body, "\n", "|"), func(t *testing.T) {
			b := replaceOnce(t, briefComplete, "TASK-9999 \u2014 Example task. Acceptance: the example is refused when it lacks a spec excerpt.", fenceOf(body))
			wantRefused(t, CheckBrief([]byte(b)), "Task card")
		})
	}
	t.Run("a fence holding real text is still an excerpt", func(t *testing.T) {
		b := replaceOnce(t, briefComplete, real, fenceOf("Acceptance: the example is refused.\n..."))
		wantClean(t, CheckBrief([]byte(b)))
	})
	t.Run("a fence with one real line among placeholders is content", func(t *testing.T) {
		b := replaceOnce(t, briefComplete, real, fenceOf("TODO\nAcceptance: real line"))
		wantClean(t, CheckBrief([]byte(b)))
	})
	t.Run("an unchanged brief still conforms", func(t *testing.T) { wantClean(t, CheckBrief([]byte(briefComplete))) })
}

func TestTemplateConformanceReportOutputFenceMustHoldRealOutput(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}
	good := r.goodReport()
	for _, body := range []string{"TODO", "<paste the failing run's output>", "...", "   "} {
		t.Run("RED output "+body, func(t *testing.T) {
			b := replaceOnce(t, good, "--- FAIL: TestExample (0.00s)\n    example_test.go:10: accepted a brief missing its spec excerpt\nFAIL\n", body+"\n")
			wantRefused(t, mustReport(t, b, g), "RED record")
		})
		t.Run("GREEN output "+body, func(t *testing.T) {
			b := replaceOnce(t, good, "ok  \texample/internal/modelcheck\t0.2s\n", body+"\n")
			wantRefused(t, mustReport(t, b, g), "GREEN record")
		})
	}
	t.Run("an unchanged report still conforms", func(t *testing.T) { wantClean(t, mustReport(t, good, g)) })
}
