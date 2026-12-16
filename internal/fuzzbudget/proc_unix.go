//go:build unix

package fuzzbudget

// Process-group control on Unix: the child leads its own group, so a timeout
// or cancellation reaches the Go test process and every fuzz worker it
// started, and a survivor is reaped even after the leader exits.

import (
	"os"
	"os/exec"
	"syscall"
)

func configureProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func interruptGroup(p *os.Process) error {
	if p == nil {
		return nil
	}
	return syscall.Kill(-p.Pid, syscall.SIGINT)
}

func killGroup(p *os.Process) error {
	if p == nil {
		return nil
	}
	return syscall.Kill(-p.Pid, syscall.SIGKILL)
}

// reapGroup kills any process still in the child's group after the leader was
// waited for. The group id stays the leader's pid while members exist; a pid
// reuse window remains, documented as a residual risk.
func reapGroup(p *os.Process) {
	if p == nil {
		return
	}
	if err := syscall.Kill(-p.Pid, 0); err != nil {
		return // no such group
	}
	_ = syscall.Kill(-p.Pid, syscall.SIGKILL)
}
