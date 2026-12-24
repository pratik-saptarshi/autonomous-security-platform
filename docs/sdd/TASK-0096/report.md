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
| signing hash, signing checksum (the seeded "signing digest" row was dropped in fix round 1, see below) | Signature | Not a hash, and not a checksum |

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

Deviations: the Part B and C RED commits (b19cc58, 924706e, 673eeb4) are listed in the bullets, not on the `RED commit:` line, because the checker takes one RED commit that must be an ancestor of every GREEN commit; RED commits hold compiling stubs and the two data files; the configuration lives at `eval/model/terminology-lint/config.json`, not `eval/terminology/`, because `TestEvalIndex` allows only registered fixture directories under `eval/`; the shim `scripts/ci/termlint.sh` also changes into the repository root before exec so the default relative config resolves; `control-plane/cmd` was excluded wholesale in run 1 (narrowed to three directories in fix round 1) (CI gate helpers, not platform code); a SKIP exits 0, FAIL 1, usage 2.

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
- (Superseded by fix round 1: the grounding check now also requires every banned word, except the documented qualifier "signing", to occur in its quote; it still cannot judge that the quote justifies the ban.)
- `shellcheck` is not installed in this sandbox, so `scripts/ci/termlint.sh` was checked with `bash -n` and by running it (rc 0 SKIP, rc 2 on a missing binary) but not linted.
- Cross-platform behaviour: only linux/amd64 was run; the Windows check for F4 is `go list` of test files, not a Windows test run.
- Part A's mutation proofs for the memory bound of the file reader (see the limit above) are not covered.
- The expected `skillindex` failure is a root-sandbox artefact; it was not investigated further here.

## Fix round 1 (2026-12-24, run 3 of 4)

The independent review returned APPROVE WITH CORRECTIONS at 4b08626, no Critical finding. Fixes were made tests first.

### Fix round 1 RED record

RED commit for this round: 694619e (tests only; it is a descendant of the main RED commit and an ancestor of the GREEN commit below).

Command: go test -count=1 -v ./internal/modelcheck -run TestTerminologyLint

```
--- FAIL: TestTerminologyLintRealRepo (0.06s)
    terminology_fs_test.go:319: the table has 7 rows, want the 6 grounded ones
    terminology_fs_test.go:338: exactly the three CI gate helper directories must be excluded, each with a reason (not all of control-plane/cmd)
--- FAIL: TestTerminologyLintGroundingMustContainTheBannedWord (8 subtests)
    terminology_round1_test.go:40: want an error containing "does not occur in its grounding", got nil
    terminology_round1_test.go:58: contexts/terminology.tsv must state the grounding rule and the signing exemption in its comments
--- FAIL: TestTerminologyLintAncestorSymlinkAboveRootIsRefused (0.00s)
    terminology_round1_unix_test.go:22: an ancestor symlink above a root must be refused (FAIL naming the symlink): the file behind the symlink was read and AlertBox reported
FAIL
```

Reason-match verdict: MATCH. The grounding rows `zap`, `foo`, a phrase sharing no word with its quote and the `signing digest`/bare `signing` rows all load although nothing in their quote grounds them (the reviewer's finding 2); the real configuration excludes all of `control-plane/cmd` (finding 1); the tree behind a symlinked ancestor of a root is scanned (finding 3a). The exclusion-boundary, excluded-catalogue and range-value tests pass at RED because those guards already existed untested; they are proven by the mutants below, not by this run.

### Fix round 1 GREEN record

GREEN command: go test -count=1 ./internal/modelcheck ./internal/ciworkflow ./internal/evalcorpus
Full-suite command: go vet ./... && gofmt -l . && go test -count=1 ./... (bootstrap.sh was not run in this round; the controller runs it)
Full-suite result: all packages ok except the expected root-only internal/skillindex TestBuildFailureKeepsPreviousOutput; doclint, vendorpin verify -all, skillindex verify and evalpromote audit ad45b24 HEAD are clean; go run ./cmd/termlint prints SKIP and exits 0

```
ok  	internal/modelcheck
ok  	internal/ciworkflow
ok  	internal/evalcorpus
--- FAIL: TestBuildFailureKeepsPreviousOutput (root-only, expected)
SKIP: terminology-lint: no identifiers declared in 2 file(s) under the configured roots [kernel control-plane gateway]: stubs and empty packages scan nothing
evalpromote: ok
```

GREEN commit for this round: 2f27f0f.

### What changed

1. **Exclusions (finding 1).** `eval/model/terminology-lint/config.json` now has one entry, each with a reason, for `control-plane/cmd/bootgate`, `control-plane/cmd/ciguard` and `control-plane/cmd/securityscan`. A future platform binary under `control-plane/cmd/` is scanned. Tests: a sibling (`cmd/other`), a prefix-sharing name (`cmd/bootgate2`), a file sharing the prefix (`cmd/bootgate.go`) and the rest of the root are scanned; the excluded directories and their nested subdirectories and catalogues are not; the real configuration is checked to hold exactly these three entries.
2. **Grounding (finding 2).** Every word of a banned phrase must occur in its quote (case-insensitive, whole fragment, inflections as the matcher treats them). One explicit exemption: the qualifier word `signing` in a phrase of two or more words. The rule is stated in the Go doc comment of `ParseTermTable` and in the table's header comments. Refused now: `zap`, `foo`, a phrase sharing no word with its quote, `signing` alone, `signing zap`, `verifying hash`. Loaded: `signing hash`, `signing checksum` and the other four seeded rows.
3. **Declined and recorded: the `signing digest` row was dropped.** The word `digest` occurs in no "Not this" cell (the Signature cell says hash and checksum), so no honest rule grounds it, and the coordinator's alternative of keeping it would need a second exemption. The table now has 6 rows, not 7. `SigningDigest` is therefore no longer flagged (a regression of coverage against run 1, recorded as a limit). The tests that used `SigningDigest` as the flagged example now use `SigningHash`.
4. **Ancestor symlink (finding 3a).** The scan walks each configured root through `checkDirChain`, so a symlink above `link/pkg` is refused (FAIL naming the symlink) and the tree behind it is not read. Unix-tagged test.
5. **Range value (finding 3b).** `for _, alertVal := range xs` is flagged; test added.

### Fix round 1 mutation proofs

| ID | Mutation | Result |
|---|---|---|
| R1 | exclusion reduced to path equality | SURVIVED the directory-walk tests (the walk skips an excluded directory whole, so the nested check is unreachable there); KILLED by `TestTerminologyLintExcludedCatalogueStaysExcluded`, which lints a catalogue nested under an excluded directory (R1b) |
| R2 | exclusion by bare prefix (no `/` boundary) | KILLED, ExclusionBoundary |
| R3 | exclusion widened to `control-plane/cmd/` | KILLED, ExclusionBoundary (R3b; the first form did not compile) |
| R4 | range clause scans the key only | KILLED, RangeValueIsDeclared |
| R5 | `signing` exempt even as a single word | KILLED, GroundingMustContainTheBannedWord |
| R6 | `digest` also exempted | KILLED, GroundingMustContainTheBannedWord |
| R7 | any quote fragment grounds any word | first form did not compile; the remaining wrong-match variants are R8 and R10 |
| R8 | exact fragment equality instead of inflection match | KILLED, GroundingMustContainTheBannedWord (`alerts`) |
| R9 | ancestor chain check made empty | KILLED, AncestorSymlinkAboveRootIsRefused |
| R10 | grounding check skipped | KILLED, GroundingMustContainTheBannedWord |

Nine mutants are killed (R1b, R2, R3b, R4, R5, R6, R8, R9, R10); R7 never compiled and is not counted; the one survivor, R1, is named above and was killed by a new test.

### Recorded without code changes

- **Finding 4:** a missing table or configuration is SKIP, so deleting them silently disables the lint. Acceptable while the job is reported-only; a reason to review before moving it to required.
- **Finding 6:** the signing rule is narrow. `SigningOf` is not covered; `SigningDigest` is not flagged (row dropped, above) while `SigningHash` is flagged and `SignDigest` stays clean.
- **Finding 7:** bootgate prints "no check behind it yet" for a green reported-only job; that wording is conservative and slightly inaccurate once the lint scans real code.
- **Finding 8:** homoglyph identifiers evade lexical matching, and any directory named exactly `acl` counts as an ACL package.

## PR #32 fix round (2026-12-24)

Owner-authorized fix round (ruling recorded at 85b2e2a in docs/sdd/progress.md), scoped to two defects found by Codex and reproduced by the controller. Tests first.

### PR #32 RED record

RED commit for this round: 6418a36 (tests only).

Command: go test -count=1 -v ./internal/modelcheck -run 'TestTerminologyLintCatalogue|TestTemplateConformanceFence|TestTemplateConformanceReportOutput'

```
--- FAIL: TestTemplateConformanceFenceIsNotContentWhenEmptyOrPlaceholder
    templates_fence_test.go:19: accepted a document that must be refused (want a finding containing "Spec excerpt")
    templates_fence_test.go:23: accepted a document that must be refused (want a finding containing "Task card")
    (subtests: empty, blank, TODO, TBD, an angle-bracket token, "...", the ellipsis character)
--- FAIL: TestTemplateConformanceReportOutputFenceMustHoldRealOutput
    (RED and GREEN output blocks holding only TODO, an angle-bracket token or "..." were accepted)
--- FAIL: TestTerminologyLintCatalogueBehindSymlinkedDirectoryIsRefused/violating and /clean
    terminology_catalogue_unix_test.go:37: want FAIL naming the symlink for contracts/events.txt, got a finding for AlertRaised read through the symlink
FAIL (27 failing lines including subtests)
```

Reason-match verdict: MATCH. Defect 1: a Source line plus an empty, TODO or placeholder fence conforms, because the fence count is taken as content. Defect 2: a catalogue under a symlinked directory is read and linted (the clean variant would count as a scanned file and could yield PASS). The guards for a missing catalogue, a regular catalogue, a symlinked catalogue file and an oversize catalogue already existed and pass at RED.

### PR #32 GREEN record

GREEN command: go test -count=1 ./internal/modelcheck ./internal/ciworkflow
Full-suite command: go vet ./... && gofmt -l . && go test -count=1 ./... (bootstrap.sh not run; the controller runs it)
Full-suite result: all packages ok except the expected root-only internal/skillindex TestBuildFailureKeepsPreviousOutput; kernel, control-plane and gateway ok; doclint, vendorpin verify -all, skillindex verify and evalpromote audit origin/develop HEAD clean; go run ./cmd/termlint prints SKIP and exits 0

```
ok  	internal/modelcheck
ok  	internal/ciworkflow
--- FAIL: TestBuildFailureKeepsPreviousOutput (root-only, expected)
evalpromote: ok
SKIP: terminology-lint: no identifiers declared in 2 file(s) under the configured roots [kernel control-plane gateway]: stubs and empty packages scan nothing
```

GREEN commit for this round: f4aa6c9.

### Fixes

1. A fenced block is content only if it holds a non-blank line that is not a placeholder (`realContent`, `fenceHasContent` in templates.go; the per-line rule is the existing `isPlaceholder`). Applied to the brief Spec excerpt rule, to the shared section-empty rule `need` (every required section of briefs, reports and reviews), and to `requireOutput` (RED and GREEN output blocks). A fence with one real line among placeholder lines still counts.
2. An event catalogue is read once through `readRepoFile` (ancestor-chain guard, regular file, 1 MiB). Absent: not a target (SKIP semantics unchanged). Any error: a finding, no scan, not counted. Present: linted from the bytes already read.

All briefs before and after: `sddgate check-brief` over the 21 `docs/sdd/TASK-*/brief.md` printed identical results (2 conform, 19 are older briefs refused for a missing Spec excerpt heading, unchanged); reports for TASK-0096 and TASK-0097 conform.

### Mutation proofs (PR #32 round)

| ID | Mutation | Result |
|---|---|---|
| P1 | Spec excerpt rule back to counting fences | KILLED, FenceIsNotContent |
| P2 | placeholder lines count as fence content | KILLED, FenceIsNotContent |
| P3 | any fence counts as content | KILLED, FenceIsNotContent |
| P4 | section-empty rule back to counting fences | KILLED, FenceIsNotContent (task card) |
| P5 | report output rule back to counting fences | KILLED, ReportOutputFenceMustHoldRealOutput |
| P6 | a fence with any placeholder line is no content | KILLED, FenceIsNotContent (the one-real-line case) |
| P7 | catalogue read error ignored | KILLED, CatalogueBehindSymlinkedDirectoryIsRefused |
| P8b | an absent catalogue is scanned | KILLED, TestTerminologyLintRun |
| P10 | catalogue error reported with no reason | KILLED, CatalogueBehindSymlinkedDirectoryIsRefused |
| P11 | `_ = err` no-op | SURVIVED (equivalent, behaviour unchanged; not counted) |
| P12 | an empty catalogue is not scanned | SURVIVED: both give SKIP and differ only in the reason text and the file count; not asserted |

Nine mutants killed (P1-P7, P8b, P10); P8 and P9 did not compile and are not counted; the two survivors are named above.

### Census of the same class

Readers of repository paths (readRegular, os.ReadFile, os.Open) in internal/modelcheck and cmd/:
- terminology_run.go `readRepoFile` (config, table, glossary inputs via LoadRepoTermCatalog, event catalogues): ancestor-chain guarded. Catalogue path was the hole: fixed.
- terminology_run.go `scan` for Go and schema files found by the walk: roots are chain-checked (fix round 1), the walk does not follow symlinked directories and reports them; not applicable beyond that.
- templates_fs.go `readChecked` (used by templates_gate.go:295 check paths): ancestor guarded.
- templates_gate.go:127 and :177 (artifacts under docs/sdd/TASK-n): preceded by `checkDirChain(root, docs, sdd, task)`: guarded.
- templates_gate.go:415 (brief template): preceded by `checkDirChain` at :412: guarded.
- templates_gate.go:370 and :377 (`-spec-file`, `-card-file` flags): user-supplied paths, not repository-relative; final component is guarded (symlink and FIFO tests exist, F3); not applicable.
- templates_gate.go:426 `os.OpenFile` with O_EXCL: a write by the generator, not a read; not applicable.
- cmd/ has no direct readers.

Fence handling: `fenceBodies` callers were templates.go (`need`, Spec excerpt) and templates_report.go (`requireOutput`); all three fixed. `CheckReview` has no fence-specific rule beyond `need`, so it is covered by the `need` fix; the brief generator output is checked by `CheckBrief` and so by the same rule; `complete` reads reports and reviews through the same checkers. glossary.go and md.go track fences only to skip them, not to count them as content: not applicable.

Carried: none. Declined: no existing text of either report was rewritten.

### Not verified (this round)

- The generator's own output with an empty or placeholder excerpt was reasoned (it passes through `CheckBrief`) and not given a dedicated test.
- A fence consisting only of lines that `isPlaceholder` treats as placeholders (for example only a path starting with an angle bracket) is now refused as no content; real output blocks in existing reports conform, but a future block of that form would be refused.
- The 19 older briefs and 7 older reports that do not conform were not examined beyond confirming their results did not change.
