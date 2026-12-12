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
