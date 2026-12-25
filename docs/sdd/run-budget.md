# R0 core task budget reconciliation (A5-R5, 2026-12-16; panel revision 2026-12-16)

Status: **advisory ledger record; owner confirmation pending for unknown charges.** This
file reconstructs the 41-task R0 denominator ruled in A4-R2 and reaffirmed in Amendment
A5-R5. It does not replace the SDD ledger (`docs/sdd/progress.md`) and does not assert
the midpoint verdict.

## Denominator

A4-R2 sets the R0 core denominator at **41 tasks and 164 agent-runs** (41 × 4). The
41 IDs are `TASK-0001`–`TASK-0030`, plus `TASK-0079`, `TASK-0080`, `TASK-0081`,
`TASK-0084`, `TASK-0085`, `TASK-0086`, `TASK-0091`, `TASK-0093`, `TASK-0094`,
`TASK-0096` and `TASK-0097`. `TASK-0103` is excluded; `TASK-0106`–`TASK-0114` are
build-lane work tracked separately.

## Reconciled inventory (as of 2026-12-16)

Recorded charges below are **reported** charges from the SDD ledger; they are not fully
authenticated run receipts. Missing rows mean unknown, not zero.

| Task | Status | Reported runs | Source / uncertainty |
|---|---|---|---|
| TASK-0001 | complete (2026-12-16, D6) | 4 (implementer, reviewer, fix round 1, scoped re-review) — reported | docs/sdd/progress.md row, D6 addendum in `docs/sdd/TASK-0001/report.md`, `docs/sdd/REVIEWS.md`; runs 4/4 (within cap) |
| TASK-0002 | complete | 4 — reported | docs/sdd/progress.md row and closure notes; docs/sdd/REVIEWS.md |
| TASK-0003 | complete | 6 (3 implementer rounds + 3 independent reviews; overrun accepted retrospectively) — reported | docs/sdd/progress.md row and closure notes; docs/sdd/REVIEWS.md |
| TASK-0004 | complete (merged #21) | 12 reported (6 implementer turns + 6 independent reviews; overrun vs ≤4 cap accepted as recorded exception by D2, 2026-12-16) | `docs/sdd/progress.md` TASK-0004 row; `docs/sdd/REVIEWS.md`; merged develop |
| TASK-0005 | complete (merged #22 as `bde310e`) | 12 reported (6 implementer turns + 6 independent reviews; overrun vs ≤4 cap accepted as recorded exception by D2, 2026-12-16) | `docs/sdd/progress.md` TASK-0005 row; `docs/sdd/REVIEWS.md`; `docs/sdd/TASK-0005/report.md`; merged develop |
| TASK-0006 | complete (2026-12-16, D7) | 7 reported later (3 implementer rounds + 4 independent reviews); early row implied 4 and is not added again; 7-vs-8 counting question unresolved; owner overrun disposition not separately ruled; no new run at closure | docs/sdd/progress.md row, D7 addendum in `docs/sdd/TASK-0006/report.md`; docs/sdd/REVIEWS.md |
| TASK-0007 | in progress | 2 (1 implementer + 1 independent review) — reported | docs/sdd/progress.md row and closure notes; docs/sdd/REVIEWS.md |
| TASK-0008 | in progress | 4 (2 implementer runs + 2 independent reviews) — reported | docs/sdd/progress.md row and closure notes; docs/sdd/REVIEWS.md |
| TASK-0009 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0010 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0011 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0012 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0013 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0014 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0015 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0016 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0017 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0018 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0019 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0020 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0021 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0022 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0023 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0024 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0025 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0026 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0027 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0028 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0029 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0030 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0079 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0080 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0081 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0084 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0085 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0086 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0091 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0093 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0094 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0096 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |
| TASK-0097 | not started | unknown / not recorded | not recorded as started in docs/sdd/progress.md |

## Totals and remaining capacity

- **2026-12-21 update:** the 51 figure below is historical; the dated reconciliation section at the end records 64 provisional reported. The 51 arithmetic remains as originally recorded.
- Reported charges on six original tasks: `TASK-0001` 4 + `TASK-0002` 4 + `TASK-0003` 6 +
  `TASK-0006` 7 + `TASK-0007` 2 + `TASK-0008` 4 = **27 reported**.
- **Develop baseline (post-#21 and merged #22, `bde310e`):** add `TASK-0004` 12 and
  `TASK-0005` 12 = **51 reported**; remaining against the 164 ceiling: **at most 113**
  before unknown charges, conditional on those reports. This is an exposure count, not a
  guaranteed minimum; both recent tasks blew the ≤4-run cap by 3× and await dated owner
  disposition.
- Unattributed: follow-up panel/CI work, briefs, review/reconciliation work and other
  execution after the original task records are not fully instrumented. They are
  unknown charges, not zero. A passing eval, mutation count, commit or summary does not
  establish a run or evidenced completion.
- TASK-0007 and `TASK-0008` remain `in progress` per the 2026-12-13 owner ruling;
  `TASK-0001`, `TASK-0002`, `TASK-0003`, `TASK-0004`, `TASK-0005` and `TASK-0006` are
  complete (TASK-0004 merged #21, TASK-0005 merged #22, TASK-0001 and TASK-0006 closed
  under D6/D7 on 2026-12-16). All other core tasks are not started. TASK-0004/0005 and
  CAP-10 M0 scheduling is recorded in A5-R1/R2.

## Run-cap and midpoint controls (2026-12-16 panel fixes)

- The ≤4 agent-runs/task cap is a stop/escalate budget, not a target. **No fifth run of a
  task may be dispatched without a dated owner ruling recorded before dispatch.** Every
  overrun is reported with the actual count and disposition; prior overruns do not
  authorize later ones. TASK-0004/0005 overruns were accepted as a recorded exception by
  owner D2 on 2026-12-16; the tripwire remains in force for all future runs.
- Before Stage 0 implementation resumes, the owner reconciles TASK-0004/0005 overruns and
  confirms or replaces the midpoint calendar/cutoff. D2 (2026-12-16) accepted the overruns
  and confirmed the Monday–Friday, no-holiday calendar with 2026-12-14 as day 1: day 7 is
  2026-12-22 and day 8 is 2026-12-23. By day 6 (2026-12-21) the owner pre-records one of:
  (A) re-scope R0 to a vertical slice, (B) extend the time-box with a new denominator, or
  (C) continue with a recorded override.
- Perform the midpoint check on time; credit only evidenced GREEN-with-receipts as
  defined in `docs/sdd/evidence-and-gates.md`; never treat unknown spend as clearance. The
  owner re-scopes if **fewer than 21 of 41** core tasks have evidenced completion records,
  or if **124 or more core agent-runs** (75% of 164) are consumed with CAP-0 incomplete
  (exactly 123 is 75%). Unknown spend cannot clear the midpoint.

## Midpoint checkpoint rules

The R0 time-box is 15 working days from the 2026-12-12 entry; the ledger's old "day ~7"
note is not an exact civil date. The owner must confirm the working calendar, day-one
convention, and any authorized pause or extension. Under a Monday–Friday, no-holiday
assumption with 2026-12-14 as day 1, day 7 is 2026-12-22 and day 8 is 2026-12-23.

Perform the midpoint check on time; credit only evidenced GREEN-with-receipts; never
treat unknown spend as clearance. The owner re-scopes if **fewer than 21 of 41** core
tasks have evidenced GREEN-with-receipts, or if **124 or more core agent-runs** (75% of
164) are consumed with CAP-0 incomplete (exactly 123 is 75%).

The printed 30/120 checkpoints in execution plan v2:335, the breakdown:55 and the
amendments summary:115 remain historical text; active records cite A4-R2/A5-R5 rather
than editing adopted plans in place.


## 2026-12-21 reconciliation (reported; owner-confirmed baseline)

- Owner confirmed **53 reported** (51 develop baseline + 1 for TASK-0006 changing 7→8 + 1 for the TASK-0008 census).
- TASK-0003's 6-run count is accepted retrospectively; TASK-0006's 8-run count/overrun is accepted as a dated exception (CI/gate fix rounds only; no further runs).
- Runs since the 53 confirmation: 11. Consultations and reviews before the records cluster: 7 (3 consultations — batch 1 plus Sonnet 5.5 and GPT-6.1 Terra; 1 plan review — GPT-6.3 Astra; 1 correction re-review — Gemini 4 Neon; 1 final re-review — Mistral Large 4; 1 outgoing-text gate validation — GPT-6.2 Sol) → **60 provisional**. The records-cluster review pass adds 4: `codex/gpt-6-luna` cluster review (1), a same-thread follow-up that returned no verdict and is charged as void (1), the fresh `antigravity/gemini-helium` re-review executed as `gemini-helium-high` (1), and the `acpRegistry_mistal_vibe`/`mistral-5-0-flash` confirmation review (1) → **64 provisional**. Counts match `progress.md` entry for entry; the consultation line there splits batch 1 from the two later consultations where this line groups them. These charge to the directly blocking remediation/planning reserve and need owner ratification beyond the single authorized consultation batch.
- Remaining against the 164 ceiling: at most 100 (`164 − 64`), conditional on every report and before unknown charges. This is an exposure count, not a guarantee.
- 124-run trigger: not tripped at 64 reported; unknown spend cannot clear it. The 41-task midpoint trigger remains formally in force until Option A (12 tasks / threshold 6) is recorded in an amendment; the owner confirmed 12/6 on 2026-12-21.

## 2026-12-21 ruling batch 4 — ratification and allowances

- **Ratified (spend only, no gate credit):** the already-authorized batch-1 consultation plus the five extra runs beyond it, charged to the Option A clarification reserve. The arithmetic reconciles exactly as ruling 4.1 states it: `53 + 1` (batch 1, which took spend to 54) `+ 5` (Sonnet 5.5, GPT-6.1 Terra, GPT-6.3 Astra plan review, Gemini 4 Neon correction re-review, Mistral Large 4 final re-review) `= 59`. Ratified spend is not gate credit: none of these runs counts as independence, panel or judge composition, or completion-gate evidence.
- **Not ratified:** the five runs charged after 59 — outgoing-text gate (`codex`/`gpt-6.2-sol`), records-cluster review (`codex`/`gpt-6-luna`), the void same-thread follow-up, records-cluster re-review (`antigravity`/`gemini-helium`), confirmation review (`acpRegistry_mistal_vibe`/`mistral-5-0-flash`). `59 + 5 = 64`, the operative reported figure. Those five stay disclosed and pending an owner disposition.
- **Allowance, not spend:** TASK-0008 runs 6 and 7 are authorized (one implementer + one independent reviewer, cap 2, ruling 4.2). They enter reported spend when executed; no further TASK-0008 run is authorized.
- **Unmapped seats keep no credit:** `phase-0a-authorization.md` now maps `gpt-6.1-terra`, `gemini-4-neon` and `mistral-large-4-0` per ruling 4.1. `opencode-go/iceman-contributor-free` stays unmapped **by owner decision** (2026-12-21), so the runner that drafted the records-cluster corrections still has no family-independent standing.

## 2026-12-24 — TASK-0008 runs 6 and 7 (authorized allowance consumed)

- Run 6, implementer: `acpRegistry_mistal_vibe` / `mistral-large-4-0` (family Mistral, owner-adopted map). Produced the D8 closure section and the promotion-audit exercise in `docs/sdd/TASK-0008/report.md`, PR #31.
- Run 7, independent reviewer: `codex` / `gpt-6.1-terra` (family OpenAI, owner-adopted map), executed model reported as `gpt-6.1-terra`. Verdict **REJECT: 0 Critical, 3 Important, 1 Minor**; the promotion-audit deliverable CLOSED on its own reproduction of exit codes 0, 1 and 2.
- Both runs were authorized in advance by ruling 4.2 (implementer + independent reviewer, cap 2), so they are **ratified by authorization**, not part of the unratified extras. The cap is now spent: any further TASK-0008 run needs a new dated ruling.
- **Reported spend: 64 + 2 = 66 provisional** (`53 + 13`). Remaining against the 164 ceiling: at most 98 (`164 − 66`), before unknown charges.
- The five runs charged after 59 in the 2026-12-21 section remain unratified; these two are separate, authorized charges.
