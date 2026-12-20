# Criterion ledger: J01 / J14

Review snapshot: `fix/panel-followups` at `d8b734c`, 2026-12-13. This is an evidence record for the owner. **The two status histories differ.** At this head `progress.md:12,15–17` says “complete” for all four foundation tasks; lines 59–62 cover the skills together. On `fix/projectsync-in-progress-status`, `06d6771:docs/sdd/progress.md:12,15–20` says “OPEN 2026-12-13 (owner ruling): moved back to in progress” for the four and “recorded 2026-12-13 from the task report” for three complete skills rows. That commit is outside the audited branch.

## How to read the evidence

- `B` = `docs/plans/2026-12-08-execution-breakdown.html`; `A3` = `docs/plans/2026-12-12-skills-amendment-a3.md`; `E` = `eval/index.json`; `P` = `docs/sdd/progress.md`; `R` and `brief` = the section's `docs/sdd/TASK-NNNN/report.md` and `brief.md`. `CI` = `.github/workflows/ci.yml`. Line numbers refer to the snapshot unless qualified. Quotes are excerpts; HTML entities are decoded.
- MET means observed for the stated scope; NOT MET means contrary evidence; NOT VERIFIABLE means insufficient independent evidence. Original date = first closure record or skills execution date, **not** an inferred review date. Review SHA = explicitly reviewed head, with scope noted; — = absent. A report commit, merge, test run or milestone head cannot supply a missing task review SHA.
- Checked commit IDs against `git log --oneline --all` and dated history, including pre-squash branches. Read the registry entries: all seven say “passing”. With Go 1.27.5, `go test -count=1 -p 2 ./internal/{skillindex,vendorpin,evalcorpus,ciworkflow} ./control-plane/cmd/{bootgate,ciguard,securityscan}` passed all seven packages. Named tests below passed in that run. `go run ./cmd/skillindex verify` and `go run ./cmd/vendorpin verify -all` both returned `ok`. `bash scripts/eval/bootgate_test.sh` reported 61/0 and `bash scripts/eval/vendor_test.sh` 30/0. Concurrent edits appeared in `control-plane/cmd/securityscan/{main.go,main_test.go}`; these are working-tree results, not a frozen CI replay.
- Review pack: `dual-verification` to check claims first-hand. No historical checkouts, mutation runs, remote settings, CI artifacts, full bootstrap or Rust runs. The shell resolved Cargo to `/opt/homebrew/bin/cargo`, outside the governed dispatcher. The local evidence cannot authenticate historical reviews or witnessed failures.

## TASK-0001 — repository skeleton

P:12 “Task 0001: complete (commits 750f24d..36a05b1, review clean). Eval 49/0.” P:32 “49 passed / 0 failed”. E:5–15 `eval/repo/bootstrap-clean-clone`.

| Criterion | Source | Claimed evidence | Independent evidence | Verdict | Gap | Original date | Review SHA |
|---|---|---|---|---|---|---|---|
| “Go workspace and Rust workspace build from a clean clone with one documented command each” | B:82–83 | R:221–226 “PASS: go build (documented)” / “PASS: cargo build (documented)” | README.md:248–249 has both; bootstrap.sh:49–61 runs workspace checks | NOT VERIFIABLE | No fresh clone build of both toolchains | 2026-12-12 | — |
| “go build ./... exits 0” / “cargo build exits 0 independently of Go” | B:86; brief:21–22 | R:224 “Rust workspace (independent of Go)” | Go tests compile selected packages; README uses explicit workspace globs and a separate `rust/` command | NOT VERIFIABLE | Root `./...` alone does not cover the three workspace modules; neither exact build replayed | 2026-12-12 | — |
| “no network beyond pinned toolchains” | B:83; E:8 | P:34 “eval does not sandbox network” | `go.work`, `rust-toolchain.toml` present; bootstrap has no network isolation | NOT VERIFIABLE | No independent offline bootstrap trace | 2026-12-12 | — |
| “develop is default branch” | B:82 | P:32 “49 passed / 0 failed” | `git symbolic-ref refs/remotes/origin/HEAD` → `refs/remotes/origin/develop` | MET | Local remote-tracking snapshot only | 2026-12-12 | — |
| “main accepts promotion merges only (branch rules documented + CI-enforced)” | B:82 | R:251 “PASS: fork spoof: develop->main from fork rejected” | `docs/BRANCHING.md`, CI:78–88 and ciguard `TestRun` reject feature and fork sources | NOT VERIFIABLE | No live main protection or bypass evidence | 2026-12-12 | — |
| “A non-Conventional commit subject is rejected by CI” / “fixture non-conventional subject is rejected” | B:82,86 | R:245 “PASS: rejected: 'WIP'” | CI:61–73; `TestRun` rejects `Update stuff` with 1; bootstrap.sh:101–124 checks invalid corpus | MET | Fixture and wiring only; manifest explicitly excludes `commit-subjects` at testdata/manifest.json:4 | 2026-12-12 | — |
| “two clean builds from the same commit on different runners produce identical artifact hashes” | B:86 | P:33 “'different runners') unmet” | CI:26–59 has matrix and comparison; `09d8e5d` documents a later PR #11 stub run | NOT VERIFIABLE | Neither original runner record available for independent hash/commit comparison | 2026-12-12 | — |
| “Repo README states build commands verbatim” | B:87 | R:232 “PASS: README has: go build ./kernel/... ./control-plane/... ./gateway/...” | README.md:248–249 gives both commands, now using `cd rust` | MET | Historical Rust invocation superseded | 2026-12-12 | — |

## TASK-0006 — CI and gates

P:17 “Task 0006: complete (commits cd600c2..86b7cd3, review APPROVE). Eval 64/0; bootgate_test.sh 42/0.” P:89 “`bootgate boot` is not wired into any job” describes closure, superseded by CI:95–110. E:73–92 `eval/ci/bootgate-fixtures`.

| Criterion | Source | Claimed evidence | Independent evidence | Verdict | Gap | Original date | Review SHA |
|---|---|---|---|---|---|---|---|
| “go-checks, rust-checks, security (gitleaks, checksum-verified install), vendor-integrity, docs-lint, shell-lint, policy-delta” | B:132 | P:17 “Seven new CI job families” | CI:145–238; ciworkflow tests and `TestInstallRejectsChecksumMismatch` pass | MET | `policy-delta` is a stub | 2026-12-12 | — |
| “each a required check on develop PRs” | B:132 | P:88 “OWNER ACTION: mark `ci-required` (only) required on develop” | CI:242–255 treats policy-delta as reported only; docs/deps/REQUIRED-CHECKS.md:3–5 says pending | NOT MET | Aggregate expressly excludes one family; live rules not inspected | 2026-12-12 | — |
| “first failure prints a named FAIL and exits 1” / “Missing policy blob → FAIL + exit 1” | B:132–133 | R:176 “first failure prints `FAIL: NAME: reason`, exit 1” | `TestBootMissingBlobIsNamedFailExit1`, `TestBootStopsAtFirstFailure`; bootgate eval | MET | File fixture, not policy evaluation | 2026-12-12 | — |
| “skipped check → SKIP token only” / “SKIP never satisfies a required-check fixture” | B:132–133,136 | R:178 “aggregate with SKIP or missing result blocks” | `TestBootSkipReportsSkipNeverPass`, `TestAggregateSkipNeverSatisfiesRequired`, `TestNeedsBlocks` | MET | Report-only job is outside required set | 2026-12-12 | — |
| “scanner error = block, never warn-and-continue” | B:132–133 | R:177 “scanner error of every kind blocks” | `TestScanErrorsBlock`, `TestScanTimeoutBlocks`; shell eval caught warn-and-continue mutant | MET | Tested error classes only | 2026-12-12 | — |
| “a PR with a deliberate Go vet failure fails go-checks and only go-checks” | B:136 | R:180 “also runs go vet, so both fail” | CI:21,152–153 and scripts/eval/bootstrap.sh:11,53 vet the same workspace modules | NOT MET | A shared vet failure reaches two jobs | 2026-12-12 | — |
| “shim exits non-zero and closed when the binary is missing — never falls back” | B:136 | R:179 “shim exits 2 when the binary is missing” | bootgate_test.sh:175–182,213; `shim-never-searches-path` caught PATH fallback | MET | Separate branch reopened .2; current wiring and fixture now present | 2026-12-12 | — |
| “Every CI job's failure is attributable to exactly one toolchain/family” | B:137 | P:92 “bootstrap-eval also runs go vet, vendor-integrity, docs-lint and the bootgate eval” | bootstrap.sh:49–82 combines Go, Rust and gate checks | NOT MET | Bootstrap spans families | 2026-12-12 | — |

## TASK-0007 — vendor pinning

P:16 “Task 0007: complete (commits e18e9d4..fa57b6b, review PASS/PASS, no Critical).” P:79 “vendor_test.sh 23/0”. E:95–106 `eval/vendor/broken-pin`.

| Criterion | Source | Claimed evidence | Independent evidence | Verdict | Gap | Original date | Review SHA |
|---|---|---|---|---|---|---|---|
| “PROVENANCE.md: upstream, pinned commit/version, license, exclusions” | B:142 | R:107 “PROVENANCE template” | docs/deps/VENDOR-PINNING.md:28; skills/aep/PROVENANCE.md:5–8; `TestProvenanceFieldsEnforcedByVerify` | MET | Field presence, not upstream licence verification | 2026-12-12 | — |
| “One sha256 manifest per tree” / “vendor-integrity CI job verifies byte-for-byte” | B:142 | P:79 “vendorpin verify -all ok” | `.github/vendor/skills__aep.sha256`, CI:206, real-tree verify and `TestVerifyAllRejectsUnregisteredProvenance` | MET | Registry covers one real tree; simultaneous removal of tree and manifest is a separate risk | 2026-12-12 | — |
| “A one-byte edit inside a pinned tree fails vendor-integrity; a clean tree passes” | B:142–143 | P:79 “a one-byte edit of skills/aep/SOURCES.md fails with a named content mismatch” | `TestCleanTreePasses`, `TestOneByteEditFailsWithContentMismatch`, vendor eval | MET | Mutation on fixture, not this checkout | 2026-12-12 | — |
| “changes happen only by wholesale re-vendoring” / “regenerating a manifest is a deliberate, reviewed action” | B:142,146 | R:139 “regeneration is the explicit `generate` command” | `TestRunGenerateIsDeliberateAndRefusedInCI`; documented procedure in PROVENANCE.md:3 | NOT VERIFIABLE | A matching regenerated digest cannot establish wholesale origin or review | 2026-12-12 | — |
| “first two pinned trees” / “both trees verify against their manifests” | B:146; brief:23 | P:16 “One real pinned tree (`skills/aep`, 263 entries) plus an eval fixture tree.” | `git ls-files .github/vendor` lists only skills__aep.sha256; second manifest is `eval/vendor/broken-pin/tree.sha256` | NOT MET | Fixture meets brief substitute, not two real pins (P:108) | 2026-12-12 | — |
| “verifier is read-only in CI” | B:146 | R:139 “verifier is read-only” | CI:206; `TestVerifyIsReadOnly`, `TestRunGenerateRefusedUnderGithubActions` | MET | — | 2026-12-12 | — |
| “lane writes its run record to the cron register; no auto-update” | B:146 | R:180 “no scheduling, no upstream comparison, no cron register” | Later `2cae36b`; `TestFreshnessRegisterRecordsRuns`, `TestFreshnessRegisterFailsClosed` | MET | On-demand stub only; docs/deps/VENDOR-PINNING.md:42–47 confirms no scheduled run | 2026-12-12 | — |
| “Dependabot config scopes vendored trees out by omission” | B:147 | R:146 “no config exists” | No tracked Dependabot config; vendor eval checks absence | MET | Vacuous until configured | 2026-12-12 | — |

## TASK-0008 — eval registry

P:15 “Task 0008: complete (commits f015b9a..3fd1e14, review APPROVE). Eval 57/0.” P:72 “80/80 entries match the breakdown”; P:119 “117 entries: 9 `passing`, 108 `planned`” after T9. E:109–120 `eval/registry/index-consistency`.

| Criterion | Source | Claimed evidence | Independent evidence | Verdict | Gap | Original date | Review SHA |
|---|---|---|---|---|---|---|---|
| “lists every eval fixture named in this plan with: task id, path, what it asserts, status” | B:152 | R:73 “80 entries” | `TestEvalIndexPreRegistration`, `TestEvalIndexAssertsAndRunnersMatchBreakdown`, `TestEvalIndex` | MET | Current names and fields, not original timing | 2026-12-12 | — |
| “loader rejects an entry with an unknown status” | B:156 | P:15 “untested unknown-status check” | `TestEvalIndexLoaderRejects`; internal/evalcorpus/evalindex.go:241 | MET | Added coverage after initial review | 2026-12-12 | — |
| “CI fails when an index entry marked 'implemented' has no file” / “a removed fixture file fails the check” | B:152–153 | R:18 “consistent, remove file, check fails” | `TestEvalIndexDanglingImplementedFails`, `TestEvalIndexRemovedFixtureFileFailsCheck`; CI:21 → bootstrap.sh:61–69 | MET | Presence alone cannot establish behavior | 2026-12-12 | — |
| “a corpus fixture has no index entry” / “Index ↔ filesystem ↔ manifest agree” | B:152–153 | R:108 “TASK-0002's entry carries all 14 ids” | E:28–43 references testdata/manifest.json fixtures; `TestManifestIntegrity`, `TestEvalIndexManifestFixtureWithoutEntryFails`, `TestEvalIndexUnknownFixtureIDFails`, `TestEvalIndexEvalDirWithoutEntryFails` | MET | ID coverage, not semantic parser coverage | 2026-12-12 | — |
| “every eval named in §§2–3 of this plan appears as 'planned'” | B:152,156; brief:23 | P:15 “76 planned, 4 passing: TASK-0001/0002/0003/0008” | First index `166acfb` has exactly those four already passing; later `6377762` adds A3 directly as passing | NOT MET | Brief excepts existing passes; literal pre-registration did not occur for all | 2026-12-12 | — |
| “planned→passing only in the PR whose task implements it (review-enforced, CI checks the diff touches both)” | B:156 | P:75 “the promotion rule is review-only” | internal/evalcorpus/evalindex.go:10–15,63; `TestEvalIndexPromotionRule` tests transitions; CI has no base/head index diff gate | NOT MET | Runner matching cannot enforce same-PR changes | 2026-12-12 | — |
| “Registry is the single list a reviewer consults to verify eval-first compliance” | B:157 | P:119 “It does not show that the test passes.” | E contains current statuses; dates and RED evidence require history and reports | NOT VERIFIABLE | No reviewer consultation record; one snapshot cannot establish order | 2026-12-12 | — |

## TASK-0112 — skillindex

P:61 “`verify` did not compare routing flags with manifest flags”; `06d6771` P:18 “build and verify, deterministic, stdlib only.” E:970–979 `eval/skills/skillindex-verify`. Review SHA below covers only the later symlink fix (R:510).

| Criterion | Source | Claimed evidence | Independent evidence | Verdict | Gap | Original date | Review SHA |
|---|---|---|---|---|---|---|---|
| “RED tests first” | A3:83 | R:32 “Build failed: not implemented” | `b61c2f0` contains tests and `stub.go` returning “not implemented” before `84a3f96` | MET | Test order confirmed; no independent witness of first execution | 2026-12-12 | — |
| “build and verify, deterministic, stdlib only” | A3:83; E:973 | R:191 “PASS: TestBuildDeterministic” | `go list -deps` shows only cmd/internal skillindex outside stdlib; `TestBuildDeterministic`, `TestVerifyFailures` repeat and sort checks at skillindex_test.go:739–744 | MET | Fixture builds | 2026-12-12 | — |
| “hash drift, missing manifest entry” | A3:83 | R:175 “hash-drift cases fail” | `TestVerifyFailures` cases at internal/skillindex/skillindex_test.go:585–608 | MET | — | 2026-12-12 | — |
| “withheld file present” / “non-markdown file” | A3:83; brief:26–27 | R:198 “PASS: TestVerifyFailures” | `TestVerifyFailures` disallowed extension and W-tier cases :611–631; `TestVerifyRejectsSymlinkedDirectories` | MET | Per brief's content allowlist; attribution text is allowed | 2026-12-12 | f387ec1 (symlinks) |
| “over-budget index/master” | A3:83 | R:177 “verify index size check disabled: 2 fail” | `TestVerifyFailures` :641–645,679–684 covers index size and both master limits | MET | Token count estimated | 2026-12-12 | — |
| “copyleft licence” | A3:83 | R:180 “licence check disabled: 4 fail” | `TestVerifyFailures` :632–634 rejects GPL-3.0; `TestVerifyFlags` passes | MET | Declared licence only | 2026-12-12 | — |

## TASK-0113 — vendored library

`06d6771` P:19 “Vendor the AEP library at the pin d7ee79f2”; E:982–990 `eval/skills/vendor-rebuild-deterministic`. R:15 identifies re-review 2, before later changes.

| Criterion | Source | Claimed evidence | Independent evidence | Verdict | Gap | Original date | Review SHA |
|---|---|---|---|---|---|---|---|
| “Vendor the library at the pin” | A3:84 | R:9 “every vendored file byte-identical to the source” | skills/aep/PROVENANCE.md:6 records `d7ee79f2b696fb1880ecf71e8887e7c3479734ff`; local vendorpin passes | NOT VERIFIABLE | No independent upstream checkout comparison | 2026-12-12 | 6da95c3 |
| “generate manifest, indexes, SOURCES” / “`verify` passes” | A3:84 | R:5 “generated `lib/`, `MANIFEST.json`, `index/`, `SOURCES.md`” | `01c2912`, `6da95c3`; real-tree `skillindex verify` and `TestVerifyClean` pass | MET | Local consistency only | 2026-12-12 | 6da95c3 |
| “rebuild is byte-identical” | A3:84; E:985 | R:9 “rebuild reproduces the committed tree exactly” | internal/skillindex/skillindex_test.go:95–97,400–419,571–576 uses `makeSource(t)` and temporary directories, not the AEP checkout | NOT VERIFIABLE | Same/different-directory fixture rebuilds pass; no real-pin rebuild compared | 2026-12-12 | 6da95c3 |

## TASK-0114 — master and routing

`06d6771` P:20 “Master skill `autonomous-secure-SDLC` and the AGENTS.md invocation rule.” E:993–1001 `eval/skills/master-skill-budget`.

| Criterion | Source | Claimed evidence | Independent evidence | Verdict | Gap | Original date | Review SHA |
|---|---|---|---|---|---|---|---|
| “Master skill `autonomous-secure-SDLC` and the `AGENTS.md` invocation rule” | A3:85 | R:5 “one rule in AGENTS.md section 7” | `.claude/skills/autonomous-secure-SDLC/SKILL.md` and AGENTS.md §7 both require first invocation | MET | No automatic invocation claim | 2026-12-12 | — |
| “Budget checks in `verify`” | A3:85; E:996 | R:7 “master <= 500 lines and <= 5,000 est. tokens” | Real-tree verify, `TestVerifyFailures` :679–705 and `TestVerifyMasterHardening` cover bounds, metadata and gated names | MET | Tests do not exercise live selection | 2026-12-12 | — |
| “independent review of routing rules against §4” | A3:63–72,85 | R:9 “Independent review findings addressed” | Master §§0–5 cover role, tier, limits, paths and owner gates; `4beecf7` changes routing; REVIEWS.md:12–14 is a transcription | NOT VERIFIABLE | No independent §4 review artifact tied to the final master; registry explicitly excludes review | 2026-12-12 | — |

## Chronology

All original sequences below are dated **2026-12-12** by commit author date. Arrows show recorded order, not witnessed execution. `REVIEWS.md:3` says “The full hand-backs are not preserved verbatim.” `d2cfee6` and `752d76e` record summaries. P:102 gives the **milestone** range `f9cf134..40167a8`; it is not seven task reviews. Separate review dates, reviewer identity evidence and full PR descriptions linking fixtures are missing across the set.

- **TASK-0001** — P:32,34; R:26; REVIEWS:7. Brief `750f24d` was the reported failing clone base; uncommitted driver then RED `853aa97` → `6110c78` → `3d14821`; fix `908a0a0` → `84ca48a` → `36a05b1`; closure `53ecd64`, squash `67e02d8`. Unit tests co-written in GREEN. Reviews summarized from notes only. First registry entry came later in `166acfb`, directly passing. PR #11 record `09d8e5d` on 2026-12-13 lacks raw runner records here.
- **TASK-0006** — P:86,94–98; REVIEWS:18–22. Vendor `cd600c2` → `269cbf4`; gate `7b2d92a` → `eede0a1`, `56f2b8a`, `0a8d3c6` (registration) → `772ee78`. R:96,158: initial RED stopped at build. Fix `057caf7` → `572647d`, `36c0435`, `f4daca4` → `86b7cd3`; closure `40167a8`. Reported PR #9 run `fe0c8aa` predates `6174a43` → `9b3ff70` → `b4ed6a2` and `0ce1475` → `3dda9a3` → `53df25d`. Four reviews reported, no respective heads. P:17 run count omits later rounds. PR #11 `a558440` added boot wiring on 2026-12-13.
- **TASK-0007** — P:79–83; REVIEWS:17. `e18e9d4` → `a8b8924` (including promotion) → `fa57b6b`; closure `4c26935`. Compile RED recorded; temporary accept-all stub absent. No task review SHA. Later register `4676995` → `2cae36b`; no actual scheduled run record checked.
- **TASK-0008** — P:72–76,111,119; REVIEWS:15–16. `f015b9a` → `166acfb`, `fb53363` → `5708eb2`; fix `7331a5b` → `30e4a5d` → `3fd1e14`; closure `5f55f6d`. Stub uncommitted; P:76 “the symlinked-index fix landed without its own RED commit”. Neither review head recorded. `34e4759` merged 0006–0008 together; its first parent had no registry. T9 registration `6377762` dated 2026-12-12 reached this history via PR #11 on 2026-12-13.
- **TASK-0112** — R:214–218,510; REVIEWS:12–14. Brief `11812b0`; `b61c2f0` → `84a3f96`, `fb2b56c` → `9fe3fd4`; `f3f92a7` → `8dd0712`; `41b10ca` → `0bf8308`; `da6552b` → `f387ec1`, re-review recorded `a262d57`. No separate initial tool review head.
- **TASK-0113** — R:3–15. `01c2912` → report `790a446` → rebuild/re-review head `6da95c3` → `f51b2a8`. No task-specific brief, separate pre-vendoring failed eval, or final rebuild transcript. `6da95c3` is an ASP revision, not the source pin.
- **TASK-0114** — R:5–11; P:61,73. Master `a74a342` predates tool tests `b61c2f0`; updates `cf02b89`, `4beecf7`, report `790a446`. No separate brief, pre-master RED or routing review SHA. P:73 later records first task use.

All three A3 tasks landed together in `61ea25a` (#8); their derived eval IDs first appear already passing in `6377762`, outside #8. `projectsync/report.md:170,194–203` records missing titles and rows at projection time, not failed evals. On 2026-12-13 `f6bea1a` and `06d6771` record the separate status work described above.

For B:44–49, the same-PR transition is **NOT MET** for 0001, 0008 and 0112–0114; for 0006/0007 it is visible between commits inside #9, not as a base-to-head status change. Historical witnessed RED, full suites, independent approval, implementation minimality and PR fixture links remain **NOT VERIFIABLE** from the available records. P:35,81,88–92 and the skills findings at P:61–62 preserve handoffs; no claim of exhaustive transfer.

## Proposed status changes

Owner proposals only, relative to `d8b734c`. No status or board changes applied.

- **TASK-0001:** complete → in progress pending the two runner records and enforcement evidence. One matching stub pair would address .4 only.
- **TASK-0006:** complete → in progress for required coverage and overlapping vet (.1). The .2 shim criterion passes now; update the separate reopening rationale.
- **TASK-0007:** complete → in progress for the second real pin (.1). Credit .3 as an on-demand stub; scheduling remains absent.
- **TASK-0008:** complete → in progress for .3. Record the .2 bootstrap exception explicitly; later registration closes the inventory gap, not historical order.
- **TASK-0112:** retain the separate branch's complete assessment for A3:83; record late registration as a process exception requiring owner disposition.
- **TASK-0113:** propose in progress pending a real-pin rebuild comparison. Keep the passing synthetic eval result.
- **TASK-0114:** propose in progress pending independent routing review evidence against §4. Keep the passing budget eval result.

## Panel follow-ups

See [Panel follow-ups](panel-followups.md) for the R0 midpoint denominator (J13, [A4-R2](../plans/2026-12-12-plan-amendment-a4.md), lines 41–56), the seven tasks’ recorded review heads and chronology gaps (J14), and the later TASK-0113 and TASK-0114 briefs merged in `3f6c75c`.

## Dispositions recorded 2026-12-16 (Amendment A5-R6)

Owner adopted the dispositions in `docs/plans/2026-12-16-plan-amendment-a5.md`: TASK-0112 remains **complete** on its A3:83 technical criteria with an explicit dated process exception for late/direct registration (work `61ea25a`; eval registered directly passing in `6377762`; no pre-registered planned state); its scoped symlink-fix review SHA `f387ec1` is not a whole-tool approval. TASK-0113 is reopened to **in progress** pending an independent real-pin rebuild comparison against upstream pin `d7ee79f2b696fb1880ecf71e8887e7c3479734ff` (`6da95c3` is an ASP revision, not the pin). TASK-0114 is reopened to **in progress** pending a named, dated independent routing review against A3 §4 at the final SHA. Prior completion history and the proposals above are retained unchanged.
