# TASK-0008 report — eval registry (run 1)

Skills pack (autonomous-secure-SDLC): `test-driven-development`, `verification-before-completion` (2 skills, per brief).

## Domain-model check
No glossary term, invariant (P1-P10) or bounded-context boundary is touched. The task is INTERNAL (CAP-0 apparatus). No new domain terms introduced beyond those in the brief ("eval index", status planned/implemented/passing).

## Tests and expected failures (RED)
New file `internal/evalcorpus/evalindex_test.go` (package `evalcorpus`, stdlib only), all named `TestEvalIndex*` so the card's command `go test ./internal/evalcorpus -run TestEvalIndex` runs them all:

| Test | Asserts |
|---|---|
| TestEvalIndex | real repo: `eval/index.json` ↔ filesystem ↔ `testdata/manifest.json` agree |
| TestEvalIndexLoaderRejects (29 subcases) | unknown/empty/wrong-case status, unknown field, bad task id, empty asserts/runner, bad release, bad/escaping/backslash/wrong-depth path, bad file paths, implemented/passing without files, bad/dup fixture ids, wrong schema version, malformed, empty, trailing data, duplicate JSON key, oversize, duplicate task+path, same path twice |
| TestEvalIndexLoaderAcceptsAllThreeStatuses | the three statuses load |
| TestEvalIndexLoadRejectsSymlinkAndMissing | non-regular / missing index file |
| TestEvalIndexDanglingImplementedFails | implemented/passing entry whose file is absent fails (the card's RED) |
| TestEvalIndexRemovedFixtureFileFailsCheck | mutation proof: consistent, remove file, check fails |
| TestEvalIndexFileMustBeRegular | directory or symlink at a listed file path fails |
| TestEvalIndexPlannedMayHaveNoFile | planned entry needs no file |
| TestEvalIndexEvalDirWithoutEntryFails / StrayEvalFilesFail / IndexFileItselfIsNotAFixture | eval-corpus side: unindexed eval dir, stray files fail; the index file itself is exempt |
| TestEvalIndexManifestFixtureWithoutEntryFails / UnknownFixtureIDFails | manifest side: corpus fixture id not referenced by any entry fails; reference to unknown id fails |
| TestEvalIndexPromotionRule | SUB-0008.3: forward-only transitions (`CanPromote`) |
| TestEvalIndexPreRegistration | SUB-0008.2: every one of the 78 extract rows registered with matching task/runner/release, plus eval/fuzz/sarif-target and eval/fuzz/cyclonedx-target |
| TestEvalIndexSeedStatuses | evidence-backed statuses (see below) |

## RED record
Independently stated reason (brief D4): the eval-index loader and consistency check do not exist (compile failure); once a stub compiles, a deliberately dangling 'implemented' entry is not detected.

Run 1, no implementation:
```
$ go test ./internal/evalcorpus -run TestEvalIndex
internal/evalcorpus/evalindex_test.go:39:43: undefined: Index
internal/evalcorpus/evalindex_test.go:41:14: undefined: ParseIndex
internal/evalcorpus/evalindex_test.go:53:14: undefined: LoadIndex
internal/evalcorpus/evalindex_test.go:53:67: undefined: IndexFile
internal/evalcorpus/evalindex_test.go:58:17: undefined: CheckIndex
internal/evalcorpus/evalindex_test.go:96:44: undefined: MaxIndexBytes
... (too many errors)
FAIL	.../internal/evalcorpus [build failed]      exit=1
```
Failure reason matches the brief: missing loader/check (compile failure).

Run 2, throwaway always-accepting stub (all-no-op `ParseIndex`, `LoadIndex`, `CheckIndex`, `CanPromote=true`; written, run, and deleted uncommitted): 41 `--- FAIL` lines, including
```
--- FAIL: TestEvalIndexDanglingImplementedFails
    evalindex_test.go:161: expected a problem containing "internal/x/x_test.go", got []
--- FAIL: TestEvalIndexRemovedFixtureFileFailsCheck
    evalindex_test.go:179: expected a problem containing "internal/x/x_test.go", got []
--- FAIL: TestEvalIndexEvalDirWithoutEntryFails ... got []
--- FAIL: TestEvalIndexManifestFixtureWithoutEntryFails ... got []
--- FAIL: TestEvalIndexLoaderRejects  (29 subcase failures "got nil")
--- FAIL: TestEvalIndexPromotionRule, TestEvalIndexPreRegistration ("TASK-0001 ... not registered")
```
Matches the second stated reason (dangling implemented entry undetected). Two tests passed vacuously against the stub: `TestEvalIndex` (the stub loader returns an empty index and no problems; no real-repo index existed at that point, so this is the stub's doing, not a real pass) and `TestEvalIndexLoaderAcceptsAllThreeStatuses`, `PlannedMayHaveNoFile`, `IndexFileItselfIsNotAFixture` (accept-direction tests, expected to pass against an accept-all stub; their mutation counterparts are the reject-direction tests above).

## GREEN
Implementation: `internal/evalcorpus/evalindex.go` (stdlib only; package doc carries the promotion rule), data `eval/index.json`, wiring in `scripts/eval/bootstrap.sh`.

Design: index file at `eval/index.json` (outside `testdata/`, so the TASK-0002 corpus integrity check is untouched and no top-level dir was added). Fields per entry: task, path (`eval/<area>/<name>`), runner, asserts, release, status, optional `files` (required for implemented/passing) and `fixtures` (manifest ids). Loader: strict decode, unknown fields, duplicate JSON keys, trailing data, 1 MiB cap, regular-file only; rejects unknown status, duplicate path (superset of task+path), bad ids/paths/releases. `CheckIndex`: implemented/passing files must be regular files; every `eval/<area>/<name>` dir needs an entry, stray files under `eval/` fail; every manifest fixture id must be referenced by an entry and every reference must resolve. `CanPromote` is forward-only (SUB-0008.3); the "same PR touches both" condition stays review-enforced (no CI diff tool, per brief YAGNI).

```
$ go test -count=1 ./internal/evalcorpus -run TestEvalIndex -v   -> 16 top-level tests, all PASS (ok ... 0.015s)
$ go vet ./internal/... && go test -count=1 ./internal/...
ok  internal/evalcorpus  ok  internal/goldentest  ok  internal/skillindex
$ bash scripts/eval/bootstrap.sh
PASS: eval index consistency (go test ./internal/evalcorpus -run TestEvalIndex)
== result: 57 passed, 0 failed ==     (was 56 passed; +1 = the new check)
```
Real-repo mutation proofs (done by hand, restored): moving `eval/repo/bootstrap-clean-clone/README.md` away fails TestEvalIndex ("file of passing eval TASK-0001 is missing on disk"); adding an unindexed `eval/zz/new/` fails it ("eval fixture directory has no index entry").

## Pre-registration (SUB-0008.2)
80 entries: all 78 rows of `evals-extract.tsv` plus `eval/fuzz/sarif-target` and `eval/fuzz/cyclonedx-target` (named in the TASK-0011/0012 cards of the breakdown; the extract had folded them into the asserts text of rows 0011/0012 and truncated them, so I restored the full asserts for those two rows and the two fuzz entries from `docs/plans/2026-12-08-execution-breakdown.html`, which is in the working tree). Rows for R2-R5 registered as `planned` too.

Count by release and status (eval/index.json):
| Release | planned | implemented | passing | total |
|---|---|---|---|---|
| R0 | 28 | 0 | 4 | 32 |
| R1 | 15 | 0 | 0 | 15 |
| R2 | 10 | 0 | 0 | 10 |
| R3 | 8 | 0 | 0 | 8 |
| R4 | 8 | 0 | 0 | 8 |
| R5 | 7 | 0 | 0 | 7 |
| total | 76 | 0 | 4 | 80 |

`passing` entries and their evidence:
- TASK-0001 `eval/repo/bootstrap-clean-clone`: `scripts/eval/bootstrap.sh` exists and runs (57 passed, 0 failed above).
- TASK-0002 `eval/corpus/manifest-integrity`: `TestManifestIntegrity` exists in `internal/evalcorpus/evalcorpus_test.go` and passes; references all 14 manifest fixture ids.
- TASK-0003 `eval/harness/golden-selftest`: `TestSelf*` in `internal/goldentest/goldentest_test.go`, passing, and run by bootstrap.sh.
- TASK-0008 `eval/registry/index-consistency`: this task; passing in this change (bootstrap runs it).
`eval/harness/rust-golden-selftest` (TASK-0004) registered `planned`, per the entry-gate note.

## v2 evals (D3 ruling)
Found: none with an explicit eval id, path or runner. `docs/plans/2026-12-08-execution-plan-v2.html` §3 describes evals only in prose, so I registered none and invented no names. Gap list for the controller to rule on (task: description of the eval; release as stated on the card): TASK-0079 context-coverage eval (R0); TASK-0080 glossary-completeness eval (R0); TASK-0081 scenario eval list (R0->R1 gate); TASK-0084 state-machine fixture (R0); TASK-0085 outcome-exhaustiveness fixture (R0); TASK-0086 alias-collision fixture (R0); TASK-0091, 0093, 0094 aggregate invariant fixture suites (R0); TASK-0096 lint fixtures (R0); TASK-0097 template-conformance fixtures (R0); also TASK-0082/0083/0087/0088/0089/0090/0092/0095 (R1-R3). Amendment A1/A2 evals (TASK-0098-0105, in the plans-amendments branch/PR #3, not read) are likewise not registered; progress.md ruling 6a extends SUB-0008.2 to them, so this remains open.

## Commit list
- f015b9a test(evalcorpus): eval-index consistency eval and RED record (TASK-0008)
- (GREEN) feat(evalcorpus): eval registry loader, consistency check and pre-registration (TASK-0008)
- (wiring) test(eval): run the eval-index consistency check in bootstrap.sh (TASK-0008)
- (this report) docs(sdd): TASK-0008 report

## Not verified / gaps
- v2 and A1/A2 evals not registered (see above).
- Promotion "same PR touches both files and the index" is not CI-enforced (review-only); `CanPromote` is not called by `CheckIndex` because there is no prior state to compare.
- `passing` is asserted by the entry author; nothing runs the `runner` to confirm (the check only verifies files exist). A `passing` entry whose runner has regressed is not detected.
- The `runner` field is free text, not validated against files; `asserts` text for rows is as extracted from the breakdown (may differ from later plan edits).
- Only `files` presence/regular-file is checked; symlinked parent directories of a listed file are not rejected. Windows and case-insensitive filesystem behaviour untested.
- Corpus-fixture agreement is by manifest id references (every fixture id must be referenced by some entry); this couples fixture additions to an index edit by design, but means TASK-0002's entry carries all 14 ids.
- The stub RED run was not committed (by design); only its output is recorded here.
- Extract rows other than 0011/0012 were not diffed against the breakdown text for truncation.

## Fix round 1 (review: PASS WITH FINDINGS, no Critical)

### RED record (tests only, before any fix)
New/changed tests in `internal/evalcorpus/evalindex_test.go`: `TestEvalIndexAssertsAndRunnersMatchBreakdown` (compares the index to the 80 eval cards of the breakdown HTML, tags stripped and entities decoded), `TestEvalIndexPreRegistration` (now also compares asserts to the extract), three symlink tests plus an area/name symlink test and a non-directory-component test, loader cases (unknown status with files present, invalid UTF-8, NUL/control/lone surrogate, case-variant keys, case-variant duplicate), and a literal-1048576 size-cap test.

```
$ go test -count=1 ./internal/evalcorpus
--- FAIL: TestEvalIndexAssertsAndRunnersMatchBreakdown   (34 "asserts differ from source"; 0 runner mismatches; tasks 0003 0004 0010 0015 ... 0075)
--- FAIL: TestEvalIndexPreRegistration                    (extract rows 0011/0012 still carry folded/truncated text)
--- FAIL: TestEvalIndexSymlinkedParentInsideRepoFails
--- FAIL: TestEvalIndexSymlinkedParentOutsideRepoFails
--- FAIL: TestEvalIndexSymlinkedEvalDirFails
--- FAIL: TestEvalIndexLoaderRejects  (9 subcases: asserts/runner invalid UTF-8, asserts/runner escaped NUL,
      asserts newline, lone surrogate, case-variant key, case-variant duplicate key, case-variant top-level key)
```
Failure reasons match the review findings. Tests that passed at RED: the unknown-status-with-files case, the area/name symlink test (ReadDir entries already classify symlinks as non-directories), the non-directory-component test (Lstat already fails with ENOTDIR), and the exact-1 MiB size test (the constant already equals 1048576). The unknown-status case is a mutation test: its value is shown in GREEN below by deleting the explicit check.

### GREEN (fix round 1)
1. Truncated asserts: regenerated `docs/sdd/TASK-0008/evals-extract.tsv` and `eval/index.json` from the 80 eval cards of the breakdown HTML with a one-off scratch script outside the repo (`python3 -I`, not committed; tags stripped, entities decoded, e.g. `&#x27;`, `&gt;`, and the `<code>asp evaluate</code>` in TASK-0027's card rendered as plain text). Truncated asserts before: 34 (the 34 tasks the reviewer listed, confirmed by the RED test); after: 0 (`mismatches: 0`). Runner mismatches before and after: 0. The index diff is exactly the 34 `asserts` lines (68 changed lines); extract rows 0011/0012 also lost the folded fuzz text. Entry count stays 80.
2. Symlinked components: `lstatUnder` Lstats each component below the root; a symlink or non-directory in a parent position fails closed. `eval/` itself is Lstat-checked (symlink or non-directory fails) before scanning; `eval/<area>` and `eval/<area>/<name>` symlinks are reported via Lstat-based DirEntry types; `eval/index.json` must be a regular file (a symlinked index file test was added and watched failing, then fixed in the same GREEN commit, so it is not in the separate RED commit).
3. Unknown status: cases now assert the "unknown status" text, including one with files present. Mutation proof: with the explicit check deleted, 4 loader subcases fail (unknown status, unknown status with files present, empty status, wrong case status); check restored.
4. Minors: invalid UTF-8 anywhere in the document is rejected; control characters (including escaped NUL, newline, DEL) and U+FFFD (lone surrogate escapes decode to it) are rejected in `asserts` and `runner`; case-variant JSON keys are rejected as "unknown field" (keys are case-sensitive, also for a duplicate differing only in case); size-cap test uses a literal 1048576 and checks the exact boundary (1048576 accepted, 1048577 rejected).

Commits: RED 7331a5b `test(evalcorpus): review round 1 RED ...`; GREEN 30e4a5d `fix(evalcorpus): review round 1 ...`.

Full suite after GREEN (committed clone, per bootstrap.sh):
```
PASS: eval index consistency (go test ./internal/evalcorpus -run TestEvalIndex)
== result: 57 passed, 0 failed ==
go vet ./internal/... && go test -count=1 ./internal/...  -> evalcorpus, goldentest, skillindex all ok
```
(One intermediate bootstrap run, before the GREEN commit, showed 55 passed / 2 failed because bootstrap.sh checks the committed tree and the RED tests were committed against the old data; resolved by the GREEN commit.)

### Ledger notes (recorded, not fixed)
- TASK-0001's passing entry asserts "no network beyond pinned toolchains", which is the breakdown's own text; bootstrap.sh states nothing is pinned. The registry follows the source and the plan is not edited; the wording is a plan issue for the owner.
- `passing` is never executed: an entry can list any file (for example go.mod) and pass the check.
- An empty or null `entries` array loads.
- `TestEvalIndexPreRegistration` and `TestEvalIndexAssertsAndRunnersMatchBreakdown` depend on doc files (`docs/sdd/TASK-0008/evals-extract.tsv`, `docs/plans/2026-12-08-execution-breakdown.html`); if those move, the tests fail.
- The breakdown HTML parse in the test is a regexp over the markup (`<li><code>..</code> · <span class="mut">..</span><br>Asserts: ..</li>`) and would need updating if the markup changes.

### Not verified (fix round 1)
- Symlink handling is tested on Linux only; Windows junctions and case-insensitive filesystems are untested. The repository root itself being a symlink is intentionally not rejected.
- Only `asserts` and `runner` get the control-character/U+FFFD check; `files` and `fixtures` ids rely on path/whitespace validation and a failed Lstat.
- Time-of-check/time-of-use races between the component walk and later reads are not addressed (the check only stats, it does not open).
- The scratch regeneration script is not in the repo; the regenerated data was verified only by the breakdown-comparison test and a diff showing only `asserts` lines changed in the index.
