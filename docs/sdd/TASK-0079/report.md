# TASK-0079 report — bounded-context map & GLOSSARY-MAP (implementer run 1)

Library skills read (pack from the brief): test-driven-development, domain-modeling, verification-before-completion. Skipped: nothing owner-gated; no AEP-specific paths were needed.

## Domain-model check

Touches: the bounded-context map itself (plan v2 §2.1) and the relationship set (§2.1.1). No new glossary term, aggregate invariant or context is introduced; the map reuses the seven context names, kinds and relationship pattern names verbatim from §2.1/§2.1.1. The three terms outside §2.2 that appear (Basis values `plan-v2-§2.1` / `inferred-pending-owner`) are controller-ruled metadata, not domain terms.

## Tests and expected failures (RED commit)

Package `internal/modelcheck` (stdlib only). Every test name starts with `TestContextCoverage`, so the registered runner `go test ./internal/modelcheck -run TestContextCoverage` runs all of them. The RED commit holds a compiling stub (`doc.go`: `LoadSpec` returns an empty Spec, `Check` returns nil) plus tests and embedded fixtures.

| Test | Expected failure against the stub |
|---|---|
| `TestContextCoverage` (real map vs real plan and breakdown) | `no GLOSSARY-MAP: GLOSSARY-MAP.md is missing` — the stated RED reason |
| `TestContextCoverageSpecDerivation` | spec empty (stub) |
| `TestContextCoverageNegativeFixtures` (18 defective maps) | "defective map accepted" (stub returns no errors) |
| `TestContextCoverageSourceMutations` (5 cases: breakdown without CAP-9, with CAP-10, renamed capability, plan without §2.1, breakdown without capabilities) | stub accepts / reports nothing |
| `TestContextCoverageCleanFixturePasses` | **passes vacuously against the stub** (Check returns nil). Suspect by design of the stub; it becomes meaningful at GREEN because the 18 negatives and the real map must pass/fail through the same checker. Disclosed, not hidden. |

Fixture-placement deviation (flagged): the brief asks for fixtures under `testdata/` registered in `testdata/manifest.json`. That manifest is the parser-format corpus: `evalcorpus.Formats` is a fixed set of 7 formats, each fixture needs an accept/reject outcome and a pinned normalized output, the Rust reader and the cross-harness ledger must agree, and `excluded_dirs` is documented as an unchecked weakening. Adding a model format would change that schema and the Rust reader, which is out of this task's scope. Instead the clean fixtures are embedded Go constants in `internal/modelcheck/fixtures_test.go` and every negative case is a single-edit mutation of the clean fixture (each mutation asserts its target occurs exactly once, so none can be vacuous). No file under `testdata/` is added. Reviewer/owner may rule otherwise.

## RED record

Command: `go test -count=1 ./internal/modelcheck -run TestContextCoverage` (Go 1.27.5)

```
--- FAIL: TestContextCoverage (0.00s)
    coverage_test.go:52: no GLOSSARY-MAP: GLOSSARY-MAP.md is missing (open ../../GLOSSARY-MAP.md: no such file or directory)
--- FAIL: TestContextCoverageSpecDerivation (0.00s)
    coverage_test.go:69: capabilities not derived from the breakdown: []
--- FAIL: TestContextCoverageNegativeFixtures (0.00s)
    (all 18 subtests) coverage_test.go:179: defective map accepted
--- FAIL: TestContextCoverageSourceMutations (0.00s)
    breakdown_without_CAP-9: want an error naming CAP-9, got []
    breakdown_gains_CAP-10: want 'CAP-10 has no row', got []
    renamed_capability: want an error naming CAP-3, got []
    plan_with_no_context_table: LoadSpec accepted a plan without §2.1
    breakdown_with_no_capabilities: LoadSpec accepted a breakdown without capabilities
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck
```

Reason match: the eval of record (`TestContextCoverage`) fails with exactly "no GLOSSARY-MAP", as the brief states; the package compiles (not a compile failure). The other failures are the stub not yet checking anything.

## GREEN

Commits: `00ba21a feat(modelcheck)` (checker `spec.go`/`check.go`/`md.go`, root `GLOSSARY-MAP.md`) and `ca3d5d1 docs(eval)` (registry `planned` → `passing` with its files list; README/AGENTS status text: 12 of 117 `passing`, GLOSSARY-MAP now present, per-context files still absent).

`go test -count=1 ./internal/modelcheck -run TestContextCoverage`: all 5 top-level tests PASS (18 negative subtests + 5 source-mutation subtests each fail for their stated reason; clean fixture passes; the real map passes against the real plan and breakdown). `go vet ./...` ok; `gofmt -l .` empty; `go run ./cmd/doclint`, `vendorpin verify -all`, `skillindex verify` ok.

`bash scripts/eval/bootstrap.sh` on the committed HEAD: `75 passed, 1 failed`. The single failure is `skillindex build/verify tool` (`TestBuildFailureKeepsPreviousOutput`: "Build succeeded into a read-only output directory"). It is not caused by this task: the same test fails on the pre-task commit 7085aa7, and the sandbox runs as uid 0, for which read-only directories are writable. The bootstrap eval therefore does NOT end "0 failed" in this environment; it should be re-run as a non-root user or in CI.

## Mutation proof on the real map

Single edits to the committed `GLOSSARY-MAP.md` (restored afterwards), each failing `TestContextCoverage` for the stated reason: CAP-9 row renamed → "row for unknown capability CAP-X" + "CAP-9 has no row"; Identity Domain kind → Core → "has kind Core, want Supporting"; CAP-2 Basis → `guess` → "unknown Basis"; relationship row deleted → "relationship ... missing"; diagram edge label removed → "diagram: missing edge ... signed snapshots".

## Decisions and deviations

- Checker derives contexts/kinds from plan v2 §2.1 and capabilities from the breakdown headings on every run. It also cross-checks every `plan-v2-§2.1` row against the plan's "Maps to" column (equal context set) and every `inferred-pending-owner` row against it (plan must name no context for that capability).
- Fixtures are embedded in Go (see RED section), not under `testdata/`; no manifest change.
- Glossary location scheme proposed: `contexts/<slug>/GLOSSARY.md` (root-level), recorded in the map; owner may rule otherwise.
- The justification text for inferred rows cites plan §2.1 and `docs/ARCHITECTURE.md` (Logical architecture). The adopted brief v1.1 §05/§06 text is not in the repository or in my brief, so I did not quote it.

## Owner decision: the four `inferred-pending-owner` rows (not final)

| Capability | Proposed contexts | One-line justification |
|---|---|---|
| CAP-0 Eval & TDD infrastructure | all seven | Cross-cutting method apparatus; serves no single context. |
| CAP-2 Assurance kernel & CLI | Evidence Domain; Policy Domain | Kernel ingests/snapshots evidence, produces receipts and runs the gate evaluation. |
| CAP-6 GitHub-native surface & worker runners | Evidence Domain | Workers emit validated artifacts that the publisher turns into signed evidence; no domain logic. |
| CAP-9 Agent surface & demand-gated extensions | Evidence Domain; Exception Domain | Agent scopes read evidence (`evidence:read`) and may only request exceptions (`exception:request`). |

## Not verified

- Bootstrap eval is 75/1 here because of the root-user skillindex test (above); not shown to end "0 failed".
- v1.1 §05/§06 not read (not available); the inferred rows are unreviewed proposals.
- The diagram is checked as a set of labelled edges by node name, not rendered; the Mermaid syntax was not rendered by a Mermaid parser. The map's note that Identity also supports Policy/Governance is prose only.
- Registry promotion CI (`eval-promotion`) not run (PR-only); the promotion rule was satisfied by construction (index and eval files in one diff) but not exercised via `evalpromote`.
- Independent review not done (not my role).

## Fix round 1 — RED record (findings 4, 5, 8)

Tests added (all prefixed `TestContextCoverage`): `RelationshipsDerivedFromPlan`, `RelationshipSourceMutations` (renamed / dropped / re-patterned plan relationship, plan without the §2.1.1 table, spec without relationships), `EmptyDocument` (empty and whitespace-only), `MalformedRows` (capability row missing its Justification cell, context row with an extra cell, duplicated relationship row, unknown extra relationship row). The clean plan fixture gained the §2.1.1 relationship table; `spec.go` gained only the `RelSpec`/`Relationships` type declarations so the tests compile.

Command: `go test -count=1 ./internal/modelcheck` before any fix:

```
--- FAIL: TestContextCoverageRelationshipsDerivedFromPlan (0.00s)
    coverage_test.go:241: relationships not derived from plan §2.1.1: []
--- FAIL: TestContextCoverageRelationshipSourceMutations (0.00s)
    --- FAIL: TestContextCoverageRelationshipSourceMutations/plan_renames_a_relationship (0.00s)
        coverage_test.go:269: want an error containing "relationship \"Exception Domain → Gate\" missing", got []
    --- FAIL: TestContextCoverageRelationshipSourceMutations/plan_drops_a_relationship_(map_keeps_a_stale_row) (0.00s)
        coverage_test.go:275: want an error containing "unknown relationship \"Exception Domain → Policy\"", got []
    --- FAIL: TestContextCoverageRelationshipSourceMutations/plan_changes_a_pattern_name (0.00s)
        coverage_test.go:278: want an error containing "relationship \"Dependency-Track → Component Domain\": pattern", got []
    --- FAIL: TestContextCoverageRelationshipSourceMutations/plan_has_no_relationship_table (0.00s)
        coverage_test.go:284: LoadSpec accepted a plan without the §2.1.1 relationship table
    --- FAIL: TestContextCoverageRelationshipSourceMutations/spec_without_relationships_fails_closed (0.00s)
        coverage_test.go:291: want 'no relationships', got []
--- FAIL: TestContextCoverageMalformedRows (0.00s)
    --- FAIL: TestContextCoverageMalformedRows/capability_row_missing_its_Justification_cell (0.00s)
        coverage_test.go:332: want an error containing "4 cells, want 5", got [CAP-6: inferred row has no justification]
    --- FAIL: TestContextCoverageMalformedRows/context_row_with_an_extra_cell (0.00s)
        coverage_test.go:332: want an error containing "6 cells, want 5", got []
    --- FAIL: TestContextCoverageMalformedRows/duplicated_relationship_row (0.00s)
        coverage_test.go:332: want an error containing "relationship \"Exception Domain → Policy\" listed twice", got []
    --- FAIL: TestContextCoverageMalformedRows/unknown_extra_relationship_row (0.00s)
        coverage_test.go:332: want an error containing "unknown relationship \"Billing → Policy\"", got []
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.011s
FAIL
```

Reasons match: derived relationships are empty (checker ignores the plan table); a changed/dropped plan relationship is not noticed; a plan with no relationship table is accepted; row-width and duplicate-row defects are either missed or reported incidentally ("inferred row has no justification" instead of a cell-count error).

Finding 5 (`EmptyDocument`) passes immediately because the guard already exists; the finding was that it was untested. To show the test bites, the guard was temporarily disabled (`if false {`), and the test then failed, then the guard was restored:

```
--- FAIL: TestContextCoverageEmptyDocument (0.00s)
    --- FAIL: TestContextCoverageEmptyDocument/whitespace_only (0.00s)
        coverage_test.go:301: want exactly [no GLOSSARY-MAP: document is empty], got [no "Contexts" table no "Capability coverage" table no "Relationships" table diagram: want exactly one mermaid bloc
    --- FAIL: TestContextCoverageEmptyDocument/empty (0.00s)
        coverage_test.go:301: want exactly [no GLOSSARY-MAP: document is empty], got [no "Contexts" table no "Capability coverage" table no "Relationships" table diagram: want exactly one mermaid bloc
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.002s
FAIL
```

## Fix round 1 — GREEN, derived vs hard-coded, accepted residuals

Fix commit: `feat(modelcheck): derive relationships ...` (after RED `c2a6ccf`). Changes: `LoadSpec` now also reads the plan §2.1.1 relationship table (name and the bold pattern lead) and fails closed if it is missing; `Check` uses `Spec.Relationships` (no hard-coded relationship list), rejects unknown and duplicate relationship rows, rejects any table row whose cell count differs from the header (Contexts, Capability coverage, Relationships), and fails closed with "spec has no relationships". The sixth relationship's Terms in the map again carry the plan's detective-only drift wording.

Derived on every run: capability ids/names (breakdown), contexts/kinds/capability mappings (plan §2.1), the six relationship names and pattern names (plan §2.1.1 table; the pattern phrases are the lower-cased lead split on " with " and cut at ", not "). Hard-coded, and why: the eleven labelled diagram edges (`diagramEdges`; the plan holds the diagram only as ASCII art, so a change to it is NOT detected and the list is checked against §2.1.1 by eye), and the requirement that the first relationship's Terms name "SecObserve → Application Domain" (`requiredTerms`; plan prose). Recorded in `doc.go`.

Accepted residuals (findings 6, 7, 9): checker not changed for them; they stand as reviewed and accepted. The empty-document guard (finding 5) was already correct; the new test pins its exact message "no GLOSSARY-MAP: document is empty".
