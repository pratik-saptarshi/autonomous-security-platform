// Command termlint is the ubiquitous-language lint (TASK-0096): it reports
// identifiers, schema names and event names that use a banned synonym of a
// glossary term. Build-lane governance tooling; lexical matching only.
package main

import (
	"os"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck"
)

func main() {
	os.Exit(modelcheck.RunTermlint(os.Args[1:], os.Stdout, os.Stderr))
}
