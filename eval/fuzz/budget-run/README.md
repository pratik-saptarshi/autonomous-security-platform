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
  corpus manifest entry whose promoted fixture exists and matches the digest is
  refused.

## Running

```
bash scripts/eval/fuzz-budget.sh                 # full inventory, pilot budget
bash scripts/eval/fuzz-budget.sh -target FuzzX   # one target, for diagnostics
```

The driver sets the repository's pinned offline Go environment
(`GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local`), builds
`cmd/fuzzbudget` once in a private temporary directory, and runs the campaign
on a disposable clone of the committed source. A genuine fuzz failure
therefore cannot write `testdata/fuzz` into the invoking worktree; if one
occurs, the driver keeps the disposable tree and prints its path, with up to
`MaxRetainedCrashers` (16) reproducers of at most 1 MiB each under
`<tree>/retained/` for promotion. On success the tree is deleted. The
promotion check runs against both the isolated campaign output and the gate
source (the invoking worktree, read-only).

Trusted execution assumptions: the repository source and the pinned Go 1.27.5
toolchain are trusted; fuzz-generated inputs are not. No network and no
secrets are used (the clone is local, modules are read-only and offline).
Exit codes: 0 all checks pass, 1 a check failed, 2 usage error. Uncommitted
edits are not part of the isolated campaign (the committed source is); the
unit tests cover the working tree.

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
refuses any crasher whose hash has no manifest entry, whose declared fixture is
missing, or whose fixture bytes do not match the declared digest. A symlinked
root or `testdata`/`fuzz` path is refused rather than silently skipped.

## Not claimed

No live SARIF, CycloneDX, VEX, in-toto, snapshot or receipt decoder fuzz
target exists at M0, and none is claimed from this infrastructure. Rust fuzz
targets are deferred to their parsers' introduction under a separately
approved pinned offline workflow.
