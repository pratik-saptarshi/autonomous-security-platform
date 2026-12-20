//go:build unix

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

func mustSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func conformingSet(r testRepo) map[string]string {
	return map[string]string{"brief.md": briefComplete, "report.md": r.goodReport(), "review-1.md": reviewComplete}
}

// ---- S1: symlinks and non-regular files ----------------------------------

func TestTemplateConformanceSymlinkedTaskDir(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}
	run := func(t *testing.T, setup func(root string)) (int, string, string, string, []string, error) {
		root := t.TempDir()
		setup(root)
		line, refusals, err := CompleteTask(root, "TASK-0501", r.Base, r.Later, g)
		code, out, errs := runCLI(t, "complete", "-root", root, "-repo", r.Dir, "-task", "TASK-0501", "-base", r.Base, "-head", r.Later)
		return code, out, errs, line, refusals, err
	}
	cases := map[string]func(root string){
		"task dir is a symlink to a directory outside docs/sdd": func(root string) {
			outside := filepath.Join(t.TempDir(), "evil")
			for n, c := range conformingSet(r) {
				mustWrite(t, filepath.Join(outside, n), c)
			}
			mustSymlink(t, outside, filepath.Join(root, "docs", "sdd", "TASK-0501"))
		},
		"docs/sdd is a symlink": func(root string) {
			outside := t.TempDir()
			for n, c := range conformingSet(r) {
				mustWrite(t, filepath.Join(outside, "TASK-0501", n), c)
			}
			mustSymlink(t, outside, filepath.Join(root, "docs", "sdd"))
		},
		"docs is a symlink": func(root string) {
			outside := t.TempDir()
			for n, c := range conformingSet(r) {
				mustWrite(t, filepath.Join(outside, "sdd", "TASK-0501", n), c)
			}
			mustSymlink(t, outside, filepath.Join(root, "docs"))
		},
	}
	for _, art := range []string{"brief.md", "report.md", "review-1.md"} {
		art := art
		cases["symlinked "+art] = func(root string) {
			for n, c := range conformingSet(r) {
				if n == art {
					elsewhere := filepath.Join(t.TempDir(), n)
					mustWrite(t, elsewhere, c)
					mustSymlink(t, elsewhere, filepath.Join(root, "docs", "sdd", "TASK-0501", n))
					continue
				}
				mustWrite(t, filepath.Join(root, "docs", "sdd", "TASK-0501", n), c)
			}
		}
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			code, out, errs, line, refusals, err := run(t, setup)
			if line != "" || out != "" {
				t.Fatalf("printed a completion line %q / %q for a symlinked path", line, out)
			}
			if err != nil || len(refusals) == 0 || code != 1 {
				t.Fatalf("want a refusal (exit 1), got refusals %v err %v exit %d stderr %q", refusals, err, code, errs)
			}
			if !hasFinding(refusals, "symlink") {
				t.Fatalf("refusal does not say symlink: %v", refusals)
			}
		})
	}
	t.Run("sanity: the same set in a real directory completes", func(t *testing.T) {
		code, out, errs, _, _, _ := run(t, func(root string) {
			for n, c := range conformingSet(r) {
				mustWrite(t, filepath.Join(root, "docs", "sdd", "TASK-0501", n), c)
			}
		})
		if code != 0 || out == "" {
			t.Fatalf("exit %d out %q err %q", code, out, errs)
		}
	})
}

func TestTemplateConformanceNonRegularArtifacts(t *testing.T) {
	r := newTestRepo(t)
	g := Git{Dir: r.Dir}
	for _, art := range []string{"brief.md", "report.md", "review-1.md"} {
		for _, kind := range []string{"fifo", "directory"} {
			t.Run(kind+" as "+art, func(t *testing.T) {
				root := t.TempDir()
				d := filepath.Join(root, "docs", "sdd", "TASK-0501")
				var fifos []string
				for n, c := range conformingSet(r) {
					if n != art {
						mustWrite(t, filepath.Join(d, n), c)
					}
				}
				p := filepath.Join(d, art)
				if kind == "fifo" {
					mkfifo(t, p)
					fifos = append(fifos, p)
				} else if err := os.MkdirAll(p, 0o755); err != nil {
					t.Fatal(err)
				}
				var line string
				var refusals []string
				var err error
				bounded(t, fifos, func() { line, refusals, err = CompleteTask(root, "TASK-0501", r.Base, r.Later, g) })
				if line != "" || err != nil || !hasFinding(refusals, "not a regular file") {
					t.Fatalf("want a 'not a regular file' refusal, got line %q refusals %v err %v", line, refusals, err)
				}
			})
		}
	}
}

func TestTemplateConformanceCheckCommandsRefuseSymlinks(t *testing.T) {
	r := newTestRepo(t)
	root := t.TempDir()
	outside := t.TempDir()
	mustWrite(t, filepath.Join(outside, "brief.md"), briefComplete)
	mustWrite(t, filepath.Join(outside, "report.md"), r.goodReport())
	mustWrite(t, filepath.Join(outside, "review-1.md"), reviewComplete)
	d := filepath.Join(root, "docs", "sdd", "TASK-0501")
	mustSymlink(t, filepath.Join(outside, "brief.md"), filepath.Join(d, "brief.md"))
	mustSymlink(t, filepath.Join(outside, "report.md"), filepath.Join(d, "report.md"))
	mustSymlink(t, filepath.Join(outside, "review-1.md"), filepath.Join(d, "review-1.md"))
	mustSymlink(t, outside, filepath.Join(root, "docs", "sdd", "TASK-0502"))
	fifo := filepath.Join(d, "fifo.md")
	mkfifo(t, fifo)

	for _, c := range []struct{ cmd, file string }{{"check-brief", "brief.md"}, {"check-report", "report.md"}, {"check-review", "review-1.md"}} {
		args := func(p string) []string {
			if c.cmd == "check-report" {
				return []string{c.cmd, "-repo", r.Dir, p}
			}
			return []string{c.cmd, p}
		}
		t.Run(c.cmd+" symlinked file", func(t *testing.T) {
			if code, _, errs := runCLI(t, args(filepath.Join(d, c.file))...); code != 1 || !strings.Contains(errs, "symlink") {
				t.Fatalf("exit %d stderr %q, want 1 and 'symlink'", code, errs)
			}
		})
		t.Run(c.cmd+" file inside a symlinked task dir", func(t *testing.T) {
			if code, _, errs := runCLI(t, args(filepath.Join(root, "docs", "sdd", "TASK-0502", c.file))...); code != 1 || !strings.Contains(errs, "symlink") {
				t.Fatalf("exit %d stderr %q, want 1 and 'symlink'", code, errs)
			}
		})
		t.Run(c.cmd+" FIFO", func(t *testing.T) {
			var code int
			var errs string
			bounded(t, []string{fifo}, func() { code, _, errs = runCLI(t, args(fifo)...) })
			if code != 1 || !strings.Contains(errs, "not a regular file") {
				t.Fatalf("exit %d stderr %q, want 1 and 'not a regular file'", code, errs)
			}
		})
		t.Run(c.cmd+" real file outside any docs/sdd still checks", func(t *testing.T) {
			if code, _, errs := runCLI(t, args(filepath.Join(outside, c.file))...); code != 0 {
				t.Fatalf("exit %d stderr %q", code, errs)
			}
		})
	}
}

func TestTemplateConformanceBriefGeneratorRefusesSymlinks(t *testing.T) {
	spec := filepath.Join(t.TempDir(), "spec.txt")
	mustWrite(t, spec, "> Acceptance: it works.")
	gen := func(root string, extra ...string) (int, string) {
		args := append([]string{"brief", "-root", root, "-task", "TASK-0503", "-spec-file", spec, "-spec-source", "plan §4", "-internal", "-fixture-anchor", "eval/x"}, extra...)
		code, _, errs := runCLI(t, args...)
		return code, errs
	}
	newRoot := func(t *testing.T) string {
		root := t.TempDir()
		mustWrite(t, filepath.Join(root, "docs", "sdd", "templates", "brief.md"), genTemplate)
		return root
	}
	t.Run("baseline writes", func(t *testing.T) {
		root := newRoot(t)
		if code, errs := gen(root); code != 0 {
			t.Fatalf("exit %d %s", code, errs)
		}
	})
	t.Run("templates dir is a symlink: execution error", func(t *testing.T) {
		root := t.TempDir()
		real := filepath.Join(t.TempDir(), "tpl")
		mustWrite(t, filepath.Join(real, "brief.md"), genTemplate)
		mustSymlink(t, real, filepath.Join(root, "docs", "sdd", "templates"))
		if code, errs := gen(root); code != 2 || !strings.Contains(errs, "symlink") {
			t.Fatalf("exit %d %q, want 2 and 'symlink'", code, errs)
		}
	})
	t.Run("template file is a symlink: execution error", func(t *testing.T) {
		root := t.TempDir()
		real := filepath.Join(t.TempDir(), "brief.md")
		mustWrite(t, real, genTemplate)
		mustSymlink(t, real, filepath.Join(root, "docs", "sdd", "templates", "brief.md"))
		if code, errs := gen(root); code != 2 || !strings.Contains(errs, "symlink") {
			t.Fatalf("exit %d %q, want 2 and 'symlink'", code, errs)
		}
	})
	t.Run("template file is a FIFO: execution error", func(t *testing.T) {
		root := t.TempDir()
		p := filepath.Join(root, "docs", "sdd", "templates", "brief.md")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		mkfifo(t, p)
		var code int
		var errs string
		bounded(t, []string{p}, func() { code, errs = gen(root) })
		if code != 2 || !strings.Contains(errs, "not a regular file") {
			t.Fatalf("exit %d %q", code, errs)
		}
	})
	t.Run("spec file is a symlink or FIFO: execution error", func(t *testing.T) {
		root := newRoot(t)
		link := filepath.Join(t.TempDir(), "spec-link.txt")
		mustSymlink(t, spec, link)
		code, _, errs := runCLI(t, "brief", "-root", root, "-task", "TASK-0503", "-spec-file", link, "-spec-source", "s", "-internal", "-fixture-anchor", "f")
		if code != 2 || !strings.Contains(errs, "symlink") {
			t.Fatalf("exit %d %q", code, errs)
		}
	})
	t.Run("output task dir is a symlink: nothing is written outside", func(t *testing.T) {
		root := newRoot(t)
		outside := t.TempDir()
		mustSymlink(t, outside, filepath.Join(root, "docs", "sdd", "TASK-0503"))
		if code, errs := gen(root); code != 1 || !strings.Contains(errs, "symlink") {
			t.Fatalf("exit %d %q, want 1 and 'symlink'", code, errs)
		}
		if ents, _ := os.ReadDir(outside); len(ents) != 0 {
			t.Fatalf("the generator wrote through the symlink: %v", ents)
		}
	})
	t.Run("docs/sdd is a symlink to a tree holding the templates", func(t *testing.T) {
		root := t.TempDir()
		real := t.TempDir()
		mustWrite(t, filepath.Join(real, "templates", "brief.md"), genTemplate)
		mustSymlink(t, real, filepath.Join(root, "docs", "sdd"))
		code, _ := gen(root)
		if code == 0 {
			t.Fatal("generator followed a symlinked docs/sdd")
		}
		if ents, _ := os.ReadDir(real); len(ents) != 1 {
			t.Fatalf("the generator wrote through the symlink: %v", ents)
		}
	})
	t.Run("a dangling symlink at the output path is not followed", func(t *testing.T) {
		root := newRoot(t)
		target := filepath.Join(t.TempDir(), "victim.md")
		mustSymlink(t, target, filepath.Join(root, "docs", "sdd", "TASK-0503", "brief.md"))
		if code, _ := gen(root); code == 0 {
			t.Fatal("generator wrote through a dangling symlink")
		}
		if _, err := os.Lstat(target); err == nil {
			t.Fatal("the symlink target was created")
		}
	})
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
