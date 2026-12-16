//go:build unix

package fuzzbudget

// Unix-only group tests: the executor establishes process-group ownership
// before the child starts, so teardown can safely reconcile same-group
// survivors on every path -- early success, early failure and timeout -- and
// it reaches a descendant that ignores SIGINT.

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// TestHelperHeartbeatChild appends to a heartbeat file, ignoring SIGINT. It has
// its own backstop so a failing executor test can never leave it running.
func TestHelperHeartbeatChild(t *testing.T) {
	hb := os.Getenv("FUZZBUDGET_TEST_HEARTBEAT")
	if hb == "" {
		return
	}
	signal.Ignore(os.Interrupt)
	stop := time.Now().Add(30 * time.Second)
	for time.Now().Before(stop) {
		if f, err := os.OpenFile(hb, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			_, _ = f.WriteString("x")
			_ = f.Close()
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestHelperSpawnAndExit starts the heartbeat descendant, waits until it is
// alive, then exits with FUZZBUDGET_TEST_EXIT (default 0). The descendant
// inherits stdout only when FUZZBUDGET_TEST_HOLD_PIPE is set, so it can be
// made to hold the output pipe (timeout path) or not (early-return paths).
func TestHelperSpawnAndExit(t *testing.T) {
	if os.Getenv("FUZZBUDGET_TEST_SPAWN") == "" {
		return
	}
	hb := os.Getenv("FUZZBUDGET_TEST_HEARTBEAT")
	cmd := exec.Command(os.Args[0], "-test.run=TestHelperHeartbeatChild")
	cmd.Env = append(os.Environ(), "FUZZBUDGET_TEST_HEARTBEAT="+hb)
	if os.Getenv("FUZZBUDGET_TEST_HOLD_PIPE") != "" {
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("spawn descendant: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if fi, err := os.Stat(hb); err == nil && fi.Size() > 0 {
			if code := os.Getenv("FUZZBUDGET_TEST_EXIT"); code != "" {
				n, cerr := strconv.Atoi(code)
				if cerr != nil {
					t.Fatalf("bad exit code %q: %v", code, cerr)
				}
				os.Exit(n)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("descendant never wrote a heartbeat")
}

func heartbeatSize(t *testing.T, p string) int64 {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatalf("heartbeat %s: %v", p, err)
	}
	return fi.Size()
}

// assertHeartbeatStops proves the descendant is gone: its heartbeat no longer
// grows.
func assertHeartbeatStops(t *testing.T, hb string) {
	t.Helper()
	size := heartbeatSize(t, hb)
	if size == 0 {
		t.Fatal("no heartbeat before teardown")
	}
	time.Sleep(400 * time.Millisecond)
	if got := heartbeatSize(t, hb); got != size {
		t.Fatalf("descendant survived teardown: heartbeat %d -> %d", size, got)
	}
}

func runSpawn(t *testing.T, env []string) (RunResult, string) {
	t.Helper()
	hb := filepath.Join(t.TempDir(), "heartbeat")
	return ExecBounded(ExecOptions{
		Name:           os.Args[0],
		Args:           []string{"-test.run=TestHelperSpawnAndExit"},
		Env:            append(append(os.Environ(), "FUZZBUDGET_TEST_SPAWN=1", "FUZZBUDGET_TEST_HEARTBEAT="+hb), env...),
		Deadline:       20 * time.Second,
		GracePeriod:    5 * time.Second,
		MaxOutputBytes: 4096,
	}), hb
}

// On an early successful return the same-group descendant is still reconciled.
func TestExecBoundedTearsDownSurvivorsOnSuccess(t *testing.T) {
	res, hb := runSpawn(t, nil)
	if res.TimedOut || res.Canceled || res.ExitCode != 0 {
		t.Fatalf("leader should exit cleanly: %+v", res)
	}
	assertHeartbeatStops(t, hb)
}

// On an early failed return the same-group descendant is still reconciled.
func TestExecBoundedTearsDownSurvivorsOnFailure(t *testing.T) {
	res, hb := runSpawn(t, []string{"FUZZBUDGET_TEST_EXIT=3"})
	if res.TimedOut || res.Canceled {
		t.Fatalf("leader failed on its own, not by timeout: %+v", res)
	}
	if res.ExitCode != 3 {
		t.Fatalf("exit = %d, want 3", res.ExitCode)
	}
	assertHeartbeatStops(t, hb)
}

// The timeout path still reconciles a pipe-holding descendant.
func TestExecBoundedCancellationKillsDescendantAfterLeaderExit(t *testing.T) {
	hb := filepath.Join(t.TempDir(), "heartbeat")
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	res := ExecBounded(ExecOptions{
		Ctx:            ctx,
		Name:           os.Args[0],
		Args:           []string{"-test.run=TestHelperSpawnAndExit"},
		Env:            append(os.Environ(), "FUZZBUDGET_TEST_SPAWN=1", "FUZZBUDGET_TEST_HEARTBEAT="+hb, "FUZZBUDGET_TEST_HOLD_PIPE=1"),
		Deadline:       time.Minute,
		GracePeriod:    5 * time.Second,
		MaxOutputBytes: 4096,
	})
	if !res.TimedOut || res.Canceled {
		t.Fatalf("want a deadline with no cancellation: %+v", res)
	}
	assertHeartbeatStops(t, hb)
}
