package fuzzbudget

// Bounded command execution for fuzz runs.
//
// `-fuzztime` is enforced by the Go fuzz coordinator after package and test
// setup, and cmd/go omits its backup test timeout when -fuzz is set, so the
// fuzz flag alone is not a command deadline. ExecBounded is: the whole child
// (startup, campaign, teardown) runs under a parent deadline or caller
// cancellation, its process group is interrupted first and killed after a
// grace period, and its output is drained into a bounded tail so a flooding
// or stuck child cannot exhaust memory.
//
// A wait for the direct child is not a wait for its group: fuzz workers are
// descendants, and one can outlive the leader while ignoring SIGINT. After
// Wait returns, the group is reconciled and any survivor is killed. A
// deadline or cancellation is reported as such even if the child exits 0
// while shutting down.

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
	GracePeriod    time.Duration
	MaxOutputBytes int
}

// ExecBounded runs one command under a hard parent deadline and returns its
// exit code, bounded output tail, and whether the deadline or a cancellation
// ended it. It never blocks past the deadline/grace plus a bounded drain.
func ExecBounded(o ExecOptions) RunResult {
	if o.Deadline <= 0 {
		return RunResult{ExitCode: -1, Output: "invalid deadline: the command would be unbounded"}
	}
	ctx := o.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	grace := o.GracePeriod
	if grace <= 0 {
		grace = KillGrace
	}
	maxOut := o.MaxOutputBytes
	if maxOut <= 0 {
		maxOut = MaxChildOutputBytes
	}
	cmd := exec.Command(o.Name, o.Args...)
	cmd.Dir = o.Dir
	if o.Env != nil {
		cmd.Env = o.Env
	}
	out := newTailBuffer(maxOut)
	cmd.Stdout, cmd.Stderr = out, out
	// WaitDelay bounds Wait's I/O drain once the process has exited (or is
	// killed), so an escaped descendant holding the pipe cannot hang us.
	cmd.WaitDelay = grace
	configureProcessGroup(cmd)
	if err := cmd.Start(); err != nil {
		return RunResult{ExitCode: -1, Output: err.Error()}
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	timer := time.NewTimer(o.Deadline)
	defer timer.Stop()
	var waitErr error
	timedOut, canceled := false, false
	select {
	case waitErr = <-done:
	case <-timer.C:
		timedOut = true
		waitErr = stopGroup(cmd, done, grace)
	case <-ctx.Done():
		canceled = true
		waitErr = stopGroup(cmd, done, grace)
	}
	// Wait established the leader's exit, not that the group is empty: a
	// descendant may survive it (and may ignore the interrupt). Reap it.
	reapGroup(cmd.Process)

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

// stopGroup interrupts the child group, waits up to grace for the leader, then
// kills the group and waits for the bounded drain.
func stopGroup(cmd *exec.Cmd, done <-chan error, grace time.Duration) error {
	_ = interruptGroup(cmd.Process)
	select {
	case err := <-done:
		return err
	case <-time.After(grace):
		_ = killGroup(cmd.Process)
		return <-done // WaitDelay bounds the remaining I/O drain
	}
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
