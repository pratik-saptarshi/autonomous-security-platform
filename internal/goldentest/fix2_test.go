package goldentest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func symlinkOrFail(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if runtime_windows() {
			t.Skip("symlinks unavailable on windows:", err)
		}
		t.Fatalf("symlink: %v", err)
	}
}

func runtime_windows() bool { return filepath.Separator == '\\' }

// layout: root/work (cwd) with td/lnk -> ../../outside/sub, td/inlinkdir -> real,
// td/real/, td/ok.json; root/outside/{x.json,sub/}.
func fix2Layout(t *testing.T) (outside string) {
	root := t.TempDir()
	work := filepath.Join(root, "work")
	outside = filepath.Join(root, "outside")
	write(t, filepath.Join(outside, "x.json"), `{"a":1}`)
	write(t, filepath.Join(outside, "sub", "keep"), "k")
	write(t, filepath.Join(work, "td", "ok.json"), `{"a":1}`)
	write(t, filepath.Join(work, "td", "real", "keep"), "k")
	symlinkOrFail(t, filepath.Join("..", "..", "outside", "sub"), filepath.Join(work, "td", "lnk"))
	symlinkOrFail(t, "real", filepath.Join(work, "td", "inlinkdir"))
	t.Chdir(work)
	return outside
}

func TestSelfFix2DotDotThroughSymlinkRefused(t *testing.T) {
	outside := fix2Layout(t)
	// a read that would match must be refused (no data from outside); done first, before any update can alter the file
	if f := run(func(x T) { compare(x, "td/lnk/../x.json", []byte(`{"a":1}`), false, false, os.LookupEnv) }); !f.failed {
		t.Fatal("read via symlink/.. must fail closed even when content matches")
	}
	if f := run(func(x T) { compare(x, "td/lnk/../x.json", []byte(`{"a":1}`), true, false, os.LookupEnv) }); !f.failed {
		t.Fatal("byte-exact read via symlink/.. must fail closed")
	}
	paths := []string{"td/lnk/../x.json", "td/lnk/../new.json", "td/inlinkdir/../td/ok.json", "td/inlinkdir/../ok.json"}
	for _, p := range paths {
		for _, exact := range []bool{false, true} {
			for _, update := range []bool{false, true} {
				f := run(func(x T) { compare(x, p, []byte(`{"a":2}`), exact, update, okEnv()) })
				if !f.failed {
					t.Errorf("%s (exact=%v update=%v) must be refused", p, exact, update)
				}
			}
		}
	}
	if got := readStr(t, filepath.Join(outside, "x.json")); got != `{"a":1}` {
		t.Fatalf("outside file modified: %q", got)
	}
	if _, err := os.Lstat(filepath.Join(outside, "new.json")); err == nil {
		t.Fatal("outside/new.json was created through symlink/..")
	}
	if got := readStr(t, "td/ok.json"); got != `{"a":1}` {
		t.Fatalf("td/ok.json modified: %q", got)
	}
}

func TestSelfFix2UncleanPathsRefused(t *testing.T) {
	fix2Layout(t)
	// pinned: any path that is not already in Clean form is refused, including a leading "./"
	for _, p := range []string{"./td/ok.json", "td//ok.json", "td/./ok.json", "td/real/../ok.json", "td/ok.json/"} {
		if f := run(func(x T) { compare(x, p, []byte(`{"a":1}`), false, false, os.LookupEnv) }); !f.failed {
			t.Errorf("unclean path %q must be refused", p)
		}
	}
	if f := run(func(x T) { compare(x, "td/ok.json", []byte(`{"a":1}`), false, false, os.LookupEnv) }); f.failed {
		t.Fatalf("clean path must work: %s", f.out())
	}
}

func TestSelfFix2SurrogateBoundaries(t *testing.T) {
	// The escapes are assembled from halves: a source file containing a complete
	// escaped pair would be a different (literal-emoji) test.
	const (
		hi   = `\ud83d`
		lo   = `\ude00`
		HI   = `\uD83D`
		LO   = `\uDE00`
		lone = `\ud800`
	)
	wrap := func(s string) []byte { return []byte(`{"v":"` + s + `"}`) }
	pair := hi + lo
	ok := []string{
		pair,
		pair + "x",
		pair + pair,
		"a" + pair + `A`,
		HI + LO,
		pair + `\\ud800`, // escaped backslash then literal text
	}
	for _, in := range ok {
		if _, err := Canonicalize(wrap(in), nil); err != nil {
			t.Errorf("valid %s rejected: %v", in, err)
		}
	}
	out, err := Canonicalize(wrap(pair), nil)
	if err != nil || !strings.Contains(string(out), "\U0001F600") {
		t.Errorf("pair must decode to U+1F600: %q %v", out, err)
	}
	bad := []string{
		lone,
		pair + lone, // pair then lone high: needs the exact skip over the pair
		pair + `\udc00`,
		lone + `\u` + `e000`, // second escape above the low-surrogate range
		lone + `\udbff`,      // second escape is another high surrogate
		lone + `\uZZZZ`,
		pair + hi,
		hi + hi + lo,
		`x` + lone + `y`,
	}
	for _, in := range bad {
		if o, err := Canonicalize(wrap(in), nil); err == nil {
			t.Errorf("invalid %s accepted: %q", in, o)
		}
	}
}

func TestSelfFix2UpdateFileMode(t *testing.T) {
	chdirTemp(t)
	write(t, "g.json", "{}")
	if err := os.Chmod("g.json", 0o640); err != nil {
		t.Fatal(err)
	}
	if f := run(func(x T) { compare(x, "g.json", []byte(`{"a":1}`), false, true, okEnv()) }); f.failed {
		t.Fatal(f.out())
	}
	if fi, _ := os.Stat("g.json"); fi.Mode().Perm() != 0o640 {
		t.Fatalf("existing golden mode must be preserved, got %v", fi.Mode().Perm())
	}
	// a new golden is 0644 regardless of umask
	if f := run(func(x T) { compare(x, "new.json", []byte(`{"a":1}`), false, true, okEnv()) }); f.failed {
		t.Fatal(f.out())
	}
	if fi, _ := os.Stat("new.json"); fi.Mode().Perm() != 0o644 {
		t.Fatalf("new golden mode must be 0644, got %v", fi.Mode().Perm())
	}
}

func TestSelfFix2UpdateDoesNotCreateDirectories(t *testing.T) {
	chdirTemp(t)
	write(t, "td/keep", "k")
	for _, p := range []string{"td/typo/g.json", "nodir/g.json", "td/typo/deeper/g.json"} {
		if f := run(func(x T) { compare(x, p, []byte(`{"a":1}`), false, true, okEnv()) }); !f.failed {
			t.Errorf("update of %s with a missing parent must fail", p)
		}
	}
	for _, d := range []string{"td/typo", "nodir"} {
		if _, err := os.Lstat(d); err == nil {
			t.Errorf("directory %s was created", d)
		}
	}
	if f := run(func(x T) { compare(x, "td/new.json", []byte(`{"a":1}`), false, true, okEnv()) }); f.failed {
		t.Fatalf("a new golden in an existing directory must work: %s", f.out())
	}
	if got := readStr(t, "td/new.json"); got != "{\n  \"a\": 1\n}\n" {
		t.Fatalf("new golden content: %q", got)
	}
}

func TestSelfFix2GitignoreCoversTempFiles(t *testing.T) {
	b, err := os.ReadFile("../../.gitignore")
	if err != nil || !strings.Contains(string(b), ".golden-*.tmp") {
		t.Fatalf(".gitignore must list .golden-*.tmp: %v", err)
	}
}

// readGolden is the second line of defence behind checkPath: even handed an
// unchecked path, the os.Root-based read must not leave the working directory.
func TestSelfFix2ReadGoldenKernelConfinement(t *testing.T) {
	fix2Layout(t)
	for _, p := range []string{"td/lnk/../x.json", "../outside/x.json", "td/lnk/keep"} {
		if b, err := readGolden(p); err == nil {
			t.Errorf("readGolden(%q) escaped the working directory: %q", p, b)
		}
	}
	if b, err := readGolden("td/ok.json"); err != nil || string(b) != `{"a":1}` {
		t.Fatalf("in-tree read failed: %q %v", b, err)
	}
}
