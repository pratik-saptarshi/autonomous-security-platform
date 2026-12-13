// Command projectsync projects plan and task state from this repository into
// the private GitHub Project board, one way (build-lane tooling, not gate
// evidence).
package main

import (
	"os"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/projectsync"
)

func main() {
	os.Exit(projectsync.Run(os.Args[1:], os.Stdout, os.Stderr))
}
