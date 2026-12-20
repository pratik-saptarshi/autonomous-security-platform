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
