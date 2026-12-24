# Failed-campaign fuzz artifact probe (2026-12-21)

Purpose: satisfy owner ruling 4.3 — "Check existing fuzz artifacts first; if none, exercise the
failed-campaign upload on a throwaway probe PR closed unmerged."

Status: **pass, closed unmerged.** The `fuzz-crashers` upload in `.github/workflows/ci.yml`
(bootstrap-eval job) had never produced an artifact. It does now, on a deliberately failed
campaign.

## 1. The check that ran first

Read-only, before any mutation:

```
gh api repos/pratik-saptarshi/autonomous-security-platform/actions/artifacts?per_page=100
  → total_count 100; distinct names: kernel-sha-ubuntu-latest, kernel-sha-macos-latest
gh api .../actions/artifacts?name=fuzz-crashers
  → total_count 0
```

No failed-campaign reproducer had ever been exported, so the ruling's "if none" branch applied.
This also means PR #27's fuzz-upload obligation could not have been met by that probe's head.

## 2. Probe design and why the first attempt was wrong

The upload step runs after `scripts/eval/record-verdict.sh` and before
`scripts/eval/apply-verdict.sh`, with `if-no-files-found: ignore`, reading
`$RUNNER_TEMP/asp-fuzz-crashers` (the driver's default retention path when `RUNNER_TEMP` is set).

Attempt 1 panicked on any non-empty input, i.e. on the seed corpus. The campaign failed in
0.6 s, `go test` wrote no reproducer, and the driver retained nothing — the upload would have had
`if-no-files-found: ignore` fire and produced no artifact. **A seed-phase failure is not the
exercise.** Discarded.

Attempt 2 panics only when the first fuzz byte is `0xff`, so the failure is discovered by the
fuzzer and Go writes the reproducer to `testdata/fuzz/FuzzManifestParse/` in the disposable clone,
which `RetainCrashers` then copies to the retention path.

Local dry run (pinned Go 1.27.5, `ASP_FUZZ_RETAIN` outside the repo):

```
fuzzbudget: FuzzManifestParse: positive run: panic: ...
FAIL
fuzzbudget: crasher: internal/fuzztargets/testdata/fuzz/FuzzManifestParse/e3443030b91d09bb: crasher has no manifest entry (sha256 e3443030b91d09bbdd7fbe67dbbbc3093401b277aa711c82dd97ee80606f56ab)
fuzzbudget: retained /Users/neo/Git-SCM/asp-fuzz-probe-retained/FuzzManifestParse-e3443030b91d09bb…
exit 1
```

## 3. The probe on CI

- Branch `probe/fuzz-artifact-exercise` from `develop` (`e6c8f14`), head `e2da983`; worktree
  `~/Git-SCM/asp-fuzz-probe`; the branch was deleted locally and on the remote after closure.
- PR #29, draft, base `develop`, **closed unmerged** (`mergedAt: null`).
- Run `51269634255`, job `bootstrap-eval` (id `158371070871`): **fail** after 2m21s.
- Artifacts on that run: 2 — `kernel-sha-ubuntu-latest` (264 B) and **`fuzz-crashers` (311 B)**.
- Artifact content, downloaded and inspected:

```
go test fuzz v1
[]byte("\xff")
```

- sha256 of the artifact file: `e3443030b91d09bbdd7fbe67dbbbc3093401b277aa711c82dd97ee80606f56ab`
  — byte-identical to the locally retained reproducer.

The job log itself was not retrievable at capture time because the run's `reproducible-build
(macos-latest)` leg was still queued. The artifact and the job conclusion carry the claim; the
log tail is not needed to establish that the upload ran.

## 4. What this proves, and what it does not

Proves: a failed fuzz campaign retains its reproducer and the GitHub artifact upload publishes it
from the failing run — the round-3 verdict-ordering fix in TASK-0005 works on CI, not only in a
local clone.

Does not prove: anything about `develop`→`main` promotion, F17 or F21. Those still need the fresh
green promotion probe after the F21 fix. This probe is a develop-targeting engineering probe and
carries no promotion, gate or independence credit.

Housekeeping: the CI run is not an agent run and is not charged to the reported-spend ledger.

## 5. Where the supersession lives

The plan's requirement to exercise the upload "on the actual PR head identified by owner ruling"
is **not** rewritten in place — `AGENTS.md` §8 forbids that, and an earlier draft of this record
did it and was rejected at review (PR #30, P1). The plan file is byte-identical to `develop`; the
supersession is recorded as proposed amendment
[`2026-12-21-plan-amendment-a6.md`](../../plans/2026-12-21-plan-amendment-a6.md), which quotes the
original requirement lines and this evidence. Amendment A6 is not adopted until the owner says so.
