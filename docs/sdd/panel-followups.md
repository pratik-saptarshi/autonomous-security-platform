# Panel follow-ups: R0 budget and review evidence

## J13 · R0 midpoint checkpoint

Use **41 core tasks and 164 agent-runs**. Measure midpoint progress against 41; track TASK-0106–0114 separately. The 30 breakdown cards supply only the first 30 of 41 (ten v2 tasks plus TASK-0081). See [Amendment A4](../plans/2026-12-12-plan-amendment-a4.md) §2, A4-R2, lines 41–56 and 63–67, and [the ledger](progress.md) lines 20 and 43.

At `dac7965`, two checkpoints print the full obsolete budget. A third location repeats only the run cap. The excerpts below are verbatim; A4-R2 names B7 and explicitly supersedes both price blocks.

| Location | Printed text | Correction for the reader | Later action |
|---|---|---|---|
| `docs/plans/2026-12-08-execution-plan-v2.html:335` | `R0's 30 tasks ≤ 120 agent-runs` | Apply A4-R2: use 41 tasks for the midpoint and 164 runs for consumption. | Agent: link A4-R2 from the working checkpoint. |
| `docs/plans/2026-12-08-execution-breakdown.html:55` | `R0's 30 tasks ≤ 120 agent-runs` | Apply A4-R2: budget 41 core tasks × 4 runs, including the v2 additions. | Agent: link A4-R2 from the working checkpoint. |
| `docs/plans/2026-12-08-plan-amendments.html:115` | `≤ 4 agent-runs per task (≤ 120 for R0)` | Read B7 under A4-R2: keep ≤ 4 per task; use ≤ 164 for core R0. | Historical summary: cite the ruling; no separate checkpoint to change. |

No new owner decision is needed to apply A4-R2. For all three locations, leave the adopted text intact. A change to the ruled budget would require an owner decision and a new amendment (`docs/plans/2026-12-12-plan-amendment-a4.md:3–7,281–282`; `AGENTS.md` §8). The quotations in A4:44,65 and `docs/sdd/progress.md:20` explicitly identify the old figures as superseded.

## J14 · What the record establishes

Snapshot: `dac7965`. Paths below are relative to `docs/sdd/`; P = `progress.md`, V = `REVIEWS.md`, R = the row's `TASK-…/report.md`. Arrows give commit order, not proof that someone observed a failure. V:3 and P:106 describe controller summaries (`d2cfee6`, `752d76e`). The milestone head `40167a8` (P:102) cannot establish which task revisions reviewers saw.

| Task and sources | RED → GREEN or first delivery | Fixes (RED → change where recorded) | Reviewed SHA and scope | Gap and smallest remedy |
|---|---|---|---|---|
| TASK-0001 · P:32–34; R:26,208; V:7 | `853aa97` → `6110c78`; failing clone base `750f24d` | `908a0a0` → `84ca48a` | Initial and scoped heads: not recorded. | Only ledger notes survive. Keep the GREEN-written unit tests distinct from the bootstrap RED; obtain a dated review of the final promotion guard. |
| TASK-0006 · P:86,95–98; V:18–22 | Vendor `cd600c2` → `269cbf4`; gates `7b2d92a` → `eede0a1`, `56f2b8a`, `0a8d3c6` | 1: `057caf7` → `572647d`, `36c0435`, `f4daca4`; 2: `6174a43` → `9b3ff70`; 3: `0ce1475` → `3dda9a3`; later shellcheck edit `5fdc35f` | Four heads: not recorded. `fe0c8aa` was a CI run before rounds 2–3. | Link the final gate review to its exact revision, including later edits; retain the overrun in P:98. |
| TASK-0007 · P:79–83; R:124; V:17 | `e18e9d4` → `a8b8924` | No task fix round (P:80); vendor carry addressed under TASK-0006. | PASS / PASS; head not recorded. | Record the reviewed vendor revision and scope of the carry; `a8b8924` identifies a test run. |
| TASK-0008 · P:72–76,111; V:15–16 | `f015b9a` → `166acfb`, `fb53363` | `7331a5b` → `30e4a5d` | Both heads: not recorded. | Record the final registry review. Preserve the missing separate symlinked-index RED as an exception (P:76). |
| TASK-0112 · R:214–218,510; V:12–14 | `b61c2f0` → `84a3f96`, `fb2b56c` | `f3f92a7` → `8dd0712`; `41b10ca` → `0bf8308`; `da6552b` → `f387ec1` | `f387ec1` for the symlink fix only (`a262d57`); initial and final whole-tool heads: not recorded. | Retain the scoped approval; record an independent review of the final tool including later changes (`ed0840e`). |
| TASK-0113 · R:5–15; V:12–13 | Separate RED: not recorded. Vendoring `01c2912` | `924d38b`, rebuild `6da95c3`, corrections `f51b2a8` | Re-review `6da95c3` before corrections; final head not recorded. | Attach a fresh pinned-source rebuild comparison and review the corrected tree at a named SHA. |
| TASK-0114 · R:5–11; P:61,73 | Separate RED: not recorded. Master `a74a342` preceded tool tests `b61c2f0`. | `cf02b89`, `4beecf7`, `f51b2a8` | Routing review head: not recorded. | Review the final routing rules against A3 §4 and record the SHA; the budget eval excludes routing review (`6377762`). |

For each missing review, attach the original dated verdict with scope and SHA if recoverable. Otherwise label a fresh review with its actual date, reviewer, scope, verdict and SHA. Neither route reconstructs an unwitnessed RED (`criterion-ledger.md:106–118`).

**Registration.** `166acfb` introduced TASK-0001 (already delivered in `67e02d8`) and TASK-0008 as `passing`. TASK-0007 and TASK-0006 went from `planned` to `passing` in `a8b8924` and `0a8d3c6` within #9 (`34e4759`). TASK-0112–0114 landed in `61ea25a`; T9 added all three already `passing` in `6377762` (P:74,118–119). Record late or direct registration for owner disposition; current entries cannot establish eval-first order.

**Briefs.** The #8 tree (`61ea25a`) and this branch at `dac7965` contain all three skills reports but only TASK-0112's brief (`11812b0`). TASK-0113 and TASK-0114 received retrospective briefs in `06d6771`, merged on `origin/develop` in `3f6c75c` (#13). Link those later briefs with their dates rather than recreating them as pre-work instructions.

**Separate T8 breach.** T8 securityscan is distinct from TASK-0008. Round 2's `2294b41` included the checker in the purported RED, so the mutations were not observed failing. P:121–122 records a reproduced tests-only RED in round 3 (`646d5a4` → `564e88c`) and two mutation-only checks (`a32d3f9`). Retain the breach alongside the later evidence; the latter cannot repair round 2's order.

## J06 · Eval status promotion audit (SUB-0008.3)

Spec excerpt (`docs/plans/2026-12-08-execution-breakdown.html`, SUB-0008.3): "Status promotion rule — done when: an entry may move planned→passing only in the PR whose task implements it (review-enforced, CI checks the diff touches both)".

Contract:

- `internal/evalcorpus.CheckPromotion(base, head, changed)` audits the registry at the PR merge base against the head registry. A forward transition, or a new entry at `implemented` or `passing`, requires `eval/index.json` and at least one of the entry's listed `files` in the PR's changed paths. A promotion-only diff, or a promotion with no listed files, fails. A backwards status fails as a correction, never a promotion. A new `planned` registration makes no promotion claim and is allowed. A nil index fails closed. Entries removed in head are not audited.
- `cmd/evalpromote audit [-root DIR] BASE HEAD` computes `git merge-base BASE HEAD`, the changed paths (`git diff --name-only <merge-base> HEAD`), and reads `eval/index.json` at both `<merge-base>` and `HEAD` with `git show`, so the check uses the PR's own diff rather than the base branch tip. Exit 0 prints `evalpromote: ok`; exit 1 prints each promotion violation; exit 2 is a usage, git or index-parse error (fail closed).
- CI job `eval-promotion` is `pull_request` only (it needs the PR base and head). It checks out with `fetch-depth: 0`, builds `cmd/evalpromote` with the pinned Go 1.27.5, and runs `bin/evalpromote audit "$BASE_SHA" "$HEAD_SHA"` with the `github.event.pull_request.base.sha` and `head.sha` values. It is listed in `ci-required`'s `needs` and `-required` lists. `internal/ciworkflow` pins the job (existence, PR-only condition, shallow-checkout refusal, build and audit lines, env names, no mixed toolchains) and covers it in mutation tests.

Honest limits: the `internal/ciworkflow` check proves the text shape of `ci.yml`, not what GitHub executes. The audit proves the PR diff touches the registry and a listed file, not that the task implements the eval or that the eval passes. The job first runs on GitHub when PR #17 is pushed; `ci-required` is still not marked required on `develop` (owner action).
