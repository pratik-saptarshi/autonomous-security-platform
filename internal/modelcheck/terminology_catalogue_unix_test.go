//go:build unix

package modelcheck

import (
	"path/filepath"
	"strings"
	"testing"
)

// PR #32 fix round: an event catalogue is read through the same ancestor-chain
// guard as every other repository file.

const catalogueCfg = `{
  "version": 1,
  "table": "contexts/terminology.tsv",
  "roots": ["kernel"],
  "exclude": [],
  "eventCatalogues": ["contracts/events.txt"],
  "allowlist": []
}
`

func TestTerminologyLintCatalogueBehindSymlinkedDirectoryIsRefused(t *testing.T) {
	for name, content := range map[string]string{"violating": "AlertRaised\n", "clean": "FindingRaised\n"} {
		t.Run(name, func(t *testing.T) {
			root, outside := t.TempDir(), t.TempDir()
			mustWrite(t, filepath.Join(outside, "events.txt"), content)
			writeTree(t, root, map[string]string{
				cfgRel: catalogueCfg, "contexts/terminology.tsv": cleanTSV(),
				"kernel/cmd/kernel/main.go": "package main\n\nfunc main() {}\n",
			})
			mustSymlink(t, outside, filepath.Join(root, "contracts"))
			out := RunTerminologyLint(root, cfgRel, func() (*TermCatalog, error) { return testCatalog(), nil })
			joined := strings.Join(out.Findings, "\n")
			if out.Status != TermFail || !strings.Contains(joined, "contracts/events.txt") || !strings.Contains(joined, "symlink") {
				t.Fatalf("want FAIL naming the symlink for contracts/events.txt, got %+v", out)
			}
			if strings.Contains(joined, "AlertRaised") || strings.Contains(joined, "alert") || out.Files != 1 {
				t.Fatalf("the catalogue behind the symlink was read or counted (Files=%d): %+v", out.Files, out)
			}
		})
	}
}

func TestTerminologyLintCatalogueFileGuards(t *testing.T) {
	base := map[string]string{
		cfgRel: catalogueCfg, "contexts/terminology.tsv": cleanTSV(),
		"kernel/cmd/kernel/main.go": "package main\n\nfunc main() {}\n",
	}
	t.Run("a catalogue that does not exist yet is not a target", func(t *testing.T) {
		out := runTree(t, base)
		if out.Status != TermSkip || len(out.Findings) != 0 {
			t.Fatalf("want SKIP, got %+v", out)
		}
	})
	t.Run("a regular catalogue is still scanned", func(t *testing.T) {
		out := runTree(t, with(base, map[string]string{"contracts/events.txt": "AlertRaised\n"}))
		if out.Status != TermFail || !strings.Contains(strings.Join(out.Findings, "\n"), "contracts/events.txt:1") {
			t.Fatalf("got %+v", out)
		}
	})
	t.Run("a symlinked catalogue file is refused", func(t *testing.T) {
		root, outside := t.TempDir(), t.TempDir()
		mustWrite(t, filepath.Join(outside, "e.txt"), "FindingRaised\n")
		writeTree(t, root, base)
		mustSymlink(t, filepath.Join(outside, "e.txt"), filepath.Join(root, "contracts", "events.txt"))
		out := RunTerminologyLint(root, cfgRel, func() (*TermCatalog, error) { return testCatalog(), nil })
		if out.Status != TermFail || !strings.Contains(strings.Join(out.Findings, "\n"), "symlink") {
			t.Fatalf("got %+v", out)
		}
	})
	t.Run("an oversize catalogue is a finding", func(t *testing.T) {
		out := runTree(t, with(base, map[string]string{"contracts/events.txt": strings.Repeat("FindingRaised\n", 80000)}))
		if out.Status != TermFail || !strings.Contains(strings.Join(out.Findings, "\n"), "1 MiB") {
			t.Fatalf("got %+v", out)
		}
	})
}
