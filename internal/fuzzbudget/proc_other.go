//go:build !unix

package fuzzbudget

// Fallback process control on platforms without process groups (for example
// Windows): only the direct child is signalled and there is no group to reap.
// The deadline, cancellation and bounded output still hold; descendant
// cleanup is weaker and documented as such.

import (
	"os"
	"os/exec"
)

func configureProcessGroup(cmd *exec.Cmd) {}

func interruptGroup(p *os.Process) error {
	if p == nil {
		return nil
	}
	return p.Signal(os.Interrupt)
}

func killGroup(p *os.Process) error {
	if p == nil {
		return nil
	}
	return p.Kill()
}

func reapGroup(p *os.Process) {}
