package fuzzbudget

// Bounded command execution for fuzz runs.
//
// `-fuzztime` is enforced by the Go fuzz coordinator after package and test
// setup, and cmd/go omits its backup test timeout when -fuzz is set, so the
// fuzz flag alone is not a command deadline. ExecBounded is: the whole child
// (startup, campaign, teardown) runs under a parent deadline or caller
// cancellation, and its output is drained into a bounded tail so a flooding
// child cannot exhaust memory.
//
// Result precedence is defined at publication: if the context is done when the
// command returns, the result is canceled or timed out even when the child
// also exited 0 (an interrupt can race a successful exit). The child's own
// exit status never overrides that.
//
// Process-group ownership: on Unix the executor starts a sentinel process
// that leads a new group before the child starts, and the child joins that
// group. The sentinel is kept unreaped until teardown, so the numeric group id
// cannot be reused while it can still be signalled: a group kill is always
// addressed to a group this execution owns. Teardown on cancellation or
// deadline is a hard SIGKILL of that group (fuzz campaigns keep no state that
// needs a graceful flush); on normal completion only the sentinel is reaped,
// and any descendant that outlived a successful leader is not signalled.
// On platforms without process groups only the direct child is killed; the
// deadline and bounded output still hold.

import (
	"context"
	"errors"
	"os/exec"
	"sync"
	"time"
)

const (
	// MaxChildOutputBytes bounds the child output kept for classification.
	MaxChildOutputBytes = 256 << 10
)

// ExecOptions is one bounded child command.
type ExecOptions struct {
	Ctx            context.Context // nil means no cancellation
	Dir            string
	Name           string
	Args           []string
	Env            []string // nil inherits
	Deadline       time.Duration
	GracePeriod    time.Duration // I/O drain bound after teardown
	MaxOutputBytes int
}

// ExecBounded runs one command under a hard parent deadline and returns its
// exit code, bounded output tail, and whether the deadline or a cancellation
// ended it. It never blocks past the deadline plus a bounded drain.
func ExecBounded(o ExecOptions) RunResult {
	if o.Deadline <= 0 {
		return RunResult{ExitCode: -1, Output: "invalid deadline: the command would be unbounded"}
	}
	parent := o.Ctx
	if parent == nil {
		parent = context.Background()
	}
	grace := o.GracePeriod
	if grace <= 0 {
		grace = KillGrace
	}
	maxOut := o.MaxOutputBytes
	if maxOut <= 0 {
		maxOut = MaxChildOutputBytes
	}

	guard, err := startGroupGuard()
	if err != nil {
		return RunResult{ExitCode: -1, Output: "cannot establish process-group ownership: " + err.Error()}
	}
	defer guard.close()

	ctx, cancel := context.WithTimeout(parent, o.Deadline)
	defer cancel()

	cmd := exec.Command(o.Name, o.Args...)
	cmd.Dir = o.Dir
	if o.Env != nil {
		cmd.Env = o.Env
	}
	guard.attach(cmd)
	// WaitDelay bounds Wait's I/O drain once the process has exited (or is
	// killed), so an escaped descendant holding the pipe cannot hang us.
	cmd.WaitDelay = grace
	out := newTailBuffer(maxOut)
	cmd.Stdout, cmd.Stderr = out, out

	if err := cmd.Start(); err != nil {
		return RunResult{ExitCode: -1, Output: err.Error()}
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var waitErr error
	select {
	case waitErr = <-done:
	case <-ctx.Done():
		guard.kill(cmd)
		waitErr = <-done
	}

	// Defined precedence at publication: if the context is done now, the run
	// is canceled or timed out even when the child also exited 0. The kill is
	// safe here because the sentinel still owns the group until close.
	timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
	canceled := !timedOut && errors.Is(ctx.Err(), context.Canceled)
	if timedOut || canceled {
		guard.kill(cmd)
	}

	code := 0
	if waitErr != nil {
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			code = ee.ExitCode()
		} else {
			code = -1
		}
	}
	if (timedOut || canceled) && code == 0 {
		code = -1 // a deadline or cancellation is never a success
	}
	return RunResult{ExitCode: code, Output: out.String(), TimedOut: timedOut, Canceled: canceled}
}

// tailBuffer keeps the last max bytes written and counts the total, so huge
// child output is drained without being retained. It is safe for concurrent
// writers.
type tailBuffer struct {
	mu    sync.Mutex
	max   int
	buf   []byte
	total int64
}

func newTailBuffer(max int) *tailBuffer { return &tailBuffer{max: max} }

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.total += int64(len(p))
	if len(p) >= b.max {
		b.buf = append(b.buf[:0], p[len(p)-b.max:]...)
		return len(p), nil
	}
	if over := len(b.buf) + len(p) - b.max; over > 0 {
		b.buf = b.buf[over:]
	}
	b.buf = append(b.buf, p...)
	return len(p), nil
}

func (b *tailBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := string(b.buf)
	if b.total > int64(len(b.buf)) {
		s = "[... output truncated ...]\n" + s
	}
	return s
}
