//go:build unix

package modelcheck

import (
	"path/filepath"
	"strings"
	"testing"
)

// TASK-0096 Part A (F1, F3): the symlink and FIFO cases of the carried
// TASK-0097 defects. Names start with TestTemplateConformance.

// F1: a symlink hidden before a ".." component. The lexical path
// base/lnk/../brief.md cancels to base/brief.md, but the operating system
// resolves it through the link to outside/brief.md.
func TestTemplateConformanceCheckPathSymlinkBeforeDotDot(t *testing.T) {
	r := newTestRepo(t)
	base := t.TempDir()
	outside := filepath.Join(base, "outside")
	for n, c := range conformingSet(r) {
		mustWrite(t, filepath.Join(outside, n), c) // conforming, one level above the link target
	}
	mustWrite(t, filepath.Join(outside, "sub", ".keep"), "x")
	mustSymlink(t, filepath.Join(outside, "sub"), filepath.Join(base, "docs", "sdd", "lnk"))
	for _, c := range []struct{ cmd, file string }{{"check-brief", "brief.md"}, {"check-report", "report.md"}, {"check-review", "review-1.md"}} {
		p := filepath.Join(base, "docs", "sdd", "lnk") + "/../" + c.file
		args := []string{c.cmd, p}
		if c.cmd == "check-report" {
			args = []string{c.cmd, "-repo", r.Dir, p}
		}
		t.Run(c.cmd, func(t *testing.T) {
			code, out, errs := runCLI(t, args...)
			if code != 1 || out != "" || !strings.Contains(errs, "..") {
				t.Fatalf("exit %d out %q stderr %q: the file behind lnk/.. was read; want exit 1 naming '..'", code, out, errs)
			}
		})
	}
}

// F3: check-* over a symlinked docs or docs/sdd (the ancestor guard).
func TestTemplateConformanceCheckCommandsSymlinkedAncestors(t *testing.T) {
	r := newTestRepo(t)
	for _, c := range []struct{ cmd, file string }{{"check-brief", "brief.md"}, {"check-report", "report.md"}, {"check-review", "review-1.md"}} {
		args := func(p string) []string {
			if c.cmd == "check-report" {
				return []string{c.cmd, "-repo", r.Dir, p}
			}
			return []string{c.cmd, p}
		}
		t.Run(c.cmd+" docs is a symlink", func(t *testing.T) {
			root := t.TempDir()
			outside := t.TempDir()
			for n, cc := range conformingSet(r) {
				mustWrite(t, filepath.Join(outside, "sdd", "TASK-0501", n), cc)
			}
			mustSymlink(t, outside, filepath.Join(root, "docs"))
			code, _, errs := runCLI(t, args(filepath.Join(root, "docs", "sdd", "TASK-0501", c.file))...)
			if code != 1 || !strings.Contains(errs, "symlink") {
				t.Fatalf("exit %d %q, want 1 and 'symlink'", code, errs)
			}
		})
		t.Run(c.cmd+" docs/sdd is a symlink", func(t *testing.T) {
			root := t.TempDir()
			outside := t.TempDir()
			for n, cc := range conformingSet(r) {
				mustWrite(t, filepath.Join(outside, "TASK-0501", n), cc)
			}
			mustSymlink(t, outside, filepath.Join(root, "docs", "sdd"))
			code, _, errs := runCLI(t, args(filepath.Join(root, "docs", "sdd", "TASK-0501", c.file))...)
			if code != 1 || !strings.Contains(errs, "symlink") {
				t.Fatalf("exit %d %q, want 1 and 'symlink'", code, errs)
			}
		})
	}
}

// F3: -card-file goes through the same guards as -spec-file.
func TestTemplateConformanceCardFileGuards(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "docs", "sdd", "templates", "brief.md"), genTemplate)
	spec := filepath.Join(t.TempDir(), "spec.txt")
	mustWrite(t, spec, "> ok")
	run := func(card string) (int, string) {
		code, _, errs := runCLI(t, "brief", "-root", root, "-task", "TASK-0507", "-spec-file", spec, "-spec-source", "s", "-internal", "-fixture-anchor", "f", "-card-file", card)
		return code, errs
	}
	t.Run("regular card file works", func(t *testing.T) {
		card := filepath.Join(t.TempDir(), "card.txt")
		mustWrite(t, card, "TASK-0507 — Example.")
		if code, errs := run(card); code != 0 {
			t.Fatalf("exit %d %q", code, errs)
		}
	})
	t.Run("symlink", func(t *testing.T) {
		real := filepath.Join(t.TempDir(), "card.txt")
		mustWrite(t, real, "TASK-0507 — Example.")
		link := filepath.Join(t.TempDir(), "card-link.txt")
		mustSymlink(t, real, link)
		if code, errs := run(link); code != 2 || !strings.Contains(errs, "symlink") {
			t.Fatalf("exit %d %q, want 2 and 'symlink'", code, errs)
		}
	})
	t.Run("FIFO", func(t *testing.T) {
		fifo := filepath.Join(t.TempDir(), "card.fifo")
		mkfifo(t, fifo)
		var code int
		var errs string
		bounded(t, []string{fifo}, func() { code, errs = run(fifo) })
		if code != 2 || !strings.Contains(errs, "not a regular file") {
			t.Fatalf("exit %d %q, want 2 and 'not a regular file'", code, errs)
		}
	})
}
