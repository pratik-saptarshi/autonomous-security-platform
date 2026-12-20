# TASK-0096 report — ubiquitous-language lint (terminology gate in CI), with carried defects (implementer run 1)

<!-- Work in progress: sections are appended per part (A carried defects, B lint, C CI wiring). The final form is checked by `go run ./cmd/sddgate check-report -repo .`. -->

## RED record

### Part A (carried defects) — RED

The Part A RED commit holds only tests, one compiling no-op stub (`internal/modelcheck/glossary_lockednums.go`: `CheckLockedNumbers` returns nil, the API the L1 tests call) and this record. F4 (moving the symlink/FIFO tests behind the unix tag) is a test-file move and is in the same commit. Guards that already existed but had no test (M10, F3 items, the F5 BOM behaviour) pass at RED by construction; they are proven by killed mutants in the mutation table, not by this run.

Command: go test -count=1 -v ./internal/modelcheck -run 'TestGlossaryCompleteness|TestTemplateConformance'

```
--- FAIL: TestGlossaryCompletenessStrayPipeLines (0.17s)
--- FAIL: TestGlossaryCompletenessRunRecordSpellings (0.02s)
--- FAIL: TestGlossaryCompletenessLockedNumbers (0.01s)
--- FAIL: TestTemplateConformanceCheckPathDotDot (0.07s)
--- FAIL: TestTemplateConformanceIdentitySymbolOnly (0.00s)
--- FAIL: TestTemplateConformanceGeneratorSizeCap (0.02s)
--- FAIL: TestTemplateConformanceCheckPathSymlinkBeforeDotDot (0.06s)
--- (62 FAIL lines including subtests; 679 PASS lines including subtests; first failure of each family:)
    glossary_carried_test.go:48: a pipe line outside any table was accepted: []
    glossary_carried_test.go:48: a pipe line outside any table was accepted: []
    glossary_carried_test.go:48: a pipe line outside any table was accepted: []
    glossary_carried_test.go:56: want the file name reported, got []
    glossary_carried_test.go:109: "Run-record" was not recognised as Run record: []
    glossary_carried_test.go:118: "Run-record" was not recognised as Run record: []
    glossary_carried_test.go:109: "run-record" was not recognised as Run record: []
    templates_carried_test.go:43: exit 0 out "<tmp>/docs/sdd/other/../TASK-0501/brief.md: conforms\n" stderr "", want exit 1 and a message naming '..'
    templates_carried_test.go:58: accepted a document that must be refused (want a finding containing "differ")
    templates_carried_test.go:182: returned a 1048577 byte brief the checker would refuse
    templates_carried_unix_test.go:35: exit 0 out "<tmp>/docs/sdd/lnk/../brief.md: conforms\n" stderr "": the file behind lnk/.. was read; want exit 1 naming '..'
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck
```

Reason-match verdict: MATCH (Part A) — every failing test fails for the defect it names, not for a compile error: a pipe line outside a table is accepted (S1, `a pipe line outside any table was accepted: []`); hyphenated `Run-record` is not recognised (R1); `CheckLockedNumbers` is a no-op so no changed number is noticed (L1; the stub is the compiling no-op the brief calls for); a path with a `..` element is accepted or reaches the filesystem (F1, including through a symlink: `exit 0 ... conforms`); two identical symbol-only identities pass the differ rule (F2); a generated brief over 1 MiB is returned and written (F5).

### Part B (the lint) — RED

The Part B RED commit holds the eval (`internal/modelcheck/terminology_test.go`, `terminology_fs_test.go`, `terminology_unix_test.go`; every test name starts `TestTerminologyLint`), a compiling stub (`internal/modelcheck/terminology.go`: the full API, every function accepts everything and reports nothing, `RunTerminologyLint` returns PASS, `RunTermlint` returns 0), the two data files the lint reads (`contexts/terminology.tsv`, `eval/terminology/config.json`) and this record. No implementation precedes it. The data files are in the RED commit because they are fixtures of the eval (the real-repository test reads them); they contain no logic.

Command: go test -count=1 -v ./internal/modelcheck -run TestTerminologyLint

```
--- FAIL: TestTerminologyLintRun (0.02s)
--- FAIL: TestTerminologyLintRunFailsClosed (0.00s)
--- FAIL: TestTerminologyLintCommand (0.01s)
--- FAIL: TestTerminologyLintRealRepo (0.01s)
--- FAIL: TestTerminologyLint (0.00s)
--- FAIL: TestTerminologyLintFragments (0.00s)
--- FAIL: TestTerminologyLintMatching (0.00s)
--- FAIL: TestTerminologyLintTable (0.00s)
--- FAIL: TestTerminologyLintConfig (0.00s)
--- FAIL: TestTerminologyLintAllowlist (0.00s)
--- FAIL: TestTerminologyLintGoDeclarations (0.00s)
--- FAIL: TestTerminologyLintSchemaNames (0.00s)
--- FAIL: TestTerminologyLintEventNames (0.00s)
--- FAIL: TestTerminologyLintRefusesSymlinksAndNonRegularFiles (0.01s)
--- (90 FAIL lines including subtests, 11 PASS lines; the PASS lines are cases a stub that accepts everything passes by construction: the 'not flagged' and clean-direction cases)
=== RUN   TestTerminologyLint/violating_Go_sample_fails_and_names_the_term_to_use
     terminology_test.go:88: want exactly one finding for CountAlerts, got:
     terminology_test.go:101: AlertCount was not refused with the glossary term: 
     terminology_test.go:149: config not read: &{Version:0 Table: Roots:[] Exclude:[] EventCatalogues:[] Allowlist:[]}
     terminology_test.go:165: outcome = {Status:PASS Reason: Findings:[] Identifiers:0 Files:0}, want SKIP naming the missing configuration
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck
```

Reason-match verdict: MATCH (Part B) — the package compiles (`go vet` clean). `TestTerminologyLint` fails because the stub passes the violating samples: the Go identifier `CountAlerts` and the card's own `AlertCount` (for the canonical term Finding) produce no finding (`want exactly one finding for CountAlerts, got:` with nothing after it; `AlertCount was not refused with the glossary term:`), the schema property `alert_level` and the event name `ExceptionMuted` likewise, and a tree with no configuration is reported PASS instead of SKIP (`outcome = {Status:PASS ...}, want SKIP`). This is the brief's independently stated reason, not a compile error or a missing file. The other failing tests fail the same way (a rule the stub does not apply: table validation, matching, ACL-only allowlist, configuration errors, fail-closed file handling, exit codes).

Part B RED, second step (tests added before any implementation, own commit): `TestTerminologyLintOutputEscapesControlCharacters` (a file name holding a newline and a forged `PASS:` line must not start a line of the output) and `TestTerminologyLintTableOverlappingRows` (rows that overlap by inflection are one row written twice). Both fail against the stub for their stated reasons (`exit 0 out "" ... want 1`; `want an overlap error, got <nil>`).
