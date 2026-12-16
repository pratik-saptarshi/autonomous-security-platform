package fuzzbudget

// Bounded native-Go fuzz runner.
//
// Each target runs `go test -run=^$ -fuzz=^FuzzX$ -fuzztime=<budget>s .` from
// its verified package directory (no third-party tooling, no network, no
// libFuzzer), under an explicit parent deadline of budget + startup +
// teardown allowance enforced by ExecBounded. A working target passes only on
// exit 0 within the deadline AND affirmative campaign evidence: at least one
// `fuzz: elapsed ... execs: N` line with N > 0, and no skip, cancellation or
// hung-worker marker. Empty output, a skipped target and a zero-exec campaign
// are failures, not passes. `go test -fuzz` prints "no fuzz tests to fuzz" and
// exits 0 for a target that does not exist, so existence is checked
// separately with `go test -list` and a zero-selected target is never a pass.
//
// The self-test target is additionally run with planted failures in its
// environment; each planted run must FAIL, within its deadline, and its output
// must carry the marker for that mode. A run that passes while a failure was
// planted is itself a failure ("not detected"), so the eval proves detection
// rather than assuming it. The limit-escape and non-contract modes are
// simulated by the fixture (a panic and an explicitly marked fatal error); no
// real decoder limit or error contract exists at M0.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// SelfTestEnv selects the planted failure mode of the self-test target.
	SelfTestEnv = "ASP_FUZZ_SELFTEST"
	// ModePanic plants a panicking input.
	ModePanic = "panic"
	// ModeLimitEscape plants an input that simulates a limit escape.
	ModeLimitEscape = "limit"
	// ModeNonContract plants a non-contract error (a fatal test error).
	ModeNonContract = "noncontract"

	// StartupAllowance covers package build and fuzz setup before the
	// coordinator's fuzz clock starts.
	StartupAllowance = 60 * time.Second
	// TeardownAllowance covers coordinator shutdown and worker cleanup.
	TeardownAllowance = 15 * time.Second
	// ListDeadline bounds the existence probe.
	ListDeadline = 60 * time.Second
	// KillGrace is the SIGINT-to-SIGKILL grace period for a child group.
	KillGrace = 10 * time.Second
)

// MarkerForMode is the output marker a planted run must report. The self-test
// fixture uses the same function, so the contract cannot drift.
func MarkerForMode(mode string) string {
	switch mode {
	case ModePanic:
		return "ASP-FUZZ-SELFTEST-PANIC"
	case ModeLimitEscape:
		return "ASP-FUZZ-SELFTEST-LIMIT-ESCAPE"
	case ModeNonContract:
		return "ASP-FUZZ-SELFTEST-NON-CONTRACT"
	}
	return ""
}

func selfTestModes() []string { return []string{ModePanic, ModeLimitEscape, ModeNonContract} }

// FuzzDeadline is the hard parent deadline for one positive fuzz run: the
// budget plus the startup and teardown allowances.
func FuzzDeadline(budget int) time.Duration {
	return time.Duration(budget)*time.Second + StartupAllowance + TeardownAllowance
}

// FuzzArgs is the fuzz command for one target (without the go binary). The
// package operand is "." because the runner sets the command directory to the
// verified package directory, never a caller-supplied path operand.
func FuzzArgs(t Target) []string {
	return []string{"test", "-run=^$", "-fuzz=^" + t.Fuzz + "$", fmt.Sprintf("-fuzztime=%ds", t.Budget), "."}
}

// ListArgs is the target-existence probe for one fuzz name.
func ListArgs(fuzz string) []string {
	return []string{"test", "-list", "^" + fuzz + "$", "."}
}

// Selected reports whether the `go test -list` output names fuzz as its own
// line (a substring match would accept FuzzAB for FuzzA).
func Selected(listOutput, fuzz string) bool {
	for _, line := range strings.Split(listOutput, "\n") {
		if strings.TrimSpace(line) == fuzz {
			return true
		}
	}
	return false
}

// RunResult is one bounded command's outcome.
type RunResult struct {
	ExitCode int
	Output   string
	TimedOut bool // the parent deadline fired
}

// RunFunc executes one go command in dir with an optional environment (nil
// inherits) under a hard deadline.
type RunFunc func(dir string, args []string, env []string, deadline time.Duration) RunResult

var execsLine = regexp.MustCompile(`(?m)^fuzz: elapsed: [^,\n]+, execs: ([0-9]+)`)

// CampaignEvidence requires affirmative evidence that the selected fuzz
// campaign actually executed inputs, and refuses skip/cancel/hang markers.
// Exit status alone is not evidence of work.
func CampaignEvidence(output string) (int64, error) {
	for _, refusal := range []struct{ marker, reason string }{
		{"--- SKIP:", "the fuzz target was skipped"},
		{"fuzzing process hung or terminated unexpectedly", "the fuzzing process hung or terminated unexpectedly"},
		{"context canceled", "the fuzz run was canceled"},
		{"panic: test timed out", "go test timed out (backup timeout fired)"},
	} {
		if strings.Contains(output, refusal.marker) {
			return 0, errors.New(refusal.reason)
		}
	}
	ms := execsLine.FindAllStringSubmatch(output, -1)
	if len(ms) == 0 {
		return 0, errors.New("no campaign evidence: no 'fuzz: elapsed ... execs' line (a skipped or no-op target proves nothing)")
	}
	n, err := strconv.ParseInt(ms[len(ms)-1][1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("campaign evidence: unparsable execs count %q", ms[len(ms)-1][1])
	}
	if n <= 0 {
		return 0, errors.New("no executions: the fuzz campaign reported zero execs")
	}
	return n, nil
}

// FailureReason classifies a failed run for the report.
func FailureReason(exitCode int, output string) string {
	switch {
	case strings.Contains(output, "panic:"):
		return "panic"
	case strings.Contains(output, "fatal error:"), strings.Contains(output, "out of memory"):
		return "limit escape or fatal runtime error"
	case exitCode == 2:
		return "build or usage error"
	default:
		return fmt.Sprintf("failure (exit %d)", exitCode)
	}
}

// ClassifyRun judges one finished run. expectMarker is empty for a run that
// must simply pass with campaign evidence; for a planted run it is the marker
// that a failing run must report.
func ClassifyRun(res RunResult, expectMarker string) (ok bool, reason string, execs int64) {
	if res.TimedOut {
		return false, "deadline exceeded: the command did not finish within its parent deadline", 0
	}
	if res.ExitCode < 0 {
		return false, "runner error: the command could not be executed or was killed", 0
	}
	if expectMarker == "" {
		if strings.Contains(res.Output, "no fuzz tests to fuzz") {
			return false, "zero selected: no fuzz target matched", 0
		}
		if res.ExitCode != 0 {
			return false, FailureReason(res.ExitCode, res.Output), 0
		}
		n, err := CampaignEvidence(res.Output)
		if err != nil {
			return false, err.Error(), 0
		}
		return true, "", n
	}
	if res.ExitCode == 0 {
		return false, "planted failure was not detected (the run passed or was skipped)", 0
	}
	if strings.Contains(res.Output, expectMarker) {
		return true, "", 0
	}
	return false, fmt.Sprintf("unexpected failure: wanted the planted marker %s, got %s", expectMarker, FailureReason(res.ExitCode, res.Output)), 0
}

// TargetDir resolves one inventory package operand to its absolute directory,
// refusing anything but a single clean in-root directory with no symlink on
// the path. The runner then executes with "." as the operand in that
// directory, so a path operand can never escape the verified directory.
func TargetDir(root, pkg string) (string, error) {
	if !strings.HasPrefix(pkg, "./") {
		return "", fmt.Errorf("package %q is not repo-relative (./dir)", pkg)
	}
	rel := strings.TrimPrefix(pkg, "./")
	if !validRepoRel(rel) || strings.Contains(rel, "...") {
		return "", fmt.Errorf("package %q is not one clean directory under the root", pkg)
	}
	fi, err := lstatUnder(root, rel)
	if err != nil {
		return "", err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("package %q is a symlink", pkg)
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("package %q is not a directory", pkg)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	return filepath.Join(abs, filepath.FromSlash(rel)), nil
}

// Runner executes an inventory.
type Runner struct {
	Root string
	Inv  *Inventory
	Run  RunFunc
	Out  io.Writer
}

// RunAll runs every selected target in order and returns every problem found.
// It never stops at the first failure, so one report shows the whole state.
func (r *Runner) RunAll(selected []Target) []error {
	if r.Inv == nil {
		return []error{errors.New("runner: nil inventory")}
	}
	if r.Run == nil {
		return []error{errors.New("runner: nil run function")}
	}
	if len(selected) == 0 {
		return []error{errors.New("runner: no targets selected")}
	}
	out := r.Out
	if out == nil {
		out = io.Discard
	}
	var problems []error
	for _, t := range selected {
		dir, err := TargetDir(r.Root, t.Package)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %v", t.Fuzz, err))
			continue
		}
		probe := r.Run(dir, ListArgs(t.Fuzz), nil, ListDeadline)
		switch {
		case probe.TimedOut:
			problems = append(problems, fmt.Errorf("%s: existence probe: %s", t.Fuzz, "deadline exceeded"))
			continue
		case probe.ExitCode != 0:
			problems = append(problems, fmt.Errorf("%s: existence probe failed (exit %d): %s", t.Fuzz, probe.ExitCode, tail(probe.Output, 5)))
			continue
		case !Selected(probe.Output, t.Fuzz):
			problems = append(problems, fmt.Errorf("%s: zero selected: no fuzz target %s in %s", t.Fuzz, t.Fuzz, t.Package))
			continue
		}

		res := r.Run(dir, FuzzArgs(t), withoutEnv(os.Environ(), SelfTestEnv), FuzzDeadline(t.Budget))
		ok, reason, execs := ClassifyRun(res, "")
		if !ok {
			problems = append(problems, fmt.Errorf("%s: positive run: %s: %s", t.Fuzz, reason, tail(res.Output, 20)))
			continue
		}
		fmt.Fprintf(out, "PASS: %s: campaign ran %ds, %d execs, no panic, limit escape or non-contract error\n", t.Fuzz, t.Budget, execs)

		if t.Kind != KindSelfTest {
			continue
		}
		for _, mode := range selfTestModes() {
			env := append(withoutEnv(os.Environ(), SelfTestEnv), SelfTestEnv+"="+mode)
			planted := r.Run(dir, FuzzArgs(t), env, FuzzDeadline(t.Budget))
			marker := MarkerForMode(mode)
			if ok, reason, _ := ClassifyRun(planted, marker); !ok {
				problems = append(problems, fmt.Errorf("%s: planted %s: %s: %s", t.Fuzz, mode, reason, tail(planted.Output, 20)))
				continue
			}
			fmt.Fprintf(out, "PASS: planted %s detected and reported\n", mode)
		}
	}
	return problems
}

// withoutEnv returns env without every KEY=... entry for key.
func withoutEnv(env []string, key string) []string {
	out := make([]string, 0, len(env))
	for _, e := range env {
		if strings.HasPrefix(e, key+"=") {
			continue
		}
		out = append(out, e)
	}
	return out
}

// tail returns the last n lines of s, marking a truncation.
func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = append([]string{"..."}, lines[len(lines)-n:]...)
	}
	return strings.Join(lines, "\n")
}

// GoRun is the real RunFunc: go in dir, inheriting env unless one is given,
// under the bounded executor.
func GoRun() RunFunc {
	return func(dir string, args []string, env []string, deadline time.Duration) RunResult {
		return ExecBounded(ExecOptions{
			Dir: dir, Name: "go", Args: args, Env: env,
			Deadline: deadline, GracePeriod: KillGrace, MaxOutputBytes: MaxChildOutputBytes,
		})
	}
}
