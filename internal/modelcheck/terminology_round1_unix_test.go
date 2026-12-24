//go:build unix

package modelcheck

import (
	"path/filepath"
	"strings"
	"testing"
)

// Finding 3a: a symlink above a configured root is refused, not followed.
func TestTerminologyLintAncestorSymlinkAboveRootIsRefused(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	mustWrite(t, filepath.Join(outside, "pkg", "a.go"), "package x\n\ntype AlertBox struct{}\n")
	cfg := strings.Replace(excludeCfg, `"roots": ["control-plane"]`, `"roots": ["link/pkg"]`, 1)
	cfg = strings.Replace(cfg, "control-plane/cmd/", "link/pkg/cmd/", -1)
	writeTree(t, root, map[string]string{cfgRel: cfg, "contexts/terminology.tsv": cleanTSV()})
	mustSymlink(t, outside, filepath.Join(root, "link"))
	out := RunTerminologyLint(root, cfgRel, func() (*TermCatalog, error) { return testCatalog(), nil })
	if out.Status != TermFail || !strings.Contains(strings.Join(out.Findings, "\n"), "symlink") {
		t.Fatalf("an ancestor symlink above a root must be refused (FAIL naming the symlink): %+v", out)
	}
	if strings.Contains(strings.Join(out.Findings, "\n"), "AlertBox") || strings.Contains(strings.Join(out.Findings, "\n"), "alert") {
		t.Fatalf("the tree behind the symlink was read: %+v", out)
	}
}
