// Package skillindex builds and verifies the vendored AEP skill library
// (Amendment A3, TASK-0112). Standard library only. The source tree handed to
// Build is untrusted data: it is read, never executed, and never followed
// through symlinks that leave it. Verify is offline and never reads the source.
package skillindex

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"regexp"
	"strings"
)

const (
	// SchemaVersion is the MANIFEST.json schema version.
	SchemaVersion = 1
	// MaxIndexBytes is the per-phase index budget (about 2,500 estimated tokens).
	MaxIndexBytes = 10000
	// HeavyTokens: a skill whose SKILL.md estimates above this is "heavy".
	HeavyTokens = 6000
	// MasterName is the only skill directory allowed under .claude/skills.
	MasterName = "autonomous-secure-SDLC"
	// Master skill budgets (Amendment A3 section 3).
	MaxMasterLines  = 500
	MaxMasterTokens = 5000
	MaxMasterDesc   = 1024

	maxManifestDesc  = 200
	maxIndexDesc     = 110
	maxFileBytes     = 8 << 20
	maxVendoredTotal = 16 << 20

	defaultOut      = "skills/aep"
	defaultUpstream = "pratik-saptarshi/autonomous-engineering-platform"
	defaultBranch   = "develop"
)

// Phases is the fixed, ordered phase list; one index file per phase.
var Phases = []string{"intake", "spec", "plan", "build", "review", "integrate", "release", "supply", "ops", "writing"}

var (
	validTiers   = map[string]int{"C": 0, "M": 1, "S": 2, "R": 3, "W": 4}
	validRoles   = map[string]bool{"pl": true, "im": true, "rv": true, "rl": true, "sec": true, "ops": true}
	validPhases  = map[string]bool{}
	allowedLicen = map[string]bool{"MIT": true, "Apache-2.0": true}
	idRe         = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	pinRe        = regexp.MustCompile(`^[0-9a-f]{40}$`)
	repoRe       = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	branchRe     = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)
)

func init() {
	for _, p := range Phases {
		validPhases[p] = true
	}
}

func validID(id string) bool {
	return idRe.MatchString(id) && !strings.Contains(id, "..")
}

// classify decides whether a file is vendored (content only). Everything that
// is not markdown, plain text or an exact LICENSE/NOTICE/COPYING is withheld
// with a reason class. Extensions compare case-insensitively.
func classify(rel string) (vendor bool, reason string) {
	base := path.Base(rel)
	switch base {
	case "LICENSE", "NOTICE", "COPYING":
		return true, ""
	}
	switch strings.ToLower(path.Ext(base)) {
	case ".md", ".txt":
		return true, ""
	case ".js", ".mjs", ".cjs", ".ts", ".sh", ".py":
		return false, "script"
	case ".html", ".htm", ".svg":
		return false, "markup"
	case ".json", ".yaml", ".yml", ".toml":
		return false, "data"
	}
	return false, "other"
}

// safeRel reports whether p is a clean, relative, slash-separated path that
// cannot leave its directory.
func safeRel(p string) bool {
	if p == "" || strings.ContainsAny(p, "\\\x00") || strings.HasPrefix(p, "/") {
		return false
	}
	if path.Clean(p) != p {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." || part == "." || part == "" {
			return false
		}
	}
	return true
}

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// truncRunes cuts s to at most n runes, ending in an ellipsis if cut.
func truncRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func countLines(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	n := strings.Count(string(b), "\n")
	if b[len(b)-1] != '\n' {
		n++
	}
	return n
}

func estTokens(n int) int { return n / 4 }

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
