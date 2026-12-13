package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Subprocess scanners: this test binary re-executes itself in a helper mode.
func TestMain(m *testing.M) {
	if mode := os.Getenv("BOOTGATE_HELPER_MODE"); mode != "" {
		helper(mode, os.Getenv("BOOTGATE_HELPER_OUT"))
		return
	}
	os.Exit(m.Run())
}

func helper(mode, out string) {
	switch mode {
	case "ok":
		os.WriteFile(out, []byte(`{"findings":[]}`), 0o644)
	case "exit2":
		os.WriteFile(out, []byte(`{"findings":[]}`), 0o644) // valid output must not rescue a failing scanner
		os.Exit(2)
	case "garbage":
		os.WriteFile(out, []byte("not json {"), 0o644)
	case "empty":
		os.WriteFile(out, nil, 0o644)
	case "ws":
		os.WriteFile(out, []byte("  \n\t\n"), 0o644)
	case "null":
		os.WriteFile(out, []byte("null"), 0o644)
	case "scalar":
		os.WriteFile(out, []byte("42"), 0o644)
	case "nooutput":
	case "crash":
		panic("scanner crash")
	case "hang":
		time.Sleep(30 * time.Second)
	}
	os.Exit(0)
}

func gate(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var o, e bytes.Buffer
	rc := run(args, &o, &e)
	return rc, o.String()
}

func lines(s string) []string { return strings.Split(strings.TrimRight(s, "\n"), "\n") }

func hasLine(out, re string) bool {
	r := regexp.MustCompile(re)
	for _, l := range lines(out) {
		if r.MatchString(l) {
			return true
		}
	}
	return false
}

func mustFail(t *testing.T, rc int, out, re string) {
	t.Helper()
	if rc != 1 {
		t.Fatalf("want exit 1, got %d; output:\n%s", rc, out)
	}
	if !hasLine(out, re) {
		t.Fatalf("no line matching %q in:\n%s", re, out)
	}
	if hasLine(out, `^(OK|PASS)\b.*boot gate|^OK:`) {
		t.Fatalf("pass token on a failing run:\n%s", out)
	}
}

// tempDir is t.TempDir with every symlink resolved. The gate refuses a symlink at
// any position of a path, and on macOS t.TempDir() lives under /var, itself a
// symlink to private/var: an unresolved path would fail every check for a reason
// unrelated to what it asserts. Symlink rejection itself is unchanged and is
// asserted directly in TestBootBlobDefects and TestScanRefusesStaleOutputAndSymlinks.
func tempDir(t *testing.T) string {
	t.Helper()
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve temp dir: %v", err)
	}
	return d
}

func blob(t *testing.T, content string) string {
	p := filepath.Join(tempDir(t), "policy.blob")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBootMissingBlobIsNamedFailExit1(t *testing.T) {
	rc, out := gate(t, "boot", "blob:policy="+filepath.Join(tempDir(t), "absent.blob"))
	mustFail(t, rc, out, `^FAIL: policy: .*(not exist|missing)`)
}

func TestBootPresentBlobPasses(t *testing.T) {
	rc, out := gate(t, "boot", "blob:policy="+blob(t, "x"))
	if rc != 0 || !hasLine(out, `^PASS: policy$`) || !hasLine(out, `^OK: boot gate`) {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

func TestBootBlobDefects(t *testing.T) {
	d := tempDir(t)
	good := filepath.Join(d, "good.blob")
	os.WriteFile(good, []byte("x"), 0o644)
	empty := filepath.Join(d, "empty.blob")
	os.WriteFile(empty, nil, 0o644)
	link := filepath.Join(d, "link.blob")
	if err := os.Symlink(good, link); err != nil {
		t.Skip(err)
	}
	realDir := filepath.Join(d, "real")
	os.Mkdir(realDir, 0o755)
	os.WriteFile(filepath.Join(realDir, "p.blob"), []byte("x"), 0o644)
	linkDir := filepath.Join(d, "linkdir")
	os.Symlink(realDir, linkDir)
	os.Mkdir(filepath.Join(d, "adir"), 0o755)
	for _, c := range []struct{ name, path, re string }{
		{"empty", empty, `^FAIL: policy: .*empty`},
		{"symlink", link, `^FAIL: policy: .*symlink`},
		{"symlinked parent", filepath.Join(linkDir, "p.blob"), `^FAIL: policy: .*symlink`},
		{"directory", filepath.Join(d, "adir"), `^FAIL: policy: .*not a regular file`},
	} {
		rc, out := gate(t, "boot", "blob:policy="+c.path)
		t.Run(c.name, func(t *testing.T) { mustFail(t, rc, out, c.re) })
	}
}

func TestBootStopsAtFirstFailure(t *testing.T) {
	good := blob(t, "x")
	rc, out := gate(t, "boot", "blob:first=/nonexistent/a", "blob:second=/nonexistent/b")
	mustFail(t, rc, out, `^FAIL: first: `)
	if strings.Contains(out, "second") {
		t.Fatalf("checks after the first failure must not run or print:\n%s", out)
	}
	rc, out = gate(t, "boot", "blob:one="+good, "blob:two=/nonexistent/b")
	mustFail(t, rc, out, `^FAIL: two: `)
	if !hasLine(out, `^PASS: one$`) {
		t.Fatalf("earlier pass must be reported:\n%s", out)
	}
}

func TestBootSkipReportsSkipNeverPass(t *testing.T) {
	rc, out := gate(t, "boot", "skip:lint")
	if rc != 1 {
		t.Fatalf("a skipped required check must block, rc=%d\n%s", rc, out)
	}
	if !hasLine(out, `^SKIP: lint\b`) {
		t.Fatalf("no SKIP token:\n%s", out)
	}
	if hasLine(out, `^PASS: lint`) || hasLine(out, `^OK:`) {
		t.Fatalf("pass token emitted for a skipped check:\n%s", out)
	}
	if !hasLine(out, `^FAIL: boot gate: .*skipped`) {
		t.Fatalf("aggregate must name the skip as a failure:\n%s", out)
	}
	// a skip beside a pass still blocks, and the pass stays its own line
	rc, out = gate(t, "boot", "blob:policy="+blob(t, "x"), "skip:lint")
	if rc != 1 || !hasLine(out, `^PASS: policy$`) || hasLine(out, `^PASS: lint`) || hasLine(out, `^OK:`) {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

func TestBootRejectsBadSpecsAndEmptyRun(t *testing.T) {
	rc, out := gate(t, "boot")
	mustFail(t, rc, out, `^FAIL: boot gate: no checks`)
	rc, out = gate(t, "boot", "bogus:x")
	mustFail(t, rc, out, `^FAIL: bogus:x: unknown check spec`)
	rc, out = gate(t, "boot", "blob:BAD NAME=/x")
	mustFail(t, rc, out, `^FAIL: .*invalid check name`)
	rc, out = gate(t, "boot", "blob:policy")
	mustFail(t, rc, out, `^FAIL: .*malformed`)
	good := blob(t, "x")
	rc, out = gate(t, "boot", "blob:policy="+good, "blob:policy="+good)
	mustFail(t, rc, out, `^FAIL: policy: .*duplicate`)
}

func scan(t *testing.T, mode string, extra ...string) (int, string, string) {
	t.Helper()
	out := filepath.Join(tempDir(t), "scan.json")
	t.Setenv("BOOTGATE_HELPER_MODE", mode)
	t.Setenv("BOOTGATE_HELPER_OUT", out)
	args := append([]string{"scan", "-name", "sec"}, extra...)
	args = append(args, "-out", out, "--", os.Args[0])
	rc, o := gate(t, args...)
	return rc, o, out
}

func TestScanCleanRunPasses(t *testing.T) {
	rc, out, _ := scan(t, "ok")
	if rc != 0 || !hasLine(out, `^PASS: sec\b`) {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

func TestScanErrorsBlock(t *testing.T) {
	for _, c := range []struct{ mode, re string }{
		{"exit2", `^FAIL: sec: scanner exited with status 2`},
		{"crash", `^FAIL: sec: scanner exited with status 2`}, // Go panic exits 2
		{"garbage", `^FAIL: sec: .*unparsable`},
		{"empty", `^FAIL: sec: .*empty`},
		{"null", `^FAIL: sec: .*not a JSON object or array`},
		{"scalar", `^FAIL: sec: .*not a JSON object or array`},
		{"nooutput", `^FAIL: sec: .*no output`},
	} {
		t.Run(c.mode, func(t *testing.T) {
			rc, out, _ := scan(t, c.mode)
			if rc != 1 || !hasLine(out, c.re) || hasLine(out, `^(PASS|OK)`) {
				t.Fatalf("rc=%d out=%s", rc, out)
			}
		})
	}
}

func TestScanSignalKilledScannerBlocks(t *testing.T) {
	out := filepath.Join(tempDir(t), "o.json")
	rc, o := gate(t, "scan", "-name", "sec", "-out", out, "--", "sh", "-c", "kill -s KILL $$")
	if rc != 1 || !hasLine(o, `^FAIL: sec: scanner (was killed|terminated).*signal`) || hasLine(o, `^PASS`) {
		t.Fatalf("rc=%d out=%s", rc, o)
	}
}

func TestScanScannerThatCannotStartBlocks(t *testing.T) {
	out := filepath.Join(tempDir(t), "o.json")
	rc, o := gate(t, "scan", "-name", "sec", "-out", out, "--", "/nonexistent/scanner")
	if rc != 1 || !hasLine(o, `^FAIL: sec: scanner did not start`) {
		t.Fatalf("rc=%d out=%s", rc, o)
	}
}

func TestScanTimeoutBlocks(t *testing.T) {
	t.Setenv("BOOTGATE_HELPER_MODE", "hang")
	out := filepath.Join(tempDir(t), "o.json")
	start := time.Now()
	rc, o := gate(t, "scan", "-name", "sec", "-timeout", "300ms", "-out", out, "--", os.Args[0])
	if rc != 1 || !hasLine(o, `^FAIL: sec: scanner timed out`) || time.Since(start) > 10*time.Second {
		t.Fatalf("rc=%d out=%s elapsed=%s", rc, o, time.Since(start))
	}
}

func TestScanRefusesStaleOutputAndSymlinks(t *testing.T) {
	d := tempDir(t)
	out := filepath.Join(d, "o.json")
	os.WriteFile(out, []byte(`{"findings":[]}`), 0o644)
	t.Setenv("BOOTGATE_HELPER_MODE", "nooutput")
	rc, o := gate(t, "scan", "-name", "sec", "-out", out, "--", os.Args[0])
	if rc != 1 || !hasLine(o, `^FAIL: sec: output path already exists`) {
		t.Fatalf("stale output must block (a leftover file could pass for fresh output): rc=%d %s", rc, o)
	}
	real := filepath.Join(d, "real")
	os.Mkdir(real, 0o755)
	if err := os.Symlink(real, filepath.Join(d, "ln")); err != nil {
		t.Skip(err)
	}
	t.Setenv("BOOTGATE_HELPER_MODE", "ok")
	t.Setenv("BOOTGATE_HELPER_OUT", filepath.Join(d, "ln", "o.json"))
	rc, o = gate(t, "scan", "-name", "sec", "-out", filepath.Join(d, "ln", "o.json"), "--", os.Args[0])
	if rc != 1 || !hasLine(o, `^FAIL: sec: .*symlink`) {
		t.Fatalf("symlinked output parent must block: rc=%d %s", rc, o)
	}
}

func TestScanUsageErrorsFailClosed(t *testing.T) {
	for _, args := range [][]string{
		{"scan"},
		{"scan", "-name", "sec", "-out", "/x"}, // no --
		{"scan", "-name", "sec", "-out", "/x", "--"}, // no command
		{"scan", "-out", "/x", "--", "true"},         // no name
		{"scan", "-name", "sec", "--", "true"},       // no out
	} {
		if rc, out := gate(t, args...); rc == 0 || hasLine(out, `^(PASS|OK)`) {
			t.Errorf("%q: rc=%d out=%s", args, rc, out)
		}
	}
}

func TestAggregateSkipNeverSatisfiesRequired(t *testing.T) {
	rc, out := gate(t, "aggregate", "go-checks", "policy-delta", "--", "go-checks=PASS", "policy-delta=SKIP")
	if rc != 1 || !hasLine(out, `^FAIL: policy-delta: skipped`) || !hasLine(out, `^PASS: go-checks$`) || hasLine(out, `^OK:`) {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

func TestAggregateAllPassPasses(t *testing.T) {
	rc, out := gate(t, "aggregate", "a", "b", "--", "a=PASS", "b=PASS")
	if rc != 0 || !hasLine(out, `^OK: aggregate \(2 required`) {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

func TestAggregateBlocksOnEverythingElse(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		re   string
	}{
		{"missing result", []string{"aggregate", "a", "b", "--", "a=PASS"}, `^FAIL: b: no result`},
		{"fail", []string{"aggregate", "a", "--", "a=FAIL"}, `^FAIL: a: reported FAIL`},
		{"lowercase pass", []string{"aggregate", "a", "--", "a=pass"}, `^FAIL: a: unrecognised result`},
		{"success word", []string{"aggregate", "a", "--", "a=success"}, `^FAIL: a: unrecognised result`},
		{"conflicting duplicate", []string{"aggregate", "a", "--", "a=PASS", "a=SKIP"}, `^FAIL: a: skipped`},
		{"no required", []string{"aggregate", "--", "a=PASS"}, `^FAIL: aggregate: no required`},
		{"no separator", []string{"aggregate", "a", "a=PASS"}, `^FAIL: aggregate: .*--`},
		{"malformed result", []string{"aggregate", "a", "--", "a"}, `^FAIL: .*malformed`},
	} {
		t.Run(c.name, func(t *testing.T) {
			rc, out := gate(t, c.args...)
			if rc != 1 || !hasLine(out, c.re) || hasLine(out, `^OK:`) {
				t.Fatalf("rc=%d out=%s", rc, out)
			}
		})
	}
}

func TestNotRun(t *testing.T) {
	rc, out := gate(t, "notrun", "policy-delta", filepath.Join(tempDir(t), "policy"))
	if rc != 0 || !hasLine(out, `^SKIP: policy-delta: .*did not run`) || hasLine(out, `PASS|OK`) {
		t.Fatalf("absent target must report SKIP only: rc=%d out=%s", rc, out)
	}
	d := tempDir(t)
	rc, out = gate(t, "notrun", "policy-delta", d)
	mustFail(t, rc, out, `^FAIL: policy-delta: .*exists`)
	rc, out = gate(t, "notrun", "policy-delta")
	if rc == 0 {
		t.Fatalf("usage error must not pass: %s", out)
	}
}

func TestUnknownSubcommandAndNoArgsFailClosed(t *testing.T) {
	for _, a := range [][]string{nil, {"nope"}, {"--help"}} {
		if rc, out := gate(t, a...); rc == 0 || hasLine(out, `^(PASS|OK)`) {
			t.Errorf("%q: rc=%d", a, rc)
		}
	}
}

// ---- fix round 1 ----

func needsJSON(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, `"`+pairs[i]+`":{"result":"`+pairs[i+1]+`","outputs":{}}`)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func needs(t *testing.T, env string, args ...string) (int, string) {
	t.Helper()
	t.Setenv("NEEDS", env)
	return gate(t, append([]string{"needs"}, args...)...)
}

func TestNeedsAllSuccessPassesAndReportedOnlyNeverPrintsPass(t *testing.T) {
	rc, out := needs(t, needsJSON("a", "success", "b", "success", "policy-delta", "success"),
		"-required", "a,b", "-reported", "policy-delta")
	if rc != 0 || !hasLine(out, `^OK: needs \(2 required`) || !hasLine(out, `^PASS: a$`) {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
	if !hasLine(out, `^SKIP: policy-delta: reported only`) || hasLine(out, `^PASS: policy-delta`) {
		t.Fatalf("reported-only job must print SKIP, never PASS:\n%s", out)
	}
}

func TestNeedsBlocks(t *testing.T) {
	for _, c := range []struct {
		name, env string
		args      []string
		re        string
	}{
		{"required skipped", needsJSON("a", "skipped", "r", "success"), []string{"-required", "a", "-reported", "r"}, `^FAIL: a: skipped`},
		{"required failure", needsJSON("a", "failure", "r", "success"), []string{"-required", "a", "-reported", "r"}, `^FAIL: a: job result is "failure"`},
		{"required cancelled", needsJSON("a", "cancelled", "r", "success"), []string{"-required", "a", "-reported", "r"}, `^FAIL: a: job result is "cancelled"`},
		{"required missing", needsJSON("r", "success"), []string{"-required", "a", "-reported", "r"}, `^FAIL: a: no result`},
		{"required empty result", needsJSON("a", "", "r", "success"), []string{"-required", "a", "-reported", "r"}, `^FAIL: a: job result is ""`},
		{"reported failure", needsJSON("a", "success", "r", "failure"), []string{"-required", "a", "-reported", "r"}, `^FAIL: r: job result is "failure"`},
		{"reported skipped", needsJSON("a", "success", "r", "skipped"), []string{"-required", "a", "-reported", "r"}, `^FAIL: r: job result is "skipped"`},
		{"reported missing", needsJSON("a", "success"), []string{"-required", "a", "-reported", "r"}, `^FAIL: r: no result`},
		{"unclassified job", needsJSON("a", "success", "r", "success", "zzz", "success"), []string{"-required", "a", "-reported", "r"}, `^FAIL: zzz: job is neither required nor reported`},
		{"no required", needsJSON("r", "success"), []string{"-reported", "r"}, `^FAIL: needs: no required`},
		{"name in both lists", needsJSON("a", "success"), []string{"-required", "a", "-reported", "a"}, `^FAIL: a: listed as both`},
		{"bad csv", needsJSON("a", "success"), []string{"-required", "a,,b"}, `^FAIL: needs: .*invalid`},
		{"invalid json", `{"a":`, []string{"-required", "a"}, `^FAIL: needs: .*not valid JSON`},
		{"empty env", ``, []string{"-required", "a"}, `^FAIL: needs: .*not set`},
		{"json array", `[]`, []string{"-required", "a"}, `^FAIL: needs: .*not valid JSON`},
		{"unknown field type", `{"a":{"result":5}}`, []string{"-required", "a"}, `^FAIL: needs: .*not valid JSON`},
	} {
		t.Run(c.name, func(t *testing.T) {
			rc, out := needs(t, c.env, c.args...)
			if rc != 1 || !hasLine(out, c.re) || hasLine(out, `^OK:`) {
				t.Fatalf("rc=%d out=%s", rc, out)
			}
		})
	}
}

func TestNeedsUsageErrors(t *testing.T) {
	t.Setenv("NEEDS", needsJSON("a", "success"))
	for _, args := range [][]string{{"needs"}, {"needs", "-bogus"}, {"needs", "-required", "a", "extra"}} {
		if rc, out := gate(t, args...); rc == 0 || hasLine(out, `^(PASS|OK)`) {
			t.Errorf("%q: rc=%d out=%s", args, rc, out)
		}
	}
}

// Log-line injection: untrusted text must never be able to start its own token line.
func TestNoForgedTokenLines(t *testing.T) {
	forged := "x\nPASS: policy"
	check := func(t *testing.T, rc int, out string) {
		t.Helper()
		if rc == 0 {
			t.Fatalf("must block, rc=0\n%s", out)
		}
		for _, l := range lines(out) {
			if strings.HasPrefix(l, "PASS") || strings.HasPrefix(l, "OK") {
				t.Fatalf("forged token line %q in:\n%s", l, out)
			}
		}
		if strings.Count(strings.TrimRight(out, "\n"), "\n") != 0 {
			t.Fatalf("one input must yield one line, got:\n%s", out)
		}
	}
	t.Run("blob name", func(t *testing.T) { rc, out := gate(t, "boot", "blob:"+forged+"=/dev/null"); check(t, rc, out) })
	t.Run("skip name", func(t *testing.T) { rc, out := gate(t, "boot", "skip:"+forged); check(t, rc, out) })
	t.Run("unknown spec", func(t *testing.T) { rc, out := gate(t, "boot", "bogus\nPASS: policy"); check(t, rc, out) })
	t.Run("blob path", func(t *testing.T) {
		rc, out := gate(t, "boot", "blob:policy=/no/such\nPASS: policy")
		check(t, rc, out)
	})
	t.Run("aggregate result", func(t *testing.T) {
		rc, out := gate(t, "aggregate", "a", "--", "a=PASS\nPASS: b")
		check(t, rc, out)
	})
	t.Run("aggregate required name", func(t *testing.T) {
		rc, out := gate(t, "aggregate", forged, "--", "a=PASS")
		check(t, rc, out)
	})
	t.Run("aggregate unrecognised value", func(t *testing.T) {
		rc, out := gate(t, "aggregate", "a", "--", "a=ok\nPASS: b")
		check(t, rc, out)
	})
	t.Run("scan output path", func(t *testing.T) {
		rc, out := gate(t, "scan", "-name", "sec", "-out", "/no/such\nPASS: sec/o.json", "--", "true")
		check(t, rc, out)
	})
	t.Run("needs job name", func(t *testing.T) {
		rc, out := needs(t, `{"a\nPASS: b":{"result":"success"}}`, "-required", "a")
		check(t, rc, out)
	})
	t.Run("needs result value", func(t *testing.T) {
		rc, out := needs(t, `{"a":{"result":"x\nPASS: b"}}`, "-required", "a")
		check(t, rc, out)
	})
	t.Run("notrun name is rejected", func(t *testing.T) {
		if rc, out := gate(t, "notrun", forged, "/no/such"); rc == 0 || hasLine(out, `^PASS`) {
			t.Fatalf("rc=%d %s", rc, out)
		}
	})
}

func TestScanNameValidation(t *testing.T) {
	d := tempDir(t)
	for _, n := range []string{"BAD NAME", "UPPER", "x\nPASS: y", "-lead", "a/b", strings.Repeat("a", 65)} {
		out := filepath.Join(d, "o.json")
		// a scanner that would SUCCEED with valid output: only name validation can stop it
		t.Setenv("BOOTGATE_HELPER_MODE", "ok")
		t.Setenv("BOOTGATE_HELPER_OUT", out)
		rc, o := gate(t, "scan", "-name", n, "-out", out, "--", os.Args[0])
		if rc == 0 || hasLine(o, `^(PASS|OK)`) {
			t.Errorf("name %q accepted: rc=%d %s", n, rc, o)
		}
		if _, err := os.Lstat(out); err == nil {
			t.Errorf("name %q: scanner ran despite invalid name", n)
		}
	}
}

// ---- fix round 2: no in-band sentinel may mean "ok" ----

func TestAggregateRejectsEveryNonPASSValueByName(t *testing.T) {
	long := strings.Repeat("A", 5000)
	for _, c := range []struct {
		name string
		args []string
		re   string
		noOK string // this name must never get a PASS line
	}{
		{"empty value", []string{"aggregate", "security", "--", "security="}, `^FAIL: security: unrecognised result ""`, "security"},
		{"empty value beside a pass", []string{"aggregate", "a", "b", "--", "a=PASS", "b="}, `^FAIL: b: unrecognised result ""`, "b"},
		{"whitespace only", []string{"aggregate", "security", "--", "security= "}, `^FAIL: security: unrecognised result " "`, "security"},
		{"tab only", []string{"aggregate", "security", "--", "security=\t"}, `^FAIL: security: unrecognised result "\\t"`, "security"},
		{"missing equals", []string{"aggregate", "security", "--", "security"}, `^FAIL: security: malformed result`, "security"},
		{"duplicate with one empty", []string{"aggregate", "security", "--", "security=PASS", "security="}, `^FAIL: security: unrecognised result ""`, "security"},
		{"duplicate empty first", []string{"aggregate", "security", "--", "security=", "security=PASS"}, `^FAIL: security: unrecognised result ""`, "security"},
		{"lowercase pass", []string{"aggregate", "security", "--", "security=pass"}, `^FAIL: security: unrecognised result "pass"`, "security"},
		{"trailing space", []string{"aggregate", "security", "--", "security=PASS "}, `^FAIL: security: unrecognised result "PASS "`, "security"},
		{"double equals", []string{"aggregate", "security", "--", "security==PASS"}, `^FAIL: security: unrecognised result "=PASS"`, "security"},
		{"very long value", []string{"aggregate", "security", "--", "security=" + long}, `^FAIL: security: unrecognised result`, "security"},
		{"unrequired name with empty value", []string{"aggregate", "a", "--", "a=PASS", "extra="}, `^FAIL: extra: unrecognised result ""`, "extra"},
		{"unrequired name with bad value", []string{"aggregate", "a", "--", "a=PASS", "extra=yes"}, `^FAIL: extra: unrecognised result "yes"`, "extra"},
		{"empty result name", []string{"aggregate", "a", "--", "a=PASS", "=PASS"}, `^FAIL: .*malformed`, ""},
		{"empty required name", []string{"aggregate", "", "--", "a=PASS"}, `^FAIL: .*invalid check name`, ""},
		{"second separator", []string{"aggregate", "a", "--", "a=PASS", "--", "b=PASS"}, `^FAIL: .*malformed`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			rc, out := gate(t, c.args...)
			if rc != 1 || !hasLine(out, c.re) || hasLine(out, `^OK:`) {
				t.Fatalf("rc=%d out=%.300s", rc, out)
			}
			if c.noOK != "" && hasLine(out, `^PASS: `+c.noOK+`$`) {
				t.Fatalf("PASS line for %s despite a bad value:\n%.300s", c.noOK, out)
			}
			for _, l := range lines(out) {
				if len(l) > 200 {
					t.Fatalf("unbounded output line (%d bytes)", len(l))
				}
			}
		})
	}
}

func TestBootEmptyBlobPathIsNamedNotAFileCheck(t *testing.T) {
	rc, out := gate(t, "boot", "blob:policy=")
	mustFail(t, rc, out, `^FAIL: policy: .*empty path`)
}

func TestNotRunRejectsEmptyOrPaddedTarget(t *testing.T) {
	for _, p := range []string{"", " ", "policy ", " policy", "\t"} {
		rc, out := gate(t, "notrun", "policy-delta", p)
		if rc == 0 || hasLine(out, `^SKIP`) || !hasLine(out, `^FAIL: policy-delta: .*target path`) {
			t.Errorf("target %q: rc=%d out=%s (an empty target must not be reported as absent)", p, rc, out)
		}
	}
}

func TestNeedsRequiresAnExactLowercaseResultField(t *testing.T) {
	for _, c := range []struct{ name, env, re string }{
		{"empty object", `{"a":{}}`, `^FAIL: a: .*no "result" field`},
		{"upper-case key", `{"a":{"RESULT":"success"}}`, `^FAIL: a: .*no "result" field`},
		{"capitalised key", `{"a":{"Result":"success"}}`, `^FAIL: a: .*no "result" field`},
		{"only outputs", `{"a":{"outputs":{}}}`, `^FAIL: a: .*no "result" field`},
		{"null job", `{"a":null}`, `^FAIL: needs: .*not valid JSON`},
		{"null result", `{"a":{"result":null}}`, `^FAIL: needs: .*not valid JSON`},
		{"number result", `{"a":{"result":5}}`, `^FAIL: needs: .*not valid JSON`},
		{"empty top-level object", `{}`, `^FAIL: a: no result`},
	} {
		t.Run(c.name, func(t *testing.T) {
			rc, out := needs(t, c.env, "-required", "a")
			if rc != 1 || !hasLine(out, c.re) || hasLine(out, `^(PASS|OK)`) {
				t.Fatalf("rc=%d out=%s", rc, out)
			}
		})
	}
	// real GitHub shape (extra "outputs") still passes
	rc, out := needs(t, `{"a":{"result":"success","outputs":{"x":"1"}}}`, "-required", "a")
	if rc != 0 || !hasLine(out, `^OK: needs`) {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
	t.Setenv("NEEDS", `{"a":{"result":"success"}}`)
	if rc, out := gate(t, "needs", "-env", "", "-required", "a"); rc == 0 || hasLine(out, `^(PASS|OK)`) {
		t.Fatalf("empty -env name: rc=%d %s", rc, out)
	}
}

func TestScanEmptyCommandAndWhitespaceOutputBlock(t *testing.T) {
	d := tempDir(t)
	rc, o := gate(t, "scan", "-name", "sec", "-out", filepath.Join(d, "a.json"), "--", "")
	if rc != 1 || !hasLine(o, `^FAIL: sec: scanner did not start`) {
		t.Fatalf("empty command: rc=%d %s", rc, o)
	}
	out := filepath.Join(d, "b.json")
	t.Setenv("BOOTGATE_HELPER_MODE", "ws")
	t.Setenv("BOOTGATE_HELPER_OUT", out)
	rc, o = gate(t, "scan", "-name", "sec", "-out", out, "--", os.Args[0])
	if rc != 1 || !hasLine(o, `^FAIL: sec: .*(unparsable|empty)`) || hasLine(o, `^PASS`) {
		t.Fatalf("whitespace-only output: rc=%d %s", rc, o)
	}
}
