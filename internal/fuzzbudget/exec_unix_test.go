//go:build unix

package fuzzbudget

// Unix-only group test: the executor establishes process-group ownership before
// the child starts, so a group kill during teardown is safe even when the child
// leader has already exited, and it reaches a descendant that ignores SIGINT.

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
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

// TestHelperSpawnAndExit starts the heartbeat descendant (inheriting stdout,
// so it holds the output pipe), waits until it is alive, then exits: the leader
// is gone while its descendant survives.
func TestHelperSpawnAndExit(t *testing.T) {
	if os.Getenv("FUZZBUDGET_TEST_SPAWN") == "" {
		return
	}
	hb := os.Getenv("FUZZBUDGET_TEST_HEARTBEAT")
	cmd := exec.Command(os.Args[0], "-test.run=TestHelperHeartbeatChild")
	cmd.Env = append(os.Environ(), "FUZZBUDGET_TEST_HEARTBEAT="+hb)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("spawn descendant: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if fi, err := os.Stat(hb); err == nil && fi.Size() > 0 {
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

func TestExecBoundedCancellationKillsDescendantAfterLeaderExit(t *testing.T) {
	hb := filepath.Join(t.TempDir(), "heartbeat")
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	res := ExecBounded(ExecOptions{
		Ctx:            ctx,
		Name:           os.Args[0],
		Args:           []string{"-test.run=TestHelperSpawnAndExit"},
		Env:            append(os.Environ(), "FUZZBUDGET_TEST_SPAWN=1", "FUZZBUDGET_TEST_HEARTBEAT="+hb),
		Deadline:       time.Minute,
		GracePeriod:    300 * time.Millisecond,
		MaxOutputBytes: 4096,
	})
	if !res.TimedOut || res.Canceled {
		t.Fatalf("want a deadline with no cancellation: %+v", res)
	}
	size := heartbeatSize(t, hb)
	if size == 0 {
		t.Fatal("no heartbeat before the group kill")
	}
	time.Sleep(400 * time.Millisecond)
	if got := heartbeatSize(t, hb); got != size {
		t.Fatalf("descendant survived the group kill: heartbeat %d -> %d", size, got)
	}
}
