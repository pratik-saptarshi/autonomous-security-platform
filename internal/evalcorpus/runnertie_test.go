package evalcorpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Runner-tie guard (T10). A 'passing' entry claims its eval runs; the registry
// alone cannot show that. CheckRunnerTies reads the two places CI runs evals
// from (.github/workflows/ci.yml and scripts/eval/bootstrap.sh) and reports
// every passing entry whose runner is not one of the commands they execute.
// It proves a tie to a command line, not that the eval passes.

// TestPassingEvalRunnersAreExecutedByCI is the real-repository check.
func TestPassingEvalRunnersAreExecutedByCI(t *testing.T) {
	idx, err := LoadIndex(filepath.Join(repoRoot, filepath.FromSlash(IndexFile)))
	if err != nil {
		t.Fatalf("load index: %v", err)
	}
	passing := 0
	for _, e := range idx.Entries {
		if e.Status == StatusPassing {
			passing++
		}
	}
	if passing == 0 {
		t.Fatal("no passing entries: the guard would be vacuous")
	}
	if problems := CheckRunnerTies(repoRoot, idx); len(problems) != 0 {
		t.Fatalf("passing runners not tied to CI: %v", problems)
	}
}

// runnerIndex is a one-entry index with a passing eval and the given runner.
func runnerIndex(t *testing.T, runner string) *Index {
	t.Helper()
	return mustIndex(t, validDoc(func(e map[string]any) {
		e["status"] = "passing"
		e["runner"] = runner
		e["files"] = []string{"internal/x/x_test.go"}
	}))
}

const (
	fixtureCI = "jobs:\n" +
		"  bootstrap-eval:\n" +
		"    steps:\n" +
		"      - run: scripts/eval/bootstrap.sh\n" +
		"  go-checks:\n" +
		"    steps:\n" +
		"      - run: go test -count=1 ./... ./control-plane/...\n"
	fixtureBootstrap = "bash scripts/eval/bootgate_test.sh\n"
)

// runnerFixture is a temporary repository root with a minimal CI workflow and
// bootstrap eval.
func runnerFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, ".github/workflows/ci.yml", fixtureCI)
	writeFile(t, root, "scripts/eval/bootstrap.sh", fixtureBootstrap)
	return root
}

func hasProblem(problems []string, want string) bool {
	for _, p := range problems {
		if strings.Contains(p, want) {
			return true
		}
	}
	return false
}

func TestRunnerTieCheckerCatchesMutants(t *testing.T) {
	cases := []struct {
		name   string
		runner string
		mutate func(t *testing.T, root string)
		want   string
	}{
		{"ci.yml stops running bootstrap", "scripts/eval/bootstrap.sh",
			func(t *testing.T, root string) {
				writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  go-checks:\n    steps:\n      - run: go test ./...\n")
			},
			"ci.yml does not invoke scripts/eval/bootstrap.sh"},
		{"bootstrap stops running an eval", "scripts/eval/bootgate_test.sh",
			func(t *testing.T, root string) { writeFile(t, root, "scripts/eval/bootstrap.sh", "echo nothing\n") },
			"bootstrap.sh does not invoke scripts/eval/bootgate_test.sh"},
		{"bootstrap only mentions an eval", "scripts/eval/bootgate_test.sh",
			func(t *testing.T, root string) {
				writeFile(t, root, "scripts/eval/bootstrap.sh", "# runs scripts/eval/bootgate_test.sh\n")
			},
			"bootstrap.sh does not invoke scripts/eval/bootgate_test.sh"},
		{"go test package outside every CI pattern", "go test ./internal/evalcorpus -run TestX",
			func(t *testing.T, root string) {
				writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  bootstrap-eval:\n    steps:\n      - run: scripts/eval/bootstrap.sh\n      - run: go test ./control-plane/...\n")
			},
			"go test package ./internal/evalcorpus is not covered"},
		{"no go test invocation in ci.yml", "go test ./internal/evalcorpus",
			func(t *testing.T, root string) {
				writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  bootstrap-eval:\n    steps:\n      - run: scripts/eval/bootstrap.sh\n")
			},
			"no go test invocation"},
		{"unrecognised runner form", "cargo test -p x",
			func(t *testing.T, root string) {},
			"not a form this guard can tie to CI"},
		{"runner escapes scripts/eval", "scripts/eval/../../ci/x.sh",
			func(t *testing.T, root string) {},
			"not a clean scripts/eval/<name>.sh path"},
		{"missing ci.yml", "go test ./internal/x",
			func(t *testing.T, root string) {
				if err := os.Remove(filepath.Join(root, ".github/workflows/ci.yml")); err != nil {
					t.Fatal(err)
				}
			},
			"ci.yml"},
		{"missing bootstrap.sh", "scripts/eval/bootstrap.sh",
			func(t *testing.T, root string) {
				if err := os.Remove(filepath.Join(root, "scripts/eval/bootstrap.sh")); err != nil {
					t.Fatal(err)
				}
			},
			"bootstrap.sh"},
		{"empty ci.yml", "go test ./internal/x",
			func(t *testing.T, root string) { writeFile(t, root, ".github/workflows/ci.yml", "") },
			"ci.yml"},
		{"unparsable go test flag", "go test ./internal/x",
			func(t *testing.T, root string) {
				writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  go-checks:\n    steps:\n      - run: go test -frobnicate ./...\n")
			},
			"unsupported go test flag"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := runnerFixture(t)
			c.mutate(t, root)
			var got []string
			for _, p := range CheckRunnerTies(root, runnerIndex(t, c.runner)) {
				got = append(got, p.Error())
			}
			if !hasProblem(got, c.want) {
				t.Fatalf("no problem containing %q; got %q", c.want, got)
			}
		})
	}
}

// Forms the guard must accept, so the mutants above are not satisfied by
// blanket rejection.
func TestRunnerTieCheckerAcceptsPermittedForms(t *testing.T) {
	root := runnerFixture(t)
	for _, runner := range []string{
		"scripts/eval/bootstrap.sh",
		"scripts/eval/bootgate_test.sh",
		"go test ./internal/evalcorpus -run 'TestA|TestB'",
		"go test ./control-plane/cmd/bootgate -count=1",
		"go test -race -run TestX ./internal/y",
	} {
		if problems := CheckRunnerTies(root, runnerIndex(t, runner)); len(problems) != 0 {
			t.Errorf("%q: wrongly rejected: %v", runner, problems)
		}
	}
	// A planned entry is not tied by this guard (it makes no run claim).
	planned := mustIndex(t, validDoc(func(e map[string]any) { e["runner"] = "cargo test" }))
	if problems := CheckRunnerTies(root, planned); len(problems) != 0 {
		t.Errorf("planned entry: wrongly rejected: %v", problems)
	}
}
