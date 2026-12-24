# Phase 1A owner rulings — intake record

Recorded: 2026-12-20T06:15:34Z
Channel: OpenCode chat, owner question/answer
Base under review: `develop`/`origin/develop` at `e6c8f14c5ee40e67c1cd82d76dba1a85628b9d1f`
Plan: `docs/plans/2026-12-19-roadmap-drift-remediation-plan.md` at `0e72ea8fb7619fc94bb136c2b734315a6e4aee1a`

## Owner's verbatim selections

- Ledger persistence: **"Commit locally (Recommended)"** — add the Phase 0A authorization and verification report under `docs/sdd/remediation-2026-12-19/` and commit locally on `docs/remediation-gap-plan`; no push or PR.
- Restart accounting: **"One logical session (Recommended)"** — treat ordinal 1's server-shutdown cancellation and ordinal 2's automatic same-session resume as one logical investigation, with both harness ordinals disclosed. No second `delegate_task` or owner prompt occurred.
- Midpoint: **"A — Vertical slice"**.
- TASK-0003: **"Accept retrospectively"** — accept the 6-run overrun as a dated owner exception for the reproduced out-of-tree write fix and re-review; no additional TASK-0003 runs authorized.
- TASK-0006: **"Rule 8 runs"** — rule that 8 is the authoritative count and record the overrun disposition; the alternative 7-count evidence remains noted.

## Scope and limits

- Option A is selected, but the required vertical-slice scope matrix is **pending**: included tasks, excluded/parked tasks, denominator, calendar, preserved safety gates, and expiry/review date. No Phase 2–5 implementation dispatch is authorized until that matrix and the remaining Phase 1 rulings are recorded.
- TASK-0006's overrun disposition (accepted exception versus process defect blocking gate credit) is **pending**.
- Controller-derived arithmetic, pending owner confirmation: the pre-census baseline becomes **52 reported** when TASK-0006 changes from 7 to 8 (`51 + 1`). Charging the completed one-logical-session census as TASK-0008's fifth run then gives **53 reported** (`52 + 1`), leaving **at most 111 conditional** against 164 before unknown charges. This is a calculation from the owner's rulings, not a new owner-asserted total.
- The 124-run trigger remains untripped on either 52 or 53. The fewer-than-21-of-41 evidenced-completion trigger remains tripped on the investigator's reading; status words are not evidenced completions.
- Per-seat allowances for future implementers, reviewers, panelists, judge, validator, and re-reviews remain pending and must be recorded before their dispatch.

## Investigation independence and evidence

- Delegate metadata and thread history confirm provider instance `claudeAgent`, requested/executed model `claude-sonnet-5-5`, matching the authorized Anthropic seat and owner-adopted minimal family map.
- Harness `runCount` is 2: ordinal 1 was cancelled by "Server shut down"; T3 automatically resumed the same turn as ordinal 2. The owner ruled this is one logical session. Both ordinals and the same investigator session `30d0a285-950e-4e8a-a053-ec4a25c4b7ea` are disclosed.
- The investigator is a fresh session but the same model/seat as the earlier risk assessor and scoped plan re-check. Independence from the Mistral drafter and OpenAI finding author holds; independence from those earlier Anthropic reviews rests only on fresh session/context and is disclosed.
- Verification report: `phase-0-verification.md`, 266 lines, SHA-256 `952927d7eb57b2df0f7e1a4ce8252f53042326d06da4e6d778f897387e6cc9b2`.
- Result: all F01–F20 STILL LIVE; 16 CONFIRMED, 4 PARTIALLY CONFIRMED (F03, F10, F12, F20), 0 REFUTED. F18 was unit-reproduced in scratch, not through GitHub CI. No item was ABSORBED or MOOT.
- Final census worktree was clean at `0e72ea8fb7619fc94bb136c2b734315a6e4aee1a`; `origin/develop` remained `e6c8f14c5ee40e67c1cd82d76dba1a85628b9d1f`; monitors were NORMAL.

## Pending before any remediation dispatch

1. Option A scope matrix and expiry/review date.
2. TASK-0006 overrun disposition and confirmation of the post-census total (controller-derived 53).
3. Phase 1B technical rulings: future package/module naming; D5 trigger and alternate paths; TASK-0082/0092 scope and sequence; board route and mutation mechanism; failed-fuzz artifact proof or waiver; main-promotion drill or NOT VERIFIABLE; plan ratification/bootstrap exceptions; OD-1 remains an R1-entry input.
4. Exact future seat/run allowances and the owner-adopted family map for each new seat.
