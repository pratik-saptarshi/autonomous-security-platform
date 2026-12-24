//go:build unix

package modelcheck

import (
	"path/filepath"
	"strings"
	"testing"
)

// TASK-0096: the lint refuses symlinks and non-regular files (fail closed).
func TestTerminologyLintRefusesSymlinksAndNonRegularFiles(t *testing.T) {
	const clean = "package kernel\n\ntype FindingBox struct{}\n"
	cases := []struct {
		name  string
		setup func(root string)
		want  string
	}{
		{"a symlinked Go file", func(root string) {
			real := filepath.Join(t.TempDir(), "x.go")
			mustWrite(t, real, clean)
			mustSymlink(t, real, filepath.Join(root, "kernel", "x.go"))
		}, "symlink"},
		{"a symlinked directory inside a root", func(root string) {
			real := t.TempDir()
			mustWrite(t, filepath.Join(real, "x.go"), clean)
			mustSymlink(t, real, filepath.Join(root, "kernel", "linked"))
		}, "symlink"},
		{"a symlinked root", func(root string) {
			real := t.TempDir()
			mustWrite(t, filepath.Join(real, "x.go"), clean)
			mustSymlink(t, real, filepath.Join(root, "gateway"))
		}, "symlink"},
		{"a symlinked schema", func(root string) {
			real := filepath.Join(t.TempDir(), "x.schema.json")
			mustWrite(t, real, `{"properties":{}}`)
			mustSymlink(t, real, filepath.Join(root, "kernel", "x.schema.json"))
		}, "symlink"},
		{"a symlinked event catalogue", func(root string) {
			real := filepath.Join(t.TempDir(), "events.txt")
			mustWrite(t, real, "ExceptionGranted\n")
			mustSymlink(t, real, filepath.Join(root, "contracts", "events.txt"))
		}, "symlink"},
		{"a symlinked table", func(root string) {
			real := filepath.Join(t.TempDir(), "terminology.tsv")
			mustWrite(t, real, cleanTSV())
			mustSymlink(t, real, filepath.Join(root, "contexts", "terminology.tsv"))
		}, "symlink"},
		{"a symlinked configuration", func(root string) {
			real := filepath.Join(t.TempDir(), "config.json")
			mustWrite(t, real, allowCfg)
			mustSymlink(t, real, filepath.Join(root, cfgRel))
		}, "symlink"},
		{"a FIFO named like a Go file", func(root string) {
			p := filepath.Join(root, "kernel", "pipe.go")
			mustWrite(t, filepath.Join(root, "kernel", ".keep"), "x")
			mkfifo(t, p)
		}, "not a regular file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			files := baseTree()
			switch c.name {
			case "a symlinked table":
				delete(files, "contexts/terminology.tsv")
			case "a symlinked configuration":
				delete(files, cfgRel)
			}
			writeTree(t, root, files)
			c.setup(root)
			var out TermOutcome
			bounded(t, []string{filepath.Join(root, "kernel", "pipe.go")}, func() {
				out = RunTerminologyLint(root, cfgRel, func() (*TermCatalog, error) { return testCatalog(), nil })
			})
			if out.Status != TermFail || !strings.Contains(out.Reason+strings.Join(out.Findings, "\n"), c.want) {
				t.Fatalf("%+v, want FAIL mentioning %q", out, c.want)
			}
		})
	}
}
