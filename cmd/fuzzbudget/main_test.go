package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(context.Background(), args, &out, &errb)
	return code, out.String(), errb.String()
}

const cliInventory = "./internal/fuzztargets\tFuzzManifestParse\tworking\t1\ttestdata/manifest.json\n" +
	"./internal/fuzzselftest\tFuzzSelfTest\tselftest\t1\t-\n"

func TestCLIUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"bogus"}, {"run", "extra"}} {
		if code, _, errOut := runCLI(args...); code != 2 || !strings.Contains(errOut, "usage") {
			t.Errorf("args %v: code %d, stderr %q; want usage and exit 2", args, code, errOut)
		}
	}
}

func TestCLIRunFailsClosed(t *testing.T) {
	root := t.TempDir()
	if code, _, _ := runCLI("run", "-root", root); code == 0 {
		t.Fatal("missing inventory passed")
	}
	write(t, root, "eval/fuzz/budget-run/targets.tsv", cliInventory)
	write(t, root, "testdata/manifest.json", "{}")
	if code, _, errOut := runCLI("run", "-root", root, "-target", "FuzzNope"); code == 0 || !strings.Contains(errOut, "FuzzNope") {
		t.Fatalf("unknown target: code %d, stderr %q", code, errOut)
	}
	// A missing golden seed is refused before any fuzz run.
	os.Remove(filepath.Join(root, "testdata", "manifest.json"))
	if code, _, errOut := runCLI("run", "-root", root); code == 0 || !strings.Contains(errOut, "missing") {
		t.Fatalf("missing seed: code %d, stderr %q", code, errOut)
	}
}

// A controls-only inventory proves nothing about a fuzz campaign and is
// refused even though it has a self-test.
func TestCLIRunRefusesControlsOnlyInventory(t *testing.T) {
	root := t.TempDir()
	write(t, root, "eval/fuzz/budget-run/targets.tsv", "./internal/fuzzselftest\tFuzzSelfTest\tselftest\t1\t-\n")
	if code, _, errOut := runCLI("run", "-root", root); code == 0 || !strings.Contains(errOut, "working") {
		t.Fatalf("controls-only inventory: code %d, stderr %q", code, errOut)
	}
}

func TestCLICheckCrashers(t *testing.T) {
	root := t.TempDir()
	if code, _, _ := runCLI("check-crashers", "-root", root); code != 0 {
		t.Fatal("empty tree should be clean")
	}
	write(t, root, "internal/x/testdata/fuzz/FuzzX/deadbeef", "go test fuzz v1\n[]byte(\"boom\")\n")
	write(t, root, "testdata/manifest.json", `{"schema_version":1,"fixtures":[]}`)
	if code, _, errOut := runCLI("check-crashers", "-root", root); code != 1 || !strings.Contains(errOut, "no manifest entry") {
		t.Fatalf("unpromoted crasher: code %d, stderr %q", code, errOut)
	}
}

// A canceled context (the CLI's SIGINT/SIGTERM path) is a failure, never a
// pass and never a hang.
func TestCLICanceledContextIsFailure(t *testing.T) {
	root := t.TempDir()
	write(t, root, "eval/fuzz/budget-run/targets.tsv", cliInventory)
	write(t, root, "testdata/manifest.json", "{}")
	for _, dir := range []string{"internal/fuzztargets", "internal/fuzzselftest"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out, errb bytes.Buffer
	if code := run(ctx, []string{"run", "-root", root}, &out, &errb); code != 1 {
		t.Fatalf("canceled run: code %d, want 1 (stdout %q, stderr %q)", code, out.String(), errb.String())
	}
}
