# TASK-0096 report — ubiquitous-language lint (terminology gate in CI), with carried defects (implementer run 1)

<!-- Work in progress: sections are appended per part (A carried defects, B lint, C CI wiring). The final form is checked by `go run ./cmd/sddgate check-report -repo .`. -->
## Domain-model check

The task touches glossary terms and one context boundary; it changes no invariant (P1-P10 are read-only for a lint) and no locked numeric value. Terms: the lint reads the nine canonical terms (plan v2 section 2.2) and every context term, and bans synonyms only for **Finding**, **Exception**, **Snapshot** and **Signature**, each grounded in that term's own "Not this" cell. The ACL boundary is the only place a banned word may appear: an allowlist entry is valid only for a path with an element exactly named `acl`, scoped to a path prefix and to named words, each with a reason (P8: upstream names stay behind the ACL). Part A tightens the glossary checker (stray pipe lines, `Run record` spellings, locked numbers kept equal to AGENTS.md) and the SDD template validators. Fail closed (P4/P5): an unreadable, symlinked, oversize, unparsable or malformed input is FAIL; "not configured" and "nothing scanned" are SKIP, never PASS. Two glossary facts found and not changed: a Policy bundle freshness of 90/180 days appears in a glossary but not in AGENTS.md section 3, and clock skew (5 min) is in AGENTS.md section 3 but in no glossary, so L1 cannot check either.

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
    templates_carried_test.go:43: exit 0 out "TMPDIR/docs/sdd/other/../TASK-0501/brief.md: conforms\n" stderr "", want exit 1 and a message naming '..'
    templates_carried_test.go:58: accepted a document that must be refused (want a finding containing "differ")
    templates_carried_test.go:182: returned a 1048577 byte brief the checker would refuse
    templates_carried_unix_test.go:35: exit 0 out "TMPDIR/docs/sdd/lnk/../brief.md: conforms\n" stderr "": the file behind lnk/.. was read; want exit 1 naming '..'
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck
```

(The temporary directory in two quoted lines is written TMPDIR here; the real run printed the test's temporary path.)

Reason-match verdict: MATCH (Part A) — every failing test fails for the defect it names, not for a compile error: a pipe line outside a table is accepted (S1, `a pipe line outside any table was accepted: []`); hyphenated `Run-record` is not recognised (R1); `CheckLockedNumbers` is a no-op so no changed number is noticed (L1; the stub is the compiling no-op the brief calls for); a path with a `..` element is accepted or reaches the filesystem (F1, including through a symlink: `exit 0, conforms`); two identical symbol-only identities pass the differ rule (F2); a generated brief over 1 MiB is returned and written (F5).

### Part B (the lint) — RED

The Part B RED commit holds the eval (`internal/modelcheck/terminology_test.go`, `terminology_fs_test.go`, `terminology_unix_test.go`; every test name starts `TestTerminologyLint`), a compiling stub (`internal/modelcheck/terminology.go`: the full API, every function accepts everything and reports nothing, `RunTerminologyLint` returns PASS, `RunTermlint` returns 0), the two data files the lint reads (`contexts/terminology.tsv`, `eval/terminology/config.json`, moved to `eval/model/terminology-lint/config.json` in the Part B GREEN commit because `TestEvalIndex` allows only registered fixture directories under `eval/`) and this record. No implementation precedes it. The data files are in the RED commit because they are fixtures of the eval (the real-repository test reads them); they contain no logic.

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

Part B RED, second step (tests added before any implementation, own commit): `TestTerminologyLintOutputEscapesControlCharacters` (a file name holding a newline and a forged `PASS:` line must not start a line of the output) and `TestTerminologyLintTableOverlappingRows` (rows that overlap by inflection are one row written twice). Both fail against the stub for their stated reasons (`exit 0, want 1`; `want an overlap error, got a nil error`).

### Part C (CI wiring) — RED

The Part C RED commit changes only `internal/ciworkflow/ciworkflow_test.go`: `terminology-lint` joins `requiredJobs`, `reportedOnly` becomes `{policy-delta, terminology-lint}` (the aggregate check no longer assumes one reported job), `mustContain` and `mustNotContain` entries are added, the mutation cases that named `-reported policy-delta` are updated and four new cases are added.

Command: go test -count=1 ./internal/ciworkflow

```
--- FAIL: TestRealWorkflowShape (0.00s)
    ciworkflow_test.go:682: ci.yml: missing job terminology-lint
          job ci-required: -reported must be exactly [policy-delta terminology-lint], got [policy-delta]
--- FAIL: TestCheckerCatchesMutants (0.00s)
    ciworkflow_test.go:764: mutation tests need a clean base workflow: [missing job terminology-lint, and the -reported list is wrong]
--- FAIL: TestCheckerAcceptsPermittedForms (0.02s)
--- FAIL: TestCheckerCatchesEmptiedAggregateLists (0.00s)
    ciworkflow_test.go:753: mutation anchor " -reported policy-delta,terminology-lint" not found
FAIL
```

Reason-match verdict: MATCH (Part C) — the shape test fails because `ci.yml` has no `terminology-lint` job and its `-reported` list names only `policy-delta`, which is the brief's stated reason; the mutation tests fail because their base workflow is not yet clean for the same reason, not because of a compile error.

## GREEN record

GREEN command: go test -count=1 ./internal/modelcheck ./internal/ciworkflow ./internal/evalcorpus
Full-suite command: go vet ./... && go test -count=1 ./... (root module), the same in kernel, control-plane and gateway, then bash scripts/eval/bootstrap.sh
Full-suite result: all packages ok except internal/skillindex TestBuildFailureKeepsPreviousOutput, which fails only because the sandbox runs as root (read-only directory is writable; pre-existing, expected); bootstrap.sh was run twice (by the implementer and by the controller on 658f869, output boot-0096.txt in the scratchpad), both times 75 passed, 1 failed, the one failure being the skillindex check (go vet + go test ./internal/skillindex); vet, gofmt -l, doclint, vendorpin verify -all, skillindex verify and evalpromote audit ad45b24 HEAD are clean

```
ok  	internal/ciworkflow	0.743s
ok  	internal/evalcorpus	0.726s
ok  	internal/modelcheck	4.451s
--- FAIL: TestBuildFailureKeepsPreviousOutput (0.01s)
    skillindex_test.go:452: Build succeeded into a read-only output directory
FAIL	internal/skillindex	0.924s
== result: 75 passed, 1 failed ==
FAIL: skillindex build/verify tool (go vet + go test ./internal/skillindex)
$ go run ./cmd/termlint
SKIP: terminology-lint: no identifiers declared in 2 file(s) under the configured roots [kernel control-plane gateway]: stubs and empty packages scan nothing
$ go run ./cmd/evalpromote audit ad45b24 HEAD
evalpromote: ok
```

### Part A defect-to-fix map

| Defect | Fix | Test |
|---|---|---|
| S1 stray pipe line outside a table accepted | `checkStructure` uses table line spans from `ParseTables` | `TestGlossaryCompletenessStrayPipeLines` |
| R1 `Run-record` spellings of Run record | `isRunRecord` (letters-only word split) in both tables | `TestGlossaryCompletenessRunRecordSpellings` |
| L1 `CheckLockedNumbers` was a stub | real check of the glossaries against AGENTS.md section 3 | `TestGlossaryCompletenessLockedNumbers` |
| F1 `..` in a check path | `hasDotDot` refusal before any filesystem access | `TestTemplateConformanceCheckPathDotDot` |
| F2 symbol-only identities of implementer and reviewer | `sameIdentity` | `TestTemplateConformanceIdentitySymbolOnly` |
| F5 generated brief over 1 MiB | `GenerateBrief` refuses | `TestTemplateConformanceGeneratorSizeCap` |
| F4 symlink/FIFO tests built on Windows | moved to a unix-tagged file; `mustSymlink` moved with them | `GOOS=windows go list` shows `templates_round1_test.go` now compiles there |
| M10, F3 items, BOM pin (guards without tests) | tests added; proven by disabling the guard | mutants A3, A16-A25 |

TASK-0097's report received only a dated addendum (BOM and generator size cap).

## Mutation proofs

Each mutant was applied to the source, the named test run, and the source restored; all are KILLED unless stated. Part A (25) and Part B/C (17). A mutant that did not compile or whose edit did not apply is not counted.

| ID | Mutation | Killed by |
|---|---|---|
| A1 | stray pipe line not reported | StrayPipeLines |
| A2 | table last-line index = header line only | StrayPipeLines |
| A3 | sharpening term not scanned (M10) | SharpeningTermScanned |
| A4 | only exact "run record" recognised | RunRecordSpellings |
| A5 | hyphen not a word separator | RunRecordSpellings |
| A6 | locked-number comparison disabled | LockedNumbers |
| A7 | outcome count hard-coded | LockedNumbers |
| A8 | missing row not reported | LockedNumbers |
| A9 | dropped number not reported | LockedNumbers |
| A10, A11 | `..` guard weakened or removed | CheckPathDotDot |
| A12, A13 | symbol-only identities treated as different | IdentitySymbolOnly |
| A14, A15 | generator cap off by one, removed | GeneratorSizeCap |
| A16 | ancestor symlink chain starts one element late | CheckCommandsSymlinkedAncestors |
| A17-A21 | task-id digits open-ended; review-name anchors removed; RED equal to base allowed; TODO word boundary removed | CarriedGuards |
| A22 | card-file guard removed | CarriedGuards |
| A23 | read-length check removed | ReadLengthCap |
| A24 | BOM stripped everywhere | ByteOrderMark |
| A25 | card-file symlink and FIFO guard | CardFileGuards |
| B1 | `IsACLPath` also accepts `adapter` | SURVIVED, then killed by `TestTerminologyLintACLOnlyIsEnforcedByTheMatcher` (new) |
| B2 | allowlist path prefix without the `/` boundary | Allowlist |
| B3 | matcher no longer re-checks ACL path | SURVIVED, then killed by the same new test |
| B4 | inflections not matched | Table |
| B5 | prefix match instead of whole-lexeme (`Mutex` vs `mute`) | TableOverlappingRows |
| B6 | files == 0 not SKIP | Run |
| B7 | identifiers == 0 not SKIP | Run |
| B8 | unreadable config is SKIP instead of FAIL | RefusesSymlinksAndNonRegularFiles |
| B9 | SKIP printed as PASS | Command |
| B10 | control characters not escaped | OutputEscapesControlCharacters |
| B11 | missing table is FAIL instead of SKIP | Run |
| B12 | `testdata`/`vendor`/dot directories scanned | Run |
| B13 | symlinks not refused | RefusesSymlinksAndNonRegularFiles |
| B14 | test files not scanned | Run |

Limit: removing only the `io.LimitReader` memory bound in the read helper survives, because the length check still refuses; the memory bound is untestable without a refactor.

## Banned-synonym table (`contexts/terminology.tsv`) and groundings

The loader refuses a row whose grounding is not verbatim in the "Not this" cell of the named term, whose banned word is itself a glossary term, or that is listed or overlaps twice. Every row below is grounded in a glossary quote.

| Banned | Use | Grounding (verbatim from the term's "Not this" cell) |
|---|---|---|
| alert | Finding | Not an "alert" |
| mute | Exception | Not a suppression, mute, or ignore flag |
| ignore flag | Exception | Not a suppression, mute, or ignore flag |
| database dump | Snapshot | not a database dump |
| signing digest, signing hash, signing checksum | Signature | Not a hash, and not a checksum |

Deliberately not seeded (see owner questions): `issue`, `vulnerability`, `suppression` (itself a defined term), `log line`, `scan report`, `live query`, `edit`, `deletion`, `exit code`, `green checkmark`, `score`, `threshold`; `SignDigest` and `SignedHash` stay clean because signing a digest is legitimate.

## Commits
RED commit: 936b599
GREEN commits: 720e241, df1ca8b, 43cd6c8, 658f869
- 936b599 test(modelcheck): TASK-0096 part A RED (carried defects)
- 720e241 fix(modelcheck): TASK-0096 part A (GREEN)
- b19cc58 test(modelcheck): TASK-0096 part B RED (eval, stub, data files)
- 924706e test(modelcheck): TASK-0096 part B RED 2 (hostile file names, overlapping rows)
- df1ca8b feat(modelcheck): TASK-0096 part B GREEN (lint and cmd/termlint)
- 43cd6c8 test(modelcheck): TASK-0096 part B (ACL-only guard pinned after mutation survivors)
- 673eeb4 test(ciworkflow): TASK-0096 part C RED
- 658f869 feat(ci): TASK-0096 part C GREEN (job, shim, REQUIRED-CHECKS, eval promotion, counts)
- the report commit is the commit that follows 658f869 and adds only this file

Deviations: the Part B and C RED commits (b19cc58, 924706e, 673eeb4) are listed in the bullets, not on the `RED commit:` line, because the checker takes one RED commit that must be an ancestor of every GREEN commit; RED commits hold compiling stubs and the two data files; the configuration lives at `eval/model/terminology-lint/config.json`, not `eval/terminology/`, because `TestEvalIndex` allows only registered fixture directories under `eval/`; the shim `scripts/ci/termlint.sh` also changes into the repository root before exec so the default relative config resolves; `control-plane/cmd` is excluded from the scan by configuration (CI gate helpers, not platform code); a SKIP exits 0, FAIL 1, usage 2.

## Owner questions
- Should `issue` or `vulnerability` be banned? They are ambiguous fragments and also reference data names in upstream formats, so they were not seeded.
- `suppression` is itself a defined glossary term; should an Exception-related ban on it be settled before it is used?
- `log line` appears in the "Not this" cells of four terms (Receipt, Canonical Event Ledger, Domain event, Evidence object): which term should it map to?
- Should `scan report`, `live query`, `edit`, `deletion`, `exit code`, `green checkmark`, `score`, `threshold` be added? Some are antonyms or generic, not synonyms.
- When should `terminology-lint` move from reported-only to required (suggestion: after it has run green on GitHub and a platform root holds real code)?
- The glossaries state a Policy bundle freshness of 90/180 days that AGENTS.md section 3 does not lock, and AGENTS.md locks clock skew 5 min that no glossary states: should either side be aligned?

## Not verified
- The `terminology-lint` CI job has never run on GitHub; only the workflow text shape (`internal/ciworkflow`) and a local run of the binary through the shim were checked.
- Matching is lexical only: it cannot tell that a name means the same thing in other words, and an inflection list can miss an irregular form.
- The platform roots (`kernel`, `control-plane`, `gateway`) are stubs, so the job prints SKIP today and has never scanned platform code; PASS on real code is not demonstrated outside fixtures.
- Event-name and schema scanning have no real inputs in the repository (`eventCatalogues` is empty, no `*.schema.json` exists under the roots); they are tested with fixtures only.
- The read-length cap test is skipped when `/proc/kallsyms` is not a zero-size regular file larger than 1 MiB; it ran here only if the sandbox provided one.
- The grounding check verifies that the quote is really in the term's "Not this" cell, not that the quote justifies banning that word.
- `shellcheck` is not installed in this sandbox, so `scripts/ci/termlint.sh` was checked with `bash -n` and by running it (rc 0 SKIP, rc 2 on a missing binary) but not linted.
- Cross-platform behaviour: only linux/amd64 was run; the Windows check for F4 is `go list` of test files, not a Windows test run.
- Part A's mutation proofs for the memory bound of the file reader (see the limit above) are not covered.
- The expected `skillindex` failure is a root-sandbox artefact; it was not investigated further here.
