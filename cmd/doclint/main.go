// Command doclint checks that relative links and anchors in the repository's
// Markdown docs resolve (TASK-0006 docs-lint).
package main

import (
	"os"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/doclint"
)

func main() { os.Exit(doclint.Run(os.Args[1:], os.Stdout, os.Stderr)) }
