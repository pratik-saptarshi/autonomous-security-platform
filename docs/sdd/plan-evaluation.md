# Plan evaluation — controller's assessment before execution (2026-12-12)

Basis: execution plan v2 + user stories (on `develop`); execution breakdown, architecture v1.2, plan amendments and runtime amendment A1 (read from open PRs #1 and #3, **not merged**). Read-only; no plan document was edited.

## Verdict
Sound and unusually executable. Execute from TASK-0001 under the **bootstrap protocol**, with the defects below ledgered rather than silently worked around.

## Strengths
- Eval-first is mechanical (registry + CI meta-check), each task states a RED reason, and a first-run pass is treated as suspect.
- Traceability both ways (CAP → FEAT → US → TASK); INTERNAL features (CAP-0 among them) are anchored CAP → FEAT → TASK with task fixtures standing in for story criteria (amendment F4).
- Explicit economics: R0 time-box 15 working days, ≤4 agent-runs per task (1 implementer + 1 reviewer + ≤2 fix rounds), midpoint kill/re-scope criterion.
- Cycle defects were found and repaired (F1–F5 and N-series fixes in the amendments record: 0 cycles after fixes).

## Findings to carry (none blocks starting)
| # | Finding | Handling |
|---|---|---|
| E1 | The task registry (breakdown), v1.2 and amendments F1–F5 exist only in open PRs #1/#3. `develop` holds v2, which references the breakdown. | Execute from PR-branch text; do not merge anything (owner's tap). Ledger names the source SHAs. |
| E2 | Bootstrap circularity: TASK-0097 "precedes every implementation task" yet depends on TASK-0008/0079. Fixed only in PR #3 (F5: scoped to TASK-0009–0078; TASK-0001–0008, 0079, 0080 run under the bootstrap protocol). | Apply F5: eval-first + TDD in full, controller-run receipts, pillar templates retrofitted at TASK-0097, gaps filed as defects. |
| E3 | R0 entry gate (F3 repair): "architecture v1.1 adopted; this plan approved". The plan is not merged. | Owner's instruction to begin execution is recorded as the approval, with this caveat. R0→R1 gate remains the owner's tap. |
| E4 | A Codex bot comment on PR #1 says the PR exceeded its 150,000-diff-character review limit (comment text; not independently re-verifiable via `gh pr view`). The breakdown extraction is ~194k characters. |  Expect further task-card defects; reviewers must check each card against the spec, not trust it. |
| E5 | Template defect in TASK-0001's RED line: "fail because workspaces build at all" is garbled. The stated reason is read as: *the eval fails because no workspaces exist yet*. | Ledgered as defect D1; eval must fail for that reason. |
| E6 | TASK-0001 asks for cross-**runner** reproducible builds and CI-enforced branch rules; this session cannot run GitHub Actions or protect branches. | Prove locally what is provable (two clean builds in different directories give identical hashes; CI workflow checked by lint/fixtures). Cross-runner proof and branch-protection settings are recorded as *not verified here*, never as done. |
| E8 | Validator-found plan defects D2–D5 (stale R0 budget vs v2; SUB-0008.2 scope; systemic garbled RED templates; literal "precedes every task" on develop) are recorded in `progress.md`. | Owner ruling needed on D2. |
| E7 | Milestone verification by independent agents is requested by the owner; the plan requires a fresh reviewer per task and whole-branch review per release. | Independent validators also run at: plan evaluation (now), each task, CAP-0 completion (TASK-0008), and R0 exit. |

## Execution order (bootstrap set)
TASK-0001 → 0002 → 0003 → 0006 / 0007 / 0008 (0004, 0005 at M1) → 0079 → 0080 → 0096/0097 → then TASK-0009+ under the full loop. TASK-0079/0080 go first and alone among the modeling tasks, after the CAP-0 bootstrap (0079 depends on 0001). TASK-0004/0005 are M1 bootstrap-set tasks; F5 scopes 0097's "precedes" to TASK-0009–0078 only. After 0002, 0006/0007 (need only 0001) and 0008 (needs only 0002) could run in parallel; the subagent loop serialises them by choice.
