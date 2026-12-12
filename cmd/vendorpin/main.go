// Command vendorpin verifies, deliberately regenerates and records the
// freshness of vendored-tree sha256 manifests (TASK-0007).
package main

import (
	"os"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/vendorpin"
)

func main() {
	os.Exit(vendorpin.Run(os.Args[1:], os.Stdout, os.Stderr))
}
