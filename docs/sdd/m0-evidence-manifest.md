# M0 evidence manifest (provisional skeleton)

Status: **provisional skeleton, 2026-12-21. No gate verdict is claimed and no row is `MET`.**
Authority: `docs/sdd/evidence-and-gates.md` §3 (stage gate evidence manifest). This file is
an SDD evidence record, not a platform artifact, and it does not amend any adopted plan.

Scope: the A5-R1 core M0 set of 12 tasks (TASK-0001–0008, TASK-0079, TASK-0080,
TASK-0096, TASK-0097), confirmed as the Option A denominator by the owner on 2026-12-21.
The exact Option A F-item matrix, calendar, preserved gates and expiry date are still
pending. The 12-task denominator organizes M0 evidence only: it does not operationally
replace the adopted A4-R2 41-task denominator, and interim trigger reporting continues to
cite the 21-of-41 and 124-run rules, until the pending reconciliation amendment is adopted.
TASK-0106–0111 are build-lane work tracked separately; TASK-0112–0114 follow A5-R6.

Rules for filling this manifest:

- A verdict is `MET` only with an actual evidence path and commit for every required
  completion-record field (`evidence-and-gates.md` §2). A ledger status word, a passing
  eval, a CI result or a summary alone is not a completion record.
- Allowed verdicts: `MET`, `MET WITH OWNER WAIVER (date, scope)`, `NOT MET`,
  `NOT VERIFIABLE (carried)`. Unknown or missing evidence blocks unless the owner
  explicitly amends scope.
- Do not backdate seats, reviews, or handbacks. Reconstructed records are labelled
  reconstructed, not authenticated.
- Fixture rows are added from the eval-registry census before the M0 tap; an incomplete
  fixture section blocks the tap.

## 1. Required M0 tasks

| Gate item | Evidence record(s) | Verdict | Independent check | Blocking status |
|---|---|---|---|---|
| TASK-0001 | `docs/sdd/TASK-0001/report.md` (D6 addendum); `docs/sdd/REVIEWS.md` | NOT VERIFIABLE (carried) | Original reviewer seat not preserved (reconstructed) | Blocks until criterion-scoped waiver or evidence |
| TASK-0002 | `docs/sdd/TASK-0002/report.md`; `docs/sdd/REVIEWS.md` | NOT VERIFIABLE (carried) | Reviewer handback intake pending | Blocks until criterion-scoped waiver or evidence |
| TASK-0003 | `docs/sdd/TASK-0003/report.md`; `docs/sdd/REVIEWS.md` | NOT VERIFIABLE (carried) | Review heads/family evidence incomplete; 6-run count owner-accepted 2026-12-21 | Blocks until criterion-scoped waiver or evidence |
| TASK-0004 | `docs/sdd/TASK-0004/report.md`; `docs/sdd/REVIEWS.md` | NOT VERIFIABLE (carried) | Late seat/template deviations recorded | Blocks until criterion-scoped waiver or evidence |
| TASK-0005 | `docs/sdd/TASK-0005/report.md`; `docs/sdd/REVIEWS.md` | NOT VERIFIABLE (carried) | Late seat record and missing trailers recorded | Blocks until criterion-scoped waiver or evidence |
| TASK-0006 | `docs/sdd/TASK-0006/report.md` (D7 addendum); `docs/sdd/REVIEWS.md` | NOT VERIFIABLE (carried) | Reviewed heads/run disposition incomplete; 8-run count owner-accepted as a dated exception 2026-12-21 | Blocks until criterion-scoped waiver or evidence |
| TASK-0007 | `docs/sdd/TASK-0007/report.md` (in progress) | NOT MET | Independent review recorded; second real pin disposition open | Blocks |
| TASK-0008 | `docs/sdd/TASK-0008/report.md` (D8 closure section, run 6; review round 1, run 7); Phase 0 census record | NOT MET | Runs 6/7 executed 2026-12-24: implementer `mistral-large-4-0` (Mistral), reviewer `gpt-6.1-terra` (OpenAI) returned REJECT 0 Critical / 3 Important / 1 Minor; corrections applied in `cf0e9a7`. Promotion-audit deliverable CLOSED by the reviewer. Outstanding: governed Rust verification (`agent-safe` was in admission hold, so the 76/0 bootstrap is not governed evidence) and a re-review, which the spent two-run cap no longer authorizes | Blocks |
| TASK-0079 | none yet | NOT MET | Not started | Blocks |
| TASK-0080 | none yet | NOT MET | Not started | Blocks |
| TASK-0096 | none yet | NOT MET | Not started; runs only after TASK-0080 + TASK-0006 and TASK-0097 | Blocks |
| TASK-0097 | none yet | NOT MET | Not started; method-gate checkpoint | Blocks |

## 2. M0 gate criteria

| Gate item | Evidence record(s) | Verdict | Independent check | Blocking status |
|---|---|---|---|---|
| C1 every M0 task has an admissible completion record (`evidence-and-gates.md` §2 fields 1–7) | section 1 rows | NOT VERIFIABLE (carried) | M0 reviewer verdict pending | Blocks |
| C2 eval registry state recorded: passing/planned split, and the four passing evals attached to in-progress tasks reconciled by scope (F19) | `eval/index.json`; census pending | NOT VERIFIABLE (carried) | No automatic demotion or promotion | Blocks |
| C3 budget ledger state recorded: reported versus unknown runs, run-cap dispositions | `docs/sdd/run-budget.md` (66 provisional reported) | NOT VERIFIABLE (carried) | Owner ratification of runs beyond the authorized batch pending | Blocks until ratified |
| C4 owner-decision records for D4–D8, the midpoint option, and the Option A scope matrix | `docs/sdd/remediation-2026-12-19/phase-1a-rulings.md`, `phase-1-supplemental-rulings.md` | NOT VERIFIABLE (carried) | Exact F-item matrix, calendar, expiry and metric pending | Blocks |
| C5 ledger-to-board sync evidence where claimed | Project #6; `projectsync` read-only diff | NOT VERIFIABLE (carried) | Board frozen by ruling 4.4 (2026-12-21); Project #6 drift is a read-only residual | Blocks any board-sync claim |
| C6 honesty updates to `README.md`/`AGENTS.md`/`docs/deps/REQUIRED-CHECKS.md` | pending cluster 3A | NOT MET | Reviewer inspection pending | Blocks |
| C7 independent M0 reviewer verdict | none yet | NOT MET | Seat must be named and family-verified | Blocks |
| C8 protected `develop`→`main` promotion probe (F17/F21) | `docs/sdd/remediation-2026-12-19/probe-main-pr27.md` (failed, closed unmerged); `probe-fuzz-artifact.md` (ruling 4.3 exercise, passed) | NOT VERIFIABLE (carried) | Fresh green probe after the F21 fix. The failed-campaign `fuzz-crashers` upload is now exercised evidence (PR #29, run `51269634255`: `bootstrap-eval` failed, 311 B artifact published, closed unmerged), which is not promotion evidence | Blocks F17; disclosure alone does not close |
| C9 owner tap | none | NOT MET | Owner-only | Blocks |

## 3. Fixtures

Fixture rows must be enumerated from `eval/index.json` before the tap. Placeholder rows:

| Gate item | Evidence record(s) | Verdict | Independent check | Blocking status |
|---|---|---|---|---|
| FIX-1 each M0 task's registered eval(s), exact runner and assertion | `eval/index.json`; registry census pending | NOT VERIFIABLE (carried) | Registry-wide census required; named examples are not exhaustive | Blocks |
| FIX-2 the four passing evals attached to in-progress tasks (F19) | `eval/index.json` census pending | NOT VERIFIABLE (carried) | Task/eval scope mapping required | Blocks |

## 4. Summary

- MET: 0. MET WITH OWNER WAIVER: 0. NOT MET: 9 rows. NOT VERIFIABLE (carried): 14 rows.
- The M0 gate is **not tappable**. This skeleton does not close F08, F17, F19 or F21 and
  does not claim any task completion beyond what its completion record proves.
