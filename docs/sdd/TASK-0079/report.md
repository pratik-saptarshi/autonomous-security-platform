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
