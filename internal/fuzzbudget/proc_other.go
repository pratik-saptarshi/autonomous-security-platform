//go:build !unix

package fuzzbudget

// Fallback process control on platforms without process groups (for example
// Windows): there is no sentinel and no group, so cancellation kills only the
// direct child. The deadline, precedence and bounded output still hold;
// descendant cleanup is weaker and documented as such.

import (
	"os/exec"
)

// groupGuard is a no-op where process groups do not exist.
type groupGuard struct{}

func startGroupGuard() (*groupGuard, error) { return &groupGuard{}, nil }

func (g *groupGuard) attach(cmd *exec.Cmd) {}

func (g *groupGuard) kill(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (g *groupGuard) close() {}
