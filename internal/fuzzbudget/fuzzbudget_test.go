package fuzzbudget

// Contract tests for the M0 fuzz budget runner (TASK-0005, A5-R1), including
// the independent review's fix round: enforced parent deadlines, affirmative
// campaign evidence, verified crasher promotion, bounded reads and root-bound
// containment.

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func mkdirs(t *testing.T, root string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(rel)), 0o755); err != nil {
			t.Fatal(err)
		}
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
		"controls only":          invDoc(selftestRow),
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
	// A relative escape is refused before it reaches the filesystem join.
	if _, err := LoadInventoryFile(root, "../outside.tsv"); err == nil {
		t.Fatal("escaping inventory path accepted")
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

func TestLoadInventoryRefusesSymlinkedRoot(t *testing.T) {
	real := t.TempDir()
	writeFile(t, real, InventoryPath, invDoc(workingRow, selftestRow))
	parent := t.TempDir()
	link := filepath.Join(parent, "root")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlink unsupported")
	}
	if _, err := LoadInventory(link); err == nil {
		t.Fatal("inventory read through a symlinked root accepted")
	}
}

func TestLoadInventoryBoundsRead(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, InventoryPath, strings.Repeat("#", MaxInventoryBytes+1))
	if _, err := LoadInventory(root); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("oversize inventory: want a 'too large' error, got %v", err)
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

func TestTargetDirIsContained(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "internal/x")
	got, err := TargetDir(root, "./internal/x")
	if err != nil {
		t.Fatalf("valid target dir rejected: %v", err)
	}
	if !filepath.IsAbs(got) || filepath.Base(got) != "x" {
		t.Fatalf("TargetDir = %q, want the absolute x directory", got)
	}
	for _, bad := range []string{"./internal/nope", "./internal/x/...", "./../x", "internal/x", "./internal/x/../x"} {
		if _, err := TargetDir(root, bad); err == nil {
			t.Errorf("TargetDir accepted %q", bad)
		}
	}
	// A symlinked package directory is refused, even inside the root.
	mkdirs(t, root, "elsewhere/y")
	if err := os.Symlink(filepath.Join(root, "elsewhere", "y"), filepath.Join(root, "internal", "y")); err != nil {
		t.Skip("symlink unsupported")
	}
	if _, err := TargetDir(root, "./internal/y"); err == nil {
		t.Error("symlinked package directory accepted")
	}
}

func TestFuzzArgs(t *testing.T) {
	got := FuzzArgs(Target{Package: "./internal/x", Fuzz: "FuzzX", Budget: 60})
	want := []string{"test", "-run=^$", "-fuzz=^FuzzX$", "-fuzztime=60s", "."}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("FuzzArgs = %q, want %q", got, want)
	}
	if got := ListArgs("FuzzX"); strings.Join(got, " ") != "test -list ^FuzzX$ ." {
		t.Fatalf("ListArgs = %q", got)
	}
}

func TestFuzzDeadline(t *testing.T) {
	if StartupAllowance != 60*time.Second || TeardownAllowance != 15*time.Second || ListDeadline != 60*time.Second || KillGrace != 10*time.Second {
		t.Fatalf("deadline constants changed: startup %s teardown %s list %s grace %s",
			StartupAllowance, TeardownAllowance, ListDeadline, KillGrace)
	}
	if got, want := FuzzDeadline(60), 135*time.Second; got != want {
		t.Fatalf("FuzzDeadline(60) = %s, want %s", got, want)
	}
	if FuzzDeadline(1) >= FuzzDeadline(60) {
		t.Fatal("a larger budget must have a larger deadline")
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

func TestCampaignEvidence(t *testing.T) {
	cases := []struct {
		name   string
		out    string
		execs  int64
		reason string
	}{
		{"last line wins", "fuzz: elapsed: 1s, execs: 5 (5/sec)\nfuzz: elapsed: 2s, execs: 9 (4/sec)\nPASS", 9, ""},
		{"minute format", "fuzz: elapsed: 1m0s, execs: 1234 (20/sec)\nPASS", 1234, ""},
		{"no evidence", "PASS\nok", 0, "no campaign"},
		{"no output at all (F.Skip before F.Fuzz)", "", 0, "no campaign"},
		{"zero execs", "fuzz: elapsed: 1s, execs: 0 (0/sec)", 0, "no executions"},
		{"skip marker", "--- SKIP: FuzzX\nPASS", 0, "skip"},
		{"hung", "fuzzing process hung or terminated unexpectedly", 0, "hung"},
		{"canceled", "fuzz: elapsed: 1s, execs: 5 (5/sec)\ncontext canceled", 0, "cancel"},
		{"backup timeout", "panic: test timed out after 10m0s", 0, "timed out"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			execs, err := CampaignEvidence(c.out)
			if c.reason == "" {
				if err != nil || execs != c.execs {
					t.Fatalf("CampaignEvidence = %d, %v; want %d", execs, err, c.execs)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.reason) {
				t.Fatalf("CampaignEvidence error = %v, want %q", err, c.reason)
			}
		})
	}
}

func TestClassifyRun(t *testing.T) {
	cases := []struct {
		name   string
		res    RunResult
		marker string
		ok     bool
		reason string
	}{
		{"clean campaign", RunResult{ExitCode: 0, Output: "fuzz: elapsed: 60s, execs: 100 (1/sec)\nPASS"}, "", true, ""},
		{"timeout with zero exit is still a failure", RunResult{ExitCode: 0, Output: "fuzz: elapsed: 5s, execs: 10 (2/sec)", TimedOut: true}, "", false, "deadline"},
		{"timeout with nonzero exit", RunResult{ExitCode: 1, TimedOut: true}, "", false, "deadline"},
		{"no campaign evidence", RunResult{ExitCode: 0, Output: "PASS"}, "", false, "no campaign"},
		{"skip before fuzz", RunResult{ExitCode: 0, Output: ""}, "", false, "no campaign"},
		{"working panic", RunResult{ExitCode: 1, Output: "panic: boom"}, "", false, "panic"},
		{"zero selected warning", RunResult{ExitCode: 0, Output: "testing: warning: no fuzz tests to fuzz\nPASS\nok"}, "", false, "zero selected"},
		{"planted detected", RunResult{ExitCode: 1, Output: "panic: " + MarkerForMode(ModePanic)}, MarkerForMode(ModePanic), true, ""},
		{"planted not detected", RunResult{ExitCode: 0, Output: "PASS"}, MarkerForMode(ModePanic), false, "not detected"},
		{"planted skipped", RunResult{ExitCode: 0, Output: ""}, MarkerForMode(ModePanic), false, "not detected"},
		{"planted wrong failure", RunResult{ExitCode: 1, Output: "panic: something else"}, MarkerForMode(ModePanic), false, "unexpected"},
		{"planted timeout", RunResult{ExitCode: -1, TimedOut: true}, MarkerForMode(ModePanic), false, "deadline"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, reason, _ := ClassifyRun(c.res, c.marker)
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

// manifestWith returns a one-entry corpus manifest declaring sha as a SARIF
// fixture at sarif/f.json.
func manifestWith(sha string) string {
	return `{"schema_version":1,"fixtures":[{"id":"f","format":"sarif","path":"sarif/f.json","sha256":"` + sha +
		`","expected":{"outcome":"reject"},"provenance":"promoted from FuzzX"}]}`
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

	// A declared digest is not enough: the promoted fixture must exist.
	writeFile(t, root, "testdata/manifest.json", manifestWith(hash))
	expectProblem(t, CheckCrashers(root), "missing")
	// ... and its bytes must match the declared digest.
	writeFile(t, root, "testdata/sarif/f.json", "different bytes")
	expectProblem(t, CheckCrashers(root), "mismatch")
	// Promoted: the fixture exists with the crasher's bytes.
	writeFile(t, root, "testdata/sarif/f.json", crasher)
	if p := CheckCrashers(root); len(p) != 0 {
		t.Fatalf("promoted crasher reported: %v", p)
	}

	// A symlinked crasher is refused, not read through.
	if err := os.Symlink(filepath.Join(root, "elsewhere"), filepath.Join(root, "internal", "x", "testdata", "fuzz", "FuzzX", "cafe")); err != nil {
		t.Skip("symlink unsupported")
	}
	expectProblem(t, CheckCrashers(root), "regular file")
}

func TestCheckCrashersRefusesSymlinkedCorpus(t *testing.T) {
	real := t.TempDir()
	writeFile(t, real, "testdata/manifest.json", `{"schema_version":1,"fixtures":[]}`)
	writeFile(t, real, "testdata/fuzz/FuzzX/a", "go test fuzz v1\n[]byte(\"x\")\n")

	// The root itself is a symlink.
	parent := t.TempDir()
	link := filepath.Join(parent, "root")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlink unsupported")
	}
	expectProblem(t, CheckCrashers(link), "symlink")

	// A symlinked testdata parent would be silently skipped by WalkDir.
	root := t.TempDir()
	writeFile(t, root, "keep", "x")
	if err := os.Symlink(filepath.Join(real, "testdata"), filepath.Join(root, "testdata")); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, CheckCrashers(root), "symlink")
}

func TestRetainCrashers(t *testing.T) {
	src := t.TempDir()
	crasher := "go test fuzz v1\n[]byte(\"boom\")\n"
	writeFile(t, src, "internal/x/testdata/fuzz/FuzzX/aaaa", crasher)
	writeFile(t, src, "internal/x/testdata/fuzz/FuzzX/bbbb", crasher+"second")

	dst := t.TempDir()
	retained, notes := RetainCrashers(src, dst, 8, 1<<20)
	if len(notes) != 0 || len(retained) != 2 {
		t.Fatalf("retained %v, notes %v", retained, notes)
	}
	for _, p := range retained {
		if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() {
			t.Fatalf("retained %s: %v", p, err)
		}
	}
	// A second run is idempotent.
	if again, notes := RetainCrashers(src, dst, 8, 1<<20); len(notes) != 0 || len(again) != 2 {
		t.Fatalf("second run: %v, %v", again, notes)
	}

	// The file bound is enforced and reported.
	if retained, notes := RetainCrashers(src, t.TempDir(), 1, 1<<20); len(retained) != 1 || len(notes) == 0 || !strings.Contains(notes[0].Error(), "bound") {
		t.Fatalf("bound: retained %v, notes %v", retained, notes)
	}
	// The byte bound is enforced and reported.
	if retained, notes := RetainCrashers(src, t.TempDir(), 8, 4); len(retained) != 0 || len(notes) == 0 {
		t.Fatalf("byte bound: retained %v, notes %v", retained, notes)
	}
}

func TestRunnerCatchesPlantedFailures(t *testing.T) {
	inv := mustInventory(t, invDoc(workingRow, selftestRow))
	root := t.TempDir()
	mkdirs(t, root, "internal/fuzztargets", "internal/fuzzselftest")
	var planted []string
	r := &Runner{
		Root: root,
		Inv:  inv,
		Run: func(dir string, args []string, env []string, deadline time.Duration) RunResult {
			if len(args) > 1 && args[1] == "-list" {
				return RunResult{ExitCode: 0, Output: "FuzzManifestParse\nFuzzSelfTest\nok\n"}
			}
			for _, e := range env {
				if strings.HasPrefix(e, SelfTestEnv+"=") {
					mode := strings.TrimPrefix(e, SelfTestEnv+"=")
					planted = append(planted, mode)
					return RunResult{ExitCode: 1, Output: "panic: " + MarkerForMode(mode)}
				}
			}
			return RunResult{ExitCode: 0, Output: "fuzz: elapsed: 1s, execs: 10 (10/sec)\nPASS\nok\n"}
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
	root := t.TempDir()
	mkdirs(t, root, "internal/fuzztargets", "internal/fuzzselftest")
	base := func(run RunFunc) *Runner {
		return &Runner{Root: root, Inv: inv, Run: run, Out: io.Discard}
	}
	listOK := func(args []string) bool { return len(args) > 1 && args[1] == "-list" }

	// The planted panic is not detected: the run passes.
	noDetect := base(func(dir string, args, env []string, deadline time.Duration) RunResult {
		if listOK(args) {
			return RunResult{ExitCode: 0, Output: "FuzzManifestParse\nFuzzSelfTest\n"}
		}
		return RunResult{ExitCode: 0, Output: "fuzz: elapsed: 1s, execs: 1 (1/sec)\nPASS"}
	})
	joined := fmt.Sprint(noDetect.RunAll(inv.Targets))
	if !strings.Contains(joined, "not detected") {
		t.Fatalf("undetected planted panic accepted: %v", joined)
	}

	// A working target fails: the runner reports it.
	workingFail := base(func(dir string, args, env []string, deadline time.Duration) RunResult {
		if listOK(args) {
			return RunResult{ExitCode: 0, Output: "FuzzManifestParse\nFuzzSelfTest\n"}
		}
		if strings.Contains(strings.Join(args, " "), "FuzzManifestParse") {
			return RunResult{ExitCode: 1, Output: "panic: boom"}
		}
		return RunResult{ExitCode: 0, Output: "fuzz: elapsed: 1s, execs: 1 (1/sec)\nPASS"}
	})
	joined = fmt.Sprint(workingFail.RunAll(inv.Targets))
	if !strings.Contains(joined, "panic") {
		t.Fatalf("working-target panic accepted: %v", joined)
	}

	// Exit 0 with no campaign evidence is not a pass.
	noWork := base(func(dir string, args, env []string, deadline time.Duration) RunResult {
		if listOK(args) {
			return RunResult{ExitCode: 0, Output: "FuzzManifestParse\nFuzzSelfTest\n"}
		}
		return RunResult{ExitCode: 0, Output: "PASS\nok"}
	})
	joined = fmt.Sprint(noWork.RunAll(inv.Targets))
	if !strings.Contains(joined, "no campaign") {
		t.Fatalf("no-work run accepted: %v", joined)
	}

	// A parent-deadline expiry is a failure even when Go exited 0.
	timedOut := base(func(dir string, args, env []string, deadline time.Duration) RunResult {
		if listOK(args) {
			return RunResult{ExitCode: 0, Output: "FuzzManifestParse\nFuzzSelfTest\n"}
		}
		return RunResult{ExitCode: 0, Output: "fuzz: elapsed: 1s, execs: 1 (1/sec)", TimedOut: true}
	})
	joined = fmt.Sprint(timedOut.RunAll(inv.Targets))
	if !strings.Contains(joined, "deadline") {
		t.Fatalf("timed-out run accepted: %v", joined)
	}

	// The target does not exist: never a silent pass because go test warns.
	missing := base(func(dir string, args, env []string, deadline time.Duration) RunResult {
		if listOK(args) {
			return RunResult{ExitCode: 0, Output: "ok\n"}
		}
		return RunResult{ExitCode: 0, Output: "testing: warning: no fuzz tests to fuzz\nPASS\n"}
	})
	joined = fmt.Sprint(missing.RunAll(inv.Targets))
	if !strings.Contains(joined, "zero selected") {
		t.Fatalf("missing target accepted: %v", joined)
	}

	// Selecting no target at all fails.
	if errs := base(func(dir string, args, env []string, deadline time.Duration) RunResult { return RunResult{} }).RunAll([]Target{}); len(errs) == 0 {
		t.Fatal("empty selection passed")
	}
}
