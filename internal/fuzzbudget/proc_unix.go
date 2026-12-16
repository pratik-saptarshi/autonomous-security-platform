//go:build unix

package fuzzbudget

// Owned process groups on Unix.
//
// The sentinel leads a new group and stays unreaped until teardown, so the
// group id is held by a process this execution controls and cannot be reused
// while it can still be signalled. The child joins that group. A group kill is
// therefore always addressed to an owned group, even if the child leader has
// already exited and been reaped.

import (
	"os/exec"
	"syscall"
)

// groupGuard owns a process group until close.
type groupGuard struct {
	pgid     int
	sentinel *exec.Cmd
}

// startGroupGuard starts the sentinel as a new group leader. sleep is a
// long-lived, dependency-free sentinel; one hour exceeds every bounded run.
func startGroupGuard() (*groupGuard, error) {
	cmd := exec.Command("sleep", "3600")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &groupGuard{pgid: cmd.Process.Pid, sentinel: cmd}, nil
}

// attach puts the child into the owned group.
func (g *groupGuard) attach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: g.pgid}
}

// kill hard-kills the owned group.
func (g *groupGuard) kill(cmd *exec.Cmd) {
	if g == nil || g.sentinel == nil {
		return
	}
	_ = syscall.Kill(-g.pgid, syscall.SIGKILL)
}

// close ends ownership: the sentinel is killed (individually, never by group
// id) and reaped. After close no group signal is ever sent again.
func (g *groupGuard) close() {
	if g == nil || g.sentinel == nil {
		return
	}
	_ = g.sentinel.Process.Kill()
	_ = g.sentinel.Wait()
	g.sentinel = nil
}
