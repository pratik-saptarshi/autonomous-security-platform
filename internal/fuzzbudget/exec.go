package fuzzbudget

// Bounded command execution for fuzz runs.
//
// `-fuzztime` is enforced by the Go fuzz coordinator after package and test
// setup, and cmd/go omits its backup test timeout when -fuzz is set, so the
// fuzz flag alone is not a command deadline. ExecBounded is: the whole child
// (startup, campaign, teardown) runs under a parent deadline, its process
// group is interrupted on expiry and killed after a grace period, and its
// output is drained into a bounded tail so a flooding or stuck child cannot
// exhaust memory. A timeout is reported as such even if the child exits 0
// while shutting down.

import (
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
	Dir            string
	Name           string
	Args           []string
	Env            []string // nil inherits
	Deadline       time.Duration
	GracePeriod    time.Duration
	MaxOutputBytes int
}

// ExecBounded runs one command under a hard parent deadline and returns its
// exit code, bounded output tail and whether the deadline fired. It never
// blocks past deadline+grace plus a bounded drain.
func ExecBounded(o ExecOptions) RunResult {
	if o.Deadline <= 0 {
		return RunResult{ExitCode: -1, Output: "invalid deadline: the command would be unbounded"}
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
	timedOut := false
	select {
	case waitErr = <-done:
	case <-timer.C:
		timedOut = true
		_ = interruptGroup(cmd.Process)
		select {
		case waitErr = <-done:
		case <-time.After(grace):
			_ = killGroup(cmd.Process)
			waitErr = <-done // WaitDelay bounds the remaining I/O drain
		}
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
	if timedOut && code == 0 {
		code = -1 // a timeout is never a success, even on a clean shutdown
	}
	return RunResult{ExitCode: code, Output: out.String(), TimedOut: timedOut}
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
