package fuzzbudget

// Tests for the bounded command executor: an enforced parent deadline, a
// defined cancellation/deadline precedence at result publication, process
// group cancellation, and bounded output draining. The helper "children" are
// this test binary re-executed, so no external process is needed.
//
// The leader-exits-descendant-survives case is Unix-only and lives in
// exec_unix_test.go, next to its heartbeat helpers.

import (
	"context"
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

// The publication precedence is defined: a completed child is still reported
// as canceled or timed out when the context is already done. The child here
// (-test.run=^$) exits successfully at once.
func TestExecBoundedCancellationPrecedence(t *testing.T) {
	cases := []struct {
		name string
		ctx  func(t *testing.T) context.Context
		want func(RunResult) bool
	}{
		{"canceled", func(t *testing.T) context.Context {
			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			cancel()
			return ctx
		}, func(r RunResult) bool { return r.Canceled && !r.TimedOut }},
		{"deadline", func(t *testing.T) context.Context {
			ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
			t.Cleanup(cancel)
			time.Sleep(time.Millisecond)
			return ctx
		}, func(r RunResult) bool { return r.TimedOut && !r.Canceled }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := ExecBounded(ExecOptions{
				Ctx:            c.ctx(t),
				Name:           os.Args[0],
				Args:           []string{"-test.run=^$"},
				Deadline:       time.Minute,
				GracePeriod:    300 * time.Millisecond,
				MaxOutputBytes: 4096,
			})
			if !c.want(res) {
				t.Fatalf("precedence lost: %+v", res)
			}
			if res.ExitCode == 0 {
				t.Fatalf("a canceled/timed-out run reported success: %+v", res)
			}
		})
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

// A successful wait with the local deadline already due -- but the timer
// receive unconsumed -- is still a timeout: the decision must use the
// monotonic expiration instant, not the timer channel.
func TestExecBoundedDeadlineDueButUnconsumed(t *testing.T) {
	base := time.Now()
	calls := 0
	old := monotonicNow
	monotonicNow = func() time.Time {
		calls++
		if calls == 1 {
			return base
		}
		return base.Add(2 * time.Second)
	}
	t.Cleanup(func() { monotonicNow = old })
	res := ExecBounded(ExecOptions{
		Name:           os.Args[0],
		Args:           []string{"-test.run=^$"},
		Deadline:       time.Second,
		GracePeriod:    500 * time.Millisecond,
		MaxOutputBytes: 4096,
	})
	if !res.TimedOut || res.Canceled {
		t.Fatalf("deadline due at publication was not a timeout: %+v", res)
	}
	if res.ExitCode == 0 {
		t.Fatalf("a timed-out run reported success: %+v", res)
	}
}

// countingContext wraps a context and counts Err reads: the publication point
// must take exactly one snapshot.
type countingContext struct {
	context.Context
	calls int
}

func (c *countingContext) Err() error {
	c.calls++
	return c.Context.Err()
}

func TestPublicationStateSingleSnapshot(t *testing.T) {
	ctx := &countingContext{Context: context.Background()}
	if timedOut, canceled := publicationState(ctx, false); timedOut || canceled {
		t.Fatalf("live context classified done: %v %v", timedOut, canceled)
	}
	if ctx.calls != 1 {
		t.Fatalf("context Err read %d times, want exactly 1", ctx.calls)
	}

	// A fired deadline wins over any parent state.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if timedOut, canceled := publicationState(canceledCtx, true); !timedOut || canceled {
		t.Fatalf("deadline precedence lost: %v %v", timedOut, canceled)
	}
	// A parent deadline is a timeout...
	deadlineCtx, deadlineCancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer deadlineCancel()
	time.Sleep(time.Millisecond)
	if timedOut, canceled := publicationState(deadlineCtx, false); !timedOut || canceled {
		t.Fatalf("parent deadline misclassified: %v %v", timedOut, canceled)
	}
	// ...and a parent cancellation is not.
	if timedOut, canceled := publicationState(canceledCtx, false); timedOut || !canceled {
		t.Fatalf("cancellation misclassified: %v %v", timedOut, canceled)
	}
}

// A successful wait result is still published as done when the context is
// already canceled: the classification is a single snapshot at that point.
func TestExecBoundedSingleContextSnapshot(t *testing.T) {
	ctx := &countingContext{Context: context.Background()}
	res := ExecBounded(ExecOptions{
		Ctx:            ctx,
		Name:           os.Args[0],
		Args:           []string{"-test.run=^$"},
		Deadline:       time.Minute,
		GracePeriod:    500 * time.Millisecond,
		MaxOutputBytes: 4096,
	})
	if res.TimedOut || res.Canceled || res.ExitCode != 0 {
		t.Fatalf("clean child misclassified: %+v", res)
	}
	if ctx.calls != 1 {
		t.Fatalf("context Err read %d times, want exactly 1", ctx.calls)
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
