package fuzzbudget

// Tests for the bounded command executor: an enforced parent deadline, process
// group cancellation, and bounded output draining. The helper "children" are
// this test binary re-executed, so no external process is needed.

import (
	"os"
	"os/signal"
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
	if res.ExitCode == 0 {
		t.Fatal("a timed-out command reported success")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("watchdog took %s; it must escalate to SIGKILL", d)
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
