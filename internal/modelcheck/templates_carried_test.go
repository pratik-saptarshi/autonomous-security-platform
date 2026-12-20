package modelcheck

import (
	"path/filepath"
	"strings"
	"testing"
)

// TASK-0096 Part A: defects carried from the TASK-0097 re-review (F1, F2, F3,
// F5). Names start with TestTemplateConformance so the registered runner of
// eval/model/template-conformance runs them. Platform-neutral cases only; the
// symlink and FIFO cases are in templates_carried_unix_test.go.

// F1: a ".." element in a check-* path is refused, whatever it resolves to.
func TestTemplateConformanceCheckPathDotDot(t *testing.T) {
	r := newTestRepo(t)
	root := t.TempDir()
	d := filepath.Join(root, "docs", "sdd", "TASK-0501")
	for n, c := range conformingSet(r) {
		mustWrite(t, filepath.Join(d, n), c)
	}
	mustWrite(t, filepath.Join(root, "docs", "sdd", "other", ".keep"), "x")
	for _, c := range []struct{ cmd, file string }{{"check-brief", "brief.md"}, {"check-report", "report.md"}, {"check-review", "review-1.md"}} {
		args := func(p string) []string {
			if c.cmd == "check-report" {
				return []string{c.cmd, "-repo", r.Dir, p}
			}
			return []string{c.cmd, p}
		}
		t.Run(c.cmd+" baseline accepts the clean path", func(t *testing.T) {
			if code, _, errs := runCLI(t, args(filepath.Join(d, c.file))...); code != 0 {
				t.Fatalf("exit %d %q", code, errs)
			}
		})
		for name, p := range map[string]string{
			"dotdot in the middle":        d + "/../TASK-0501/" + c.file,
			"dotdot through a sibling":    root + "/docs/sdd/other/../TASK-0501/" + c.file,
			"dotdot at the end of parent": d + "/sub/../" + c.file,
		} {
			t.Run(c.cmd+" "+name, func(t *testing.T) {
				code, out, errs := runCLI(t, args(p)...)
				if code != 1 || out != "" || !strings.Contains(errs, "..") {
					t.Fatalf("exit %d out %q stderr %q, want exit 1 and a message naming '..'", code, out, errs)
				}
			})
		}
	}
}

// F2: two identical symbol-only identities are the same identity.
func TestTemplateConformanceIdentitySymbolOnly(t *testing.T) {
	mk := func(rev, imp string) string {
		b := replaceOnce(t, reviewComplete, "Implementer: implementer-a", "Implementer: "+imp)
		return replaceOnce(t, b, "Reviewer: reviewer-b", "Reviewer: "+rev)
	}
	for _, same := range [][2]string{{"🤖", "🤖"}, {"!!!", "!!!"}, {"  🤖 ", "🤖"}, {"???", "???"}} {
		t.Run("same "+same[0], func(t *testing.T) {
			wantRefused(t, CheckReview([]byte(mk(same[0], same[1]))), "differ")
		})
	}
	for _, diff := range [][2]string{{"🤖", "🔧"}, {"!!!", "???"}, {"🤖", "implementer-a"}} {
		t.Run("different "+diff[0]+" "+diff[1], func(t *testing.T) {
			wantClean(t, CheckReview([]byte(mk(diff[0], diff[1]))))
		})
	}
}

// F3: guards that existed but had no test (mutants must be killed).
func TestTemplateConformanceCarriedGuards(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}

	t.Run("task id with five digits or three digits is refused", func(t *testing.T) {
		for _, id := range []string{"TASK-00500", "TASK-050", "TASK-0050x", "TASK-"} {
			root := t.TempDir()
			for n, c := range conformingSet(r) {
				mustWrite(t, filepath.Join(root, "docs", "sdd", id, n), c)
			}
			if line, refusals, err := CompleteTask(root, id, r.Base, r.Later, g); line != "" || (err == nil && len(refusals) == 0) {
				t.Errorf("CompleteTask accepted task id %q: %q", id, line)
			}
			p := fullParams()
			p.Task = id
			if _, fs := GenerateBrief(genTemplate, p); len(fs) == 0 {
				t.Errorf("GenerateBrief accepted task id %q", id)
			}
		}
		root := t.TempDir()
		for n, c := range conformingSet(r) {
			mustWrite(t, filepath.Join(root, "docs", "sdd", "TASK-0500", n), c)
		}
		if _, refusals, err := CompleteTask(root, "TASK-0500", r.Base, r.Later, g); err != nil || len(refusals) != 0 {
			t.Errorf("a four-digit id is refused: %v %v", refusals, err)
		}
	})

	t.Run("a stray review-like file is not a review and does not supersede a REJECT", func(t *testing.T) {
		rejected := replaceOnce(t, reviewComplete, "Spec-compliance verdict: APPROVE", "Spec-compliance verdict: REJECT")
		for _, stray := range []string{"review-99.md.txt", "review-98.md~", "xreview-97.md", "review-96.md.bak", "review-.md", "review-x.md"} {
			t.Run(stray, func(t *testing.T) {
				root := t.TempDir()
				set := conformingSet(r)
				set["review-1.md"] = rejected
				set[stray] = reviewComplete // would read as a clean, later review if the name were taken as one
				writeArtifacts(t, root, "TASK-0501", set)
				line, refusals, err := CompleteTask(root, "TASK-0501", r.Base, r.Later, g)
				if err != nil || line != "" {
					t.Fatalf("a stray %s superseded a REJECT: line %q err %v", stray, line, err)
				}
				wantRefused(t, refusals, "REJECT")
				if hasFinding(refusals, stray) {
					t.Fatalf("the stray file %s was read as a review: %v", stray, refusals)
				}
			})
		}
		t.Run("the same set without a REJECT completes, strays ignored", func(t *testing.T) {
			root := t.TempDir()
			set := conformingSet(r)
			set["review-99.md.txt"] = "not a review at all"
			set["review-98.md~"] = "not a review at all"
			writeArtifacts(t, root, "TASK-0501", set)
			if line, refusals, err := CompleteTask(root, "TASK-0501", r.Base, r.Later, g); err != nil || len(refusals) != 0 || line == "" {
				t.Fatalf("line %q refusals %v err %v", line, refusals, err)
			}
		})
	})

	t.Run("RED equal to the base commit is outside the range", func(t *testing.T) {
		root := t.TempDir()
		set := conformingSet(r)
		set["report.md"] = r.report(r.Base[:12], r.Green[:12])
		writeArtifacts(t, root, "TASK-0501", set)
		line, refusals, err := CompleteTask(root, "TASK-0501", r.Base, r.Later, g)
		if err != nil || line != "" {
			t.Fatalf("a RED commit equal to the base was accepted: %q %v", line, err)
		}
		wantRefused(t, refusals, "RED commit")
	})

	t.Run("a word that merely starts with todo or tbd is not a placeholder", func(t *testing.T) {
		for _, body := range []string{"Todoist rollout: run 1 of at most 4.", "tbdx is a branch name; run 1 of 4.", "Todos are tracked elsewhere; run 1 of 4."} {
			wantClean(t, CheckBrief([]byte(setBody(t, briefComplete, "Run budget", body))))
		}
		for _, body := range []string{"TODO", "todo: later", "TBD", "tbd."} {
			wantRefused(t, CheckBrief([]byte(setBody(t, briefComplete, "Run budget", body))), "Run budget")
		}
	})

	t.Run("-card-file over 1 MiB is an execution error", func(t *testing.T) {
		root := t.TempDir()
		mustWrite(t, filepath.Join(root, "docs", "sdd", "templates", "brief.md"), genTemplate)
		spec := filepath.Join(t.TempDir(), "spec.txt")
		mustWrite(t, spec, "> ok")
		card := filepath.Join(t.TempDir(), "card.txt")
		mustWrite(t, card, strings.Repeat("c", (1<<20)+1))
		code, _, errs := runCLI(t, "brief", "-root", root, "-task", "TASK-0505", "-spec-file", spec, "-spec-source", "s", "-internal", "-fixture-anchor", "f", "-card-file", card)
		if code != 2 || !strings.Contains(errs, "1 MiB") {
			t.Fatalf("exit %d %q, want 2 and '1 MiB'", code, errs)
		}
	})
}

// F5: the generator never writes a brief its own checker refuses for size.
func TestTemplateConformanceGeneratorSizeCap(t *testing.T) {
	base, fs := GenerateBrief(genTemplate, func() BriefParams { p := fullParams(); p.SpecExcerpt = "x"; return p }())
	wantClean(t, fs)
	over := func(total int) BriefParams {
		p := fullParams()
		p.SpecExcerpt = strings.Repeat("x", total-len(base)+1)
		return p
	}
	t.Run("a brief of exactly 1 MiB is generated", func(t *testing.T) {
		out, fs := GenerateBrief(genTemplate, over(1<<20))
		wantClean(t, fs)
		if len(out) != 1<<20 {
			t.Fatalf("fixture is %d bytes, want exactly 1 MiB", len(out))
		}
	})
	t.Run("one byte more is refused and nothing is returned", func(t *testing.T) {
		out, fs := GenerateBrief(genTemplate, over(1<<20+1))
		if out != "" {
			t.Fatalf("returned a %d byte brief the checker would refuse", len(out))
		}
		wantRefused(t, fs, "1 MiB")
	})
	t.Run("the CLI writes nothing", func(t *testing.T) {
		root := t.TempDir()
		mustWrite(t, filepath.Join(root, "docs", "sdd", "templates", "brief.md"), genTemplate)
		spec := filepath.Join(t.TempDir(), "spec.txt")
		mustWrite(t, spec, strings.Repeat("s", 1<<20)) // the spec file alone is at the input cap
		code, _, errs := runCLI(t, "brief", "-root", root, "-task", "TASK-0506", "-spec-file", spec, "-spec-source", "s", "-internal", "-fixture-anchor", "f")
		if code != 1 || !strings.Contains(errs, "1 MiB") {
			t.Fatalf("exit %d %q, want 1 and '1 MiB'", code, errs)
		}
		if _, err := readRegular(filepath.Join(root, "docs", "sdd", "TASK-0506", "brief.md")); err == nil {
			t.Fatal("an oversize brief was written")
		}
	})
}

// F5: what the checker really does with a byte-order mark. The TASK-0097
// report said a BOM is refused only incidentally; in fact a BOM before a "# "
// title line is accepted and a BOM before the first "## " heading is refused.
func TestTemplateConformanceByteOrderMark(t *testing.T) {
	const bom = "\ufeff"
	t.Run("before the title line: accepted", func(t *testing.T) {
		wantClean(t, CheckBrief([]byte(bom+briefComplete)))
		wantClean(t, CheckReview([]byte(bom+reviewComplete)))
	})
	t.Run("before the first section heading: refused", func(t *testing.T) {
		b := replaceOnce(t, briefComplete, "\n## Task card", "\n"+bom+"## Task card")
		wantRefused(t, CheckBrief([]byte(b)), "Task card")
		b = replaceOnce(t, reviewComplete, "\n## Identity", "\n"+bom+"## Identity")
		wantRefused(t, CheckReview([]byte(b)), "Identity")
	})
}
