# TASK-0080 report — glossary publication (implementer run 1)

Library skills read (pack from the brief): test-driven-development, domain-modeling, verification-before-completion. Nothing owner-gated skipped; no AEP-specific paths used.

## Part A — carried defects C1–C4: RED record

Tests: `internal/modelcheck/carried_test.go` (names start `TestContextCoverage`). Command: `go test -count=1 ./internal/modelcheck` before any fix:

```
--- FAIL: TestContextCoverageRelationshipLeadDefects (0.00s)
    --- FAIL: TestContextCoverageRelationshipLeadDefects/unbolded_lead (0.00s)
        carried_test.go:42: LoadSpec accepted a relationship row it could not read
    --- FAIL: TestContextCoverageRelationshipLeadDefects/nested_tag_in_lead (0.00s)
        carried_test.go:42: LoadSpec accepted a relationship row it could not read
    --- FAIL: TestContextCoverageRelationshipLeadDefects/empty_lead (0.00s)
        carried_test.go:42: LoadSpec accepted a relationship row it could not read
--- FAIL: TestContextCoverageSeparatorWidth (0.00s)
    --- FAIL: TestContextCoverageSeparatorWidth/narrow_separator (0.00s)
        carried_test.go:70: want a separator-width error, got []
    --- FAIL: TestContextCoverageSeparatorWidth/wide_separator (0.00s)
        carried_test.go:70: want a separator-width error, got []
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.014s
FAIL
```

- C2 (three variants) and C4 (two variants) fail for their stated reasons: LoadSpec accepts a row it cannot read; a narrow/wide separator is accepted.
- C1 and C3 passed on first run (the guards exist; they were untested). Suspect, so mutation-proved: with the guard disabled the new test fails.

C1 mutant (relationships `checkWidths` call removed):
```
--- FAIL: TestContextCoverageRelationshipRowWidths (0.00s)
    --- FAIL: TestContextCoverageRelationshipRowWidths/relationship_row_with_fewer_cells (0.00s)
        carried_test.go:23: want an error containing "Relationships table row 3 has 2 cells, want 3", got []
    --- FAIL: TestContextCoverageRelationshipRowWidths/relationship_row_with_an_extra_cell (0.00s)
        carried_test.go:23: want an error containing "Relationships table row 3 has 4 cells, want 3", got []
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.003s
FAIL
```
C3 mutant (`requiredTerms` loop made empty):
```
--- FAIL: TestContextCoverageRequiredTermsDropped (0.00s)
    carried_test.go:55: dropping the second-instance requirement went undetected: []
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.002s
FAIL
```
Both mutants were reverted (check.go restored byte-identically).

## Part A — GREEN

Fix: `md.go` records the separator-row cell count (`Table.SepCells`); `checkWidths` rejects a separator whose width differs from the header ("<label> table separator has N cells, want M"); `LoadSpec` counts the §2.1.1 `<tr><td` rows, errors when the count differs from the rows with a plain bold lead ("N table rows but only M have a plain bold pattern lead") and rejects an empty lead ("empty pattern lead"). `go test -count=1 ./internal/modelcheck` is green (all TASK-0079 tests plus the new ones).

## Part B — RED record

Files in the RED commit: `internal/modelcheck/glossary.go` (compiling stub: types plus functions that return zero values and check nothing), `glossary_test.go`, `glossary_fixtures_test.go`. No glossary file and no checker logic exist. Every test name starts `TestGlossaryCompleteness` so the registered runner executes all of them.

| Test | Expected failure against the stub |
|---|---|
| `TestGlossaryCompleteness` (real glossaries vs real plan, breakdown, map) | the stated RED reason: "undefined canonical terms [the nine] : 7 glossary files missing: [paths]". The nine names come from a test-side regexp over plan §2.2, independent of the checker. It then also fails "spec has 0 canonical terms …" because the stub derives nothing. |
| `…SpecDerivation`, `…SpecAndSourceMutations`, `…ExtractionRule`, `…ImplementationDetailCheck` | the stub derives and detects nothing |
| `…NegativeFixtures` (31 cases) | fail with "no fixture file …" (the stub spec has no contexts, so the clean fixture set is empty) or "defective glossary set accepted". This is a stub artefact, not each case's own reason; each case's own reason is proved at GREEN. |
| `…CleanFixturePasses` | passes vacuously against the stub (as TASK-0079's did); meaningful at GREEN because the negatives and the real set go through the same checker. |

Command: `go test -count=1 ./internal/modelcheck -run TestGlossaryCompleteness` (Go 1.27.5). 54 `--- FAIL` lines in all; the top-level summary and the eval-of-record lines:

```
--- FAIL: TestGlossaryCompleteness (0.00s)
--- FAIL: TestGlossaryCompletenessSpecDerivation (0.00s)
--- FAIL: TestGlossaryCompletenessNegativeFixtures (0.00s)
--- FAIL: TestGlossaryCompletenessSpecAndSourceMutations (0.00s)
--- FAIL: TestGlossaryCompletenessExtractionRule (0.00s)
--- FAIL: TestGlossaryCompletenessImplementationDetailCheck (0.00s)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.005s
FAIL

--- FAIL: TestGlossaryCompleteness (0.00s)
    glossary_test.go:66: undefined canonical terms [Finding Disposition Exception VEX statement Receipt Snapshot Revocation Coverage Attestation Hard Floor]: 7 glossary files missing: [contexts/component-domain/GLOSSARY.md contexts/application-domain/GLOSSARY.md contexts/exception-domain/GLOSSARY.md contexts/evidence-domain/GLOSSARY.md contexts/policy-domain/GLOSSARY.md contexts/identity-domain/GLOSSARY.md contexts/governance-reporting/GLOSSARY.md]
    glossary_test.go:73: spec has 0 canonical terms, 0 contexts, 0 cards; want 9, 7, 78
```

Reason match: the eval of record fails with the undefined-canonical-terms listing the brief states, from missing files, with a compiling package (not a compile error).
