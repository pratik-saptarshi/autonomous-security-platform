package goldentest

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func okEnv() func(string) (string, bool) { return envOf("ASP_GOLDEN_UPDATE", "1") }

// chdirTemp moves into a fresh temp dir (golden paths are cwd-relative) and
// returns its path.
func chdirTemp(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	t.Chdir(d)
	return d
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readStr(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// --- 1. array length ---------------------------------------------------

func TestSelfFix1ArrayLength(t *testing.T) {
	cases := []struct{ name, want, got, path string }{
		{"longer got", `[1,2]`, `[1,2,3]`, "$: length want 2, got 3"},
		{"shorter got", `[1,2,3]`, `[1,2]`, "$: length want 3, got 2"},
		{"empty vs one", `{"a":[]}`, `{"a":[1]}`, "$.a: length want 0, got 1"},
		{"one vs empty", `{"a":[1]}`, `{"a":[]}`, "$.a: length want 1, got 0"},
		{"nested", `{"a":[[1],[1,2]]}`, `{"a":[[1],[1]]}`, "$.a[1]: length want 2, got 1"},
	}
	for _, c := range cases {
		d, err := DiffCanonical([]byte(c.want), []byte(c.got), nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if d == "" || !strings.Contains(d, c.path) {
			t.Errorf("%s: want report containing %q, got %q", c.name, c.path, d)
		}
	}
}

func TestSelfFix1ArrayLengthThroughCompare(t *testing.T) {
	chdirTemp(t)
	write(t, "g.golden.json", "{\n  \"a\": [\n    1,\n    2\n  ]\n}\n")
	f := run(func(x T) { compare(x, "g.golden.json", []byte(`{"a":[1,2,3]}`), false, false, os.LookupEnv) })
	if !f.failed {
		t.Fatal("array length mismatch must fail the test")
	}
	mustContain(t, "report", f.out(), "$.a: length want 2, got 3")
}

// --- 2a. atomic update write -------------------------------------------

func TestSelfFix1UpdateAtomic(t *testing.T) {
	dir := chdirTemp(t)
	write(t, "testdata/g.golden.json", "ORIGINAL")
	orig := renameFile
	renameFile = func(string, string) error { return os.ErrPermission }
	t.Cleanup(func() { renameFile = orig })
	f := run(func(x T) { compare(x, "testdata/g.golden.json", []byte(`{"a":1}`), false, true, okEnv()) })
	if !f.failed {
		t.Fatal("a failed write must fail the test")
	}
	if got := readStr(t, "testdata/g.golden.json"); got != "ORIGINAL" {
		t.Fatalf("original golden modified by a failed write: %q", got)
	}
	ents, _ := os.ReadDir(filepath.Join(dir, "testdata"))
	if len(ents) != 1 {
		t.Fatalf("temp file left behind: %v", ents)
	}
}

func TestSelfFix1UpdateSuccessLeavesNoTemp(t *testing.T) {
	chdirTemp(t)
	write(t, "testdata/g.golden.json", "ORIGINAL")
	f := run(func(x T) { compare(x, "testdata/g.golden.json", []byte(`{"a":1}`), false, true, okEnv()) })
	if f.failed {
		t.Fatal(f.out())
	}
	if got := readStr(t, "testdata/g.golden.json"); got != "{\n  \"a\": 1\n}\n" {
		t.Fatalf("not updated: %q", got)
	}
	ents, _ := os.ReadDir("testdata")
	if len(ents) != 1 {
		t.Fatalf("temp file left behind: %v", ents)
	}
}

// --- 2b. path confinement ----------------------------------------------

func TestSelfFix1PathConfinement(t *testing.T) {
	root := t.TempDir()
	work := filepath.Join(root, "work")
	outside := filepath.Join(root, "outside")
	write(t, filepath.Join(outside, "target"), "OUTSIDE")
	write(t, filepath.Join(work, "testdata", "inside.golden"), `{"a":1}`)
	if err := os.Symlink(filepath.Join("..", "..", "outside", "target"), filepath.Join(work, "testdata", "link.golden")); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks unavailable:", err)
		}
		t.Fatalf("symlink creation failed (skip allowed only on windows): %v", err)
	}
	if err := os.Symlink(filepath.Join("..", "..", "outside"), filepath.Join(work, "testdata", "dirlink")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("inside.golden", filepath.Join(work, "testdata", "inlink.golden")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("nowhere", filepath.Join(work, "testdata", "dangling.golden")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)

	updates := map[string]string{
		"absolute path":          filepath.Join(outside, "abs.golden"),
		"dotdot escape":          "../outside/dd.golden",
		"dotdot after clean":     "testdata/../../outside/dd2.golden",
		"symlinked file":         "testdata/link.golden",
		"symlinked dir":          "testdata/dirlink/new.golden",
		"symlink to inside file": "testdata/inlink.golden",
		"dangling symlink":       "testdata/dangling.golden",
	}
	for name, p := range updates {
		f := run(func(x T) { compare(x, p, []byte(`{"a":2}`), false, true, okEnv()) })
		if !f.failed {
			t.Errorf("update %s: must fail", name)
		}
		fe := run(func(x T) { compare(x, p, []byte("raw"), true, true, okEnv()) })
		if !fe.failed {
			t.Errorf("byte-exact update %s: must fail", name)
		}
	}
	if got := readStr(t, filepath.Join(outside, "target")); got != "OUTSIDE" {
		t.Fatalf("symlink target modified: %q", got)
	}
	for _, n := range []string{"abs.golden", "dd.golden", "dd2.golden", "new.golden"} {
		if _, err := os.Lstat(filepath.Join(outside, n)); err == nil {
			t.Errorf("file escaped to outside: %s", n)
		}
	}
	if got := readStr(t, filepath.Join("testdata", "inside.golden")); got != `{"a":1}` {
		t.Fatalf("inside target modified via symlink: %q", got)
	}
	// reads fail closed too, even when the symlink target would match
	for _, p := range []string{"testdata/inlink.golden", "testdata/link.golden", "testdata/dirlink/target", filepath.Join(outside, "target"), "../outside/target"} {
		if f := run(func(x T) { compare(x, p, []byte(`{"a":1}`), false, false, os.LookupEnv) }); !f.failed {
			t.Errorf("read of %s must fail closed", p)
		}
		if f := run(func(x T) { compare(x, p, []byte("OUTSIDE"), true, false, os.LookupEnv) }); !f.failed {
			t.Errorf("byte-exact read of %s must fail closed", p)
		}
	}
	// a plain in-tree golden still works
	if f := run(func(x T) { compare(x, "testdata/inside.golden", []byte(`{"a":1}`), false, false, os.LookupEnv) }); f.failed {
		t.Fatalf("plain golden rejected: %s", f.out())
	}
}

// --- 3. checkout bytes ---------------------------------------------------

func TestSelfFix1GoldensAreNotEOLTranslated(t *testing.T) {
	for _, d := range []string{"testdata/bytes", "testdata/canonical"} {
		b, err := os.ReadFile(filepath.Join(d, ".gitattributes"))
		if err != nil || !strings.Contains(string(b), "-text") {
			t.Errorf("%s/.gitattributes must mark goldens -text: %v %q", d, err, b)
		}
	}
	b := readStr(t, "testdata/bytes/payload.golden")
	if strings.Contains(b, "\r") || b != payloadOK {
		t.Fatalf("byte-exact golden not checked out with exact bytes: %q", b)
	}
}

// --- 4. invalid UTF-8 / surrogates ---------------------------------------

func TestSelfFix1InvalidUnicodeFailsClosed(t *testing.T) {
	bad := map[string]string{
		"invalid utf8 value":      "{\"v\":\"\xff\"}",
		"invalid utf8 key":        "{\"\xff\":1}",
		"lone high surrogate":     `{"v":"\ud800"}`,
		"lone low surrogate":      `{"v":"\udc00"}`,
		"high then non-low":       `{"v":"\ud800A"}`,
		"high then text":          `{"v":"\ud800x"}`,
		"lone surrogate in key":   `{"\ud800":1}`,
		"escaped backslash fakes": "{\"v\":\"\\\\\xff\"}",
	}
	for name, in := range bad {
		if out, err := Canonicalize([]byte(in), nil); err == nil {
			t.Errorf("%s: Canonicalize accepted %q -> %q", name, in, out)
		}
	}
	// the reviewer's probe: two different invalid bytes must not compare equal
	if d, err := DiffCanonical([]byte("{\"v\":\"\xff\"}"), []byte("{\"v\":\"\xfe\"}"), nil); err == nil && d == "" {
		t.Fatal("\\xff vs \\xfe compared equal")
	}
	good := []string{"{\"v\":\"" + `\ud83d` + `\ude00` + "\"}", "{\"v\":\"hé\"}", `{"v":"\\ud800"}`, "{\"v\":\"�\"}"}
	for _, in := range good {
		if _, err := Canonicalize([]byte(in), nil); err != nil {
			t.Errorf("valid input %q rejected: %v", in, err)
		}
	}
	// compare path
	chdirTemp(t)
	write(t, "g.json", `{"v":"x"}`)
	if f := run(func(x T) { compare(x, "g.json", []byte("{\"v\":\"\xff\"}"), false, false, os.LookupEnv) }); !f.failed {
		t.Fatal("invalid UTF-8 output must fail in canonical mode")
	}
	// byte-exact is unaffected
	write(t, "b.golden", "\xff\xfe raw")
	if f := run(func(x T) { compare(x, "b.golden", []byte("\xff\xfe raw"), true, false, os.LookupEnv) }); f.failed {
		t.Fatalf("byte-exact must accept identical invalid-UTF-8 bytes: %s", f.out())
	}
	if f := run(func(x T) { compare(x, "b.golden", []byte("\xff\xff raw"), true, false, os.LookupEnv) }); !f.failed {
		t.Fatal("byte-exact must fail on differing invalid bytes")
	}
}

// --- 5. number and scalar semantics, volatile golden, depth --------------

func TestSelfFix1NumberAndScalarSemantics(t *testing.T) {
	differ := [][2]string{
		{`1.0`, `1`}, {`1e2`, `100`}, {`-0`, `0`},
		{`9007199254740993`, `9007199254740992`},
		{`"1"`, `1`}, {`"true"`, `true`}, {`"null"`, `null`}, {`0`, `null`}, {`false`, `0`},
		{`{}`, `[]`}, {`[]`, `null`}, {`{"x":1}`, `[1]`}, {`1`, `[1]`},
	}
	for _, p := range differ {
		d, err := DiffCanonical([]byte(`{"v":`+p[0]+`}`), []byte(`{"v":`+p[1]+`}`), nil)
		if err != nil || d == "" || !strings.Contains(d, "$.v") {
			t.Errorf("%s vs %s must differ at $.v: %v %q", p[0], p[1], err, d)
		}
	}
	for _, s := range []string{`1.5`, `9007199254740993`, `"s"`, `null`, `true`} {
		in := []byte(`{"v":` + s + `}`)
		if d, err := DiffCanonical(in, in, nil); err != nil || d != "" {
			t.Errorf("%s vs itself: %v %q", s, err, d)
		}
	}
}

func TestSelfFix1VolatileKeyInGolden(t *testing.T) {
	// Designed behavior (doc.go): volatile keys are stripped from BOTH sides, so
	// a golden that contains one still matches whatever the output holds there.
	g := []byte(`{"id":1,"generated_at":"A"}`)
	for _, got := range []string{`{"id":1,"generated_at":"B"}`, `{"id":1}`} {
		if d, err := DiffCanonical(g, []byte(got), VolatileFields); err != nil || d != "" {
			t.Errorf("golden volatile key must be ignored vs %s: %v %q", got, err, d)
		}
	}
	if d, _ := DiffCanonical(g, []byte(`{"id":2,"generated_at":"A"}`), VolatileFields); d == "" {
		t.Error("non-volatile difference must still be reported")
	}
}

func TestSelfFix1NestingBound(t *testing.T) {
	nest := func(n int) []byte { return []byte(strings.Repeat("[", n) + strings.Repeat("]", n)) }
	if _, err := Canonicalize(nest(256), nil); err != nil {
		t.Fatalf("256 levels must be accepted: %v", err)
	}
	if _, err := Canonicalize(nest(257), nil); err == nil {
		t.Fatal("257 levels must be rejected")
	}
}

// --- 6. empty CI -----------------------------------------------------------

// Fix round 3 (F8) reverses the round-1 decision that an empty CI is not CI:
// the documented rule is "set to any value", so presence is what counts.
func TestSelfFix1EmptyCIIsStillCI(t *testing.T) {
	for _, kv := range [][]string{
		{"CI", "", "ASP_GOLDEN_UPDATE", "1"},
		{"GITHUB_ACTIONS", "", "ASP_GOLDEN_UPDATE", "1"},
		{"CI", "", "GITHUB_ACTIONS", "", "ASP_GOLDEN_UPDATE", "1"},
	} {
		if got, err := CheckUpdate(true, envOf(kv...)); err == nil || got {
			t.Fatalf("%q: set-but-empty must refuse: got=%v err=%v", kv, got, err)
		}
	}
	if got, err := CheckUpdate(true, envOf("ASP_GOLDEN_UPDATE", "1")); err != nil || !got {
		t.Fatalf("both absent must allow update: got=%v err=%v", got, err)
	}
}

// --- 7. update logging -----------------------------------------------------

func TestSelfFix1UpdateIsLogged(t *testing.T) {
	chdirTemp(t)
	write(t, "g.json", "{}")
	f := run(func(x T) { compare(x, "g.json", []byte(`{"a":1}`), false, true, okEnv()) })
	if f.failed || !strings.Contains(strings.Join(f.logs, "\n"), "g.json") {
		t.Fatalf("rewritten golden must be logged: failed=%v logs=%v", f.failed, f.logs)
	}
}

// --- 8. diff fallback ------------------------------------------------------

func TestSelfFix1DiffFallbackBound(t *testing.T) {
	// even lines are common, odd lines differ: the LCS path reports the common
	// lines as context; the bounded fallback is a whole replacement.
	mk := func(n int, side string) []byte {
		var s strings.Builder
		for i := 0; i < n; i++ {
			if i%2 == 0 {
				s.WriteString("common " + strings.Repeat("c", i%9) + "\n")
			} else {
				s.WriteString(side + strings.Repeat("d", i%11) + "\n")
			}
		}
		return []byte(s.String())
	}
	small := DiffExact("g", mk(100, "a"), mk(100, "b"))
	if !strings.Contains(small, "\n common") {
		t.Fatalf("below the bound the LCS diff must keep common lines as context:\n%.300s", small)
	}
	const n = 2100 // n*n cells exceeds the bound
	d := DiffExact("big", mk(n, "a"), mk(n, "b"))
	mustContain(t, "fallback diff", d, "@@ -1,2100 +1,2100 @@", "--- big")
	if strings.Contains(d, "\n common") {
		t.Fatal("fallback must be a whole replacement with no context lines")
	}
	if c := strings.Count(d, "\n-"); c != n+1 { // +1: the "--- big" header
		t.Fatalf("want %d '-' lines, got %d", n+1, c)
	}
	if c := strings.Count(d, "\n+"); c != n+1 { // +1: the "+++ got" header
		t.Fatalf("want %d '+' lines, got %d", n+1, c)
	}
}
