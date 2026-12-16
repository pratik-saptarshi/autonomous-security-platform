package fuzzbudget

// Tests for the bounded command executor: an enforced parent deadline,
// process group cancellation that also reaps descendants when the leader
// exits first, and bounded output draining. The helper "children" are this
// test binary re-executed, so no external process is needed.

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestHelperStuckChild is not a real test: when re-executed with the marker it
// ignores SIGINT and hangs, so the parent must escalate to SIGKILL.
func TestHelperStuckChild(t *testing.T) {
	if os.Getenv("FUZZBUDGET_TEST_STUCK") == "" {
		return
	}
	signal.Ignore(os.Interrupt)
	for {
		time.Sleep(time.Hour)
	}
}

// TestHelperHeartbeatChild appends to a heartbeat file forever, ignoring
// SIGINT: a descendant that survives its leader unless the group is swept.
func TestHelperHeartbeatChild(t *testing.T) {
	hb := os.Getenv("FUZZBUDGET_TEST_HEARTBEAT")
	if hb == "" {
		return
	}
	signal.Ignore(os.Interrupt)
	for {
		if f, err := os.OpenFile(hb, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			_, _ = f.WriteString("x")
			_ = f.Close()
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestHelperSpawnAndExit starts the heartbeat descendant, waits until it is
// alive, then exits: the leader is gone while its descendant survives.
func TestHelperSpawnAndExit(t *testing.T) {
	if os.Getenv("FUZZBUDGET_TEST_SPAWN") == "" {
		return
	}
	hb := os.Getenv("FUZZBUDGET_TEST_HEARTBEAT")
	cmd := exec.Command(os.Args[0], "-test.run=TestHelperHeartbeatChild")
	cmd.Env = append(os.Environ(), "FUZZBUDGET_TEST_HEARTBEAT="+hb)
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

// TestHelperChattyChild writes far more than the output bound, ending with a
// marker that must survive in the retained tail.
func TestHelperChattyChild(t *testing.T) {
	if os.Getenv("FUZZBUDGET_TEST_CHATTY") == "" {
		return
	}
	line := strings.Repeat("x", 99) + "\n"
	for i := 0; i < 20000; i++ {
		_, _ = os.Stdout.WriteString(line)
	}
	_, _ = os.Stdout.WriteString("END-MARKER\n")
}

func TestExecBoundedKillsStuckCommand(t *testing.T) {
	start := time.Now()
	res := ExecBounded(ExecOptions{
		Name:           os.Args[0],
		Args:           []string{"-test.run=TestHelperStuckChild"},
		Env:            append(os.Environ(), "FUZZBUDGET_TEST_STUCK=1"),
		Deadline:       300 * time.Millisecond,
		GracePeriod:    300 * time.Millisecond,
		MaxOutputBytes: 1024,
	})
	if !res.TimedOut {
		t.Fatalf("a stuck command was not reported as timed out: %+v", res)
	}
	if res.Canceled {
		t.Fatalf("a deadline was reported as cancellation: %+v", res)
	}
	if res.ExitCode == 0 {
		t.Fatal("a timed-out command reported success")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("watchdog took %s; it must escalate to SIGKILL", d)
	}
}

func TestExecBoundedCancellationKillsGroup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	res := ExecBounded(ExecOptions{
		Ctx:            ctx,
		Name:           os.Args[0],
		Args:           []string{"-test.run=TestHelperStuckChild"},
		Env:            append(os.Environ(), "FUZZBUDGET_TEST_STUCK=1"),
		Deadline:       time.Minute,
		GracePeriod:    300 * time.Millisecond,
		MaxOutputBytes: 1024,
	})
	if !res.Canceled {
		t.Fatalf("cancellation was not reported: %+v", res)
	}
	if res.TimedOut {
		t.Fatalf("cancellation was reported as a deadline: %+v", res)
	}
	if res.ExitCode == 0 {
		t.Fatal("a canceled command reported success")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("cancellation took %s; it must escalate to SIGKILL", d)
	}
}

// A descendant that outlives its leader (and ignores SIGINT) must be killed by
// the post-Wait group sweep: its heartbeat stops growing.
func TestExecBoundedReapsDescendantAfterLeaderExit(t *testing.T) {
	hb := filepath.Join(t.TempDir(), "heartbeat")
	res := ExecBounded(ExecOptions{
		Name:           os.Args[0],
		Args:           []string{"-test.run=TestHelperSpawnAndExit"},
		Env:            append(os.Environ(), "FUZZBUDGET_TEST_SPAWN=1", "FUZZBUDGET_TEST_HEARTBEAT="+hb),
		Deadline:       20 * time.Second,
		GracePeriod:    300 * time.Millisecond,
		MaxOutputBytes: 4096,
	})
	if res.TimedOut || res.Canceled || res.ExitCode != 0 {
		t.Fatalf("leader should exit cleanly on its own: %+v", res)
	}
	fi, err := os.Stat(hb)
	if err != nil || fi.Size() == 0 {
		t.Fatalf("no heartbeat before the sweep: %v", err)
	}
	size := fi.Size()
	time.Sleep(400 * time.Millisecond)
	if fi, err := os.Stat(hb); err != nil || fi.Size() != size {
		t.Fatalf("descendant survived the group sweep: heartbeat %d -> %d (%v)", size, fi.Size(), err)
	}
}

func TestExecBoundedBoundsOutput(t *testing.T) {
	res := ExecBounded(ExecOptions{
		Name:           os.Args[0],
		Args:           []string{"-test.run=TestHelperChattyChild"},
		Env:            append(os.Environ(), "FUZZBUDGET_TEST_CHATTY=1"),
		Deadline:       60 * time.Second,
		GracePeriod:    time.Second,
		MaxOutputBytes: 1024,
	})
	if res.TimedOut || res.ExitCode != 0 {
		t.Fatalf("chatty child failed: %+v", res)
	}
	if len(res.Output) > 1024+64 {
		t.Fatalf("output was not bounded: %d bytes", len(res.Output))
	}
	if !strings.Contains(res.Output, "END-MARKER") {
		t.Fatalf("the tail was not retained: %q", res.Output)
	}
}

func TestExecBoundedRefusesInvalidDeadline(t *testing.T) {
	res := ExecBounded(ExecOptions{Name: os.Args[0], Args: []string{"-test.run=^$"}, Deadline: 0})
	if res.ExitCode >= 0 || res.TimedOut {
		t.Fatalf("zero deadline accepted: %+v", res)
	}
}

func TestTailBuffer(t *testing.T) {
	b := newTailBuffer(8)
	_, _ = b.Write([]byte("abc"))
	_, _ = b.Write([]byte("defghij"))
	if got := b.String(); !strings.HasPrefix(got, "[...") || !strings.HasSuffix(got, "cdefghij") {
		t.Fatalf("tail = %q, want a truncation marker and cdefghij", got)
	}
	b = newTailBuffer(8)
	_, _ = b.Write([]byte("0123456789abcdef"))
	got := b.String()
	if !strings.HasPrefix(got, "[...") || !strings.HasSuffix(got, "89abcdef") {
		t.Fatalf("oversize tail = %q", got)
	}
}
