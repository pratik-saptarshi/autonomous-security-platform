package skillindex

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Fix round 3 (F2): an explicit empty value is not "use the default". An empty
// -root used to be read as the current directory, so `verify -root ""` verified
// whatever happened to be the working directory and printed ok.

func runCLI(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	c := Run(args, &o, &e)
	return c, o.String(), e.String()
}

func TestVerifyEmptyRootIsAUsageErrorNotTheCurrentDirectory(t *testing.T) {
	f := fullFixture(t)
	t.Chdir(f.root) // a clean, valid repo: a cwd fallback would print "ok"
	if c, o, e := runCLI("verify", "-root", f.root); c != 0 || !strings.Contains(o, "ok") {
		t.Fatalf("control: verify of the clean fixture must pass, got %d %q %q", c, o, e)
	}
	for _, args := range [][]string{
		{"verify", "-root", ""},
		{"verify", "-root="},
	} {
		c, o, e := runCLI(args...)
		if c != 2 {
			t.Errorf("%q: want usage exit 2, got %d (stdout %q stderr %q)", args, c, o, e)
		}
		if strings.Contains(o, "ok") {
			t.Errorf("%q: printed ok for an empty root: %q", args, o)
		}
		if !strings.Contains(e, "usage") {
			t.Errorf("%q: stderr should show usage, got %q", args, e)
		}
	}
}

func TestVerifyLibraryRefusesEmptyRoot(t *testing.T) {
	f := fullFixture(t)
	t.Chdir(f.root)
	got := strings.Join(Verify(""), "\n")
	if got == "" {
		t.Fatal("Verify(\"\") reported no failures: an empty root was read as the cwd")
	}
	if !strings.Contains(got, "root") || !strings.Contains(got, "empty") {
		t.Fatalf("failure should name the empty root, got %q", got)
	}
}

func TestBuildEmptyFlagsAreUsageErrorsNotDefaults(t *testing.T) {
	f := newFixture(t, nil)
	valid := []string{"build", "-src", f.src, "-pin", testPin, "-routing", f.routing, "-out", f.out}
	for _, name := range []string{"-src", "-pin", "-routing", "-out", "-upstream", "-branch"} {
		t.Run(name, func(t *testing.T) {
			work := t.TempDir()
			t.Chdir(work) // the default -out (skills/aep) would be created here
			args := append(append([]string{}, valid...), name, "")
			// last occurrence wins in package flag, so this sets the flag to ""
			c, o, e := runCLI(args...)
			if c != 2 {
				t.Fatalf("%s empty: want usage exit 2, got %d (stdout %q stderr %q)", name, c, o, e)
			}
			if strings.Contains(o, "ok") {
				t.Fatalf("%s empty: printed ok: %q", name, o)
			}
			if _, err := os.Lstat("skills"); err == nil {
				t.Fatalf("%s empty: build wrote the default output directory", name)
			}
		})
	}
}

func TestBuildLibraryRefusesEmptyDefaultedFields(t *testing.T) {
	f := newFixture(t, nil)
	for name, mut := range map[string]func(*BuildOptions){
		"out":      func(o *BuildOptions) { o.Out = "" },
		"upstream": func(o *BuildOptions) { o.Upstream = "" },
		"branch":   func(o *BuildOptions) { o.Branch = "" },
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			o := f.opts()
			mut(&o)
			err := Build(o)
			if err == nil || !strings.Contains(err.Error(), "empty") {
				t.Fatalf("Build with empty %s: want an error naming it empty, got %v", name, err)
			}
		})
	}
}
