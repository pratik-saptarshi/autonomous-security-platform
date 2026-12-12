package skillindex

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// copyTree copies a directory tree (regular files only) for fixtures.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// swapDirForSymlink replaces root/rel with a symlink to an external copy,
// optionally mutating the copy first.
func swapDirForSymlink(t *testing.T, root, rel string, mutate func(copyDir string)) {
	t.Helper()
	orig := filepath.Join(root, filepath.FromSlash(rel))
	ext := filepath.Join(t.TempDir(), "copy")
	copyTree(t, orig, ext)
	if mutate != nil {
		mutate(ext)
	}
	if err := os.RemoveAll(orig); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(ext, orig); err != nil {
		t.Skip("symlinks unsupported")
	}
}

func swapFileForSymlink(t *testing.T, root, rel string) {
	t.Helper()
	orig := filepath.Join(root, filepath.FromSlash(rel))
	b, err := os.ReadFile(orig)
	if err != nil {
		t.Fatal(err)
	}
	ext := filepath.Join(t.TempDir(), "copy")
	write(t, ext, string(b))
	os.Remove(orig)
	if err := os.Symlink(ext, orig); err != nil {
		t.Skip("symlinks unsupported")
	}
}

func TestVerifyRejectsSymlinkedDirectories(t *testing.T) {
	inject := func(c string) { write(t, filepath.Join(c, "alpha/injected.sh"), "echo pwned\n") }
	cases := []struct {
		name   string
		rel    string
		mutate func(string)
	}{
		{"lib symlink to copy with injected.sh", "skills/aep/lib", inject},
		{"lib symlink to identical copy", "skills/aep/lib", nil},
		{"skills/aep symlink", "skills/aep", nil},
		{"skills symlink", "skills", nil},
		{"index symlink", "skills/aep/index", nil},
		{"NOTICES symlink", "skills/aep/NOTICES", nil},
		{".claude symlink", ".claude", nil},
		{".claude/skills symlink", ".claude/skills", nil},
		{"master directory symlink", ".claude/skills/autonomous-secure-SDLC", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := fullFixture(t)
			swapDirForSymlink(t, f.root, c.rel, c.mutate)
			verifyContains(t, f.root, c.rel+": not a real directory")
		})
	}
}

func TestVerifyRejectsSymlinkedFiles(t *testing.T) {
	for _, rel := range []string{
		"skills/aep/MANIFEST.json", "skills/aep/routing.tsv", "skills/aep/licenses.tsv", "skills/aep/SOURCES.md",
		"skills/aep/index/plan.md", "skills/aep/NOTICES/README.md", "skills/aep/NOTICES/apache-2.0.LICENSE",
		".claude/skills/autonomous-secure-SDLC/SKILL.md",
	} {
		t.Run(rel, func(t *testing.T) {
			f := fullFixture(t)
			if rel == "skills/aep/licenses.tsv" {
				write(t, filepath.Join(f.root, rel), "# none\n")
			}
			swapFileForSymlink(t, f.root, rel)
			verifyContains(t, f.root, rel+": not a regular file")
		})
	}
}

func TestBuildRefusesToWriteThroughSymlinks(t *testing.T) {
	for _, name := range []string{"MANIFEST.json", "SOURCES.md"} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, nil)
			victim := filepath.Join(t.TempDir(), "victim")
			write(t, victim, "precious\n")
			if err := os.Symlink(victim, filepath.Join(f.out, name)); err != nil {
				t.Skip("symlinks unsupported")
			}
			err := Build(f.opts())
			if err == nil || !strings.Contains(err.Error(), "symlink") || strings.Contains(err.Error(), "not implemented") {
				t.Fatalf("err = %v, want symlink refusal", err)
			}
			if readFile(t, victim) != "precious\n" {
				t.Error("build wrote through the symlink")
			}
			if exists(filepath.Join(f.out, "lib")) {
				t.Error("partial output left behind")
			}
		})
	}
	t.Run("licenses.tsv symlink is not read", func(t *testing.T) {
		f := newFixture(t, nil)
		ext := filepath.Join(t.TempDir(), "lic")
		write(t, ext, "# empty\n")
		if err := os.Symlink(ext, filepath.Join(f.out, "licenses.tsv")); err != nil {
			t.Skip("symlinks unsupported")
		}
		err := Build(f.opts())
		if err == nil || !strings.Contains(err.Error(), "licenses.tsv") {
			t.Fatalf("err = %v, want licenses.tsv refusal", err)
		}
	})
}
