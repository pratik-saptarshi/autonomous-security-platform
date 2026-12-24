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

## GREEN record

GREEN command: go test -count=1 ./internal/modelcheck ./cmd/... (Go 1.27.5; GREEN commits listed under Commits)
Full-suite command: bash scripts/eval/bootstrap.sh
Full-suite result: 75 passed, 1 failed; the one failure is the pre-existing root-only skillindex TestBuildFailureKeepsPreviousOutput (go vet + go test ./internal/skillindex), which fails because this sandbox runs as uid 0 (read-only directories stay writable to root); it also fails on pre-task commits and CI runs non-root. Not caused by this task.

```
$ go test -count=1 ./internal/modelcheck ./cmd/...
ok  	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	2.514s
ok  	github.com/pratik-saptarshi/autonomous-security-platform/cmd/fuzzbudget	0.008s
(other cmd packages: no test files)
$ go vet ./...            -> vet-ok
$ gofmt -l .              -> (empty)
$ go run ./cmd/doclint    -> doclint: ok
$ go run ./cmd/vendorpin verify -all -> vendorpin verify: ok
$ go run ./cmd/skillindex verify     -> skillindex verify: ok
$ go run ./cmd/evalpromote audit 36e8572 HEAD -> evalpromote: ok
$ go test -count=1 ./internal/ciworkflow -> ok (CI shape test unchanged; no CI job added)
$ bash scripts/eval/bootstrap.sh (committed HEAD 0a6fa57)
FAIL: skillindex build/verify tool (go vet + go test ./internal/skillindex)
== result: 75 passed, 1 failed ==
```

Between the GREEN commits c6ced33 and the templates commit, `TestTemplateConformanceRealTemplates` and `TestTemplateConformanceOwnBrief` were red (templates and brief fields not yet added); from the brief-fix commit onward `go test ./internal/modelcheck` is fully green. One test-fixture adjustment was made after the RED commit and recorded in c6ced33: the GREEN fixture key became `GREEN command:` because the RED fixture's `Command:` made the single-line drop mutation ambiguous (a fixture change, not a weakening: every case still asserts the same refusal). The `base equals head` test was added after the mutation run found M19 surviving.

## Tests and expected failures

`internal/modelcheck/templates_test.go` and `templates_fixtures_test.go`; names start `TestTemplateConformance`. Embedded fixtures: a complete brief, report and review; every negative is a single edit (replaceOnce/dropLine/setBody/dropSection assert the target occurs once). A temporary git repository (base, red, green, later, plus an orphan unrelated commit, and a depth-1 clone for the shallow case) is built in the test; the real history is never read.

| Group | Cases (each fails against the stub, proved at RED) |
|---|---|
| Brief | every mandatory section removed and replaced by each of 10 placeholder forms; Source, Fixture anchor, Feature class, Eval id, Eval path removed or placeholder; no excerpt text; angle token inside a line; INTERNAL + fixture anchor passes; non-INTERNAL + fixture only refused; non-INTERNAL + story passes; malformed story ids; N/A with a reason passes; HTML comment is not content |
| Generator | no spec excerpt, placeholder excerpt, no source, no anchor, fixture anchor without INTERNAL, INTERNAL without fixture, malformed story, bad task id; optional fields omitted leave the brief non-conforming |
| Report | every section and keyed field removed or placeholder; no output block (RED and GREEN); MISMATCH; no RED hash; non-hex hash; unknown RED/GREEN hash; one unknown among several; RED unrelated / after GREEN / equal / ancestor of only one GREEN; full-length hashes; git unavailable, not a repository, shallow clone (execution errors) |
| Review | every section and key removed or placeholder; merged verdict; only one verdict; verdict outside the three; case-insensitive verdicts; quality before spec; reviewer equals implementer (also case/spacing); no domain-model result; findings without severity |
| Completion | all conform; clean wording only when both APPROVE; each artifact missing; non-conforming brief/report/review; REJECT spec or quality; latest review decides (both directions, numeric order review-10 after review-2); every review must conform; unknown base/head, base not an ancestor, unrelated, base equals head; report commits outside the range; path-like task id; the helper edits nothing |
| CLI | exit 0/1/2 for each subcommand; brief refused without spec excerpt (nothing written); written with it; never overwrites; missing template is exit 2, not a skip |
| Real repository | the real templates carry every mandatory heading and are themselves refused when blank; the real brief template renders into a conforming brief with all inputs and into a non-conforming one with only spec and anchor; TASK-0097's own brief conforms |

## Mutation proofs

24 single-edit mutants of the validators and the helper were applied to the committed code and the eval run (`go test ./internal/modelcheck -run TestTemplateConformance`); each file was restored afterwards (git status clean). Raw output of the run: killed unless stated.

| Mutant | Result |
|---|---|
| placeholder switch without N/A | killed (Task card N/A) |
| angle tokens no longer placeholders | killed (Task card ...) |
| story regex loosened to prefix US- | killed (malformed story id) |
| INTERNAL needs no anchor | killed (drop Fixture anchor) |
| non-INTERNAL accepts a fixture anchor | killed |
| reviewer may equal implementer | killed |
| merged verdict accepted | killed |
| verdict value unchecked | killed |
| verdict order unchecked | killed |
| RED need not be an ancestor of GREEN | killed |
| RED equal to GREEN allowed | killed |
| shallow clone accepted | killed (shallow repository case) |
| MISMATCH accepted | killed |
| RED output block not required | killed |
| unknown RED hash not reported | killed |
| REJECT not refused by completion | killed |
| latest review taken as the first | killed |
| report commits not checked against the range | killed |
| generator allows an empty spec excerpt | killed |
| generator allows a fixture anchor without INTERNAL | killed |
| review order lexical (review-10 before review-2) | killed |
| completion ignores conformance of earlier reviews | killed |
| base equal to head accepted as a range | SURVIVED the first run (the report-range check caught it downstream with a different message); test now asserts "strict ancestor"; re-run: killed |
| TBD dropped from the word rule only | SURVIVED: equivalent, `tbd` is also in the placeholder switch (two defences); dropping both: killed (TBD placeholder cases) |

Four first attempts (INTERNAL anchor, reviewer equality, RED ancestor, shallow) did not compile (an unused variable) and were not valid mutants; they were redone as compiling mutants and killed. Mutants of `RunSDDGate` (exit codes) were not run; the CLI test asserts the codes but is not mutation-proved.

## Commits

RED commit: bcd51f5
GREEN commits: c6ced33, 59c499e, af6f89b, edb0d09, fccd581, 0a6fa57
- bcd51f5 test(modelcheck): TASK-0097 template-conformance eval, compiling stub, RED record
- c6ced33 feat(modelcheck): template validators, brief generator, ledger completion helper, sddgate CLI
- 59c499e docs(sdd): pillar templates for brief, report, review and the ledger completion line
- af6f89b docs(sdd): TASK-0097 brief gains the mandatory pillar fields (dogfood)
- edb0d09 docs(sdd): retroactive pillar audit of the bootstrap set (v2 §6)
- fccd581 test(modelcheck): base equal to head is not a commit range (mutation M19)
- 0a6fa57 docs(eval): promote eval/model/pillar-template-conformance to passing; document sddgate

The report itself and the review files are committed afterwards by the controller flow; they are not in the list above.

## Dogfood

`sddgate check-brief docs/sdd/TASK-0097/brief.md` first refused the brief (missing Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget); only those sections were added, in af6f89b. This report was checked with `go run ./cmd/sddgate check-report -repo . docs/sdd/TASK-0097/report.md` (result in the final reply).

## Retroactive audit summary

Full table in `docs/sdd/retroactive-pillar-audit.md`. Over TASK-0001–0008, 0079, 0080: 0 of 10 briefs and 0 of 10 reports conform (most gaps are headings and keyed lines the older artifacts name differently or lack; the validator cannot tell form from missing content); no `review-N.md` exists for any task (reviews are condensed in REVIEWS.md); 1 of 10 ledger lines (TASK-0002) is in the exact form. Because no report has the RED/GREEN commit lines, the git ancestry check could not run for any of them. No task directory failed to parse; two non-template files were noted (TASK-0006 fix-round-3.md, TASK-0008 evals-extract.tsv). Nothing was edited or waived; defects are listed per task for the controller.

## Owner questions

1. Wire `sddgate` into CI (a job that runs `check-*` for changed task directories)? Not done: adding a CI job is an owner decision, and `internal/ciworkflow` pins the job set.
2. Are the `REVIEWS.md` entries accepted as the review record for the bootstrap set (the plan says gaps are filed as defects, never waived), or must each task get a retroactive `review-N.md`? A retroactive file would assert a verdict record that was not produced in that form.
3. The completion-line wording: the specified form says `review clean`; the helper writes `review clean` only when both latest verdicts are APPROVE and `review approved with corrections` otherwise, so the line cannot overstate APPROVE WITH CORRECTIONS. Accept, or keep the literal form?
4. Should a review by the same model family as the implementer be refused (different-family-reviewer)? The tool records the family but only enforces reviewer identity differs, because the bootstrap tasks were all same-family (Sonnet 5.5). Enforcing it would refuse every existing review.
5. Do the older tasks' defects get closed by renaming headings (form) or by re-authoring content?

## Not verified

- The validators check presence and form, not truth: a fabricated failing-run record, a copied hash or an invented verdict passes.
- The ancestry check proves order, not that the RED run failed for the stated reason or that the recorded output is real.
- Reviewer identity and model family are self-declared text; no authentication, and no different-family enforcement.
- Abbreviated hashes that are ambiguous in git are reported as unknown (fail closed).
- Windows paths and a case-insensitive filesystem were not tried; linux/amd64 only.
- `RunSDDGate` exit-code logic is covered by tests but was not mutation-tested.
- The bootstrap result of 75 passed and 1 failed was observed on this sandbox (uid 0) only; the failing test is not related to this task; CI (non-root) was not run.
- The independent review is not done here; the implementer did not review the work.

## Fix round 1 (run 3) — RED record

Review findings S1 (symlinks and non-regular files), S2 (task-id guard untested), Q1 (revisions reach git), Q2 (no size cap), Q3 (identity normalisation) and the Minor test gaps M-c to M-h. Tests are in `internal/modelcheck/templates_round1_test.go` (build tag `unix`: symlinks and FIFOs; helpers in `templates_unix_test.go`) plus `Side` added to the fixture repository; all names start `TestTemplateConformance`. Exit-code policy chosen for S1: a symlink, non-regular file, oversize file or symlinked parent directory on an artifact, check target or output path is a refusal (exit 1); the same problems on the template, or on the `-spec-file` and `-card-file` inputs, are execution errors (exit 2).

Command: go test -count=1 -v ./internal/modelcheck -run TestTemplateConformance

```
--- FAIL: TestTemplateConformanceSymlinkedTaskDir
--- FAIL: TestTemplateConformanceNonRegularArtifacts
--- FAIL: TestTemplateConformanceCheckCommandsRefuseSymlinks
--- FAIL: TestTemplateConformanceBriefGeneratorRefusesSymlinks
--- FAIL: TestTemplateConformanceRevisionsAreHashes
--- FAIL: TestTemplateConformanceIdentityNormalisation
--- FAIL: TestTemplateConformanceSizeCap
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	23.515s
(42 failing subtests; TaskIDGuard and MinorGaps pass, see below)
```

Reason-match verdict: MATCH. Failure reasons, from the run: a symlinked task directory, `docs/sdd`, `docs`, or brief/report/review completes with exit 0 and prints "Task 0501: complete (commits 26bc041..e4d8bc5, review approved with corrections)"; a FIFO as an artifact or check target blocks the open (the test's 3 s bound trips: "blocked opening a non-regular file (FIFO)"); `check-*` on a symlinked file exits 0; the brief generator writes through a symlinked task dir, a symlinked `docs/sdd` and a dangling symlink and follows symlinked templates; `HEAD`, `main`, `--help`, `HEAD~1`, `<hash>^`, 6-character and over-long strings are accepted as `-head` or reach git; a 1 MiB+1 file is checked (exit 0 where 1 is wanted); the reviewer `sonnet-5.5`, `sonnet55`, `SONNET_5.5` equals the implementer `Sonnet 5.5` and is not refused.

Passed on first run (suspect, so mutation-proved after the fix): `TestTemplateConformanceTaskIDGuard` (six traversal and garbage ids against genuinely conforming artifact sets at each traversed location) and `TestTemplateConformanceMinorGaps` (M-c to M-h). The guards exist; the tests pin them. Mutant results are in the fix-round GREEN section below.

## Fix round 1 (run 3) — GREEN record

Fix commit: ed39c4c. New file `internal/modelcheck/templates_fs.go`; changes in `templates_gate.go`, `templates.go`, `templates_git.go`.

- **S1.** Every artifact, template, `-spec-file` and `-card-file` is read through `readRegular`: `Lstat` first (symlink, directory, FIFO, device refused before any open, so nothing blocks or follows), 1 MiB cap, then a bounded read. Directory components are `Lstat`-ed one by one: `docs`, `docs/sdd`, the task directory and `templates` for `complete` and `brief`; for `check-*`, every component from `docs/sdd` down to the parent (or the immediate parent when the path is not under `docs/sdd`). The brief writer creates directories component by component and the file with `O_EXCL` (no overwrite, no following of a dangling symlink). Exit codes: violations on an artifact, check target or output path exit 1; on a template or a spec/card input exit 2. A path in a symlinked parent that is not under `docs/sdd` and not the immediate parent is not checked.
- **S2.** `TestTemplateConformanceTaskIDGuard` places a conforming artifact set at each traversed location (`docs/x`, `TASK-0500` at the root, `docs/sdd/TASK-0500x`, a directory named with a trailing newline, `TASK-0500/sub`); `GenerateBrief` is checked with the same ids.
- **Q1.** `CompleteTask` returns an execution error (CLI exit 2) unless `-base` and `-head` match `^[0-9a-f]{7,40}$`; git is called with `--end-of-options` for `rev-parse` and `merge-base` (git 2.43 here; an older git that rejects the flag fails closed).
- **Q2.** 1 MiB cap on every input; a file of exactly 1 MiB passes, 1 MiB + 1 is refused with a "1 MiB" message.
- **Q3.** Reviewer and implementer are compared after lower-casing and removing every non-alphanumeric: `Sonnet 5.5`, `sonnet-5.5`, `SONNET_5.5` and `sonnet55` are one identity. The model-family field stays separate and is not compared.
- **AGENTS.md section 8 / README staleness.** Nothing to fix at this commit: AGENTS.md section 8 already states that `GLOSSARY-MAP.md` and the seven `contexts/<slug>/GLOSSARY.md` files exist as definitions only, and a search of README.md, AGENTS.md and docs/ARCHITECTURE.md for "still planned", "not present" and "0079/0080" finds nothing. No edit was made.

Full-suite command: bash scripts/eval/bootstrap.sh
Full-suite result: 75 passed, 1 failed (the pre-existing root-only skillindex TestBuildFailureKeepsPreviousOutput, uid 0 sandbox, unrelated to this task)

```
$ go test -count=1 ./internal/modelcheck ./internal/ciworkflow ./internal/evalcorpus ./cmd/...
ok  	.../internal/modelcheck	3.288s
ok  	.../internal/ciworkflow	0.616s
ok  	.../internal/evalcorpus	0.591s
ok  	.../cmd/fuzzbudget	0.010s
$ go vet ./...  -> vet-ok;  gofmt -l . -> empty;  doclint ok;  vendorpin verify ok;  skillindex verify ok
$ go run ./cmd/evalpromote audit 36e8572 HEAD -> evalpromote: ok
$ go run ./cmd/sddgate check-brief docs/sdd/TASK-0097/brief.md -> conforms
$ go run ./cmd/sddgate check-report -repo . docs/sdd/TASK-0097/report.md -> conforms
$ bash scripts/eval/bootstrap.sh
FAIL: skillindex build/verify tool (go vet + go test ./internal/skillindex)
== result: 75 passed, 1 failed ==
```

### Fix round 1 — mutation results

Run on the committed fix (`go test ./internal/modelcheck -run TestTemplateConformance`, file restored after each; git status clean). "Killed" names the failing test.

| Mutant | Result |
|---|---|
| S2a `reTaskID` without `^` | killed (TaskIDGuard, leading garbage) |
| S2b `reTaskID` without `$` | killed (TaskIDGuard, traversal and trailing garbage) |
| M-c GREEN-in-head check disabled | killed (MinorGaps M-c) |
| M-d verdict whitespace not collapsed | killed (M-d) |
| M-e hash regex `{1,40}`, and `{7,}` | both killed (RevisionsAreHashes, MinorGaps M-e) |
| M-f fenced `## ` starts a section | killed (M-f) |
| M-g commit list not required | killed (M-g) |
| M-h TODO/TBD word rule removed | killed (M-h) |
| Q3 identity keeps non-alphanumerics; keeps case | both killed (IdentityNormalisation) |
| Q1 base/head not constrained to hashes | killed (RevisionsAreHashes, `HEAD`) |
| Q1b `--end-of-options` removed | SURVIVED: unreachable by test, because every revision is hash-validated before git is called; it is defence in depth only |
| S1a directory symlink check removed; S1b file symlink case removed; S1c non-regular case removed (FIFO blocks, the 3 s bound trips) | all killed |
| S1d ancestor check for `check-*` removed; S1e task-dir chain check removed (`complete`); S1f output dir chain check removed (`brief`); S1h templates dir chain removed | all killed |
| S1g output opened with `O_TRUNC` instead of `O_EXCL` | killed (dangling symlink) |
| Q2a Lstat size check removed alone; Q2b read-length check removed alone | each SURVIVED (redundant: the other check catches it); both removed together: killed |

Invalid first attempts that did not compile (an unused variable) were redone as compiling mutants: M-c, Q3a, S1e, S1f, S1h. One earlier multi-line attempt applied no change and was reported as a survivor until redone (M-c); the table shows the redone result.

### Fix round 1 — limits (stated, not coded)

- The INTERNAL feature class is self-declared: neither the generator nor the validator checks it against user-stories sections 4.1 and 4.2 or amendment A5-R2.
- The spec excerpt is not verified as verbatim from its cited source; a one-character excerpt passes.
- Reviewer differs from implementer is checked within one review file only: not against the report's author and not across review rounds.
- The latest review is chosen by file number. A later APPROVE review-N+1 supersedes an earlier REJECT with no check that it addresses it. That is policy, not a defect of the helper.
- The brief generator does not escape its inputs: a spec or card containing a `## Anchor` line or a `{{TOKEN}}` injects structure or is substituted. The generator still demands an anchor of its own, so a brief cannot be generated without one, but the injected text can add or shadow sections.
- `-base` and `-head` were accepted as arbitrary git revisions before this round; they are now restricted to hashes.
- A byte-order mark before the first heading is refused only incidentally (the heading is not recognised), not by design.
- Headings written with lookalike Unicode characters were not examined.
- Windows and case-insensitive filesystems are unverified. The symlink and FIFO tests carry the `unix` build tag and do not run elsewhere.
- Lstat-then-open is not atomic: a file swapped between the two calls is not covered.

## Fix round 1 — commits

- 5e885c8 test(modelcheck): TASK-0097 fix round 1 RED (symlinks, task-id guard, revisions, size cap, identity)
- ed39c4c fix(modelcheck): refuse symlinks and non-regular files, cap input size, hashes only, normalised identities
- edc0e5c docs(eval): list the fix-round files for eval/model/pillar-template-conformance
- the report update (next commit)

## Addendum 2026-12-20 (appended by TASK-0096 Part A; the text above is unchanged)

Two statements of this report are corrected here, as the ledger's carried defect F5 requires. Nothing above was rewritten.

- **Byte-order mark.** The limit above says a byte-order mark before the first heading "is refused only incidentally". That is only half of the behaviour. Observed on 2026-12-20 and pinned by `TestTemplateConformanceByteOrderMark`: a mark before a `# ` title line is **accepted** (the validators never read the title line), and a mark before the first `## ` section heading is **refused**, incidentally, because that heading is then not recognised and its section is missing. Neither case is a designed behaviour.
- **Generated brief size.** The report did not say that the brief generator could emit a brief larger than the 1 MiB input limit that `check-brief` enforces, so it could write a file its own checker refuses. TASK-0096 Part A makes `GenerateBrief` refuse to produce such a brief (so the `brief` command writes nothing and exits 1), tested by `TestTemplateConformanceGeneratorSizeCap`.

## Addendum 2026-12-24 (PR #32 fix round)

Codex found, and the controller reproduced, that the brief Spec excerpt rule accepted a Source line followed by an empty, TODO or placeholder fenced block, because a fence counted as content whatever it held. Fixed in f4aa6c9 (tests first, 6418a36): a fenced block is content only if it holds a non-blank line that is not a placeholder; the same rule now applies to the shared section-empty check (all required sections of briefs, reports and reviews) and to the recorded-output blocks of reports. All existing briefs gave identical `check-brief` results before and after. Details and the mutation table are in the TASK-0096 report, section "PR #32 fix round (2026-12-24)".
