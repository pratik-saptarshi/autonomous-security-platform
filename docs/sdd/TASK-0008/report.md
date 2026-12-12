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
