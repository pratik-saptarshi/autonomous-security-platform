package evalcorpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Cross-harness agreement (TASK-0004, SUB-0004.3): the Rust golden harness
// reports the same outcome set for the seed corpus as this Go harness. The
// ledger is the shared contract: each harness derives the set from
// testdata/manifest.json independently and must reproduce the ledger exactly,
// so a divergence in either reader fails on that side. The Rust half is
// rust/parsers/tests/golden_selftest.rs; both run in CI (go-checks and
// rust-checks, plus bootstrap.sh in the clean-clone eval).
const crossHarnessLedger = "eval/harness/rust-golden-selftest/seed-outcomes.tsv"

func TestCrossHarnessSeedOutcomeAgreement(t *testing.T) {
	m := mustLoad(t, corpusRoot)
	derived := map[string]string{}
	for _, e := range m.Fixtures {
		derived[e.ID] = e.Format + "\t" + e.Expected.Outcome
	}

	b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(crossHarnessLedger)))
	if err != nil {
		t.Fatalf("read shared outcome ledger: %v", err)
	}
	reported := map[string]string{}
	for n, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 3 {
			t.Fatalf("%s:%d: %d columns, want 3", crossHarnessLedger, n+1, len(cols))
		}
		if cols[0] == "" || cols[1] == "" || cols[2] == "" {
			t.Fatalf("%s:%d: empty column", crossHarnessLedger, n+1)
		}
		if _, dup := reported[cols[0]]; dup {
			t.Fatalf("%s:%d: duplicate id %q", crossHarnessLedger, n+1, cols[0])
		}
		reported[cols[0]] = cols[1] + "\t" + cols[2]
	}

	if len(reported) != len(derived) {
		t.Errorf("ledger reports %d fixtures, manifest has %d", len(reported), len(derived))
	}
	for id, want := range derived {
		if got, ok := reported[id]; !ok || got != want {
			t.Errorf("%s: ledger %q, manifest %q", id, got, want)
		}
	}
	for id := range reported {
		if _, ok := derived[id]; !ok {
			t.Errorf("%s: in the ledger but not in the manifest", id)
		}
	}
}
