# eval/fuzz/budget-run (TASK-0005)

Bounded fuzz-budget eval for the repository's native Go fuzz targets, runner
`scripts/eval/fuzz-budget.sh`.

## Scope at M0 (Amendment A5-R1)

This is the M0 fuzz infrastructure, not live parser coverage. A5-R1 moves the
Go decoder targets (SUB-0005.1) and the Rust parser targets (SUB-0005.2) to
each decoder's introduction (TASK-0011, TASK-0012 and later); this eval does
not claim them, adds no `cargo-fuzz` dependency and changes no Rust toolchain.

At M0 the eval asserts:

- a non-empty explicit target inventory (`targets.tsv`) that includes a
  self-test/planted-crasher target;
- golden-seed presence and coverage for every working target;
- failure on a missing or zero-selected target;
- a bounded positive run of every working target (pilot budget: 60 seconds per
  target, recorded in the inventory and revisited at R0 exit);
- detection and reporting of a synthetic planted panic, limit escape and
  non-contract error in the self-test target;
- failure on any unexpected panic, limit escape or non-contract error; and
- the crasher-promotion check (SUB-0005.3): a fuzz crasher without a shared
  corpus manifest entry is refused.

## Inventory

`targets.tsv`, tab-separated, comments (`#`) and blank lines ignored:

```
package	fuzz	kind	budget_seconds	seeds
```

- `package` is repo-relative (`./internal/...`); `fuzz` is the `FuzzX` name.
- `kind` is `working` or `selftest`; exactly one `selftest` target exists.
- `budget_seconds` is the per-target fuzz time for the positive run. Working
  targets use the 60-second pilot; the self-test uses a short control budget
  because it exists to exercise failure detection, not coverage.
- `seeds` is `-` (none) or comma-separated repo-relative golden seed files.
  Working targets must list at least one; the planted-crasher target lists
  none. Each seed must exist as a regular, non-empty file, and the fuzz target
  registers exactly the inventory's seeds.

## Crasher promotion (SUB-0005.3)

When a fuzz run finds a crasher, Go writes it under the package's
`testdata/fuzz/<FuzzName>/<hash>`. Before the fix lands it must be promoted to
a golden fixture: its bytes are copied into the shared corpus under a format
directory and `testdata/manifest.json` gains an entry whose `sha256` is the
crasher's hash and whose provenance names the fuzz target. The shared corpus
integrity check (`TestManifestIntegrity`) never sees a package-level
`testdata/fuzz` directory, so `fuzzbudget check-crashers` scans for those and
refuses any crasher whose hash has no manifest entry.

## Not claimed

No live SARIF, CycloneDX, VEX, in-toto, snapshot or receipt decoder fuzz
target exists at M0, and none is claimed from this infrastructure. Rust fuzz
targets are deferred to their parsers' introduction under a separately
approved pinned offline workflow.
