package fuzzbudget

// RED tests for the M0 fuzz budget runner (TASK-0005, A5-R1). They pin the
// inventory contract, golden-seed checking, run classification, target
// selection and the crasher-promotion check before any of it is implemented.

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	workingRow  = "./internal/fuzztargets\tFuzzManifestParse\tworking\t60\ttestdata/manifest.json"
	selftestRow = "./internal/fuzzselftest\tFuzzSelfTest\tselftest\t1\t-"
)

func invDoc(rows ...string) string {
	return "# package\tfuzz\tkind\tbudget_seconds\tseeds\n\n" + strings.Join(rows, "\n") + "\n"
}

func mustInventory(t *testing.T, doc string) *Inventory {
	t.Helper()
	inv, err := ParseInventory([]byte(doc))
	if err != nil {
		t.Fatalf("parse inventory: %v", err)
	}
	return inv
}

func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func expectProblem(t *testing.T, problems []error, substr string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p.Error(), substr) {
			return
		}
	}
	t.Fatalf("expected a problem containing %q, got %v", substr, problems)
}

func TestParseInventoryValid(t *testing.T) {
	inv := mustInventory(t, invDoc(workingRow, selftestRow))
	if len(inv.Targets) != 2 {
		t.Fatalf("targets = %d, want 2", len(inv.Targets))
	}
	if got := inv.SeedsFor("FuzzManifestParse"); len(got) != 1 || got[0] != "testdata/manifest.json" {
		t.Errorf("SeedsFor(FuzzManifestParse) = %v", got)
	}
	if got := inv.SeedsFor("FuzzSelfTest"); len(got) != 0 {
		t.Errorf("self-test seeds = %v, want none", got)
	}
	if got := inv.SeedsFor("FuzzNope"); got != nil {
		t.Errorf("unknown target seeds = %v, want nil", got)
	}
}

func TestParseInventoryRejects(t *testing.T) {
	bad := func(old, new string) string { return strings.Replace(invDoc(workingRow, selftestRow), old, new, 1) }
	cases := map[string]string{
		"empty":                  "",
		"comments only":          "# nothing here\n",
		"missing selftest":       invDoc(workingRow),
		"two selftests":          invDoc(workingRow, selftestRow, "./internal/other\tFuzzOther\tselftest\t1\t-"),
		"duplicate fuzz name":    invDoc(workingRow, workingRow, selftestRow),
		"unknown kind":           bad("\tworking\t", "\tweird\t"),
		"zero budget":            bad("\t60\t", "\t0\t"),
		"negative budget":        bad("\t60\t", "\t-5\t"),
		"budget not a number":    bad("\t60\t", "\tsoon\t"),
		"budget over cap":        bad("\t60\t", "\t601\t"),
		"working without seeds":  bad("testdata/manifest.json", "-"),
		"selftest with seeds":    strings.Replace(invDoc(workingRow, selftestRow), "selftest\t1\t-", "selftest\t1\tx", 1),
		"seed escape":            bad("testdata/manifest.json", "testdata/../x"),
		"seed absolute":          bad("testdata/manifest.json", "/etc/passwd"),
		"seed not clean":         bad("testdata/manifest.json", "testdata//manifest.json"),
		"duplicate seed":         bad("testdata/manifest.json", "testdata/manifest.json,testdata/manifest.json"),
		"empty seed element":     bad("testdata/manifest.json", "testdata/manifest.json,"),
		"package not relative":   bad("./internal/fuzztargets", "internal/fuzztargets"),
		"package escapes":        bad("./internal/fuzztargets", "./../fuzztargets"),
		"package not clean":      bad("./internal/fuzztargets", "./internal/../fuzztargets"),
		"bad fuzz name":          bad("FuzzManifestParse", "ManifestParse"),
		"wrong field count":      invDoc("./internal/x\tFuzzX\tworking\t60", selftestRow),
		"control character":      bad("testdata/manifest.json", "testdata/manifest.json\x01"),
		"leading space in field": bad("./internal/fuzztargets", " ./internal/fuzztargets"),
	}
	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseInventory([]byte(doc)); err == nil {
				t.Fatalf("%s: inventory accepted, want rejection", name)
			}
		})
	}
}

func TestLoadInventoryFailsClosed(t *testing.T) {
	root := t.TempDir()
	if _, err := LoadInventory(root); err == nil {
		t.Fatal("missing inventory accepted")
	}
	writeFile(t, root, InventoryPath, invDoc(workingRow, selftestRow))
	if _, err := LoadInventory(root); err != nil {
		t.Fatalf("valid inventory rejected: %v", err)
	}
	// A symlinked inventory is refused, not followed.
	os.Remove(filepath.Join(root, filepath.FromSlash(InventoryPath)))
	if err := os.Symlink(filepath.Join(root, "real.tsv"), filepath.Join(root, filepath.FromSlash(InventoryPath))); err != nil {
		t.Skip("symlink unsupported")
	}
	if _, err := LoadInventory(root); err == nil {
		t.Fatal("symlinked inventory accepted")
	}
}

func TestCheckSeeds(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "testdata/manifest.json", `{"schema_version":1,"fixtures":[]}`)
	inv := mustInventory(t, invDoc(workingRow, selftestRow))
	if p := CheckSeeds(root, inv); len(p) != 0 {
		t.Fatalf("baseline should pass: %v", p)
	}
	// Missing seed file.
	os.Remove(filepath.Join(root, "testdata", "manifest.json"))
	expectProblem(t, CheckSeeds(root, inv), "missing")

	// Empty seed file.
	writeFile(t, root, "testdata/manifest.json", "")
	expectProblem(t, CheckSeeds(root, inv), "empty")

	// A directory is not a seed.
	os.Remove(filepath.Join(root, "testdata", "manifest.json"))
	if err := os.MkdirAll(filepath.Join(root, "testdata", "manifest.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, CheckSeeds(root, inv), "regular file")

	// A symlink (or a symlinked parent) is refused even when it resolves.
	writeFile(t, root, "elsewhere.json", "{}")
	os.RemoveAll(filepath.Join(root, "testdata", "manifest.json"))
	if err := os.Symlink(filepath.Join(root, "elsewhere.json"), filepath.Join(root, "testdata", "manifest.json")); err != nil {
		t.Skip("symlink unsupported")
	}
	expectProblem(t, CheckSeeds(root, inv), "symlink")
}

func TestSelect(t *testing.T) {
	inv := mustInventory(t, invDoc(workingRow, selftestRow))
	got, err := inv.Select(nil)
	if err != nil || len(got) != 2 {
		t.Fatalf("Select(nil) = %v, %v", got, err)
	}
	got, err = inv.Select([]string{"FuzzSelfTest"})
	if err != nil || len(got) != 1 || got[0].Fuzz != "FuzzSelfTest" {
		t.Fatalf("Select(FuzzSelfTest) = %v, %v", got, err)
	}
	if _, err := inv.Select([]string{"FuzzNope"}); err == nil {
		t.Fatal("unknown target accepted")
	}
	if _, err := inv.Select([]string{"FuzzSelfTest", "FuzzSelfTest"}); err == nil {
		t.Fatal("duplicate selection accepted")
	}
}

func TestFuzzArgs(t *testing.T) {
	got := FuzzArgs(Target{Package: "./internal/x", Fuzz: "FuzzX", Budget: 60})
	want := []string{"test", "-run=^$", "-fuzz=^FuzzX$", "-fuzztime=60s", "-timeout=120s", "./internal/x"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("FuzzArgs = %q, want %q", got, want)
	}
	if got := ListArgs("./internal/x", "FuzzX"); strings.Join(got, " ") != "test -list ^FuzzX$ ./internal/x" {
		t.Fatalf("ListArgs = %q", got)
	}
}

func TestSelected(t *testing.T) {
	for _, c := range []struct {
		out  string
		want bool
	}{
		{"FuzzA\nFuzzB\nok\n", true},
		{"ok\n", false},
		{"FuzzAB\n", false},
		{"", false},
	} {
		if got := Selected(c.out, "FuzzA"); got != c.want {
			t.Errorf("Selected(%q) = %v, want %v", c.out, got, c.want)
		}
	}
}

func TestClassifyRun(t *testing.T) {
	cases := []struct {
		name   string
		exit   int
		output string
		marker string
		ok     bool
		reason string
	}{
		{"clean pass", 0, "PASS\nok", "", true, ""},
		{"working panic", 1, "--- FAIL\npanic: boom", "", false, "panic"},
		{"working fatal runtime", 2, "fatal error: runtime: out of memory", "", false, "limit"},
		{"zero selected is not a pass", 0, "testing: warning: no fuzz tests to fuzz\nPASS\nok", "", false, "zero selected"},
		{"runner error", -1, "", "", false, "runner"},
		{"planted detected", 1, "panic: " + MarkerForMode(ModePanic), MarkerForMode(ModePanic), true, ""},
		{"planted not detected", 0, "PASS\nok", MarkerForMode(ModePanic), false, "not detected"},
		{"planted wrong failure", 1, "panic: something else", MarkerForMode(ModePanic), false, "unexpected"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, reason := ClassifyRun(c.exit, c.output, c.marker)
			if ok != c.ok {
				t.Fatalf("ClassifyRun ok = %v, want %v (reason %q)", ok, c.ok, reason)
			}
			if c.reason != "" && !strings.Contains(reason, c.reason) {
				t.Fatalf("reason %q does not contain %q", reason, c.reason)
			}
		})
	}
}

func TestMarkersAreDistinctAndNonEmpty(t *testing.T) {
	seen := map[string]bool{}
	for _, mode := range []string{ModePanic, ModeLimitEscape, ModeNonContract} {
		m := MarkerForMode(mode)
		if m == "" || seen[m] {
			t.Fatalf("mode %q marker %q is empty or duplicated", mode, m)
		}
		seen[m] = true
	}
	if MarkerForMode("bogus") != "" {
		t.Fatal("unknown mode has a marker")
	}
}

func TestCheckCrashers(t *testing.T) {
	crasher := "go test fuzz v1\n[]byte(\"boom\")\n"
	sum := sha256.Sum256([]byte(crasher))
	hash := fmt.Sprintf("%x", sum)

	// No fuzz crash directory: nothing to check, no manifest needed.
	if p := CheckCrashers(t.TempDir()); len(p) != 0 {
		t.Fatalf("empty tree: %v", p)
	}

	root := t.TempDir()
	writeFile(t, root, "internal/x/testdata/fuzz/FuzzX/deadbeef", crasher)
	// A crasher with no manifest entry fails, and a missing manifest fails closed.
	expectProblem(t, CheckCrashers(root), "manifest")
	writeFile(t, root, "testdata/manifest.json", `{"schema_version":1,"fixtures":[]}`)
	expectProblem(t, CheckCrashers(root), "no manifest entry")

	// Promotion: a manifest entry whose sha256 is the crasher's hash.
	writeFile(t, root, "testdata/manifest.json", `{"schema_version":1,"fixtures":[{"id":"f","format":"sarif","path":"sarif/f.json","sha256":"`+hash+`","expected":{"outcome":"reject"},"provenance":"promoted from FuzzX"}]}`)
	if p := CheckCrashers(root); len(p) != 0 {
		t.Fatalf("promoted crasher reported: %v", p)
	}

	// A symlinked crasher is refused, not read through.
	if err := os.Symlink(filepath.Join(root, "elsewhere"), filepath.Join(root, "internal", "x", "testdata", "fuzz", "FuzzX", "cafe")); err != nil {
		t.Skip("symlink unsupported")
	}
	expectProblem(t, CheckCrashers(root), "regular file")
}

func TestRunnerCatchesPlantedFailures(t *testing.T) {
	inv := mustInventory(t, invDoc(workingRow, selftestRow))
	var planted []string
	r := &Runner{
		Root: t.TempDir(),
		Inv:  inv,
		Run: func(args, env []string) (int, string) {
			if len(args) > 1 && args[1] == "-list" {
				return 0, "FuzzManifestParse\nFuzzSelfTest\nok\n"
			}
			for _, e := range env {
				if strings.HasPrefix(e, SelfTestEnv+"=") {
					mode := strings.TrimPrefix(e, SelfTestEnv+"=")
					planted = append(planted, mode)
					return 1, "panic: " + MarkerForMode(mode)
				}
			}
			return 0, "PASS\nok\n"
		},
		Out: io.Discard,
	}
	if errs := r.RunAll(inv.Targets); len(errs) != 0 {
		t.Fatalf("expected all planted failures detected, got %v", errs)
	}
	if strings.Join(planted, ",") != strings.Join([]string{ModePanic, ModeLimitEscape, ModeNonContract}, ",") {
		t.Fatalf("planted runs = %v", planted)
	}
}

func TestRunnerRefusesUndetectedOrUnexpected(t *testing.T) {
	inv := mustInventory(t, invDoc(workingRow, selftestRow))
	base := func(run RunFunc) *Runner {
		return &Runner{Root: t.TempDir(), Inv: inv, Run: run, Out: io.Discard}
	}
	listOK := func(args []string) bool { return len(args) > 1 && args[1] == "-list" }

	// The planted panic is not detected: the run passes.
	noDetect := base(func(args, env []string) (int, string) {
		if listOK(args) {
			return 0, "FuzzManifestParse\nFuzzSelfTest\n"
		}
		return 0, "PASS\n"
	})
	joined := fmt.Sprint(noDetect.RunAll(inv.Targets))
	if !strings.Contains(joined, "not detected") {
		t.Fatalf("undetected planted panic accepted: %v", joined)
	}

	// A working target fails: the runner reports it.
	workingFail := base(func(args, env []string) (int, string) {
		if listOK(args) {
			return 0, "FuzzManifestParse\nFuzzSelfTest\n"
		}
		if len(args) > 0 && strings.Contains(strings.Join(args, " "), "FuzzManifestParse") {
			return 1, "panic: boom"
		}
		return 0, "PASS\n"
	})
	joined = fmt.Sprint(workingFail.RunAll(inv.Targets))
	if !strings.Contains(joined, "panic") {
		t.Fatalf("working-target panic accepted: %v", joined)
	}

	// The target does not exist: never a silent pass because go test warns.
	missing := base(func(args, env []string) (int, string) {
		if listOK(args) {
			return 0, "ok\n"
		}
		return 0, "testing: warning: no fuzz tests to fuzz\nPASS\n"
	})
	joined = fmt.Sprint(missing.RunAll(inv.Targets))
	if !strings.Contains(joined, "zero selected") {
		t.Fatalf("missing target accepted: %v", joined)
	}

	// Selecting no target at all fails.
	if errs := base(func(args, env []string) (int, string) { return 0, "" }).RunAll([]Target{}); len(errs) == 0 {
		t.Fatal("empty selection passed")
	}
}
