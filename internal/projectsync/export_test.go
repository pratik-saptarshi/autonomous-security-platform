package projectsync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportWritesOutsideRepoWithTightModes(t *testing.T) {
	root := repoFixture(t)
	out := filepath.Join(t.TempDir(), "export")
	if err := Export(root, out); err != nil {
		t.Fatalf("Export: %v", err)
	}
	dirInfo, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0o700 {
		t.Errorf("directory mode = %o, want 700", perm)
	}
	file := filepath.Join(out, "plan.json")
	fi, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("file mode = %o, want 600", perm)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "TASK-0001") || !strings.HasSuffix(string(data), "\n") {
		t.Errorf("export content = %q", data)
	}
}

func TestExportRefusesInsideRepository(t *testing.T) {
	root := repoFixture(t)
	for _, out := range []string{
		filepath.Join(root, "export"),
		root, // the repository root itself
		filepath.Join(root, "docs", "plans", "export"), // even a plan-doc directory
	} {
		if err := Export(root, out); err == nil {
			t.Errorf("Export(root, %q) = nil error; writing into the repository must be refused", out)
		}
	}
}

func TestExportRefusesSymlinkedTarget(t *testing.T) {
	root := repoFixture(t)
	outside := t.TempDir()
	link := filepath.Join(outside, "link")
	if err := os.Symlink(filepath.Join(root, "docs"), link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	if err := Export(root, link); err == nil {
		t.Error("Export through a symlinked target directory = nil error")
	}
}

func TestExportRefusesSymlinkAsOutput(t *testing.T) {
	root := repoFixture(t)
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "out-link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	if err := Export(root, link); err == nil {
		t.Fatal("Export(out = symlink) = nil error; the output itself must not be a symlink")
	}
	if _, err := os.Stat(filepath.Join(real, "plan.json")); !os.IsNotExist(err) {
		t.Errorf("export wrote through the symlink (stat err = %v)", err)
	}
}

func TestExportIsDeterministic(t *testing.T) {
	root := repoFixture(t)
	a, b := t.TempDir(), t.TempDir()
	if err := Export(root, a); err != nil {
		t.Fatal(err)
	}
	if err := Export(root, b); err != nil {
		t.Fatal(err)
	}
	da, _ := os.ReadFile(filepath.Join(a, "plan.json"))
	db, _ := os.ReadFile(filepath.Join(b, "plan.json"))
	if string(da) != string(db) {
		t.Errorf("two exports differ:\n%s\n%s", da, db)
	}
}

// Export sets modes only on directories it creates. A directory that already
// exists, whether an ancestor of the output or the output itself, keeps its mode.
func TestExportLeavesExistingDirectoryModesAlone(t *testing.T) {
	root := repoFixture(t)
	mode := func(p string) os.FileMode {
		t.Helper()
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		return fi.Mode().Perm()
	}
	shared := func(p string) string {
		t.Helper()
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}

	ancestor := shared(filepath.Join(t.TempDir(), "shared"))
	out := filepath.Join(ancestor, "a", "b")
	if err := Export(root, out); err != nil {
		t.Fatalf("Export: %v", err)
	}
	if got := mode(ancestor); got != 0o755 {
		t.Errorf("existing ancestor mode = %o, want 755", got)
	}
	for _, d := range []string{filepath.Join(ancestor, "a"), out} {
		if got := mode(d); got != 0o700 {
			t.Errorf("created directory %s mode = %o, want 700", d, got)
		}
	}

	existing := shared(filepath.Join(t.TempDir(), "existing"))
	if err := Export(root, existing); err != nil {
		t.Fatalf("Export into an existing directory: %v", err)
	}
	if got := mode(existing); got != 0o755 {
		t.Errorf("existing output mode = %o, want 755", got)
	}
	if got := mode(filepath.Join(existing, ExportFileName)); got != 0o600 {
		t.Errorf("file mode = %o, want 600", got)
	}
}

// Export replaces only a plan.json that an earlier export wrote. Any other file
// of that name is the user's and is refused untouched.
func TestExportReplacesOnlyItsOwnFile(t *testing.T) {
	root := repoFixture(t)
	for name, content := range map[string]string{
		"notes":          "OPERATOR NOTES, NOT A PLAN\n",
		"other json":     `{"name":"x"}`,
		"other schema":   `{"schema":2,"items":[]}`,
		"no items":       `{"schema":1}`,
		"extra key":      `{"schema":1,"items":[],"mine":true}`,
		"trailing bytes": `{"schema":1,"items":[]} more`,
		"empty":          "",
	} {
		out := t.TempDir()
		target := filepath.Join(out, ExportFileName)
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Export(root, out); err == nil || !strings.Contains(err.Error(), "not a previous export") {
			t.Errorf("%s: err = %v, want a refusal", name, err)
		}
		if got, err := os.ReadFile(target); err != nil || string(got) != content {
			t.Errorf("%s: file changed to %q (%v)", name, got, err)
		}
	}

	out := t.TempDir()
	for i := range 2 {
		if err := Export(root, out); err != nil {
			t.Fatalf("export %d: %v", i+1, err)
		}
	}
}
