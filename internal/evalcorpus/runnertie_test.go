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

// TestRunsScriptDoesNotCountMentions: the matcher stays conservative. A
// comment, an argument or a conditional wrapper is not counted as an
// invocation of the script itself; the one-hop helper chain in
// CheckRunnerTies covers a real helper invocation.
func TestRunsScriptDoesNotCountMentions(t *testing.T) {
	cases := map[string]bool{
		"      - run: scripts/eval/bootstrap.sh\n":                                                         true,
		"      - run: bash scripts/eval/bootstrap.sh\n":                                                    true,
		"      - run: echo scripts/eval/bootstrap.sh\n":                                                    false,
		"# runs scripts/eval/bootstrap.sh\n":                                                               false,
		"      - run: |\n          if scripts/eval/bootstrap.sh; then\n            echo 0\n          fi\n": false,
	}
	for text, want := range cases {
		if got := runsScript(text, "scripts/eval/bootstrap.sh"); got != want {
			t.Errorf("runsScript(%q) = %v, want %v", text, got, want)
		}
	}
}

// TestRunnerTieFollowsOneEvalHelperHop: CI may invoke a scripts/eval helper
// that invokes the runner, as the bootstrap verdict handoff does. The hop is
// exact and one level deep; a comment or a quoted mention is not an invocation.
func TestRunnerTieFollowsOneEvalHelperHop(t *testing.T) {
	root := runnerFixture(t)
	writeFile(t, root, "scripts/eval/record-verdict.sh", "scripts/eval/bootstrap.sh || status=$?\n")
	writeFile(t, root, ".github/workflows/ci.yml",
		"jobs:\n  bootstrap-eval:\n    steps:\n      - run: scripts/eval/record-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\"\n  go-checks:\n    steps:\n      - run: go test -count=1 ./... ./control-plane/...\n")
	if problems := CheckRunnerTies(root, runnerIndex(t, "scripts/eval/bootstrap.sh")); len(problems) != 0 {
		t.Fatalf("helper chain not followed: %v", problems)
	}
	// A mention that is not an invocation must not tie.
	writeFile(t, root, ".github/workflows/ci.yml",
		"jobs:\n  bootstrap-eval:\n    steps:\n      # scripts/eval/record-verdict.sh\n      - run: echo scripts/eval/record-verdict.sh\n  go-checks:\n    steps:\n      - run: go test -count=1 ./... ./control-plane/...\n")
	if problems := CheckRunnerTies(root, runnerIndex(t, "scripts/eval/bootstrap.sh")); len(problems) == 0 {
		t.Fatal("a comment or argument mention was accepted as an invocation")
	}
	// The same rule applies at the helper hop: a comment or an argument in the
	// helper body is not an invocation.
	writeFile(t, root, ".github/workflows/ci.yml",
		"jobs:\n  bootstrap-eval:\n    steps:\n      - run: scripts/eval/record-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\"\n  go-checks:\n    steps:\n      - run: go test -count=1 ./... ./control-plane/...\n")
	for _, body := range []string{
		"# bash scripts/eval/bootstrap.sh\n",
		"echo scripts/eval/bootstrap.sh\n",
	} {
		writeFile(t, root, "scripts/eval/record-verdict.sh", body)
		if problems := CheckRunnerTies(root, runnerIndex(t, "scripts/eval/bootstrap.sh")); len(problems) == 0 {
			t.Fatalf("helper body %q was accepted as an invocation", body)
		}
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

// rustFixtureCI is fixtureCI plus a rust-checks job that runs the whole Rust
// workspace, the form ci.yml uses today.
const rustFixtureCI = fixtureCI +
	"  rust-checks:\n" +
	"    steps:\n" +
	"      - run: cargo test --locked --manifest-path rust/Cargo.toml\n"

// makeRustWorkspace writes, under root, a two-member Rust workspace with a
// tested parsers package (one ignored test) and an untested worker-runner, plus
// the CI job above.
func makeRustWorkspace(t *testing.T, root string) {
	t.Helper()
	writeFile(t, root, ".github/workflows/ci.yml", rustFixtureCI)
	writeFile(t, root, "rust/Cargo.toml", "[workspace]\nresolver = \"2\"\nmembers = [\"parsers\", \"worker-runner\"]\n")
	writeFile(t, root, "rust/parsers/Cargo.toml", "[package]\nname = \"parsers\"\nversion = \"0.0.0\"\n")
	writeFile(t, root, "rust/parsers/src/lib.rs",
		"#[cfg(test)]\nmod tests {\n    #[test]\n    fn golden_selftest_unit() {}\n\n    #[test]\n    #[ignore = \"slow\"]\n    fn ignored_slow() {}\n}\n")
	writeFile(t, root, "rust/parsers/tests/golden_selftest.rs", "#[test]\nfn golden_selftest_integration() {}\n")
	writeFile(t, root, "rust/worker-runner/Cargo.toml", "[package]\nname = \"worker-runner\"\nversion = \"0.0.0\"\n")
	writeFile(t, root, "rust/worker-runner/src/main.rs", "fn main() {}\n")
}

// rustRunnerFixture is runnerFixture plus makeRustWorkspace.
func rustRunnerFixture(t *testing.T) string {
	t.Helper()
	root := runnerFixture(t)
	makeRustWorkspace(t, root)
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
		{"unrecognised runner form", "cargo fmt --check",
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

		// A -run pattern that names no real test runs nothing and exits 0, so a
		// 'passing' entry carrying it would be vacuous.
		{"-run matches no test", "go test ./internal/evalcorpus -run TestGoneGoneGone",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
			},
			"matches no top-level test"},
		{"-run matches only a underscore-prefixed file", "go test ./internal/evalcorpus -run TestHidden",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/_x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestHidden(t *testing.T) {}\n")
			},
			"matches no top-level test"},
		{"-run matches only a dot-prefixed file", "go test ./internal/evalcorpus -run TestDot",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/.x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestDot(t *testing.T) {}\n")
			},
			"matches no top-level test"},
		{"-run matches only a build-constrained test", "go test ./internal/evalcorpus -run TestLinuxOnly",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/x_test.go", "//go:build linux\n\npackage evalcorpus\n\nimport \"testing\"\n\nfunc TestLinuxOnly(t *testing.T) {}\n")
			},
			"build constraints"},
		{"-run matches only a platform-suffixed test", "go test ./internal/evalcorpus -run TestWindowsOnly",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/x_windows_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestWindowsOnly(t *testing.T) {}\n")
			},
			"build constraints"},
		{"-run pattern is not a valid regexp", "go test ./internal/evalcorpus -run 'Test['",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
			},
			"invalid -run"},
		{"-run against a recursive package pattern", "go test ./... -run TestA",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
			},
			"recursive package pattern"},
		{"-run with a missing package directory", "go test ./internal/nope -run TestA",
			func(t *testing.T, root string) {},
			"does not exist"},
		// A -run filter in CI means CI does not run the whole package: an eval
		// selecting a different test is not tied to it.
		{"-run not selected by CI's -run", "go test ./internal/evalcorpus -run TestB",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\nfunc TestB(t *testing.T) {}\n")
				writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  bootstrap-eval:\n    steps:\n      - run: scripts/eval/bootstrap.sh\n  go-checks:\n    steps:\n      - run: go test ./internal/evalcorpus -run TestA\n")
			},
			"does not select"},
		{"-run without a pattern", "go test ./internal/evalcorpus -run",
			func(t *testing.T, root string) {
				writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
			},
			"needs a pattern"},

		// Cargo runners are tied to the Rust workspace, the CI cargo test
		// invocation of it, and the tests the filter actually selects.
		{"cargo runner without a CI cargo invocation", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, ".github/workflows/ci.yml", fixtureCI)
			},
			"not covered by any ci.yml cargo test invocation"},
		{"cargo runner names a package outside the workspace", "cargo test -p ghost golden_selftest",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"not a member of the Rust workspace"},
		{"cargo runner filter matches no test", "cargo test -p parsers no_such_test",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"matches no runnable #[test] function"},
		{"cargo runner filter matches only an ignored test", "cargo test -p parsers ignored_slow",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"selects the ignored test"},
		{"cargo runner package not run by CI", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, ".github/workflows/ci.yml", fixtureCI+
					"  rust-checks:\n    steps:\n      - run: cargo test --locked --manifest-path rust/Cargo.toml -p worker-runner\n")
			},
			"not covered by any ci.yml cargo test invocation"},
		{"cargo CI filter excludes the eval's tests", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, ".github/workflows/ci.yml", fixtureCI+
					"  rust-checks:\n    steps:\n      - run: cargo test --locked --manifest-path rust/Cargo.toml other_filter\n")
			},
			"filter that does not select"},
		{"cargo runner has an unsupported flag", "cargo test -p parsers --no-run golden_selftest",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"unsupported cargo test flag"},
		{"cargo runner has two filters", "cargo test -p parsers a b",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"at most one filter"},
		{"cargo runner has an empty filter", "cargo test -p parsers ''",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"filter is empty"},
		{"cargo CI invocation names another workspace", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, ".github/workflows/ci.yml", fixtureCI+
					"  rust-checks:\n    steps:\n      - run: cargo test --locked --manifest-path kernel/Cargo.toml\n")
			},
			"not covered by any ci.yml cargo test invocation"},

		// The runner's own manifest argument is validated, not just CI's.
		{"cargo runner names a foreign manifest", "cargo test --manifest-path other/Cargo.toml -p parsers golden_selftest",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"is not the Rust workspace"},
		{"cargo runner manifest is empty", "cargo test --manifest-path '' -p parsers golden_selftest",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"manifest-path"},
		{"cargo runner manifest is repeated", "cargo test --manifest-path rust/Cargo.toml --manifest-path rust/Cargo.toml -p parsers golden_selftest",
			func(t *testing.T, root string) { makeRustWorkspace(t, root) },
			"twice"},

		// Target discovery and test eligibility: a match in a file the target
		// does not compile, or behind an unevaluable cfg, is not evidence.
		{"cargo test hidden by autotests = false", "cargo test -p parsers golden_selftest_integration",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/Cargo.toml", "[package]\nname = \"parsers\"\nversion = \"0.0.0\"\nautotests = false\n")
			},
			"matches no runnable"},
		{"cargo test behind a false cfg is not runnable", "cargo test -p parsers cfg_disabled",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#[cfg(any())]\n#[test]\nfn cfg_disabled() {}\n")
			},
			"matches no runnable"},
		{"cargo test with cfg_attr ignore is not runnable", "cargo test -p parsers maybe_ignored",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#[cfg_attr(test, ignore)]\n#[test]\nfn maybe_ignored() {}\n")
			},
			"matches no runnable"},
		{"cargo test in a block comment is not a test", "cargo test -p parsers commented_out",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "/*\n#[test]\nfn commented_out() {}\n*/\n")
			},
			"matches no runnable"},

		// Round three: only recognized compiled targets, supported TOML
		// spellings, and provably runnable selected tests are evidence.
		{"cargo quoted default-members is not modeled", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/Cargo.toml", "[workspace]\nresolver = \"2\"\nmembers = [\"parsers\", \"worker-runner\"]\n\"default-members\" = [\"worker-runner\"]\n")
			},
			"quoted TOML key"},
		{"cargo quoted autotests is not modeled", "cargo test -p parsers golden_selftest_integration",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/Cargo.toml", "[package]\nname = \"parsers\"\nversion = \"0.0.0\"\n\"autotests\" = false\n")
			},
			"quoted TOML key"},
		{"cargo test in an unreferenced source file is not evidence", "cargo test -p parsers golden_selftest_unused",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/src/unused.rs", "#[test]\nfn golden_selftest_unused() {}\n")
			},
			"matches no runnable"},
		{"cargo nested tests dir is not modeled", "cargo test -p parsers golden_selftest_helper",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/support/helpers.rs", "#[test]\nfn golden_selftest_helper() {}\n")
			},
			"under tests/"},
		{"cargo crate-level cfg is not runnable", "cargo test -p parsers golden_selftest_crate_cfg",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#![cfg(any())]\n#[test]\nfn golden_selftest_crate_cfg() {}\n")
			},
			"crate-level"},
		{"cargo ignore without spaces is still ignored", "cargo test -p parsers golden_selftest_ignored",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#[test]\n#[ignore=\"slow\"]\nfn golden_selftest_ignored() {}\n")
			},
			"ignored test"},
		{"cargo one gated test among matches rejects", "cargo test -p parsers golden_selftest_",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#[test]\nfn golden_selftest_active() {}\n#[cfg(any())]\n#[test]\nfn golden_selftest_gated() {}\n")
			},
			"may not run"},
		{"cargo test in a multiline string is not a test", "cargo test -p parsers golden_selftest_in_string",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "const S: &str = \"\n#[test]\nfn golden_selftest_in_string() {}\n\";\n")
			},
			"matches no runnable"},
		{"cargo test in a raw string is not a test", "cargo test -p parsers golden_selftest_raw",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "const S: &str = r#\"\n#[test]\nfn golden_selftest_raw() {}\n\"#;\n")
			},
			"matches no runnable"},
		{"cargo nested block comment is not a test", "cargo test -p parsers golden_selftest_nested_comment",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "/* outer\n/* inner */\n#[test]\nfn golden_selftest_nested_comment() {}\n*/\n")
			},
			"matches no runnable"},

		// Round four: virtual-workspace shape, confined source reads and
		// whitespace-normalized attributes.
		{"cargo root package plus workspace is not virtual", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/Cargo.toml", "[package]\nname = \"root\"\nversion = \"0.0.0\"\n[workspace]\nmembers = [\"parsers\", \"worker-runner\"]\n")
			},
			"virtual workspace"},
		{"cargo autobins is not modeled", "cargo test -p parsers golden_selftest_unit",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/Cargo.toml", "[package]\nname = \"parsers\"\nversion = \"0.0.0\"\nautobins = false\n")
			},
			"target selection is not modeled"},
		{"cargo symlinked tests dir is refused", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				dir := filepath.Join(root, "rust/parsers")
				if err := os.Rename(filepath.Join(dir, "tests"), filepath.Join(dir, "tests-real")); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("tests-real", filepath.Join(dir, "tests")); err != nil {
					t.Skip("symlinks unsupported")
				}
			},
			"symlink"},
		{"cargo symlinked test file is refused", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				if err := os.Symlink("golden_selftest.rs", filepath.Join(root, "rust/parsers/tests/link.rs")); err != nil {
					t.Skip("symlinks unsupported")
				}
			},
			"not a regular file"},
		{"cargo symlinked src root is refused", "cargo test -p parsers golden_selftest_unit",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				dir := filepath.Join(root, "rust/parsers/src")
				if err := os.Rename(filepath.Join(dir, "lib.rs"), filepath.Join(dir, "real.rs")); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("real.rs", filepath.Join(dir, "lib.rs")); err != nil {
					t.Skip("symlinks unsupported")
				}
			},
			"not a regular file"},
		{"cargo spaced ignore attribute is still ignored", "cargo test -p parsers golden_selftest_spaced_ignore",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#[test]\n#[ ignore ]\nfn golden_selftest_spaced_ignore() {}\n")
			},
			"ignored test"},
		{"cargo spaced crate cfg is refused", "cargo test -p parsers golden_selftest_spaced_cfg",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#![cfg (any())]\n#[test]\nfn golden_selftest_spaced_cfg() {}\n")
			},
			"crate-level"},
		{"cargo second attribute on an inner-attribute line is seen", "cargo test -p parsers golden_selftest_two_on_line",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#![allow(dead_code)] #![cfg(any())]\n#[test]\nfn golden_selftest_two_on_line() {}\n")
			},
			"crate-level"},
		{"cargo one ignored test among active ones rejects", "cargo test -p parsers golden_selftest_mix",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/tests/extra.rs", "#[test]\nfn golden_selftest_mix_active() {}\n#[test]\n#[ignore]\nfn golden_selftest_mix_ignored() {}\n")
			},
			"ignored test"},

		// Round five: auto-discovery selectors and root manifest shapes.
		{"cargo autolib is not modeled", "cargo test -p parsers golden_selftest_unit",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/parsers/src/main.rs", "fn main() {}\n")
				writeFile(t, root, "rust/parsers/Cargo.toml", "[package]\nname = \"parsers\"\nversion = \"0.0.0\"\nautolib = false\n")
			},
			"target selection is not modeled"},
		{"cargo quoted root package header is not virtual", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/Cargo.toml", "[\"package\"]\nname = \"root\"\nversion = \"0.0.0\"\n[workspace]\nresolver = \"2\"\nmembers = [\"parsers\", \"worker-runner\"]\n")
				writeFile(t, root, "rust/src/lib.rs", "#[test]\nfn root_test() {}\n")
			},
			"unsupported root table"},
		{"cargo top-level assignment in the workspace manifest", "cargo test -p parsers golden_selftest",
			func(t *testing.T, root string) {
				makeRustWorkspace(t, root)
				writeFile(t, root, "rust/Cargo.toml", "package = \"root\"\n[workspace]\nresolver = \"2\"\nmembers = [\"parsers\", \"worker-runner\"]\n")
			},
			"top-level assignment"},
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

// TestRunnerTieAcceptsCIBroaderRunPattern: CI's -run is a regex, so a broader
// pattern (Test.*) does select the eval's test even though it is not a
// substring of it.
func TestRunnerTieAcceptsCIBroaderRunPattern(t *testing.T) {
	root := runnerFixture(t)
	writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
	writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  bootstrap-eval:\n    steps:\n      - run: scripts/eval/bootstrap.sh\n  go-checks:\n    steps:\n      - run: go test ./internal/evalcorpus -run 'Test.*'\n")
	if problems := CheckRunnerTies(root, runnerIndex(t, "go test ./internal/evalcorpus -run TestA")); len(problems) != 0 {
		t.Fatalf("wrongly rejected: %v", problems)
	}
}

// TestRunnerTieAcceptsEmptyCIRunFilter: an explicitly empty -run matches
// every test (go help testflag), so it is the same as no filter.
func TestRunnerTieAcceptsEmptyCIRunFilter(t *testing.T) {
	root := runnerFixture(t)
	writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
	writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  bootstrap-eval:\n    steps:\n      - run: scripts/eval/bootstrap.sh\n  go-checks:\n    steps:\n      - run: go test ./internal/evalcorpus -run \"\"\n")
	if problems := CheckRunnerTies(root, runnerIndex(t, "go test ./internal/evalcorpus -run TestA")); len(problems) != 0 {
		t.Fatalf("wrongly rejected: %v", problems)
	}
}

// TestRunnerTieAcceptsEvalWithoutRunUnderFullCISelector: an eval with no -run
// runs the whole package, which CI's -run '.*' also selects.
func TestRunnerTieAcceptsEvalWithoutRunUnderFullCISelector(t *testing.T) {
	root := runnerFixture(t)
	writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
	writeFile(t, root, ".github/workflows/ci.yml", "jobs:\n  bootstrap-eval:\n    steps:\n      - run: scripts/eval/bootstrap.sh\n  go-checks:\n    steps:\n      - run: go test ./internal/evalcorpus -run '.*'\n")
	if problems := CheckRunnerTies(root, runnerIndex(t, "go test ./internal/evalcorpus")); len(problems) != 0 {
		t.Fatalf("wrongly rejected: %v", problems)
	}
}

// Forms the guard must accept, so the mutants above are not satisfied by
// blanket rejection.
func TestRunnerTieCheckerAcceptsPermittedForms(t *testing.T) {
	root := runnerFixture(t)
	writeFile(t, root, "internal/evalcorpus/x_test.go", "package evalcorpus\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\nfunc TestB(t *testing.T) {}\n")
	writeFile(t, root, "internal/y/y_test.go", "package y\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n")
	for _, runner := range []string{
		"scripts/eval/bootstrap.sh",
		"scripts/eval/bootgate_test.sh",
		"go test ./internal/evalcorpus -run 'TestA|TestB'",
		"go test ./control-plane/cmd/bootgate -count=1",
		"go test -race -run TestX ./internal/y",
		// Go's -run semantics: an anchored alternation, a slash-separated
		// subtest filter (only the first element filters top-level tests) and
		// the inline -run=value form.
		"go test ./internal/evalcorpus -run '^TestA$'",
		"go test ./internal/evalcorpus -run TestA/subtest",
		"go test ./internal/evalcorpus -run=TestB",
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

// TestRunnerTieAcceptsCargoForms: the Cargo support must accept real forms, so
// the Cargo mutants above are not satisfied by blanket rejection.
func TestRunnerTieAcceptsCargoForms(t *testing.T) {
	root := rustRunnerFixture(t)
	// A file that mixes non-code with real tests: the commented and raw-string
	// fakes are masked, while the real tests (including one after the comment
	// and one under a spaced cfg(test)) are still found.
	writeFile(t, root, "rust/parsers/tests/extra.rs",
		"/* outer\n/* inner */\n#[test]\nfn golden_selftest_fake() {}\n*/\n"+
			"const RAW: &str = r#\"fn golden_selftest_raw_fake() {}\"#;\n"+
			"#[test]\nfn golden_selftest_after_comment() {}\n"+
			"#[ cfg(test) ]\n#[test]\nfn golden_selftest_spaced_cfg() {}\n")
	for _, runner := range []string{
		"cargo test -p parsers golden_selftest",
		"cargo test --locked --offline -p parsers golden_selftest",
		"cargo test --manifest-path rust/Cargo.toml -p parsers golden_selftest_unit",
		"cargo test -p parsers golden_selftest_integration",
		"cargo test -p parsers golden_selftest_after_comment",
		"cargo test -p parsers golden_selftest_spaced_cfg",
	} {
		if problems := CheckRunnerTies(root, runnerIndex(t, runner)); len(problems) != 0 {
			t.Errorf("%q: wrongly rejected: %v", runner, problems)
		}
	}
}

// TestMaskRustNonCode exercises the mask directly: literals are blanked, code
// and lifetimes survive, and line structure is preserved.
func TestMaskRustNonCode(t *testing.T) {
	// Character literals, including a Unicode escape, are fully masked.
	got := maskRustNonCode("let c = '\\u{41}'; let d = 'x'; let e = '\\n';")
	if strings.Contains(got, "u{41}") || strings.Contains(got, "'x'") || strings.ContainsRune(got, '\'') {
		t.Errorf("char literals not masked: %q", got)
	}
	// A lifetime is not a char literal and survives.
	if got := maskRustNonCode("fn f<'a>(x: &'a str) -> &'a str { x }"); !strings.Contains(got, "'a") {
		t.Errorf("lifetime masked: %q", got)
	}
	// String and raw-string contents are masked, their delimiters kept.
	got = maskRustNonCode("let s = \"fn golden_selftest_str() {}\"; let r = r#\"fn golden_selftest_raw() {}\"#;")
	if strings.Contains(got, "golden_selftest_str") || strings.Contains(got, "golden_selftest_raw") {
		t.Errorf("string contents not masked: %q", got)
	}
	// A multiline string keeps its newlines.
	src := "let s = \"a\n#[test]\nfn x() {}\n\";"
	got = maskRustNonCode(src)
	if strings.Contains(got, "#[test]") || strings.Count(got, "\n") != strings.Count(src, "\n") {
		t.Errorf("multiline string not masked: %q", got)
	}
	// A nested block comment is masked to its end, and code after it survives.
	got = maskRustNonCode("/* a /* b */ #[test] fn x() {} */ fn y() {}")
	if strings.Contains(got, "#[test]") || !strings.Contains(got, "fn y") {
		t.Errorf("nested comment not masked: %q", got)
	}
}

// TestRunnerTieCargoWorkspaceSelection: an unqualified cargo test runs
// default-members, not necessarily every member.
func TestRunnerTieCargoWorkspaceSelection(t *testing.T) {
	root := rustRunnerFixture(t)
	writeFile(t, root, "rust/Cargo.toml", "[workspace]\nresolver = \"2\"\nmembers = [\"parsers\", \"worker-runner\"]\ndefault-members = [\"worker-runner\"]\n")
	if problems := CheckRunnerTies(root, runnerIndex(t, "cargo test -p parsers golden_selftest")); len(problems) == 0 {
		t.Fatal("an unqualified CI cargo test that runs only default-members was accepted as covering parsers")
	}
	writeFile(t, root, ".github/workflows/ci.yml", fixtureCI+
		"  rust-checks:\n    steps:\n      - run: cargo test --locked --manifest-path rust/Cargo.toml --workspace\n")
	if problems := CheckRunnerTies(root, runnerIndex(t, "cargo test -p parsers golden_selftest")); len(problems) != 0 {
		t.Fatalf("explicit workspace coverage rejected: %v", problems)
	}
}
