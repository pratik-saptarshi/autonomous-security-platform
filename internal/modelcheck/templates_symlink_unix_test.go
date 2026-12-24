//go:build unix

package modelcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Symlink and FIFO tests of TASK-0097 fix round 1 (moved here by TASK-0096 Part A F4 so that
// only they sit behind the unix tag; the platform-neutral tests stay in templates_round1_test.go).

func mustSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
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
