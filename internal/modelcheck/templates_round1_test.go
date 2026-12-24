package modelcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fix round 1 for TASK-0097 (review findings S1, S2, Q1-Q3, M-c..M-h).
// Names start with TestTemplateConformance so the registered runner runs them.

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func conformingSet(r testRepo) map[string]string {
	return map[string]string{"brief.md": briefComplete, "report.md": r.goodReport(), "review-1.md": reviewComplete}
}

// ---- S2: the task-id guard ---------------------------------------------------

func TestTemplateConformanceTaskIDGuard(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}
	// A genuinely conforming artifact set sits at each location the id would
	// traverse to, so a regexp missing its anchors would exit 0.
	cases := []struct{ name, id, dir string }{
		{"traversal out of docs/sdd", "TASK-0500/../../x", "docs/x"},
		{"leading garbage (no ^)", "../../TASK-0500", "TASK-0500"},
		{"leading dotdot sibling (no ^)", "x/../TASK-0500", "docs/sdd/TASK-0500"},
		{"trailing garbage (no $)", "TASK-0500x", "docs/sdd/TASK-0500x"},
		{"trailing newline", "TASK-0500\n", "docs/sdd/TASK-0500\n"},
		{"trailing path (no $)", "TASK-0500/sub", "docs/sdd/TASK-0500/sub"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			for n, content := range conformingSet(r) {
				mustWrite(t, filepath.Join(root, filepath.FromSlash(c.dir), n), content)
			}
			line, refusals, err := CompleteTask(root, c.id, r.Base, r.Later, g)
			if line != "" || (err == nil && len(refusals) == 0) {
				t.Fatalf("accepted task id %q: line %q", c.id, line)
			}
			if code, out, _ := runCLI(t, "complete", "-root", root, "-repo", r.Dir, "-task", c.id, "-base", r.Base, "-head", r.Later); code == 0 || out != "" {
				t.Fatalf("CLI exit %d out %q for task id %q", code, out, c.id)
			}
			// the generator guards the same id
			if _, fs := GenerateBrief(genTemplate, func() BriefParams { p := fullParams(); p.Task = c.id; return p }()); len(fs) == 0 {
				t.Fatalf("GenerateBrief accepted task id %q", c.id)
			}
		})
	}
}

// ---- Q1: -base/-head are hashes only ----------------------------------------

func TestTemplateConformanceRevisionsAreHashes(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}
	root := t.TempDir()
	for n, c := range conformingSet(r) {
		mustWrite(t, filepath.Join(root, "docs", "sdd", "TASK-0501", n), c)
	}
	for _, bad := range []string{"HEAD", "main", "--help", "-h", r.Base + "^", "HEAD~1", "ABCDEF1", r.Base[:6], r.Base + "0000000000000000000000000000000000000000"[:10]} {
		t.Run("head "+bad, func(t *testing.T) {
			line, refusals, err := CompleteTask(root, "TASK-0501", r.Base, bad, g)
			if line != "" || (err == nil && len(refusals) == 0) {
				t.Fatalf("accepted head %q: %q", bad, line)
			}
			if code, out, _ := runCLI(t, "complete", "-root", root, "-repo", r.Dir, "-task", "TASK-0501", "-base", bad, "-head", r.Later); code != 2 || out != "" {
				t.Fatalf("CLI base %q: exit %d, want 2", bad, code)
			}
		})
	}
	if _, refusals, err := CompleteTask(root, "TASK-0501", r.Base[:7], r.Later[:7], g); err != nil || len(refusals) != 0 {
		t.Fatalf("7-char hashes refused: %v %v", refusals, err)
	}
}

// ---- minor test gaps (the guards exist; mutants must be killed) ------------------

func TestTemplateConformanceMinorGaps(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}

	t.Run("M-c GREEN not in the head's ancestry within a conforming range", func(t *testing.T) {
		root := t.TempDir()
		set := conformingSet(r)
		set["report.md"] = r.report(r.Red[:12], r.Side[:12]) // side descends from RED, is not an ancestor of Later
		writeArtifacts(t, root, "TASK-0501", set)
		_, refusals, err := CompleteTask(root, "TASK-0501", r.Base, r.Later, g)
		if err != nil {
			t.Fatal(err)
		}
		wantRefused(t, refusals, "GREEN commit")
	})

	t.Run("M-d verdict whitespace is normalised", func(t *testing.T) {
		b := replaceOnce(t, reviewComplete, "Code-quality verdict: APPROVE WITH CORRECTIONS", "Code-quality verdict:   approve  with\tcorrections ")
		wantClean(t, CheckReview([]byte(b)))
		if _, q := reviewVerdicts([]byte(b)); q != "APPROVE WITH CORRECTIONS" {
			t.Fatalf("verdict not normalised: %q", q)
		}
	})

	t.Run("M-e short and over-long hashes are refused", func(t *testing.T) {
		for _, h := range []string{r.Red[:1], r.Red[:4], r.Red[:6], r.Red + "0"} {
			fs, err := CheckReport([]byte(r.report(h, r.Green[:12])), Git{Dir: r.Dir})
			if err != nil {
				t.Fatal(err)
			}
			wantRefused(t, fs, "not a commit hash")
		}
		if fs, _ := CheckReport([]byte(r.report(r.Red[:7], r.Green[:12])), Git{Dir: r.Dir}); len(fs) != 0 {
			t.Fatalf("a 7-char hash was refused: %v", fs)
		}
	})

	t.Run("M-f a fenced heading does not start a section", func(t *testing.T) {
		b := dropSection(t, briefComplete, "Run budget")
		b = setBody(t, b, "Library skills", "```\n## Run budget\nRun 1 of at most 4.\n```")
		wantRefused(t, CheckBrief([]byte(b)), "Run budget")
	})

	t.Run("M-g the commit list must follow the RED and GREEN lines", func(t *testing.T) {
		b := setBody(t, r.goodReport(), "Commits", "RED commit: "+r.Red[:12]+"\nGREEN commits: "+r.Green[:12])
		fs, err := CheckReport([]byte(b), g)
		if err != nil {
			t.Fatal(err)
		}
		wantRefused(t, fs, "no commit list")
	})

	t.Run("M-h TODO and TBD with trailing words are placeholders", func(t *testing.T) {
		for _, p := range []string{"TODO fix this", "tbd later", "Todo: write it", "TBD."} {
			wantRefused(t, CheckBrief([]byte(setBody(t, briefComplete, "Run budget", p))), "Run budget")
		}
		wantClean(t, CheckBrief([]byte(setBody(t, briefComplete, "Run budget", "Run 1 of 4; the todo list is closed."))))
	})
}

// ---- Q3: identity normalisation ---------------------------------------------------

func TestTemplateConformanceIdentityNormalisation(t *testing.T) {
	for _, same := range []string{"sonnet-5.5", "sonnet55", "Sonnet 5.5", "SONNET_5.5", "  sonnet 5 . 5 ", "Sonnet-5.5!"} {
		t.Run(same, func(t *testing.T) {
			b := replaceOnce(t, reviewComplete, "Implementer: implementer-a", "Implementer: Sonnet 5.5")
			b = replaceOnce(t, b, "Reviewer: reviewer-b", "Reviewer: "+same)
			wantRefused(t, CheckReview([]byte(b)), "differ")
		})
	}
	t.Run("different identities pass; the family field is separate", func(t *testing.T) {
		b := replaceOnce(t, reviewComplete, "Implementer: implementer-a", "Implementer: Sonnet 5.5 run 2")
		b = replaceOnce(t, b, "Reviewer: reviewer-b", "Reviewer: Sonnet 5.5 run 3")
		wantClean(t, CheckReview([]byte(b)))
	})
	t.Run("same family, different identity still passes", func(t *testing.T) {
		wantClean(t, CheckReview([]byte(replaceOnce(t, reviewComplete, "Reviewer model family: Sonnet 5.5", "Reviewer model family: implementer-a"))))
	})
}

// ---- Q2: input size cap -----------------------------------------------------------

func TestTemplateConformanceSizeCap(t *testing.T) {
	r := newTestRepo(t)
	const capBytes = 1 << 20
	pad := func(doc string, total int) string {
		// pad the Run budget section with a long text line to exactly total bytes
		base := replaceOnce(t, doc, "Run 1 of at most 4.", "Run 1 of at most 4.\n")
		n := total - len(base)
		if n < 0 {
			t.Fatal("fixture larger than cap")
		}
		return strings.Replace(base, "Run 1 of at most 4.\n", "Run 1 of at most 4.\n"+strings.Repeat("x", n), 1)
	}
	dir := t.TempDir()
	atCap := filepath.Join(dir, "at.md")
	over := filepath.Join(dir, "over.md")
	mustWrite(t, atCap, pad(briefComplete, capBytes))
	mustWrite(t, over, pad(briefComplete, capBytes+1))
	if fi, _ := os.Stat(atCap); fi.Size() != capBytes {
		t.Fatalf("fixture size %d", fi.Size())
	}
	if code, _, errs := runCLI(t, "check-brief", atCap); code != 0 {
		t.Fatalf("a file of exactly 1 MiB was refused: %d %s", code, errs)
	}
	if code, _, errs := runCLI(t, "check-brief", over); code != 1 || !strings.Contains(errs, "1 MiB") {
		t.Fatalf("oversize brief: exit %d %q, want 1 and a '1 MiB' message", code, errs)
	}
	root := t.TempDir()
	set := conformingSet(r)
	set["review-1.md"] = reviewComplete + strings.Repeat("y", capBytes+1)
	writeArtifacts(t, root, "TASK-0501", set)
	_, refusals, err := CompleteTask(root, "TASK-0501", r.Base, r.Later, Git{Dir: r.Dir})
	if err != nil {
		t.Fatal(err)
	}
	wantRefused(t, refusals, "1 MiB")
	// templates and spec files are capped too: an execution error
	tr := t.TempDir()
	mustWrite(t, filepath.Join(tr, "docs", "sdd", "templates", "brief.md"), genTemplate+strings.Repeat("z", capBytes+1))
	spec := filepath.Join(t.TempDir(), "spec.txt")
	mustWrite(t, spec, "> ok")
	if code, _, errs := runCLI(t, "brief", "-root", tr, "-task", "TASK-0504", "-spec-file", spec, "-spec-source", "s", "-internal", "-fixture-anchor", "f"); code != 2 || !strings.Contains(errs, "1 MiB") {
		t.Fatalf("oversize template: exit %d %q", code, errs)
	}
	bigSpec := filepath.Join(t.TempDir(), "big.txt")
	mustWrite(t, bigSpec, strings.Repeat("s", capBytes+1))
	mustWrite(t, filepath.Join(tr, "docs", "sdd", "templates", "brief.md"), genTemplate)
	if code, _, errs := runCLI(t, "brief", "-root", tr, "-task", "TASK-0504", "-spec-file", bigSpec, "-spec-source", "s", "-internal", "-fixture-anchor", "f"); code != 2 || !strings.Contains(errs, "1 MiB") {
		t.Fatalf("oversize spec file: exit %d %q", code, errs)
	}
}
