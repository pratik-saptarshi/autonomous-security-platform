// Command skillindex builds and verifies the vendored AEP skill library.
package main

import (
	"os"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/skillindex"
)

func main() {
	os.Exit(skillindex.Run(os.Args[1:], os.Stdout, os.Stderr))
}
