package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Fix round 3. Each case asserts the specific failure line, not just exit 1.

// F1: dec.More() is false for a closing bracket, so `}}}` or `]` after the
// document used to be accepted. A second Decode must be io.EOF.
func TestNeedsRejectsTrailingDataAfterTheDocument(t *testing.T) {
	const doc = `{"a":{"result":"success"}}`
	for _, c := range []struct{ name, tail string }{
		{"closing brace", `}`},
		{"closing bracket", `]`},
		{"space then closing bracket", ` ]`},
		{"comma", `,`},
		{"garbage", `garbage`},
		{"second JSON object", `{"a":{"result":"failure"}}`},
		{"second JSON scalar", ` 1`},
	} {
		t.Run(c.name, func(t *testing.T) {
			rc, out := needs(t, doc+c.tail, "-required", "a")
			if rc != 1 || !hasLine(out, `^FAIL: needs: .*trailing data`) || hasLine(out, `^(PASS|OK)`) {
				t.Fatalf("rc=%d out=%s", rc, out)
			}
		})
	}
	// trailing whitespace is not data (GitHub-style newline) and must still pass
	for _, ws := range []string{"\n", " \n\t", "\r\n"} {
		rc, out := needs(t, doc+ws, "-required", "a")
		if rc != 0 || !hasLine(out, `^OK: needs`) {
			t.Fatalf("trailing whitespace %q: rc=%d out=%s", ws, rc, out)
		}
	}
}

// F3: duplicate keys are last-wins in encoding/json. A second "result" key
// could turn a failure into a success, so duplicates are rejected at every level.
func TestNeedsRejectsDuplicateKeysAtEveryLevel(t *testing.T) {
	for _, c := range []struct{ name, env string }{
		{"duplicate result, failure first", `{"a":{"result":"failure","result":"success"}}`},
		{"duplicate result, success first", `{"a":{"result":"success","result":"failure"}}`},
		{"duplicate job key", `{"a":{"result":"failure"},"a":{"result":"success"}}`},
		{"duplicate inside outputs", `{"a":{"result":"success","outputs":{"x":"1","x":"2"}}}`},
		{"duplicate in nested outputs value", `{"a":{"result":"success","outputs":{"x":{"k":1,"k":2}}}}`},
		{"duplicate outputs key", `{"a":{"result":"success","outputs":{},"outputs":{}}}`},
		{"case-folded result", `{"a":{"result":"failure","RESULT":"success"}}`},
		{"case-folded job key", `{"a":{"result":"success"},"A":{"result":"failure"}}`},
		{"escaped duplicate of result", `{"a":{"result":"failure","result":"success"}}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			rc, out := needs(t, c.env, "-required", "a")
			if rc != 1 || !hasLine(out, `^FAIL: needs: .*duplicate key`) || hasLine(out, `^(PASS|OK)`) {
				t.Fatalf("rc=%d out=%s", rc, out)
			}
		})
	}
	// distinct keys that merely look alike still pass: only true duplicates are refused
	rc, out := needs(t, `{"a":{"result":"success","outputs":{"x":"1","y":"2"}},"b":{"result":"success"}}`, "-required", "a,b")
	if rc != 0 || !hasLine(out, `^OK: needs`) {
		t.Fatalf("distinct keys: rc=%d out=%s", rc, out)
	}
}

// F4: a blob of only whitespace has size > 0 but carries nothing.
func TestBootRejectsWhitespaceOnlyBlob(t *testing.T) {
	for _, c := range []struct{ name, content string }{
		{"spaces", "   "},
		{"newline", "\n"},
		{"mixed", " \t\r\n \n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			rc, out := gate(t, "boot", "blob:policy="+blob(t, c.content))
			mustFail(t, rc, out, `^FAIL: policy: .*(empty|whitespace)`)
		})
	}
	if rc, out := gate(t, "boot", "blob:policy="+blob(t, " x ")); rc != 0 || !hasLine(out, `^PASS: policy`) {
		t.Fatalf("a blob with content must still pass: rc=%d %s", rc, out)
	}
}

// F9: a duplicated name used to print PASS twice and count twice.
func TestNeedsRejectsDuplicateNamesInLists(t *testing.T) {
	env := needsJSON("a", "success", "b", "success")
	for _, c := range []struct {
		name string
		args []string
		re   string
	}{
		{"required a,a", []string{"-required", "a,a,b"}, `^FAIL: a: .*duplicate`},
		{"required a,b,a", []string{"-required", "a,b,a"}, `^FAIL: a: .*duplicate`},
		{"reported b,b", []string{"-required", "a", "-reported", "b,b"}, `^FAIL: b: .*duplicate`},
	} {
		t.Run(c.name, func(t *testing.T) {
			rc, out := needs(t, env, c.args...)
			if rc != 1 || !hasLine(out, c.re) || hasLine(out, `^(PASS|OK)`) {
				t.Fatalf("rc=%d out=%s", rc, out)
			}
		})
	}
}

// F9: `scan --` with nothing after the separator is no scanner at all.
func TestScanDashDashWithNoCommandBlocks(t *testing.T) {
	out := filepath.Join(t.TempDir(), "scan.json")
	rc, o := gate(t, "scan", "-name", "sec", "-out", out, "--")
	if rc != 2 || hasLine(o, `^(PASS|OK)`) {
		t.Fatalf("rc=%d out=%s", rc, o)
	}
	if _, err := os.Lstat(out); err == nil {
		t.Fatal("an output file appeared with no scanner")
	}
}
