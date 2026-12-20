# TASK-0097 report — pillar-gate templates, validators, retroactive audit (implementer run 1)

Library skills read (pack from the brief): test-driven-development, verification-before-completion, different-family-reviewer. Nothing owner-gated skipped; no AEP-specific path used (the "dispatcher allowlist" of different-family-reviewer is AEP tooling and was not built; the review template records the family fields it requires).

## Domain-model check

Touches no glossary term, invariant or context boundary beyond the ubiquitous-language words already in use for the SDD process (brief, report, review, ledger). No domain type, aggregate or event is introduced. It is build-lane governance tooling, not platform functionality; no platform context owns it. Invariants P4/P5 (fail closed) are mirrored in the tool's behaviour (missing git, shallow clone or unknown hash refuse; there is no SKIP-as-pass).

## RED record

The RED commit holds a compiling stub (`internal/modelcheck/templates.go`: validators and generator that accept everything, `RunSDDGate` returning 0; `cmd/sddgate/main.go`), the eval `internal/modelcheck/templates_test.go` + `templates_fixtures_test.go` (every test name starts `TestTemplateConformance`), and this record. No implementation precedes it.

Command: go test -count=1 -v ./internal/modelcheck -run TestTemplateConformance

Output (top-level lines; the full run has 436 `--- FAIL` and 12 `--- PASS` lines including subtests):

```
--- FAIL: TestTemplateConformance (0.00s)
--- FAIL: TestTemplateConformanceBriefSections (0.00s)
--- FAIL: TestTemplateConformanceBriefKeys (0.00s)
--- FAIL: TestTemplateConformanceBriefAnchor (0.00s)
--- FAIL: TestTemplateConformanceGenerator (0.00s)
--- FAIL: TestTemplateConformanceReports (0.06s)
--- FAIL: TestTemplateConformanceReportGitFailures (0.06s)
--- FAIL: TestTemplateConformanceReviews (0.01s)
--- FAIL: TestTemplateConformanceCompletion (0.06s)
--- FAIL: TestTemplateConformanceCLI (0.05s)
--- PASS: TestTemplateConformanceGitRequired (0.05s)
--- FAIL: TestTemplateConformanceRealTemplates (0.00s)
--- PASS: TestTemplateConformanceOwnBrief (0.00s)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.294s
FAIL

First failure of the eval of record (a brief missing its spec excerpt is accepted by the stub):
=== RUN   TestTemplateConformance
    templates_test.go:46: accepted a document that must be refused (want a finding containing "Spec excerpt")
--- FAIL: TestTemplateConformance (0.00s)
```

Reason-match verdict: MATCH — the package compiles (go vet passes); `TestTemplateConformance` fails with "accepted a document that must be refused (want a finding containing "Spec excerpt")" because the stub `CheckBrief` accepts a brief with its Spec excerpt section removed, and `GenerateBrief` returns no refusal for a missing spec excerpt. This is the brief's independently stated reason, not a compile error.

What passes against the stub, and why that is expected: `TestTemplateConformanceGitRequired` (only asserts that git can build the temporary repository) and `TestTemplateConformanceOwnBrief` (the stub accepts every brief, so TASK-0097's own brief "passes" vacuously; it becomes meaningful at GREEN, where the real validator reads that brief). Every `wantClean` positive case also passes against the stub for the same vacuous reason; the negative cases carry the proof.
