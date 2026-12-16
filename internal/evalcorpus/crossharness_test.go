package evalcorpus

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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

// parseOutcomeLedger reads the shared ledger: comment and blank lines skipped,
// three tab-separated columns, unique ids, a known outcome. Lines split on LF;
// a CRLF file is accepted by stripping the trailing CR, but a bare CR inside a
// column is preserved, so it fails the outcome check instead of being silently
// normalized away.
func parseOutcomeLedger(b []byte) (map[string]string, error) {
	out := map[string]string{}
	for n, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 3 {
			return nil, fmt.Errorf("line %d: %d columns, want 3", n+1, len(cols))
		}
		if cols[0] == "" || cols[1] == "" {
			return nil, fmt.Errorf("line %d: empty column", n+1)
		}
		if cols[2] != "accept" && cols[2] != "reject" {
			return nil, fmt.Errorf("line %d: unknown outcome %q", n+1, cols[2])
		}
		if _, dup := out[cols[0]]; dup {
			return nil, fmt.Errorf("line %d: duplicate id %q", n+1, cols[0])
		}
		out[cols[0]] = cols[1] + "\t" + cols[2]
	}
	return out, nil
}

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
	reported, err := parseOutcomeLedger(b)
	if err != nil {
		t.Fatalf("%s: %v", crossHarnessLedger, err)
	}
	if !reflect.DeepEqual(reported, derived) {
		t.Errorf("Go harness's outcome set differs from the shared ledger:\n ledger: %v\n manifest: %v", reported, derived)
	}
}

// Minor 3: LF and CRLF ledgers read identically, and the checked-in ledger is
// pinned to LF (see .gitattributes).
func TestOutcomeLedgerLineEndings(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(crossHarnessLedger)))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte("\r")) {
		t.Fatalf("%s must stay LF-only", crossHarnessLedger)
	}
	lf, err := parseOutcomeLedger(b)
	if err != nil {
		t.Fatal(err)
	}
	crlf, err := parseOutcomeLedger([]byte(strings.ReplaceAll(string(b), "\n", "\r\n")))
	if err != nil {
		t.Fatalf("CRLF ledger: %v", err)
	}
	if !reflect.DeepEqual(lf, crlf) {
		t.Errorf("LF and CRLF ledgers differ:\n LF: %v\n CRLF: %v", lf, crlf)
	}
	if _, err := parseOutcomeLedger([]byte("id\tsarif\taccept\rx\n")); err == nil {
		t.Error("a bare CR inside a column was silently normalized")
	}
}

// Minor 1: Go's typed decoder accepts zero values the Rust reader rejects
// (documented divergence in TASK-0004's report). Pinned here so the Go side
// cannot drift silently.
func TestManifestZeroValueAcceptanceGoSide(t *testing.T) {
	for _, doc := range []string{
		`{"schema_version":1}`,
		`{"schema_version":1,"fixtures":null}`,
		`{"schema_version":1,"excluded_dirs":null,"fixtures":[]}`,
		`{"schema_version":1,"excluded_dirs":[{"dir":"commit-subjects","reason":"x"}],"fixtures":null}`,
	} {
		if _, err := Parse([]byte(doc)); err != nil {
			t.Errorf("Go decoder should accept %q as zero values: %v", doc, err)
		}
	}
	h := strings.Repeat("0", 64)
	emptyPin := `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"reject","normalized":""},"provenance":"x"}]}`
	if _, err := Parse([]byte(emptyPin)); err != nil {
		t.Errorf("Go loader treats a present-but-empty reject pin as absent: %v", err)
	}
}

// Minor 1: the Go side of the case rules TASK-0004 documents as diverging from
// the Rust reader. Go uses EqualFold (simple Unicode case folding) for reserved
// corpus names and simple per-rune lowercasing for identity; Rust's stdlib
// cannot reproduce either exactly (see rust/parsers/tests/golden_selftest.rs).
func TestManifestCaseRulesGoSide(t *testing.T) {
	for _, doc := range []string{
		`{"schema_version":1,"excluded_dirs":[{"dir":"ſarif","reason":"x"}],"fixtures":[]}`,
		`{"schema_version":1,"excluded_dirs":[{"dir":"SARIF","reason":"x"}],"fixtures":[]}`,
	} {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("Go EqualFold should reject the reserved-name variant %q", doc)
		}
	}
	h := strings.Repeat("0", 64)
	e := func(id, p string) string {
		return `{"id":"` + id + `","format":"sarif","path":"` + p + `","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":"x"}`
	}
	ids := `{"schema_version":1,"fixtures":[` + e("İ", "sarif/a") + `,` + e("i", "sarif/b") + `]}`
	if _, err := Parse([]byte(ids)); err == nil {
		t.Error("Go's simple lowercase should collide the ids İ and i")
	}
}
