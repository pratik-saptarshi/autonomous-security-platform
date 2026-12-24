# Supplemental Phase 1 rulings — scratch intake

Recorded after the Phase 1A record was committed locally as `f94ed19eaf1a03b5efecb9dd1307cc6f73efb5c0`.
Channel: OpenCode chat, owner question/answer.

## Owner's verbatim selections

- Option A scope: **"M0-only slice (Recommended)"** — include only remaining M0 core tasks and directly blocking F-remediation; park all M1+ R0/R1 work. The option described denominator 12 and midpoint threshold 6 as suggestions requiring confirmation, plus included F-items, calendar, and expiry/review date. Those details are **pending**, not inferred.
- TASK-0006 disposition: **"Accept exception"** — accept the 8-run overrun as a dated owner exception with scope limited to TASK-0006's recorded CI/gate fix rounds; no additional TASK-0006 runs authorized.
- Budget total: **"Confirm 53 (Recommended)"** — confirm 53 reported and at most 111 conditional remaining before unknown charges; update ledger arithmetic accordingly.
- Future allowances: **"After scope approval (Recommended)"** — defer exact per-seat counts until the Option A scope matrix is approved, then require them in each cluster brief before dispatch and review cumulative spend at every gate.

## Controller notes

- The earlier controller-derived arithmetic is now owner-confirmed: 51 original baseline + 1 for TASK-0006 changing 7→8 + 1 for the completed TASK-0008 census = **53 reported**, at most **111 conditional** before unknown charges.
- The 124-run trigger remains untripped. The fewer-than-21-of-41 evidenced-completion trigger remains tripped unless Option A validly changes the denominator/threshold.
- No Phase 2–5 implementation dispatch is authorized until the Option A scope details and Phase 1B technical rulings are complete.

## Supplemental Phase 1B selections

- Scope confirmation: **"Confirm 12 / threshold 6"** — denominator 12 and midpoint threshold 6 confirmed. Included F-items, calendar, preserved-gate details, and expiry/review date remain pending.
- D5: **"Fixture-first; gate at 0023 (Recommended)"** — TASK-0020/0021 remain fixture-only; real policy-delta gate activates with TASK-0023 for shipped bundle/signing paths; F18 alternate-path fail-closed fix lands before any shipped executable bundle path; no dependency cycle.
- Board route: **"TDD tool expansion"** — projectsync expansion requires authoritative sources, call-budget proof, and same-invocation computed-set allowlist comparison before writes. No mutation yet.
- Package naming: **"Adopt asp names"** — exact crate/module mapping remains an open fork: renaming the two existing crates versus adding crates has different lockfile/bootstrap effects and must be confirmed before registry edits.
- TASK-0082/0092: **"Include design work"** — exact scope, sequence, seats, and run allowances are pending. This selection conflicts with a strict M0-only denominator unless the slice is expanded or the work is limited to artifacts; owner reconciliation required.
- Main promotion: **"Authorize probe PR"** — a develop→main probe PR is authorized solely to exercise protection and will be closed unmerged after checks/reviews; no merge or production promotion.
- Fuzz artifact: **"Exercise on next PR (Recommended)"** — exercise failed-campaign artifact upload on the next separately authorized PR head and record the actual GitHub result.
- Ratification: **"Reconcile; no exceptions (Recommended)"** — ratify only through a new reconciliation/amendment preserving the historical proposal; no bootstrap exceptions and no non-bootstrap implementation before TASK-0097.

## Standing clarification instruction and current batch

- Owner's verbatim standing instruction: **"Henceforth for all open questions and clarifications - provide context and take recommendations from Sonnet 5.5; and bring those back for my review."**
- Current batch: one Sonnet 5.5 consultation covering (a) outgoing-text-gate validation of the authorized main-promotion probe PR body and (b) recommendations for the remaining Option A scope details, TASK-0082/0092 contradiction, and `asp-*` package naming fork. Recommendations return to the owner; they are not rulings.
- Charging record: owner-directed **Open questions and clarifications** reserve within the directly blocking Option A remediation work. One run is authorized for this batch by the standing instruction; any further batch requires a fresh allowance. Controller-derived cumulative reported spend becomes **54** (`53 + 1`) pending ledger update and owner confirmation.
- No implementation, board mutation, or additional task dispatch is authorized by this consultation.

## Owner ruling — F21 sequence (2026-12-21)

- Owner's verbatim instruction: **"Fix F21 as its own reviewed small change after TASK-0097, then run one fresh green promotion probe. Proceed with adequate planning."**
- Effect: F21 is accepted as its own reviewed gate-repair change sequenced after TASK-0097; a fresh green promotion probe follows the fix. Planning is authorized. F21 implementation remains gated by the exact scope/template/method-chain prerequisites, seat/family/allowance rulings and review-scope decision recorded in `f21-addendum.md`.
- This instruction adopts Sonnet 5.5's recommended classification as Phase 3 gate-code item "3E" after TASK-0097 and rejects reopening PR #27 for the green re-probe.
- Consultation note: two additional read-only runs occurred (Sonnet 5.5 PR #27/F21 consultation and an independent GPT-6.1 Terra immediate-blocker probe). Controller-derived reported spend becomes **56** (`53 + 1 + 2`) pending ledger confirmation; GPT-6.1 Terra still needs an owner-adopted family-map entry.
- 2026-12-21 addendum (post-review correction): one plan-review run (`codex/gpt-6.3-astra`; executed-model field unset, no session ID → not independent gate credit) and one correction re-review (`antigravity/gemini-4-neon`, Google family, session `d5601f6c-…`, not yet in the owner-adopted family map) completed. Provisional reported spend is **57** before the re-review (`53 + 1 + 2 + 1`) and **58** including it (`+ 1`), pending ledger reconciliation/owner confirmation. The runs beyond the single authorized clarification batch are disclosed and require owner ratification/charging disposition (they were not pre-authorized as separate named allowances beyond the standing instruction's "one run ... for this batch" note). Board route remains owner-selected TDD expansion but **no board mutation authorized**; PR #27 fuzz-artifact-upload obligation remains **UNVERIFIED**. Later on 2026-12-21 five further runs were charged — the final re-review (`acpRegistry_mistal_vibe`/`mistral-large-4-0`, APPROVED), the outgoing-text gate validation (`codex`/`gpt-6.2-sol`), the records-cluster review (`codex`/`gpt-6-luna`) plus a void same-thread follow-up, the records-cluster re-review (`antigravity`/`gemini-helium`, executed `gemini-helium-high`), and the confirmation review (`acpRegistry_mistal_vibe`/`mistral-5-0-flash`, APPROVED) — bringing the operative reported figure to **64 provisional**. `docs/sdd/run-budget.md` §2026-12-21 reconciliation carries the itemized ledger and is the only operative figure; the 54/56/57/58 statements above are dated history.

## Owner ruling batch 4 — ratification, TASK-0008 allowance, fuzz evidence, board freeze (2026-12-21)

Owner's message, verbatim (four items):

> 4.1 Ratify all five extra runs (53→59) charged to the Option A clarification reserve with no gate credit; extend the family map: gpt-6.1-terra→OpenAI, gemini-4-neon→Google, mistral-large-4-0→Mistral, and [owner rules iceman-contributor-free's family]. 4.2 Authorize TASK-0008 runs 6/7 (implementer + independent reviewer, cap 2); further runs need a new ruling. 4.3 Check existing fuzz artifacts first; if none, exercise the failed-campaign upload on a throwaway probe PR closed unmerged. 4.4 Board stays frozen (no mutation) until TDD projectsync expansion is authorized/validated; record drift as read-only residual.

### 4.1 — ratification, recorded arithmetic, family map

- The five extra runs beyond the single authorized consultation batch are **ratified as spend** charged to the Option A clarification reserve. Ratified spend is not gate credit: none of them counts as independence, panel or judge composition, or any completion-gate evidence.
- The arithmetic reconciles exactly as ruled, once the already-authorized batch-1 consultation is counted: `53 + 1` (batch 1, recorded above as taking spend to 54) `+ 5` (Sonnet 5.5, GPT-6.1 Terra, GPT-6.3 Astra plan review, Gemini 4 Neon correction re-review, Mistral Large 4 final re-review) `= 59`, which is the endpoint in the ruling. An earlier note here read the five extras against 53 alone and concluded `53 + 5 = 58`, contradicting the ruling; that reading was wrong and is retracted. The final Mistral re-review is the fifth ratified run, not an unratified one.
- `docs/sdd/run-budget.md` §2026-12-21 reconciliation reports **64 provisional**: the five runs charged after 59 are the outgoing-text gate validation (`codex`/`gpt-6.2-sol`), the records-cluster review (`codex`/`gpt-6-luna`), a void same-thread follow-up to that reviewer, the records-cluster re-review (`antigravity`/`gemini-helium`, executed `gemini-helium-high`), and the confirmation review (`acpRegistry_mistal_vibe`/`mistral-5-0-flash`). **Those five are not covered by this ruling** and stay unratified pending an owner disposition.
- Family map extended by this ruling: `codex`/`gpt-6.1-terra` → **OpenAI**, `antigravity`/`gemini-4-neon` → **Google**, `acpRegistry_mistal_vibe`/`mistral-large-4-0` → **Mistral** (`phase-0a-authorization.md`).
- The `opencode-go/iceman-contributor-free` entry is **not set** by this message: the owner left it as a bracketed placeholder ("owner rules iceman-contributor-free's family"). It stays unmapped, and by the map's own rule an unlisted or ambiguous model stops for an owner ruling. That seat therefore carries no family-independent credit, and the records-cluster corrections it drafted remain content-checked only.
- **4.1a — that slot is now closed, not pending.** Owner's verbatim instruction, 2026-12-21: **"Leave it unmapped"**. `opencode-go/iceman-contributor-free` is unmapped **by decision**, so it never gains a family entry and never counts as family-independent credit for any artifact, including the records-cluster corrections it drafted. This supersedes the "owner ruling pending" status; no further ruling is owed on it.

### 4.2 — TASK-0008 runs 6 and 7 authorized

- Individually named authorization for **two** runs: one implementer plus one independent reviewer, **cap 2**. Further TASK-0008 runs require a new ruling; this does not reopen the closed TASK-0006 exception and authorizes no other task.
- The two runs are an **allowance, not reported spend**, until each is actually executed; the ledger adds them on execution, not on approval.
- Scope stays what the task already carries: D8 closure work that keeps the historical record with the dated exception and the validator, **without claiming re-registration proof**. Runs 6/7 do not authorize board writes, push, PR creation, merge, or any change to `eval/index.json` outside the task's own card.

### 4.3 — fuzz artifact evidence: none exist, so the exercise branch is live

- Check performed read-only before any mutation: `gh api repos/pratik-saptarshi/autonomous-security-platform/actions/artifacts` returns 100 artifacts whose only distinct names are `kernel-sha-ubuntu-latest` and `kernel-sha-macos-latest`; `?name=fuzz-crashers` returns `total_count: 0`. No failed-campaign reproducer artifact has ever been produced.
- The upload step exists in `.github/workflows/ci.yml` inside the bootstrap-eval job (`name: fuzz-crashers`, `path: ${{ runner.temp }}/asp-fuzz-crashers`, `if-no-files-found: ignore`) and has never been exercised.
- Therefore the owner's "if none" branch applies: exercise the failed-campaign upload on a throwaway probe PR, closed unmerged. PR #27's obligation stays **UNVERIFIED** as history; it is superseded by the throwaway exercise, not retrospectively satisfied.
- **Executed and passed, same day.** PR #29 (`probe/fuzz-artifact-exercise`, head `e2da983`, base `develop`, draft, closed unmerged, branch deleted) failed `bootstrap-eval` on run `51269634255` (2m21s) and published the **`fuzz-crashers`** artifact (311 B, `go test fuzz v1` / `[]byte("\xff")`, sha256 `e3443030…`) — byte-identical to the reproducer retained by the local dry run. Full record: [probe-fuzz-artifact.md](probe-fuzz-artifact.md). This proves the failed-campaign upload works on CI; it is not promotion, F17 or F21 evidence and carries no gate credit.

### 4.4 — board frozen

- No board mutation until TDD `projectsync` expansion is authorized and validated. Project #6 drift is recorded as a **read-only residual**, and it blocks any ledger-to-board sync claim (manifest C5) without blocking docs or code work.
- The owner-performed board-correction default stays superseded; only a new dated ruling revives it.

### 4.3a — supersession recorded as an amendment, not as a plan edit

- Review finding (PR #30, P1) accepted: the first pass rewrote two requirement lines of `docs/plans/2026-12-19-roadmap-drift-remediation-plan.md` in place and marked the exercise complete there. `AGENTS.md` §8 forbids resolving conflicts by editing existing plan documents in place and requires an SDD ruling plus a new amendment document.
- Correction: the plan file is restored byte-identical to `develop` (`2aafc43`), so both requirement lines read exactly as merged in PR #28 and neither checkbox is marked. The supersession is recorded in [`docs/plans/2026-12-21-plan-amendment-a6.md`](../../plans/2026-12-21-plan-amendment-a6.md), which quotes both original lines, the verbatim ruling, the mechanism change, and the evidence.
- Amendment A6 is **proposed, not adopted**: registering it in the `AGENTS.md` amendment table and merging it are the owner's word. Until then the plan's requirement stands unmodified and open, and the amendment explains why it is superseded.
