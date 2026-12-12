# TASK-0002 implementer report

## Domain-model check
Touches no glossary term, invariant or context boundary beyond test-data plumbing (P8/P9 are served indirectly: the corpus is the deterministic input set for later parsers). No domain terms introduced beyond the brief ("fixture", "manifest", "corpus", "expected outcome"). TASK-0079/0080 glossary does not exist yet.

## Decisions
- Module: added a root-level module `github.com/pratik-saptarshi/autonomous-security-platform` (`/go.mod`, stdlib only, no `require`) and `.` to `go.work`, so `go test ./internal/evalcorpus` runs from the repo root. The root module does not swallow `kernel/`, `control-plane/`, `gateway/` (nested modules are excluded from it).
- Corpus root is `testdata/` per the card; manifest is `testdata/manifest.json` (JSON, `schema_version` 1).
- `testdata/commit-subjects/` is a NON-corpus fixture dir (plain-text ciguard eval inputs from TASK-0001). Decision: excluded by name, but the exclusion is explicit and reviewable inside the manifest (`excluded_dirs` with a reason), and any other unlisted top-level dir fails closed ("unknown directory"). A test proves removing the exclusion makes the check fail.
- Pinned normalized output: for `accept` entries `expected.normalized` is a path under `testdata/normalized/` with its own `normalized_sha256`. Parsers do not exist yet (TASK-0011+), so these are placeholder files, labelled as such in provenance.

## RED record (before any implementation)
Tests: `internal/evalcorpus/evalcorpus_test.go` (TestManifestIntegrity plus mutation/tamper/loader tests). Seed documents under `testdata/{sarif,cyclonedx,vex,in-toto,snapshots,policies,receipts}/` (hand-written, one valid + one malformed each) are committed without a manifest. `go.mod`/`go.work` are scaffolding committed in the RED commit so the package can be addressed at all.

Command: `go test ./internal/evalcorpus -run TestManifestIntegrity`

Observation 1 (committed state, exit 1): compile failure, matches the brief's first stated reason (no schema/loader/check exists):
```
# github.com/pratik-saptarshi/autonomous-security-platform/internal/evalcorpus [...evalcorpus.test]
internal/evalcorpus/evalcorpus_test.go:13:43: undefined: Manifest
internal/evalcorpus/evalcorpus_test.go:15:12: undefined: Load
internal/evalcorpus/evalcorpus_test.go:15:37: undefined: ManifestFile
internal/evalcorpus/evalcorpus_test.go:59:17: undefined: Check
...
```
Observation 2 (throwaway uncommitted stub that only walks files and has no manifest, deleted afterwards): fails on the brief's second reason:
```
--- FAIL: TestManifestIntegrity (0.00s)
    evalcorpus_test.go:60: corpus integrity failed: [../../testdata/cyclonedx/valid.cdx.json: fixture without manifest entry ../../testdata/in-toto/... (all 16 files)]
FAIL
```
Both failures match the independently stated reasons; neither passed first time.

## Tests and expected failures (mutation proofs)
All in `internal/evalcorpus/evalcorpus_test.go`; each mutant must make `Check`/`Parse` fail: duplicate id (SUB-0002.1), 13 invalid-manifest variants, one flipped byte in a fixture copy and in a normalized file (SUB-0002.2), unlisted file, entry with deleted file, deleted normalized file, orphan normalized file, unknown top-level dir, removal of the `commit-subjects` exclusion, symlink in corpus. Coverage test asserts each of 7 formats has an accept and a reject seed (SUB-0002.3).

## GREEN
`go test -count=1 -v ./internal/evalcorpus`: 13 tests PASS. `bash scripts/eval/bootstrap.sh` (clean clone of committed files): `== result: 51 passed, 0 failed ==` (includes 2 new checks: corpus integrity with `go vet ./internal/...`, and root go.mod has no `require`).

## Commits
1. `test(evalcorpus): add manifest-integrity eval, seed fixtures and RED record`
2. `feat(evalcorpus): manifest schema v1, loader and corpus integrity check`
3. `docs(sdd): TASK-0002 green record` (this update)
Eval registry (TASK-0008) does not exist yet: `eval/corpus/manifest-integrity` is not registered; note for TASK-0008. The eval is wired into `scripts/eval/bootstrap.sh` (extended in place).

## Not verified / honest gaps
- Expected outcome (accept/reject) is pinned but cannot be checked against a parser (none exists); "disagree on expected outcome" is enforced only structurally (accept needs a pinned, hashed normalized file; reject must not have one).
- Normalized outputs are placeholders, not real parser output.
- CI (`.github/workflows/ci.yml`) was not run; it invokes `scripts/eval/bootstrap.sh`, which now covers the new eval. `go build/vet/test` documented commands in README still list only the three original modules; the root module is covered by bootstrap only.
- The Rust-side reader agreement (TASK-0004) is only documented, not tested.
- Seed `.rego` files are not validated by OPA (not available); "malformed" is by inspection.
- Toolchain pinning left to TASK-0007.

## Fix loop round 1 (run 3): RED record
Finding (Important): `excluded_dirs` could name a corpus dir (e.g. `sarif`), silently disabling integrity checking of it. Minors (a) case-insensitive id/path collisions, blank/padded ids, (b) symlinked manifest, (c) duplicate JSON keys, (d) Parse size cap.
New tests added to `internal/evalcorpus/evalcorpus_test.go`; no implementation changed. Command: `go test -count=1 ./internal/evalcorpus`, exit 1. Failing output (all for the stated reasons: validation absent):
```
--- FAIL: TestExcludedDirsCannotShadowCorpusDirs (0.00s)
    evalcorpus_test.go:240: excluded dir "normalized" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "manifest.json" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "README.md" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "sarif" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "cyclonedx" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "vex" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "in-toto" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "snapshots" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "policies" accepted, want rejection
    evalcorpus_test.go:240: excluded dir "receipts" accepted, want rejection
--- FAIL: TestExcludedDirBypassDoesNotHideTampering (0.00s)
    evalcorpus_test.go:253: manifest excluding a format dir was accepted
--- FAIL: TestExcludedDirCannotContainListedFixtureOrCollide (0.00s)
    evalcorpus_test.go:261: case-variant of a format dir accepted as excluded
--- FAIL: TestCaseInsensitiveCollisionsRejected (0.00s)
    evalcorpus_test.go:279: id case: accepted, want rejection
    evalcorpus_test.go:279: path case: accepted, want rejection
    evalcorpus_test.go:279: blank id: accepted, want rejection
    evalcorpus_test.go:279: padded id: accepted, want rejection
--- FAIL: TestSymlinkManifestRejected (0.00s)
    evalcorpus_test.go:294: symlinked manifest accepted
--- FAIL: TestDuplicateJSONKeysRejected (0.00s)
    evalcorpus_test.go:307: duplicate key accepted: {"schema_version":1,"schema_version":1,"fixtures":[]}
    evalcorpus_test.go:307: duplicate key accepted: {"schema_version":1,"fixtures":[{"id":"a","id":"b","format":"sarif","path":"sarif/a","sha256":"00000000000000000000000000000000000000000000000000000
    evalcorpus_test.go:307: duplicate key accepted: {"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"00000000000000000000000000000000000000000000000000000000000000
--- FAIL: TestParseSizeCap (0.01s)
    evalcorpus_test.go:315: want 'too large' error, got manifest: json: unknown field "x"
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/evalcorpus	0.046s
```
Note: TestParseSizeCap fails with a different error ("unknown field") than the asserted "too large" because no cap exists; it asserts the cap message.

## Fix loop round 1: GREEN
Changes in `internal/evalcorpus/evalcorpus.go`: `excluded_dirs` may not name (case-insensitively) a format dir, `normalized`, `manifest.json` or `README.md`; ids/paths compared case-insensitively, ids must be non-blank and unpadded; `Load` requires a regular file; duplicate JSON keys rejected via the `encoding/json` token API (`rejectDuplicateKeys`); `Parse` input capped at 1 MiB (`MaxManifestBytes`). `testdata/README.md` Known limits now states that excluded dirs are unchecked by design.
`go test -count=1 ./internal/evalcorpus`: ok (all tests, including the 7 new/changed ones above). Full suite result below.
Not verified: Unicode-normalization path collisions; exclusion of a listed fixture's own path is covered because fixtures must live in format dirs, which cannot be excluded (no separate check exists).
Full suite after round 1: `bash scripts/eval/bootstrap.sh` => `== result: 51 passed, 0 failed ==`.
