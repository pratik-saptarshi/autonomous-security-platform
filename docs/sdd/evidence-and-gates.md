# Gate evidence and completion records (SDD policy, 2026-12-16)

Status: **working policy established 2026-12-16 under the owner's instruction to fix gaps
found by adversarial review of the M0→R0→R1 plan.** The owner may amend it; it does not
change any adopted plan document and is not a platform gate artifact.

## 1. Two different things called "receipt"

- **Platform Receipt (runtime, signed):** the canonical-serialized, signed record of one
  gate evaluation defined by the architecture and Amendment A5-R4. It does not exist until
  TASK-0022/TASK-0025 and is never invented for planning gates.
- **Task completion record (SDD evidence, controller-authored, unsigned):** the auditable
  record used to credit a task at an M0/R0/R1 gate. A passing eval, a status word, a lead
  row, a commit message or a summary alone is not a completion record.

## 2. Required task completion record

For every task claimed at a stage gate, the controller records in the task report/ledger
(and referenced in the stage manifest) at least:

1. Task ID, title, brief/spec excerpt and anchor (or A5-R2 INTERNAL fixture anchor), and
   Amendment A5 scope.
2. Base and head commits; tree identity; files changed; any adopted-plan or progress-ledger
   exception disposition.
3. Eval command and observed output; RED commit/witness and independently stated failure
   reason match; GREEN commit(s); full-suite/bootstrap result where applicable.
4. Fresh independent reviewer identity/seat family, review scope/head, verdict, fix rounds,
   and unresolved Minor notes.
5. Run count by implementer/reviewer seat and any owner ruling for a run beyond 4.
6. Evidence file paths (eval output, review artifact, report) and date.
7. Honest `not verified` list and known limits.

If a record is reconstructed after the fact, it must be labelled **reconstructed, not
authenticated**; it cannot repair a missing historical witness or serve as evidence that
the original TDD/RED order happened. An owner waiver is recorded separately with date,
criterion and scope; it does not turn a non-met criterion into MET.

## 3. Stage gate evidence manifest

Before an M0 exit, R0 exit, R1 entry or R1 exit decision, the controller produces a dated
manifest with a row per required task, criterion and fixture:

| Field | Content |
|---|---|
| Gate item | task/criterion/fixture ID and exact source clause |
| Evidence record(s) | path/hash/commit of completion record, eval output, review verdict, demo run |
| Verdict | `MET` / `MET WITH OWNER WAIVER (date, scope)` / `NOT MET` / `NOT VERIFIABLE (carried)` |
| Independent check | release/M0 reviewer verdict and any security/trust evidence |
| Blocking status | any `NOT MET` or required `NOT VERIFIABLE` blocks the gate unless owner-amended |

A stage gate also attaches: the current eval registry state with which entries are
passing/planned; the budget ledger state (reported vs unknown); owner-decision record(s);
ledger-to-board sync evidence where claimed; and the relevant honesty updates to
`README.md`/`AGENTS.md`/`docs/deps/REQUIRED-CHECKS.md`.

Gate checks must be falsifiable and negative-capable: test the failure mode, not only a
green success path. Unknown or missing evidence blocks unless an explicit dated owner
decision changes scope.

## 4. Run budget and midpoint controls

- The 41-task / 164-run denominator and the ≤4-run-per-task cap remain; a fifth run of any
  task requires a dated owner ruling recorded **before** dispatch. Prior overruns never
  authorize later ones.
- Every run count is reported by seat; unknown/unattributed work is written as unknown,
  not zero, and cannot clear a midpoint trigger.
- Current accounting: 39 reported on `develop` after TASK-0004 (12); with pending PR #22
  TASK-0005 (12) the reported subtotal is 51, leaving at most 113 conditional runs. See
  `docs/sdd/run-budget.md`.
- The owner confirms the working calendar/cutoff and, before the midpoint, records one
  pre-agreed option: (A) re-scope to a vertical slice, (B) extend the box with a new
  denominator, or (C) continue with a recorded override. The ledger's provisional
  Monday–Friday no-holiday date is day 7 = 2026-12-22 (day 8 = 2026-12-23); it is an
  assumption, not an owner-confirmed cutoff.
- Stop/re-scope triggers: fewer than 21 of 41 core tasks with evidenced GREEN completion
  records, or 124+ core runs consumed with CAP-0 incomplete. Unknown spend does not clear
  either trigger.

## 5. Change authority and traceability

Agents propose and execute; the owner merges, names the pilot repository (OD-1), approves
scope/budget changes and taps each gate. Agents do not push/rewrite shared branches or
merge without the owner's explicit direction. Plan amendments use new documents; adopted
plan HTML and historical ledger entries are not edited in place. Every `MET` verdict must
resolve to an actual evidence path and commit, not just a ledger word.
