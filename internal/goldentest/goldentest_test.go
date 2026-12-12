package goldentest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeT records failures so the harness can be tested for failing correctly.
type fakeT struct {
	failed bool
	msgs   []string
	logs   []string
}

type stopped struct{}

func (f *fakeT) Helper() {}
func (f *fakeT) Logf(format string, args ...any) {
	f.logs = append(f.logs, fmt.Sprintf(format, args...))
}
func (f *fakeT) Errorf(format string, args ...any) {
	f.failed = true
	f.msgs = append(f.msgs, fmt.Sprintf(format, args...))
}
func (f *fakeT) Fatalf(format string, args ...any) {
	f.Errorf(format, args...)
	panic(stopped{})
}
func (f *fakeT) out() string { return strings.Join(f.msgs, "\n") }

func run(fn func(T)) (f *fakeT) {
	f = &fakeT{}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(stopped); !ok {
				panic(r)
			}
		}
	}()
	fn(f)
	return f
}

func envOf(kv ...string) func(string) (string, bool) {
	m := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

const (
	findingGolden = "testdata/canonical/finding.golden.json"
	payloadGolden = "testdata/bytes/payload.golden"
	// same logical content as findingGolden, different key order, plus a volatile field
	findingGot = `{"severity":"HIGH","id":"F-1","generated_at":"2026-12-12T10:00:00Z","detail":{"z":1,"a":[1,2]}}`
	payloadOK  = `{"id":"F-1","severity":"HIGH","observed_at":"2026-01-01T00:00:00Z"}` + "\n"
)

func mustContain(t *testing.T, what, s string, subs ...string) {
	t.Helper()
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			t.Errorf("%s: missing %q in:\n%s", what, sub, s)
		}
	}
}

func TestSelfCanonicalizing(t *testing.T) {
	t.Run("identical output passes (key order and volatile fields ignored)", func(t *testing.T) {
		f := run(func(x T) { CompareCanonical(x, findingGolden, []byte(findingGot)) })
		if f.failed {
			t.Fatalf("expected pass, got: %s", f.out())
		}
	})
	t.Run("one-field change fails with unified diff and field path", func(t *testing.T) {
		got := strings.Replace(findingGot, `"HIGH"`, `"LOW"`, 1)
		f := run(func(x T) { CompareCanonical(x, findingGolden, []byte(got)) })
		if !f.failed {
			t.Fatal("expected failure on one-field change")
		}
		mustContain(t, "diff", f.out(), "$.severity", "--- ", "+++ ", "@@ ",
			`-  "severity": "HIGH"`, `+  "severity": "LOW"`)
	})
	t.Run("nested array element path", func(t *testing.T) {
		got := strings.Replace(findingGot, `[1,2]`, `[1,3]`, 1)
		f := run(func(x T) { CompareCanonical(x, findingGolden, []byte(got)) })
		if !f.failed {
			t.Fatal("expected failure")
		}
		mustContain(t, "diff", f.out(), "$.detail.a[1]")
	})
	t.Run("missing and extra fields reported", func(t *testing.T) {
		got := `{"detail":{"a":[1,2],"z":1,"extra":true},"severity":"HIGH"}`
		f := run(func(x T) { CompareCanonical(x, findingGolden, []byte(got)) })
		if !f.failed {
			t.Fatal("expected failure")
		}
		mustContain(t, "diff", f.out(), "$.id", "$.detail.extra")
	})
	t.Run("non-volatile timestamp-like field is not stripped", func(t *testing.T) {
		got := strings.Replace(findingGot, `"id":"F-1"`, `"id":"F-1","observed_at":"x"`, 1)
		f := run(func(x T) { CompareCanonical(x, findingGolden, []byte(got)) })
		if !f.failed {
			t.Fatal("observed_at is not in the strip list and must differ")
		}
	})
	t.Run("fails closed on bad input", func(t *testing.T) {
		for name, got := range map[string]string{
			"invalid json":   `{"id":`,
			"trailing data":  findingGot + ` {}`,
			"duplicate keys": `{"id":"a","id":"b"}`,
			"empty":          ``,
		} {
			f := run(func(x T) { CompareCanonical(x, findingGolden, []byte(got)) })
			if !f.failed {
				t.Errorf("%s: expected failure", name)
			}
		}
	})
	t.Run("missing golden fails", func(t *testing.T) {
		f := run(func(x T) { CompareCanonical(x, "testdata/canonical/nope.json", []byte(findingGot)) })
		if !f.failed {
			t.Fatal("missing golden must fail, never pass")
		}
	})
}

func TestSelfCanonicalize(t *testing.T) {
	a, err := Canonicalize([]byte(`{"b":1,"a":{"y":2,"x":[true,null,"s"]},"timestamp":"t"}`), VolatileFields)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Canonicalize([]byte(`{"timestamp":"other","a":{"x":[true,null,"s"],"y":2},"b":1}`), VolatileFields)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) { // harness self-test of the canonicalizer itself
		t.Fatalf("canonical forms differ:\n%s\n%s", a, b)
	}
	if strings.Contains(string(a), "timestamp") {
		t.Fatalf("volatile field not stripped: %s", a)
	}
	// stripping applies at any depth
	c, _ := Canonicalize([]byte(`{"a":[{"created_at":1,"k":1}]}`), VolatileFields)
	if strings.Contains(string(c), "created_at") {
		t.Fatalf("nested volatile field not stripped: %s", c)
	}
}

func TestSelfByteExact(t *testing.T) {
	t.Run("identical bytes pass", func(t *testing.T) {
		f := run(func(x T) { CompareByteExact(x, payloadGolden, []byte(payloadOK)) })
		if f.failed {
			t.Fatalf("expected pass: %s", f.out())
		}
	})
	t.Run("reordered keys fail byte-exact but pass canonicalizing", func(t *testing.T) {
		reordered := `{"severity":"HIGH","id":"F-1","observed_at":"2026-01-01T00:00:00Z"}` + "\n"
		f := run(func(x T) { CompareByteExact(x, payloadGolden, []byte(reordered)) })
		if !f.failed {
			t.Fatal("byte-exact must fail on reordered keys")
		}
		mustContain(t, "diff", f.out(), "--- ", "+++ ", "@@ ")
		d, err := DiffCanonical([]byte(payloadOK), []byte(reordered), nil)
		if err != nil || d != "" {
			t.Fatalf("canonicalizing mode must pass the same pair: %v %q", err, d)
		}
	})
	t.Run("timestamp differing from fixture value fails (never normalized)", func(t *testing.T) {
		got := strings.Replace(payloadOK, "2026-01-01T00:00:00Z", "2026-12-12T10:00:00Z", 1)
		f := run(func(x T) { CompareByteExact(x, payloadGolden, []byte(got)) })
		if !f.failed {
			t.Fatal("byte-exact must fail on a differing timestamp")
		}
		mustContain(t, "diff", f.out(), "2026-01-01T00:00:00Z", "2026-12-12T10:00:00Z")
		// even with observed_at on a strip list the byte-exact comparator must not strip
		if DiffExact(payloadGolden, []byte(payloadOK), []byte(got)) == "" {
			t.Fatal("DiffExact reported equal")
		}
	})
	t.Run("one-byte differences canonicalization would hide", func(t *testing.T) {
		for name, got := range map[string]string{
			"no trailing newline": strings.TrimSuffix(payloadOK, "\n"),
			"CRLF":                strings.TrimSuffix(payloadOK, "\n") + "\r\n",
			"extra space":         strings.Replace(payloadOK, `"id":`, `"id": `, 1),
			"extra newline":       payloadOK + "\n",
		} {
			f := run(func(x T) { CompareByteExact(x, payloadGolden, []byte(got)) })
			if !f.failed {
				t.Errorf("%s: byte-exact must fail", name)
			}
		}
	})
	t.Run("missing golden fails", func(t *testing.T) {
		f := run(func(x T) { CompareByteExact(x, "testdata/bytes/nope", []byte(payloadOK)) })
		if !f.failed {
			t.Fatal("missing golden must fail")
		}
	})
}

func TestSelfDiffFormat(t *testing.T) {
	want := "a\nb\nc\nd\ne\nf\ng\nh\n"
	got := "a\nb\nc\nX\ne\nf\ng\nh\n"
	d := DiffExact("g.golden", []byte(want), []byte(got))
	exp := "--- g.golden\n+++ got\n@@ -1,7 +1,7 @@\n a\n b\n c\n-d\n+X\n e\n f\n g\n"
	if !strings.HasPrefix(d, "first difference at byte 6 ") || !strings.HasSuffix(d, exp) {
		t.Fatalf("unified diff mismatch:\n%q\nwant suffix\n%q", d, exp)
	}
	d = DiffExact("g", []byte("a\nb"), []byte("a\nb\n"))
	mustContain(t, "no-newline diff", d, "\\ No newline at end of file", "@@ ")
}

func TestSelfUpdateGuard(t *testing.T) {
	cases := []struct {
		name    string
		flag    bool
		env     func(string) (string, bool)
		want    bool
		wantErr string
	}{
		{"no flag: not update", false, envOf("ASP_GOLDEN_UPDATE", "1"), false, ""},
		{"flag without env guard refused", true, envOf(), false, "ASP_GOLDEN_UPDATE"},
		{"flag with env guard allowed", true, envOf("ASP_GOLDEN_UPDATE", "1"), true, ""},
		{"wrong env guard value refused", true, envOf("ASP_GOLDEN_UPDATE", "true"), false, "ASP_GOLDEN_UPDATE"},
		{"CI=true refused even with guard", true, envOf("ASP_GOLDEN_UPDATE", "1", "CI", "true"), false, "CI"},
		{"CI=false still refused (fail closed)", true, envOf("ASP_GOLDEN_UPDATE", "1", "CI", "false"), false, "CI"},
		{"CI set but empty refused", true, envOf("ASP_GOLDEN_UPDATE", "1", "CI", ""), false, "CI"},
		{"GITHUB_ACTIONS set but empty refused", true, envOf("ASP_GOLDEN_UPDATE", "1", "GITHUB_ACTIONS", ""), false, "CI"},
		{"GITHUB_ACTIONS refused", true, envOf("ASP_GOLDEN_UPDATE", "1", "GITHUB_ACTIONS", "true"), false, "CI"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := CheckUpdate(c.flag, c.env)
			if got != c.want {
				t.Fatalf("update=%v want %v (err=%v)", got, c.want, err)
			}
			if c.wantErr == "" && err != nil {
				t.Fatalf("unexpected error %v", err)
			}
			if c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
				t.Fatalf("error %v does not mention %q", err, c.wantErr)
			}
		})
	}
}

// probe runs only when re-executed by TestSelfUpdateRefusedUnderCI. It calls the
// public API exactly as a consumer test would, with the real flag and environment.
func TestUpdateProbe(t *testing.T) {
	p := os.Getenv("ASP_GOLDENTEST_PROBE")
	if p == "" {
		t.Skip("probe only runs when re-executed by TestSelfUpdateRefusedUnderCI")
	}
	CompareCanonical(t, p, []byte(`{"changed":true}`))
}

func TestSelfUpdateRefusedUnderCI(t *testing.T) {
	dir := t.TempDir()
	golden := "x.golden.json"
	orig := "{\n  \"changed\": false\n}\n"
	if err := os.WriteFile(filepath.Join(dir, golden), []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	probe := func(env ...string) (string, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestUpdateProbe$", "-test.v", "-update-golden")
		cmd.Dir = dir
		cmd.Env = append(filteredEnv(), append([]string{"ASP_GOLDENTEST_PROBE=" + golden}, env...)...)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	for _, ci := range []string{"CI=true", "CI=1"} {
		out, err := probe("ASP_GOLDEN_UPDATE=1", ci)
		if err == nil {
			t.Fatalf("%s: update-golden run must FAIL under CI, passed:\n%s", ci, out)
		}
		mustContain(t, ci, out, "refused")
		b, _ := os.ReadFile(filepath.Join(dir, golden))
		if string(b) != orig {
			t.Fatalf("%s: golden was modified under CI: %q", ci, b)
		}
	}
	// without CI and with the guard, the same invocation updates the golden
	out, err := probe("ASP_GOLDEN_UPDATE=1")
	if err != nil {
		t.Fatalf("update with flag+guard outside CI should succeed: %v\n%s", err, out)
	}
	b, _ := os.ReadFile(filepath.Join(dir, golden))
	if string(b) != "{\n  \"changed\": true\n}\n" {
		t.Fatalf("golden not updated to canonical form: %q", b)
	}
}

func filteredEnv() []string {
	var out []string
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		switch k {
		case "CI", "GITHUB_ACTIONS", "ASP_GOLDEN_UPDATE", "ASP_GOLDENTEST_PROBE":
			continue
		}
		out = append(out, e)
	}
	return out
}

func TestSelfUpdateByteExactWritesRaw(t *testing.T) {
	dir := t.TempDir()
	golden := "p.golden"
	if err := os.WriteFile(filepath.Join(dir, golden), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	raw := "{\"b\":1,\"a\":2}\r\n"
	cmd := exec.Command(os.Args[0], "-test.run=^TestUpdateProbeExact$", "-update-golden")
	cmd.Dir = dir
	cmd.Env = append(filteredEnv(), "ASP_GOLDENTEST_PROBE="+golden, "ASP_GOLDENTEST_RAW="+raw, "ASP_GOLDEN_UPDATE=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	b, _ := os.ReadFile(filepath.Join(dir, golden))
	if string(b) != raw {
		t.Fatalf("byte-exact update must write raw bytes, got %q", b)
	}
}

func TestUpdateProbeExact(t *testing.T) {
	p := os.Getenv("ASP_GOLDENTEST_PROBE")
	if p == "" {
		t.Skip("probe only")
	}
	CompareByteExact(t, p, []byte(os.Getenv("ASP_GOLDENTEST_RAW")))
}

func TestSelfCanonicalizeRejects(t *testing.T) {
	for name, in := range map[string]string{
		"duplicate key, same value": `{"a":1,"a":1}`,
		"nested duplicate key":      `{"x":{"a":1,"a":2}}`,
		"trailing data":             `{"a":1}{"a":1}`,
		"invalid":                   `{"a":`,
		"empty":                     ``,
	} {
		if out, err := Canonicalize([]byte(in), nil); err == nil {
			t.Errorf("%s: expected error, got %q", name, out)
		}
	}
}
