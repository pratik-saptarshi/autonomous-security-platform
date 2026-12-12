# SDD ledger — Autonomous Security Platform (R0)

Governing files: `docs/plans/2026-12-08-execution-plan-v2.html` (governing), breakdown (PR #1, head `01ecba0`-lineage; registry), amendments F1–F5/N1–N4 (PR #3). Branch: `claude/kind-cori-qaqiai`. Posture: pilot-only, production not authorized.
Run budget: ≤4 agent-runs/task. R0 time-box 15 working days from 2026-12-12; midpoint kill check at day ~7.

Ruling: R0 entry — owner instructed execution to begin on 2026-12-12; recorded as plan approval (see plan-evaluation.md E3).
Defect D1: TASK-0001 RED-reason text is garbled in the card; read as "no workspaces exist yet".

## Tasks
| Task | Status | Runs used | Notes |
|---|---|---|---|

## Plan defects found by independent validation of the plan evaluation (2026-12-12)
- D2 (High): the R0 budget (30 tasks, ≤120 agent-runs, 15 days) predates v2, which adds about ten R0 tasks (0079, 0080, 0084, 0085, 0086, 0091, 0093, 0094, 0096, 0097). The midpoint kill criterion ("fewer than half GREEN") uses a stale denominator. **Owner ruling needed**: 30 vs ~40 tasks; until then the ledger tracks against ~40/160 and reports both.
- D3 (Medium): SUB-0008.2 pre-registers evals "named in §§2–3 of this plan" (breakdown); v2's TASK-0079–0097 evals are not in the breakdown. Decide whether SUB-0008.2 also registers v2 evals; otherwise the meta-check flags them.
- D4 (Medium): the garbled RED template is systemic (TASK-0002 "fail because manifest check passes", TASK-0007 "passes vacuously before manifests exist"), not only D1. Reviewers require an independently stated failure reason per task.
- D5 (Low): `develop` still carries the literal "Precedes: every implementation task" on TASK-0097; the F5 scoping exists only in PR #3.

## Findings register
Spike/research findings are stored in `docs/spikes/FINDINGS-REGISTER.md`, keyed to consuming tasks (entry-gate notes). The controller copies the relevant rows into each task brief.

## Owner instruction: NeuroStrata runtime dependency (2026-12-12)
Ruling: not implemented as given. It conflicts with adopted A1 (NeuroStrata memory-only, no authority; ledger = runtime task record) and with offline-CLI/gate and zero-extra-deployment rules. Draft A2 filed: `docs/plans/2026-12-12-runtime-amendment-a2-draft.md`, awaiting owner decisions O1–O4. Upstream pinned by digest in the draft; nothing vendored (TASK-0007 not yet executed; eval-first).
