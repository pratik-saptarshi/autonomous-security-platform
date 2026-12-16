package fuzzbudget

// Bounded native-Go fuzz runner.
//
// Each target runs `go test -run=^$ -fuzz=^FuzzX$ -fuzztime=<budget>s
// -timeout=<2*budget>s <package>` (no third-party tooling, no network, no
// libFuzzer). A working target passes only on exit 0 and is failed on any
// panic, fatal runtime error or other non-zero exit. The self-test target is
// additionally run with planted failures in its environment; each planted run
// must FAIL and its output must carry the marker for that mode. A run that
// passes while a failure was planted is itself a failure ("not detected"), so
// the eval proves detection rather than assuming it.
//
// `go test -fuzz` prints "no fuzz tests to fuzz" and exits 0 for a target that
// does not exist, so existence is checked separately with `go test -list` and
// a zero-selected target is never a pass.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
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

// FuzzArgs is the fuzz command for one target (without the go binary).
func FuzzArgs(t Target) []string {
	return []string{
		"test", "-run=^$", "-fuzz=^" + t.Fuzz + "$",
		fmt.Sprintf("-fuzztime=%ds", t.Budget),
		fmt.Sprintf("-timeout=%ds", t.Budget*2),
		t.Package,
	}
}

// ListArgs is the target-existence probe for one package and fuzz name.
func ListArgs(pkg, fuzz string) []string {
	return []string{"test", "-list", "^" + fuzz + "$", pkg}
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

// ClassifyRun judges one finished run. expectMarker is empty for a run that
// must simply pass; for a planted run it is the marker that a failing run must
// report.
func ClassifyRun(exitCode int, output, expectMarker string) (ok bool, reason string) {
	if exitCode < 0 {
		return false, "runner error: go could not be executed"
	}
	if expectMarker == "" {
		if strings.Contains(output, "no fuzz tests to fuzz") {
			return false, "zero selected: no fuzz target matched"
		}
		if exitCode == 0 {
			return true, ""
		}
		return false, FailureReason(exitCode, output)
	}
	if exitCode == 0 {
		return false, "planted failure was not detected (the run passed)"
	}
	if strings.Contains(output, expectMarker) {
		return true, ""
	}
	return false, fmt.Sprintf("unexpected failure: wanted the planted marker %s, got %s", expectMarker, FailureReason(exitCode, output))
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

// RunFunc executes one go command with an optional environment (nil inherits)
// and returns its exit code and combined output.
type RunFunc func(args []string, env []string) (exitCode int, output string)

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
		code, listOut := r.Run(ListArgs(t.Package, t.Fuzz), nil)
		if code != 0 {
			problems = append(problems, fmt.Errorf("%s: existence probe failed (exit %d): %s", t.Fuzz, code, tail(listOut, 5)))
			continue
		}
		if !Selected(listOut, t.Fuzz) {
			problems = append(problems, fmt.Errorf("%s: zero selected: no fuzz target %s in %s", t.Fuzz, t.Fuzz, t.Package))
			continue
		}

		code, runOut := r.Run(FuzzArgs(t), withoutEnv(os.Environ(), SelfTestEnv))
		if ok, reason := ClassifyRun(code, runOut, ""); !ok {
			problems = append(problems, fmt.Errorf("%s: positive run: %s: %s", t.Fuzz, reason, tail(runOut, 20)))
			continue
		}
		fmt.Fprintf(out, "PASS: %s completed %ds with no panic, limit escape or non-contract error\n", t.Fuzz, t.Budget)

		if t.Kind != KindSelfTest {
			continue
		}
		for _, mode := range selfTestModes() {
			env := append(withoutEnv(os.Environ(), SelfTestEnv), SelfTestEnv+"="+mode)
			code, plantedOut := r.Run(FuzzArgs(t), env)
			marker := MarkerForMode(mode)
			if ok, reason := ClassifyRun(code, plantedOut, marker); !ok {
				problems = append(problems, fmt.Errorf("%s: planted %s: %s: %s", t.Fuzz, mode, reason, tail(plantedOut, 20)))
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

// GoRun is the real RunFunc: go in root, inheriting env unless one is given.
func GoRun(root string) RunFunc {
	return func(args []string, env []string) (int, string) {
		cmd := exec.Command("go", args...)
		cmd.Dir = root
		if env != nil {
			cmd.Env = env
		}
		out, err := cmd.CombinedOutput()
		if err == nil {
			return 0, string(out)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode(), string(out)
		}
		return -1, string(out) + err.Error()
	}
}
