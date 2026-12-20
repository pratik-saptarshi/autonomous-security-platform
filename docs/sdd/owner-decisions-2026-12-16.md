# Batched owner decisions for M0 → R0 → R1 (2026-12-16)

Status: **D1–D11 decided 2026-12-16.** D1 was authorized and executed; for D2–D11 the owner adopted the recommended options (resolution log below; D10's OD-1 pilot-repo naming remains an owner input before R1 entry). The original request table is retained.

| ID | Blocks | Decision / options | Recommendation |
|---|---|---|---|
| D1 | Stage 0 / PR #22 | Authorize restacking `feat/task-0005-fuzz-infrastructure` onto `origin/develop` (e.g. rebase `--onto origin/develop eb146c1`, verify the residual equals only TASK-0005, then force-with-lease and fresh review), or authorize a fresh branch/PR and close #22 as superseded. | Restack with proof; merge #22 after review. |
| D2 | M0 / midpoint | Disposition of TASK-0004 and TASK-0005 run overruns (12 each vs ≤4 cap); adopt the "no 5th run without prior dated owner ruling" tripwire; confirm/replace the midpoint calendar/cutoff (assumed day 7 = 2026-12-22/23) and choose Option A vertical-slice re-scope, B extend box with a new denominator, or C recorded override. | Accept overruns as recorded exception, enforce tripwire, confirm calendar; choose by day 6 (assumed 2026-12-21). |
| D3 | All gates | Ratify `docs/sdd/evidence-and-gates.md` (task completion record, stage evidence manifest, `MET`/`MET WITH OWNER WAIVER`/`NOT MET`/`NOT VERIFIABLE` vocabulary, no credit from status/ledger word alone). | Ratify as written. |
| D4 | M0 exit / all merges | Protect `main` and record live protection evidence (develop already requires `ci-required`); resolve the single-maintainer review constraint (`CODEOWNERS` currently routes nothing without code-owner review) and the fact that a PR can edit the aggregate workflow/gate source. | Keep `ci-required` required; protect `main`; require an independent recorded review for gate-touching PRs if practical, otherwise accept and record the bounded risk. |
| D5 | M0 / TASK-0006 | Whether to accept bootstrap-only `policy-delta` SKIP or activate a real check; if accepted, make it a dated, scope-limited deferral only while no executable policy bundle exists, with a required real policy-delta gate before first policy/bundle path or signing workflow. | Accept a bounded deferral with the activation gate at TASK-0023; no production policy path without the real check. |
| D6 | M0 / TASK-0001 | Accept the fresh clean-clone offline build/evidence plan, main promotion/protection evidence, and whether existing cross-runner stub evidence discharges SUB-0001.4 or needs a new documented run; record any obligation not met as dated waiver. | Require fresh clean-clone evidence + a recorded runner/hash comparable run; close by evidence or explicit waiver. |
| D7 | M0 / TASK-0006 | Close SUB-0006.2 (boot-gate wiring) and resolve SUB-0006.1 overlap: accept `bootstrap-eval`'s documented overlap with `go-checks`/other jobs or split the job; record `policy-delta` treatment consistently with D5. | Accept documented overlap with ban on redundant-only failure; record separately from required check. |
| D8 | M0 / TASK-0007, TASK-0008 | Decide whether TASK-0106 is the second real pinned tree for SUB-0007.1 (with provenance/origin limitations), schedule or waive SUB-0007.3 freshness; decide TASK-0008 historical pre-registration/same-PR exception disposition and backfill scope; schedule the TASK-0008 validator. | Use a genuine second pin after 0097 if available; preserve 0008 history with dated exception and validator; do not call re-registration historical proof. |
| D9 | R1 entry | Resolve TASK-0092's dependency on R2-gated TASK-0082: schedule TASK-0082 design-only before R1 outside the 41-task denominator, or adopt an amendment splitting 0092 into component (0081/0088) and application (0082) halves with gates preserved. | Schedule 0082 design-only early, or split 0092 by amendment; do not enter R1 with unresolved modeling evidence. |
| D10 | R1 entry / exit | Name OD-1 pilot repo; approve the R1 deployment profile (A2/A4 obligations: TASK-0103 discipline, TASK-0106 pin, TASK-0110 procedure, TASK-0111 licence gate, NeuroStrata/supervisor only if deploying the control-plane profile) or keep R1 to a local fixture/no server; authorize the four-week ≤3 h/week operator trial and restore drill (RPO ≤24 h/RTO ≤4 h). | Name pilot repo; keep R1 scoped to local/fixture control-plane proof unless A2/A4 prerequisites are explicitly scheduled; require the four-week trial and restore drill for R1 exit. |
| D11 | Board / evidence | Create authoritative briefs/ledger rows/board cards for TASK-0106–0111 (currently no board cards; board has 108/114 tasks) or record an explicit partial-board disclosure; sync TASK-0004/0005 after merges via `projectsync`. | Create the six cards with corrected titles/ledger after PR #22 merge if full coverage is wanted; otherwise disclose 108/114. |

## Exact gate consequences

- **M0 exit** is blocked by D2, D3, D4, D5, D6, D7, D8 (plus TASK-0001/0006/0007/0008
  criteria and CAP-10 M0 chain 0079→0080→0097→0096).
- **R0 exit** is blocked by R0 task evidence and an R0 gate manifest under D3; R1 entry is
  blocked by R1 modeling resolution D9, OD-1 naming D10, and R0 exit.
- **R1 exit** is blocked by V1/V3 evidence (TASK-0031/0032), fixtures TASK-0037/0043/0044/0045,
  the four-week ≤3 h/week operating trial, and the R1 deployment profile ruling D10.

## Resolution log

- **D1 — authorized and executed (2026-12-16):** PR #22 restacked onto `origin/develop`
  `f62e79e` (`bcafaed`; same 33 TASK-0005 paths, no `rust/` diff), independent scoped review
  APPROVE WITH NOTES, force-with-lease pushed, merged as `bde310e`; Project #6 synced
  (TASK-0004/TASK-0005 Done, verify clean). Evidence: `docs/sdd/progress.md` Stage 0 entry
  and `docs/sdd/TASK-0005/report.md`. D2–D11 remained pending at that time.
- **D2 — adopted 2026-12-16:** TASK-0004 and TASK-0005 12-run overruns accepted as a
  recorded exception; fifth-run tripwire enforced (no fifth run of any task without a prior
  dated owner ruling in the ledger; earlier overruns do not authorize later ones); working
  calendar confirmed as Monday–Friday, no holidays, 2026-12-14 = day 1 (day 7 =
  2026-12-22, day 8 = 2026-12-23); midpoint option A/B/C to be pre-recorded by day 6
  (2026-12-21).
- **D3 — adopted 2026-12-16:** `docs/sdd/evidence-and-gates.md` ratified as written.
- **D4 — adopted and applied 2026-12-16:** `develop` keeps `ci-required` required; `main`
  branch protection applied requiring `ci-required` (GitHub Actions app 15368), admin
  enforcement on, no required review, force pushes/deletions blocked. Single-maintainer
  review constraint recorded: branch protection cannot require code-owner review on the
  maintainer's own PRs; bounded risk accepted, with an independent recorded review required
  for gate-touching PRs as the procedural control.
- **D5 — adopted 2026-12-16:** bootstrap-only `policy-delta` SKIP accepted as a dated,
  scope-limited deferral while no executable policy bundle exists; activation gate is
  TASK-0023; no production policy/bundle path or signing workflow without the real check.
- **D6 — adopted 2026-12-16:** TASK-0001 closes only on fresh clean-clone offline build
  evidence plus a recorded runner/hash comparable run (or an explicit dated waiver);
  closure evidence is recorded against the current tree.
- **D7 — adopted 2026-12-16:** SUB-0006.2 closed by the boot-gate wiring evidence;
  bootstrap-eval's documented overlap with `go-checks`/other jobs is accepted with a ban on
  redundant-only failure, and `policy-delta` is recorded separately from required checks
  consistent with D5.
- **D8 — adopted 2026-12-16:** use a genuine second real pin after TASK-0097 if available;
  preserve TASK-0008 history with a dated exception and the validator; do not present
  re-registration as historical proof.
- **D9 — adopted 2026-12-16:** schedule TASK-0082 design-only early, before R1, outside the
  41-task denominator; do not enter R1 with unresolved modeling evidence.
- **D10 — adopted 2026-12-16:** keep R1 scoped to local/fixture control-plane proof unless
  A2/A4 prerequisites are explicitly scheduled; require the four-week ≤3 h/week operator
  trial and restore drill (RPO ≤24 h/RTO ≤4 h) for R1 exit. OD-1 pilot repo naming remains
  an owner input before R1 entry.
- **D11 — adopted 2026-12-16:** create authoritative briefs, ledger rows and board cards
  for TASK-0106–0111 with corrected titles/ledger; sync via `projectsync` after merge.
  **Executed after PR #25 merged as `c73c421`:** projectsync diff 6 create / 2 update,
  apply 14 mutations in 26 GraphQL calls, verify 0 to create / 0 to update / 0 untitled;
  board now 114 task cards (TASK-0106–0111 created; TASK-0001/TASK-0006 Done).
