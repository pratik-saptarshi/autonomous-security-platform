package fuzztargets

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/evalcorpus"
	"github.com/pratik-saptarshi/autonomous-security-platform/internal/fuzzbudget"
)

// repoRoot is the repository root from this package's test directory.
const repoRoot = "../.."

// addInventorySeeds registers the golden seeds the inventory lists for one
// target. The inventory is the single source: a dropped seed fails
// TestFuzzTargetsCoverInventory, and a target that stops calling this helper
// registers no golden seed at all.
func addInventorySeeds(f *testing.F, fuzzName string) {
	f.Helper()
	inv, err := fuzzbudget.LoadInventory(repoRoot)
	if err != nil {
		f.Fatalf("load inventory: %v", err)
	}
	seeds := inv.SeedsFor(fuzzName)
	if len(seeds) == 0 {
		f.Fatalf("%s: no golden seeds in %s", fuzzName, fuzzbudget.InventoryPath)
	}
	for _, rel := range seeds {
		b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			f.Fatalf("%s: seed %s: %v", fuzzName, rel, err)
		}
		f.Add(b)
	}
}

// FuzzManifestParse fuzzes the shared corpus manifest parser. A rejection is
// a contract outcome, not a test failure; a panic is the failure.
func FuzzManifestParse(f *testing.F) {
	addInventorySeeds(f, "FuzzManifestParse")
	f.Add([]byte(""))
	f.Add([]byte("{"))
	f.Add([]byte(`{"schema_version":1,"fixtures":[]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 0 && data[0] == 0xff {
			panic("throwaway probe: deliberate campaign failure to exercise the fuzz-crashers artifact upload")
		}
		_, _ = evalcorpus.Parse(data)
	})
}

// FuzzEvalIndexParse fuzzes the eval registry parser.
func FuzzEvalIndexParse(f *testing.F) {
	addInventorySeeds(f, "FuzzEvalIndexParse")
	f.Add([]byte(""))
	f.Add([]byte("{"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = evalcorpus.ParseIndex(data)
	})
}

// TestFuzzTargetsCoverInventory ties the fuzz functions here to the explicit
// inventory in both directions: every working inventory target is declared
// here with golden seeds, and every declared target is in the inventory.
func TestFuzzTargetsCoverInventory(t *testing.T) {
	inv, err := fuzzbudget.LoadInventory(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	declared := map[string]bool{"FuzzManifestParse": true, "FuzzEvalIndexParse": true}
	inInventory := map[string]bool{}
	for _, tgt := range inv.Targets {
		if tgt.Kind != fuzzbudget.KindWorking {
			continue
		}
		inInventory[tgt.Fuzz] = true
		if !declared[tgt.Fuzz] {
			t.Errorf("inventory target %s has no fuzz function in this package", tgt.Fuzz)
		}
		if len(inv.SeedsFor(tgt.Fuzz)) == 0 {
			t.Errorf("%s has no golden seeds", tgt.Fuzz)
		}
	}
	for name := range declared {
		if !inInventory[name] {
			t.Errorf("declared target %s is not in the inventory", name)
		}
	}
}
