// Command sddgate generates SDD briefs and checks SDD artifacts against the
// pillar templates (TASK-0097). Build-lane governance tooling only.
package main

import (
	"os"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck"
)

func main() {
	os.Exit(modelcheck.RunSDDGate(os.Args[1:], os.Stdout, os.Stderr))
}
