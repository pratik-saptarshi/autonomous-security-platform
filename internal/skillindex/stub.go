// Package skillindex builds and verifies the vendored AEP skill library
// (Amendment A3, TASK-0112). Stdlib only. RED-phase stubs: not implemented.
package skillindex

import (
	"errors"
	"io"
)

// BuildOptions are the inputs of Build.
type BuildOptions struct {
	Src      string // untrusted checkout of the AEP skills/ directory
	Pin      string // 40-hex upstream commit
	Routing  string // routing.tsv
	Out      string // output root (default skills/aep)
	Upstream string // OWNER/REPO
	Branch   string
}

var errNotImplemented = errors.New("not implemented")

// Build is a RED-phase stub.
func Build(o BuildOptions) error { return errNotImplemented }

// Verify is a RED-phase stub.
func Verify(root string) []string { return []string{"not implemented"} }

// ParseFrontmatter is a RED-phase stub.
func ParseFrontmatter(b []byte) (map[string]string, bool) { return nil, false }

// Run is a RED-phase stub.
func Run(args []string, stdout, stderr io.Writer) int { return 99 }
