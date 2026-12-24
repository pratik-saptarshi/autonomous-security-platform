# Roadmap Drift Remediation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `autonomous-secure-SDLC` and `subagent-driven-development` only after the applicable owner ruling (Phase 0A for read-only census, Phase 1 for remediation). Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reconcile the live roadmap, evidence records, eval registry, implementer template, and Project #6 with adopted rulings without rewriting history, inventing evidence, widening writer scope, or weakening any gate.

**Architecture:** A serial remediation bundle starts with a clean-tree, read-only census and independent verification, then obtains explicit owner rulings. The M0 method chain precedes non-bootstrap implementation. Documentation/evidence, spec/registry, board, and task-completion work are separate reviewed PRs; board mutation and verification occur only after the relevant merge.

**Tech Stack:** Markdown/JSON/HTML records, Go standard library for tooling changes and tests, GitHub Projects one-way projection, pinned Go 1.27.5 and Rust 1.100.1. No Python platform code and no new third-party dependencies.

**Spec:** Independent roadmap review delivered 2026-12-19 (GPT-6.3 Astra, read-only), adversarial plan panel delivered 2026-12-19, and the primary sources cited below: `AGENTS.md`, execution plan v2, execution breakdown, Amendments A4/A5, `docs/sdd/evidence-and-gates.md`, and live repository/Project #6 state.

**Status (2026-12-21):** Phase 0A/0 intake + read-only census completed and recorded locally (`f94ed19`, `docs/sdd/remediation-2026-12-19/phase-0-verification.md`, SHA-256 `952927d7…`); Phase 1 rulings partially recorded; Phase 2–6 execution pending owner decisions/authorizations. This file is a plan candidate (locally revised after review), not authorization. F21 is a subsequent post-census finding (2026-12-21, PR #27 probe evidence), not part of the original 2026-12-19 F01–F20 census set.

## Global Constraints

- Draft base pin: `develop`/`origin/develop` at `e6c8f14c5ee40e67c1cd82d76dba1a85628b9d1f`. Re-pin before every dispatch, panel, judge, push, and board operation; abort if the recorded base moved. This pin is history, not authorization.
- No implementation, task dispatch, push, PR edit, board mutation, branch-setting change, or merge occurs without the explicit owner ruling for that action. Merge is always separate; auto-merge stays unarmed.
- Owner rulings must preserve the owner's verbatim words, date, channel, exact scope, and authorized seats/run counts. An agent-written summary is not an owner ruling.
- Do not edit adopted plan documents or historical evidence snapshots in place. Use new amendment/reconciliation records. The breakdown HTML, historical eval TSVs, and criterion-ledger snapshot remain byte-identical unless the owner explicitly rules otherwise.
- Eval-first and TDD apply to every code, registry, template-check, or tooling change: registered fixture and RED evidence precede GREEN. A finding may require multiple Conventional Commits (for example separate RED and GREEN commits); shared changes must name every covered finding ID in the commit message and receive explicit owner approval for grouping. Family independence is controller-procedural in this repo (no dispatcher enforcement code; AGENTS.md governs): **pre-dispatch**, query the live model catalog, record provider instance/model ID/label/options and the owner-adopted model-ID/pattern→family map from Phase 0A/1A, compare implementer and reviewer families, and flag any model absent from the catalog as non-existent. Provider is not family (one provider can host multiple families). **Post-dispatch/handback**, record executed model and session and verify they equal the cataloged seat and mapped family; a mismatch or unavailable evidence means the review does not count as independent. If the catalog, owner-adopted family map, executed model, session, or family comparison is unavailable or families match, stop and report; never fall back to an unrecorded seat.
- No fifth run of any task without a prior dated owner ruling naming task, seat, count, and charging bucket. Record actual runs; unknown/unattributed work remains unknown, never zero. Remediation, panel, judge, and validation runs need an owner-assigned task/fixture anchor and budget bucket before dispatch.
- Missing, stale, reconstructed, or conflicting evidence is not a pass. A fresh review can validate current-tree behavior only; it cannot repair a missing historical witness. A ledger status, passing registry row, CI result, or summary alone is not a completion record.
- Project #6 remains a one-way read model. No ad hoc `gh api`/GraphQL project writes. Do not expand `projectsync` writer scope or mutate foreign/unmanaged items without a separate owner-approved design, exact diff, call-budget proof, and mutation allowlist.
- Default to serial seats and serial heavy gates; no parallel agent fan-out or concurrent heavy Rust/Go workloads without separate resource review. The testing panelist re-runs the gate first-hand; log-trusting is insufficient.
- Rust execution: from a fresh ungoverned parent shell use `~/.local/bin/agent-safe cargo test --locked --offline` from `rust/`. Inside an already governed session, first verify `command -v cargo` resolves to `/Volumes/Build/rust/tools/cargo-dispatcher-v2/cargo`, then use `cargo test --offline --locked`. Never nest `agent-safe` or invoke raw Cargo.
- Production deployment remains unauthorized; no planned capability may be described as shipped.

## Review Focus

1. **Historical record versus current truth:** old proposals and snapshots remain dated history while operative records cite current rulings. Check: every current-state claim has a live pin or dated reconciliation.
2. **Spec changes versus literal fixtures:** registry changes require an adopted spec delta and narrow amendment-keyed overlays. Check: historical HTML/TSV files have empty diffs and overlay narrowness tests fail on near-miss identities/text.
3. **Evidence credit versus status words:** completed rows with lost reviewer handbacks cannot become authenticated completions. Check: manifest rows distinguish current-tree evidence from historical process evidence and record criterion-scoped waivers.
4. **Board writer scope:** zero drift covers only projected items, not all 114 task cards. Check: owned, foreign, and unmanaged populations and exact item/field mutation allowlists are reported separately.
5. **Schedule and budget:** autonomous execution stops for owner A/B/C and run-cap rulings. Check: every dispatch cites the prior ruling line and charging bucket; base movement aborts the dispatch.

## Finding Register

Claims were intake allegations until the Phase 0 investigator verified them (completed 2026-12-20, see `docs/sdd/remediation-2026-12-19/phase-0-verification.md`; census pinned to local `develop` `e6c8f14c…`). IDs are stable bundle keys; examples are not exhaustive where a registry-wide census is required. F21 was added after that census from PR #27 probe evidence.

| ID | Severity | Finding / required disposition |
|---|---|---|
| F01 | Important | Proposed execution plan retains stale baseline, PR #22, pending-decision, budget, and board-count text. Preserve it; add current reconciliation/ratification route. |
| F02 | Important | Project #6 zero-drift covers only 17 projected task cards; 97 other task cards are foreign/unmanaged. Live metadata contradicts A4/A5 and completed statuses. |
| F03 | Important | Run budget contradicts D2; TASK-0006 is explicitly unresolved at 4 versus 7 (7-versus-8), and TASK-0003's six-run retrospective disposition needs owner confirmation. Do not assert 8 or 52 without verification. |
| F04 | Minor | Blank line at `docs/sdd/progress.md:23` breaks the human Markdown Tasks table although the parser skips it. |
| F05 | Important | Criterion ledger is a historical 2026-12-13 snapshot without current D4–D8 reconciliation. Preserve it byte-identical; add dated reconciliation. |
| F06 | Minor | README/AGENTS/deps understate reproducibility observations and omit current tooling/Rust-test facts; PR #24 was 17 successful Actions checks plus one skipped Sourcery review, not 18/18. Avoid volatile hardcoded test counts. |
| F07 | Important | D9 TASK-0082 early design lacks an executable brief/ledger assignment and must be reconciled with v2's code-adjacent modeling/fixture rule; D10 OD-1 pilot repo remains unnamed. |
| F08 | Critical | Closed-task gate evidence is incomplete: lost TASK-0001/0002 handbacks, TASK-0003 review heads/family evidence, TASK-0006 reviewed heads/run disposition, TASK-0004/0005 late seat/template deviations. |
| F09 | Important | Board subtask titles/statuses retain superseded A4/A5 instructions, including SUB-0042.3, SUB-0012.1, SUB-0016.1, SUB-0005.1/0005.2, and SUB-0039.1; TASK-0099 terminology also needs census. |
| F10 | Important | Registry retains superseded acceptance semantics, including but not limited to TASK-0022, TASK-0035, TASK-0060, TASK-0099/0101/0102/0105. Literal HTML/TSV/provenance checks enforce historical text. |
| F11 | Important | Planned runners include nonexistent `asp-parsers`/`asp-worker`, future Go module paths, non-tieable `cargo fuzz`/argument-bearing scripts/docs, and TASK-0106's vacuous generic `vendorpin verify -all`. Census all 117 entries. |
| F12 | Important | D5 activation at TASK-0023 needs an explicit trigger/sequence ruling; moving it wholesale to TASK-0020 can deadlock dependencies. Root-`policy/`-only `notrun` also misses alternate bundle paths (F18). |
| F13 | Important | D9 resolves early TASK-0082 design but not TASK-0092 invariant-fixture timing required by v2 §6 before dependent R1 work. |
| F14 | Important | Implementer template hardcodes obsolete workspace, branch, model identity, and session trailer, and omits current playbook/master-skill/governed-Cargo instructions. |
| F15 | Minor | Required-check/dependency docs retain stale Rust-test and A4-R4 CLI-exemption statements. |
| F16 | Critical | Midpoint A/B/C is unrecorded; 6/41 statuses are not 6 evidenced completions; budget, task-anchor, and run-cap controls block unauthorized continuation. |
| F17 | Important | `main` protection is configured but no live promotion from `develop` has demonstrated the protected path; disclosure alone does not close the criterion. |
| F18 | Important | `bootgate notrun policy-delta policy` checks only root `policy/`; alternate executable bundle paths can bypass the intended fail-closed behavior. |
| F19 | Important | Four passing evals belong to in-progress tasks; their scope must be reconciled in the evidence manifest without automatic demotion or promotion. |
| F20 | Minor | Volatile counts and unnecessary new document layers can reintroduce stale-count review defects; use dated evidence pins and minimize new records. |
| F21 | Important (subsequent, 2026-12-21; post-census) | `eval-promotion` exits 2 on the first `develop→main` promotion when merge-base `main` lacks `eval/index.json`, so protected `main` is unpromotable. Fix initial-registration handling after TASK-0097, then run a fresh green promotion probe. See `docs/sdd/remediation-2026-12-19/f21-addendum.md`. |

## Phase 0A — Pre-intake Authorization and Clean Census Workspace

**Status: completed 2026-12-20** (authorization record and clean census at `f94ed19`); the checkboxes below are retained as historical plan text.

- [ ] Obtain the owner's verbatim **pre-intake** authorization for read-only census only, naming the investigator's planned provider instance/model ID/family from the owner-adopted family map, exact run count, task/fixture charging anchor, and budget bucket. Include permission for the local plan commit and census-worktree creation, and for any fetch, each recorded as a local Git write. This authorization does not approve remediation, task dispatch, board writes, push, or merge; those remain for Phase 1.
- [ ] After that authorization, finalize and commit the plan locally on `docs/remediation-gap-plan` (no push), then create a clean census worktree at that local commit. Record the separate `develop` base pin and preserve the draft; if the plan is not committed, use a controller-approved scratch copy outside the repository and do not claim a clean target worktree. Record the commit and `git worktree add` as local writes requiring the user's instruction.
- [ ] Distinguish remote read-only inspection (`git ls-remote`, `gh api` GET, read-only `projectsync diff/verify`) from `git fetch`, which writes local Git refs. Record any authorized fetch as a local ref mutation; do not describe it as read-only. After investigator handback, record executed model/session and verify them against the cataloged seat and owner-adopted family map before counting the investigation as independent.

## Phase 0 — Clean-Tree Re-census and Independent Verification

**Status: completed 2026-12-20** (report committed `f94ed19`, SHA-256 `952927d7…`); checkboxes are retained as historical plan text.

**Files:** no repository writes in the clean census worktree. Store the investigator's scratch report in the controller-approved scratch directory outside the repo; commit it only after owner intake.

- [ ] After Phase 0A authorization, inspect fresh pins for `develop`, `main`, relevant remote topic branches, and any open PR using `git ls-remote`/`gh api` GET; record local/remote divergence, other-agent branches, and worktrees. If a fetch is separately authorized, record its local ref writes. Classify each F-item `STILL LIVE`, `CHANGED`, `ABSORBED`, `MOOT`, or `UNVERIFIED` per remediation-cycle Step 0.
- [ ] Assign one fresh investigation-only agent, independent of the implementer and finding author, to trace/reproduce each still-live claim. Record `CONFIRMED`/`PARTIALLY CONFIRMED`/`REFUTED`, independent severity, and proof level (`E2E-reproduced`, `unit-reproduced`, `log-verified`, `trace-only`).
- [ ] Re-list current CI jobs/checks/review threads and Project #6 items/fields. Distinguish Actions checks from skipped external reviews and owned from foreign/unmanaged board items. Verify PR #24 as 17 successful Actions checks plus one skipped Sourcery review.
- [ ] Census all 117 registry entries for superseded semantics, actual/future package and module paths, non-tieable runner forms, and passing entries attached to in-progress tasks. Verify actual Rust package names from `rust/*/Cargo.toml` and Go module paths from `go.work`/every `go.mod`.
- [ ] Verify F08 directly from `docs/sdd/REVIEWS.md` and task reports, not grep absence. Verify TASK-0006's count from primary records; retain 7-versus-8 as unresolved unless the investigator proves otherwise.
- [ ] Return the re-censused bundle for owner ruling. `trace-only` confirmations require executed reproduction before design; changed/absorbed/moot items are re-planned, not executed verbatim.

**Exit:** every candidate finding has a current verdict, proof level, severity, and evidence path; repository worktree remains clean.

## Phase 1 — Owner Ruling on the Verified Bundle

**Files:** create one dated decision record under `docs/sdd/` only after the owner supplies the ruling; preserve verbatim owner text and channel.

### 1A — Urgent midpoint and scope ruling (due 2026-12-21, day 6)

- [ ] Record the owner's midpoint choice: **A** vertical-slice re-scope, **B** extended box with a new denominator, or **C** recorded override. No default and no agent-authored choice. Day 7 is 2026-12-22; day 15 is **2027-01-01** under the confirmed Monday–Friday, no-holiday convention.
- [ ] Attach the exact scope matrix for A/B/C: included tasks, excluded/parked tasks, denominator, calendar, required safety gates, and expiry/review date. Phases 2–5 execute only the authorized slice; full-roadmap work is not implied by A.
- [ ] Adopt and record the model-ID/pattern→family map used for every later seat, including provider-hosted cases where provider is not family. Flag any model absent from the live catalog as non-existent; do not improvise a mapping. Refresh this map in each later ruling when the catalog changes.
- [ ] Assign the remediation bundle's task/fixture anchor and charging bucket. Record exact allowances for investigator, implementers, reviewers, panelists, judge, validator, and re-reviews. Include TASK-0003's disposition and TASK-0006's verified count; authorize any additional TASK-0001/0002/0004/0005/0006/0008 runs individually (TASK-0008 needs at least implementer + reviewer, not one run).

### 1B — Technical and authority rulings after verification

- [ ] Rule on future Rust crate and Go module/package naming, workspace membership, and the locked-workspace contract before any registry runner edit. Decide whether current `parsers`/`worker-runner` names, new crates/modules, or another owner-specified naming scheme governs each future target; do not infer names from planned registry text.
- [ ] Rule on D5's exact activation trigger and dependency-safe sequence, including the root-`policy/`-only blind spot. Do not move TASK-0023 wholesale before TASK-0020/0021; distinguish fixture-only work from shipped executable bundle/signing paths.
- [ ] Rule on TASK-0082's code-adjacent design-only scope, brief/ledger/eval anchor and budget bucket, and TASK-0092's required fixtures before dependent R1 work. State which prior-release modeling artifacts satisfy R1 entry; OD-1 remains an owner input.
- [ ] Board route (supplemental ruling recorded 2026-12-21): owner selected **TDD `projectsync` expansion** (authoritative sources, call-budget proof, same-invocation computed-set allowlist comparison before writes). This supersedes the earlier owner-performed default; reverting to owner-performed corrections requires a new dated owner ruling. No board mutation is authorized yet; expansion code/allowlist/dispatch still requires Phase 1B/4 design approval and separate owner authorization.
- [ ] Decide whether a non-merged `develop`→`main` promotion drill is authorized and when; otherwise F17 remains `NOT VERIFIABLE`. Fuzz artifact: supplemental ruling selected **exercise failed-campaign artifact upload on the next separately authorized PR head** (not waiver). PR #27 occurred after that ruling but its head's fuzz-artifact-upload obligation is **UNVERIFIED** (probe PR, closed unmerged); the owner must identify the precise authorized PR/head that satisfies or will satisfy this obligation, or issue a dated scoped waiver.
- [ ] Name the ratification route for the proposed execution plan and any bootstrap exception. Default: no non-bootstrap implementation dispatch before TASK-0097; any earlier exception requires an explicit spec amendment and corrected template first.

**Exit:** verbatim owner rulings name the authorized bundle, scope matrix, run allowances, and every unresolved fork. Unruled items remain parked with re-entry conditions.

## Owner-ruled execution sequence (2026-12-21)

The owner selected Option A (M0-only slice; denominator 12, midpoint threshold 6), accepted TASK-0003's 6-run and TASK-0006's 8-run overruns, confirmed 53 reported before the clarification consultations (controller-derived 57 provisional before the correction re-review and 58 including it, pending ledger reconciliation/owner confirmation; itemized: +1 batch-1 consultation, +2 additional consultations, +1 plan-review run, +1 correction re-review; runs beyond the single authorized batch require ratification/charging disposition), ruled D5 fixture-first with the real gate at TASK-0023, chose TDD board expansion (selected, no mutation authorized), adopted `asp-*` naming (exact rename/add contract pending), chose to include TASK-0082/0092 design work (scope conflict pending), selected reconcile-with-no-bootstrap-exceptions, and ruled: **"Fix F21 as its own reviewed small change after TASK-0097, then run one fresh green promotion probe."** The following ordered sequence is the working execution path, still subject to the remaining owner approvals named in the plan and in `f21-addendum.md`:

1. **Publish records/rulings and small records cluster:** commit supplemental rulings, update `progress.md`/`run-budget.md` with 53→58 provisional pending reconciliation/owner confirmation (itemized: +1 batch-1, +2 extra consultations, +1 plan review, +1 correction re-review; extra runs need ratification disposition) and TASK-0003/0006 dispositions, fix F14 template as the process-document prerequisite (with residue grep and independent review; not a non-bootstrap implementation task), fix F04 table, create reconciliation amendment, provisional manifest skeleton.
2. **Execute M0 chain:** TASK-0008 closure (runs 6 and 7 require individually named prior owner authorization) → 0079 → 0080 → 0097 → 0096 → 0007 if a genuine second pin exists.
3. **F21 fix cluster after TASK-0097:** RED tests for genuine absent base + all negative controls → implement detection/representation → independent reviewers/mutations → merge on owner word.
4. **Fresh green promotion probe:** local preflight, fresh owner authorization, outgoing-text-gate body, draft PR, observe checks, close unmerged, capture F17 evidence. Do not reopen #27.
5. **M0 manifest/validator/tap at day 14–15**, with F17 remaining NOT VERIFIABLE until the green re-probe.

Before step 1 dispatch, the owner must still provide: exact Option A scope matrix (included F-items, calendar, preserved gates, expiry/review date), metric/waiver definition, publication/adoption route for records, F14 template approval, future per-cluster allowances/family map (extend to include all seats used/referenced, including `codex/gpt-6.1-terra` and this session's `opencode-go/iceman-contributor-free` if retained), ratification/charging disposition for the disclosed extra consultation + plan-review runs, PR #27 fuzz-artifact-upload obligation disposition (unverified) / precise next authorized PR head for that evidence, interim board-sync confirmation (no mutation until TDD projectsync expansion authorized/validated), reconciliation of the TASK-0082/0092 "Include design work" selection with the 12-task M0-only slice (artifacts-only vs expanded denominator), the `asp-*` rename-vs-add crate/module fork before registry edits, approval of F21's N6b invalid-parent and head mode checks, and an explicit ruling on whether the F21 investigation basis satisfies Phase 0. No implementation begins before those rulings and the corrected template.

## Phase 2 — M0 Method Chain and Evidence Foundation

**Files:** task briefs/reports under `docs/sdd/TASK-*`, `docs/sdd/progress.md`, `docs/sdd/REVIEWS.md`, and a provisional `docs/sdd/m0-evidence-manifest.md` after owner intake.

- [ ] Close TASK-0008 only within the owner's D8 exception/validator scope and exact run authorization. Do not present later registration as historical pre-registration proof.
- [ ] Dispatch TASK-0079, then TASK-0080, with seats named before dispatch, registered evals, RED before GREEN, and different-family independent reviews. These are A5-R1 bootstrap tasks and may proceed under full eval-first/TDD/review controls before the TASK-0097 method-gate checkpoint; they are not a bootstrap exception.
- [ ] Apply the F14 template correction as a process-document prerequisite in the Phase 3A/records cluster before TASK-0097 (exact file/scope/review recorded). TASK-0097 then audits/applies the corrected template, performs the retroactive bootstrap review, and files defects without backdating. TASK-0097 is the method-gate checkpoint; its own template-audit/application artifacts are process/bootstrap work, not a non-bootstrap feature implementation.
- [ ] Execute TASK-0096 only after TASK-0080 + TASK-0006 and TASK-0097, per A5-R1.
- [ ] Build the provisional M0 manifest with rows for every required task, criterion, and fixture—not only 12 task rows. Use `MET`, `MET WITH OWNER WAIVER (date, scope)`, `NOT MET`, or `NOT VERIFIABLE`, with evidence path/commit for every `MET`.
- [ ] Reconcile passing evals attached to in-progress tasks by scope; do not automatically demote or promote them. Keep TASK-0007 open until a genuine second real pin and freshness disposition exist under D8, with a named post-TASK-0097 route or owner disposition if none is available.

**Exit / checkpoint:** TASK-0097 method-gate audit is complete (or owner explicitly amends the sequence). A5-R1 bootstrap work (the exact A5-R1 bootstrap set is TASK-0001–0008, TASK-0079, TASK-0080; here TASK-0008 closure records per D8, then TASK-0079 and TASK-0080) may run in this phase under full eval-first/TDD/review controls. TASK-0097 is the method-gate checkpoint itself (process/bootstrap audit, not a non-bootstrap feature); TASK-0096 runs only after TASK-0080 + TASK-0006 and TASK-0097, per A5-R1, and is not bootstrap-exempt. No non-bootstrap implementation occurs before the TASK-0097 checkpoint unless separately owner-authorized as an explicit amendment.

## Phase 3 — Separate Remediation Clusters (each with its own PR)

### 3A — Evidence and honesty reconciliation

**Files:** `docs/sdd/remediation-2026-12-19/reconciliation.md`, `docs/sdd/criterion-reconciliation-2026-12-19.md`, `docs/sdd/progress.md`, `docs/sdd/run-budget.md`, `docs/sdd/TEMPLATE-implementer.md` (F14 process-document prerequisite; residue grep + independent review), `README.md`, `AGENTS.md`, `docs/BRANCHING.md`, `docs/deps/REQUIRED-CHECKS.md`, `docs/deps/DEPENDENCIES.md`, and the shared owner-approved amendment under `docs/plans/` created for this bundle.

- [ ] Remove the Tasks-table blank line and correct PR #24 to 17 successful Actions checks plus one skipped Sourcery review. Append current notes rather than deleting history.
- [ ] Reconcile D2/D3 dispositions, TASK-0003 and TASK-0006 counts, reported versus unknown runs, the selected midpoint option, and actual completion evidence.
- [ ] Add dated D4–D8 criterion reconciliation; leave `criterion-ledger.md` byte-identical as the already-labeled historical snapshot.
- [ ] Update operative docs with the census-verified number and scope of matched empty-kernel cross-runner observations, including cancelled/failed legs rather than cherry-picking green runs, current fuzz/eval tooling, the existence of Rust golden-harness tests without a volatile hardcoded count, A4-R4's CLI/gate exemption, and the `main` promotion path status (failed probe PR #27 (created 2026-12-20T06:33Z; recorded 2026-12-21) proved the path is exercisable but blocked by F21; no green protected promotion observed).
- [ ] Keep `AGENTS.md` §3 invariants and §4 language policy byte-identical; limit edits to approved factual status/tooling lines. Minimize new document layers.

### 3B — Spec amendment, registry, and provenance overlays

**Files:** the shared owner-approved amendment under `docs/plans/`; new append-only overlay/provenance files under `docs/sdd/remediation-2026-12-19/`; after RED, `eval/index.json`, `internal/evalcorpus/evalindex_test.go`, `internal/evalcorpus/evalregistration_test.go`, `internal/evalcorpus/runnertie_test.go`, and related fixtures.

- [ ] Write design notes for every confirmed F10–F13/F18–F20 item (F14 is a process-document fix in 3A). Census all registry entries; named examples are not the whole scope. Unresolved package/module or acceptance-semantics forks stop the cluster.
- [ ] Adopt the spec delta before changing fixtures. Use append-only amendment-clause/eval-ID supersession tables mapping exact old runner/assertion text to new text. Keep the breakdown HTML, `docs/sdd/TASK-0008/evals-extract.tsv`, `docs/sdd/eval-registration.tsv`, and criterion snapshot byte-identical; tests consume historical sources plus narrow overlays and provenance addenda.
- [ ] Add narrowness and near-miss tests for every overlay, covering both HTML-card and TSV/pre-registration/provenance checks. Existing Cargo negative tests already reject nonexistent packages and zero-test selectors for passing entries; do not add first-run-green duplicates. Add only tests for new behavior and watch them fail for the stated reason.
- [ ] Apply A5-R4 by distinguishing canonical decision-payload byte identity from independently verified signed envelopes. Resolve TASK-0035 and other identity wording through A4-R7; census TASK-0060/0099/0101/0102/0105 and non-tieable runners rather than assuming the two examples are exhaustive.
- [ ] Resolve future Rust/Go package and module names by owner-adopted spec. Do not blindly rename unimplemented targets to current `parsers`/`worker-runner`, add a third crate without changing the locked workspace contract, or require planned future runners to execute before their tasks exist. Passing entries always require real packages, selected tests, CI coverage, and execution evidence.
- [ ] Keep TASK-0106 unscheduled until its own authorized task brief; then author an artifact-specific RED eval proving wrong/modified NeuroStrata digests fail closed and no `latest` resolution exists. Generic `vendorpin verify -all` is supporting evidence only and currently covers AEP alone.
- [ ] Encode the owner's D5 and TASK-0082/0092 rulings in the amendment and affected task/eval records; changed clauses re-enter eval-first for the delta.

### 3C — TASK-0082/0092 scheduling artifacts

**Files:** create `docs/sdd/TASK-0082/brief.md`, update `docs/sdd/progress.md`, and update the shared amendment/eval provenance overlays.

- [ ] Create the owner-authorized TASK-0082 design-only brief and ledger row with exact code-adjacent type-sketch/fixture scope, eval anchor, seats, and charging bucket; reconcile D9 with v2's prohibition on standalone design documents.
- [ ] Record TASK-0092's fixture prerequisites and placement after TASK-0081/0082 and before TASK-0036/TASK-0051 and R1 entry as ruled. Do not dispatch either task without its own owner authorization and run allowance.

### 3D — Policy-delta alternate-path enforcement (F18)

**Files:** `control-plane/cmd/bootgate/main.go`, `control-plane/cmd/bootgate/main_test.go`, `scripts/ci/bootgate.sh` only as a thin shim if needed, `internal/ciworkflow/ciworkflow_test.go`, `.github/workflows/ci.yml` only when the owner-approved D5 amendment requires it, and `docs/deps/REQUIRED-CHECKS.md`.

- [ ] Write the design note naming the complete owner-approved set of executable bundle paths and the expected fail-closed behavior for root `policy/` and every alternate path. Keep policy logic in Go; shell remains a thin fail-closed shim.
- [ ] **RED:** add bootgate and ciworkflow negative fixtures proving an alternate executable bundle path currently escapes the root-only `notrun policy-delta policy` check. Run `go test -count=1 ./control-plane/cmd/bootgate ./internal/ciworkflow` and preserve the exact failure reason before implementation.
- [ ] **GREEN:** implement the smallest owner-approved path/check change that makes every named alternate path fail closed while preserving the existing root-`policy/` behavior and all prior gate regression chains. Update workflow/text pins only through the adopted D5 amendment; never weaken or delete an existing negative test.
- [ ] Re-run the focused tests, bootgate eval, and full combined gate; record actual output and any path left outside the approved set as a blocking residual.

### 3E — F21 initial-registration handling in the promotion audit (after TASK-0097)

**Files:** `internal/evalcorpus/promote_run.go`, `internal/evalcorpus/promote_run_test.go`; after the fix, append notes to `docs/sdd/panel-followups.md`, `docs/deps/REQUIRED-CHECKS.md`, and `docs/BRANCHING.md`. Full design and P1–P7/N1–N11 (including N6b) matrix: `docs/sdd/remediation-2026-12-19/f21-addendum.md`.

- [ ] **RED:** add `TestEvalIndexPromotion...` cases reproducing the exact PR #27 failure when the base lacks `eval/index.json` (on-disk and off-disk variants) plus negative controls for malformed base/head, wrong modes (symlink/tree/gitlink/executable), invalid non-tree parent (N6b), missing head, unknown revision, base-tip-present squash case (N9; only if the owner approves the tip condition), parseable wrong-mode fixture (N11), and a direct helper-level `ls-tree` error unit test (N10). Run `go test -count=1 ./internal/evalcorpus -run TestEvalIndex` and preserve the failure reason before implementation.
- [ ] **GREEN:** implement presence-aware base **and head** lookup with `git ls-tree -z --full-tree <commit> -- eval/index.json` (the same mode/type and invalid-parent checks apply to both; head is never substituted), substitute an empty schema-v1 index only for genuinely absent merge-base when the base tip is also absent (tip condition pending owner confirmation), keep head absence/malformed errors at exit 2, print the initial-registration stdout note including the resolved merge-base SHA, leave `CheckPromotion` unchanged, and update the file header. No workflow or `ciworkflow` change unless separately approved.
- [ ] Run mutation proofs for any-error-as-absent, dropped `--full-tree`, dropped tip condition, dropped mode/type check, and empty-ls-tree-with-invalid-parent; obtain independent review under operative default 6A (three panelists + judge, different-family, recorded seats) unless a dated owner ruling explicitly authorizes a narrower scope naming replaced controls. Re-review after any fix round.
- [ ] Candidate acceptance requires reviewed RED/GREEN + mutation/regression + gates + judge PASS for the diff. Only after fix merge and separate owner authorization, execute the fresh green promotion probe plan in `f21-addendum.md`: local `evalpromote audit origin/main origin/develop` preflight, fresh owner authorization, outgoing-text-gate body, draft probe PR, observe checks, close unmerged, capture F17 evidence; do not reopen #27. Probe success is operational closure evidence, not a pre-push candidate gate.

## Phase 4 — Project #6 Reconciliation Plan (no mutation yet)

**Files:** create `docs/sdd/remediation-2026-12-19/board-reconciliation.md`; modify `internal/projectsync/*` only if the owner-selected TDD expansion design (supplemental ruling 2026-12-21) is approved for dispatch.

- [ ] Export a read-only census of all 114 TASK and 167 SUB cards, fields, titles, and statuses. Map every discrepancy to an adopted source or `NO AUTHORITATIVE REPOSITORY SOURCE`.
- [ ] Include TASK-0004/0005/0067 milestone tags, completed TASK/SUB statuses, SUB-0005.1/0005.2, SUB-0039.1, TASK-0099 terminology, missing TASK-0106–0114 metadata, and eval-registration release tags that conflict with A2 milestones. Do not infer subtask completion from parents or invent missing Size/Language/Milestone values; compound A2 milestones may not fit single-select fields.
- [ ] Respect A4-R11 and the current mutation contract: docs are authoritative for plan/task fields, the tracker owns finding bodies, existing titles/bodies are not rewritten by `projectsync`, and SUB statuses have no repository source. Any title/body or multi-field expansion needs a separate owner-approved schema and TDD design.
- [ ] Prove the GraphQL/R0 call budget before any expansion. Preferred route is the owner-selected TDD `projectsync` expansion (supplemental ruling 2026-12-21; no mutation authorized). If budget/authoritative source is insufficient, leave a dated residual disclosure instead of mutating.
- [ ] Produce an exact proposed mutation allowlist bound to authoritative ledger content hashes, not a not-yet-existing merge SHA. Re-derive and reapprove it at the actual post-merge pin because squash/rebase changes commit IDs. Include operation, stable item identity, field ID/name, and expected from/to values. For creates, use the stable title/identity because no item ID exists yet; map returned item IDs afterward. The current formatted diff and separate `apply` invocation do not bind this allowlist, so they are insufficient by themselves.
- [ ] For the owner-selected TDD expansion, add a tested `apply --allowlist FILE` (or equivalent) that fetches and computes the plan in the same invocation, compares the actual computed mutation set and allowlist hash before the first write, and aborts on any mismatch. Handle create-ID mapping, partial failures, and unconfirmed creates without automatic retry; re-census before resume. Disclose any remaining fetch/write race even with this mechanism. If owner later re-rules to owner-performed corrections, record residual inspection/write race explicitly and require independent before/after readback; never make unbound `projectsync apply -apply` safe for agent execution.
- [ ] **Interim board-sync disposition (until expansion is authorized/validated):** no board mutation. Reconcile ledger/docs first; record board drift as residual with read-only before/after census. Do not claim M0 reconciliation closed by ledger changes alone while Project #6 remains unsynced.

**Exit:** an owner-reviewable board plan exists. No board mutation has occurred.

## Phase 5 — Completion Evidence and Separately Authorized Task PRs

- [ ] Finalize the M0 manifest with criterion/fixture rows and exact evidence paths. Fresh scoped reviews may credit current-tree behavior only with mutation proof and prior run authorization; historical process gaps remain `NOT VERIFIABLE` unless the owner waives them by criterion, date, and scope.
- [ ] Obtain owner dispositions for TASK-0001/0002/0003/0004/0005/0006 evidence and run gaps. Do not backdate seats, reviews, or handbacks.
- [ ] Dispatch TASK-0113/0114 independent build-lane reviews and any remaining authorized M0 tasks as separate PRs with separate eval-promotion attribution. Never bundle multiple task completions or eval promotions into one remediation PR.
- [ ] Keep TASK-0106–0111 unscheduled unless each receives its own brief, seats, artifact-specific eval, and owner run authorization.
- [ ] Exercise the failed-fuzz GitHub artifact-upload path on the actual PR head identified by owner ruling (supplemental ruling selected exercise on next separately authorized PR head; PR #27 disposition is UNVERIFIED and must not be assumed compliant), or record a dated owner waiver with scope and re-entry condition. A local 76/0 result is not upload evidence and disclosure alone does not close the criterion.
- [ ] Run the `main` promotion drill only after the F21 fix merges and fresh owner authorization is given (probe #27 failed 2026-12-20); otherwise carry F17 as `NOT VERIFIABLE` in the manifest.

## Phase 6 — Candidate Gate, Panel, Judge, Push, and Post-merge Sync

### 6A — Candidate gate and independent review per PR

- [ ] Re-pin the base and candidate head; abort on movement. Run focused RED/GREEN and regression chains, then the combined gate serially: Go vet/test in every workspace; governed Rust test; governed bootstrap; doclint; vendorpin; skillindex; applicable evalpromote audit; registry/overlay narrowness tests; and read-only board diff against the **expected** candidate diff.
- [ ] Do not require zero board drift for an unmerged candidate whose ledger intentionally changed. Record the expected diff instead, together with the interim no-mutation board residual (Phase 4). Zero-drift verification belongs after the relevant merge.
- [ ] Empanel three fresh, different-family panelists serially: code/spec correctness and non-regression; first-hand testing/RED validation with gate re-run; disclosure and PR-body accuracy. Each rules CLOSED/NOT CLOSED per finding with evidence and recorded provider/model/session.
- [ ] Empanel one fresh supreme judge, independent of force and panel, to spot-check the diff and rule per finding plus overall PASS/FAIL and exact push conditions. Any NOT CLOSED/FAIL returns to design; no push around the verdict.
- [ ] **Candidate acceptance vs operational closure:** a fix PR may be pushed only after all candidate-scope findings are CLOSED and judge PASS for the reviewed diff (RED/GREEN, mutation/regression, gates, disclosure). Findings whose closure requires post-merge evidence (protected promotion probe, post-merge board readback/verify, artifact upload on a later PR head) remain `PENDING OPERATIONAL VERIFICATION` / `NOT VERIFIABLE` until that separately authorized post-action evidence exists; they do not block the fix PR when the candidate acceptance criteria are met and the residual is recorded explicitly.

### 6B — Separately authorized push/PR, merge, and board sync

- [ ] Only after all candidate-scope findings CLOSED + PASS and separate owner authorization, push the exact judged commits and open/update only the authorized PR. `ci-required` runs on PRs, so observe PR CI and reviews; a topic-branch push alone is not gate evidence.
- [ ] Merge only on the owner's explicit word. After merge, inspect the new `develop` pin using `git ls-remote`/`gh api` GET, or record an authorized `git fetch` as a local ref write. Re-derive the allowlist from the merged ledger content hashes and run `projectsync diff`; inspect the exact expected mutations. For owner-performed corrections, record the residual race and independently read back every changed item/field. For an approved tool expansion, require the same-invocation computed-set/allowlist comparison from Phase 4 immediately before any owner-authorized `apply`; an earlier formatted diff alone never authorizes writes.
- [ ] Run `projectsync verify` after the relevant merge and require zero drift for the owned projection. Report residual foreign/unmanaged discrepancies explicitly; never mutate the board before merge to make a candidate gate green.
- [ ] Record post-push CI and review state honestly, including reviewer-unavailable states. M0 tap occurs only after the manifest, independent M0 validation, post-merge board/ledger verification, and the owner's explicit tap.

## Test Plan

1. **Historical immutability:** against the verified base, require empty diffs for the adopted breakdown HTML, execution plan v2, A4/A5 amendments, `docs/sdd/TASK-0008/evals-extract.tsv`, `docs/sdd/eval-registration.tsv`, and `docs/sdd/criterion-ledger.md`. Use explicit file lists, not wildcards that include new amendments.
2. **Overlay non-vacuity and narrowness:** `go test -count=1 ./internal/evalcorpus`; run HTML-card, TSV pre-registration, provenance, runner-tie, and new overlay near-miss tests. Prove each new test fails on pre-fix code for the stated reason; do not count existing negative tests as new RED evidence.
3. **Passing-eval execution:** for every promoted entry, execute its exact runner at the candidate head and preserve output. Static `CheckRunnerTies` is necessary but not sufficient; it never executes tests.
4. **Template residue:** grep `docs/sdd/TEMPLATE-implementer.md` for `/home/user`, `kind-cori-qaqiai`, fixed session URLs, and hardcoded model identities; expect zero hits. Verify playbook/master-skill/governed-Cargo instructions are present.
5. **Documentation:** `go run ./cmd/doclint`, `git diff --check`, and reviewer inspection that `AGENTS.md` §3/§4 and adopted historical files are unchanged. Avoid volatile test-count claims in operative docs.
6. **Full gate:** from a fresh ungoverned parent, run `~/.local/bin/agent-safe bash scripts/eval/bootstrap.sh` from the repository root, and run `~/.local/bin/agent-safe cargo test --locked --offline` from `rust/` (separate working directory; do not use `--manifest-path`). Inside a governed session, verify dispatcher resolution first and never nest `agent-safe`. Run all Go workspace vet/tests, vendorpin, skillindex, and applicable evalpromote audits serially.
7. **Board:** read-only census and diff before/after; exact operation/identity/field/from/to allowlist and call-budget proof. For tool expansion, test same-invocation computed-set comparison, create-ID mapping, mismatch abort, partial failure, and no automatic retry. For owner-performed corrections, disclose the residual race and independently read back every change. Post-merge verify zero owned drift and explicit residual foreign/unmanaged report; never use zero drift alone to prove unmanaged subtask titles/statuses were corrected.
8. **Governance:** every dispatch/panel/judge/push record contains base pin, owner ruling quote/date/channel, task/fixture anchor, charging bucket, planned seat provider/model/family from the owner-adopted map, and post-handback executed model/session verification. Missing any field, an absent catalog model, or an unavailable/ambiguous family mapping blocks execution; a post-dispatch mismatch invalidates independence.
9. **F18 alternate paths:** `go test -count=1 ./control-plane/cmd/bootgate ./internal/ciworkflow` with RED evidence for the root-only escape, then GREEN evidence for root `policy/` and every owner-named alternate executable bundle path. Run the bootgate eval and full gate afterward; any unapproved path remains a blocking residual.

## Acceptance Criteria

- Every F-item has a fresh census classification, verification verdict/proof/severity, and verbatim owner disposition; changed or absorbed items are not executed from stale assumptions.
- Operative docs distinguish current state from dated history; adopted plans and historical evidence snapshots remain byte-identical.
- Registry assertions/runners match the amended spec through narrow overlays; passing entries have real packages, selected tests, CI coverage, and execution evidence.
- Board changes occur only after merge through the authorized one-way route with same-invocation computed-set comparison or an explicitly disclosed owner-performed residual race, exact allowlists, call-budget proof, and independent readback; foreign/unmanaged limitations remain disclosed.
- Midpoint, run-cap, task-anchor, D5, D8, D9/D10, F17, and board-scope rulings are recorded before dependent dispatch/mutation.
- M0/R0/R1 gate claims come only from completion records and stage manifests, never from this plan, status words, or CI alone.
- Each PR has its own candidate gate, panel, and judge; all candidate-scope findings are CLOSED/PASS before authorized push. Post-merge-only evidence (promotion probe, post-merge board verification, later artifact-upload evidence) is recorded as pending operational verification/NOT VERIFIABLE until separately authorized and observed; it is never claimed closed by the fix PR alone. Post-merge CI, reviews, and board verification are reported accurately.

## Finding → Phase → Closure Comparison Matrix

A finding closes only as `CORRECTED` against the complete comparison below, `OWNER-WAIVED (date, scope)`, or `OUT-OF-SCOPE (disclosed residual)`. `NOT VERIFIABLE` remains blocking where required. Zero board drift alone never proves an unmanaged title/status was corrected.

| ID | Phase | Expected artifact | Pass/fail comparison | Residual disposition |
|---|---|---|---|---|
| F01 | 2, 3A | Shared amendment plus current reconciliation | Reviewer judgment: operative records cite the new amendment; old proposal remains byte-identical and labeled historical | Owner ratification pending = open |
| F02 | 4, 6B | Full 114 TASK/167 SUB census and owned-projection report | Every owned field matches its adopted source; foreign/unmanaged counts and residuals are explicit | Out-of-scope fields listed individually, not hidden by zero drift |
| F03 | 0, 1A, 3A | Verified run ledger and owner disposition | Arithmetic reconciles each task and total; TASK-0006 owner disposition accepts 8-run count/overrun as dated exception (scope limited to TASK-0006 CI/gate fix rounds) while historical reconstruction remains unresolved where records conflict; unknown runs stay unknown | Historical reconstruction remains NOT VERIFIABLE where primary records conflict; no additional TASK-0006 runs authorized |
| F04 | 3A | Repaired `progress.md` Tasks table | Markdown renders one table and `projectsync plan` returns identical 17 task statuses | None |
| F05 | 3A | Dated D4–D8 criterion reconciliation | Every changed criterion cites current evidence; historical ledger diff is empty | Historical gaps remain labeled NOT VERIFIABLE |
| F06 | 3A | Honesty-doc diff and CI evidence pack | PR #24 reads 17 success + 1 skipped; reproducibility text includes green and cancelled/failed legs and empty-stub scope; tooling lists are complete | Unobserved runs remain unclaimed |
| F07 | 1B, 3C | TASK-0082 brief/ledger/eval anchor and OD-1 decision record | Reviewer judgment: brief has code-adjacent scope, seats, budget, and dependency order; OD-1 is named or explicitly open | OD-1 unnamed blocks R1 entry |
| F08 | 0, 2, 5 | Criterion-level evidence manifest and owner dispositions | Every MET has path/commit; fresh reviews cover current tree only; historical process gaps have criterion-scoped waivers or remain NOT VERIFIABLE | Missing historical proof is never repaired by a fresh review |
| F09 | 4, 6B | Exact live title/status readback for every affected SUB/TASK | Each affected live title/status equals the adopted source or has a named owner waiver; independent readback covers unmanaged items | Any unwritable field remains OUT-OF-SCOPE with owner disclosure |
| F10 | 0, 3B | Registry-wide semantics census, amendment, and overlays | Every confirmed old assertion maps to exact new text; HTML/TSV/provenance historical diffs are empty; overlay near-miss tests fail | Unmapped entry remains open, not silently accepted |
| F11 | 0, 1B, 3B, 5 | Package/module ruling and runner census | Planned runners match the adopted future contract; every passing runner has real package/test/CI coverage and execution output; TASK-0106 has artifact-specific RED/GREEN evidence | Future/unimplemented runners stay planned; vacuous proof blocks promotion |
| F12 | 1B, 3B | Dependency-safe D5 amendment and sequence test | Reviewer judgment plus dependency-graph check: no 0020/0021/0023 cycle; fixture-only and shipped-path triggers are explicit and tested | Unresolved trigger blocks affected policy work |
| F13 | 1B, 2, 3C | TASK-0092 fixture/scheduling record | Reviewer judgment: required fixtures precede TASK-0036/0051 and R1 entry as ruled; dependency review cites v2 §6 | Missing fixtures block dependent R1 work |
| F14 | 1B, 3A, 2 | Corrected implementer template (process-document prerequisite) + TASK-0097 audit | Residue grep returns zero; playbook/master-skill/governed-Cargo instructions are present; family-check record is complete; TASK-0097 audits/applies template before non-bootstrap implementation | Stale template blocks implementer dispatch; F14 fix is process-doc work, not non-bootstrap implementation |
| F15 | 3A | Required-check/dependency doc diff | Rust harness tests are described without volatile counts; A4-R4 CLI/gate exemption matches the adopted ruling | None |
| F16 | 0, 1A, 3A | Midpoint A/B/C record and scope/run matrix | Owner verbatim choice, date, denominator, calendar, task anchor, and per-seat allowances exist before dispatch | No ruling = no dispatch; midpoint trigger remains open |
| F17 | 1B, 5 | Promotion-drill record or manifest limitation | Authorized drill proves the protected path, or the row remains NOT VERIFIABLE with owner disposition | Disclosure alone does not close |
| F18 | 1B, 3D | Alternate-bundle-path bootgate negative fixture produced in Phase 3D | Root `policy/` and every owner-named alternate executable path fail closed in RED/GREEN bootgate/ciworkflow tests; dependency-safe D5 test passes | Unchecked path remains a blocking gap |
| F19 | 0, 2, 5 | Passing-eval/in-progress-task scope reconciliation | Each of the four entries has task/eval scope and evidence mapped; no automatic status change | Unexplained scope mismatch blocks affected gate credit |
| F20 | 3A | Minimal document-set diff and dated evidence pins | Reviewer judgment: no volatile test counts or duplicate current-state records; each new record has one owner and purpose | Extra layers are removed or justified by owner review |
| F21 | 1B, 3E, 5, 6B | Approved F21 addendum, RED/GREEN fix PR, mutation/review record, fresh green probe evidence | **Candidate acceptance (before push/merge of fix):** absent-base and negative tests match P1–P7/N1–N11 (including N6b), mutation proofs pass for stated reasons, focused/full gates green, and independent review/judge PASS on the reviewed diff. **Operational closure (after fix merge, separate owner authorization):** fresh draft probe goes green on required checks and closes unmerged. | Initial-registration path exercised only once live; later merge-base-present promotions remain untested and F17 stays NOT VERIFIABLE until the post-merge probe succeeds. Candidate acceptance does not close F17/F21 operationally. |

## Plan Review Record

- Feasibility analyst: **FEASIBLE-WITH-CHANGES** — required midpoint/run budgeting, criterion-level evidence, phase order, TASK-0097 sequencing, dependency edges, and board allowlists.
- Risk assessor: **FEASIBLE-WITH-CHANGES** — required verbatim owner rulings, charging anchors, no ad hoc board writes, append-only supersessions, re-pinning, and mechanical checks.
- Devil's advocate: **INFEASIBLE** on the initial draft — identified post-apply/pre-merge verify deadlock, omnibus PR attribution, method-gate ordering, missing registry/board mechanics, D5/D9 gaps, and shell-governance errors.
- Controller adjudication: accepted the valid structural findings and rewrote the plan. Rejected the claim that new `PLAN` files automatically create board items (live `projectsync diff` remained 0/0 with the draft present). Did not adopt an unverified TASK-0006=8/52 total; the primary ledger explicitly leaves 7-versus-8 unresolved. Did not hardcode volatile Rust test counts.
- Independent reviewer (provider `codex`, model `gpt-6.1-terra`, OpenAI): **REJECTED** on the refined draft — required pre-intake authorization/clean census workspace, a mutation-bound board allowlist, per-finding closure comparisons, executable family checks, the 2027-01-01 day-15 correction, and commit-attribution clarification.
- Scoped re-check (provider `claudeAgent`, model `claude-sonnet-5-5`, Anthropic, fresh session): **APPROVED-WITH-CHANGES** — confirmed Phase 0A, board mechanism, calendar, and commit-rule fixes; required an F18 producing cluster and pre/post-dispatch family-check ordering with an owner-adopted family map. Those required text fixes and the minor content-hash/fetch/provider-format corrections are applied in this final revision. The re-check used the same model as the earlier risk assessor but a separate fresh session. Any edit after that verdict invalidates its file pin, so this final revision is not represented as independently re-approved.
- Recorded planning seats and families: controller/drafter provider instance `opencode`, model ID `console-mistral/mistral-5-flash` (Mistral); feasibility `codex`/`gpt-6.2-sol` (OpenAI); risk `claudeAgent`/`claude-sonnet-5-5` (Anthropic); devil's advocate `antigravity`/`gemini-4-carbon` (Google); independent reviewer `codex`/`gpt-6.1-terra` (OpenAI); scoped re-check `claudeAgent`/`claude-sonnet-5-5` (Anthropic, fresh session). These records establish family separation from the Mistral drafter; future dispatches must repeat the pre/post-dispatch live-catalog and owner-adopted-family-map checks rather than relying on this historical list.
- 2026-12-21 post-review correction pass (this revision): updated-candidate drafter/controller seat `opencode-go/iceman-contributor-free` (provider/model ID as reported by harness; **family UNMAPPED** in the owner-adopted map). Plan reviewer: `codex/gpt-6.3-astra` (T3 delegated task, requested model recorded; executed-model field unset and no session ID captured → **not counted as independent gate credit** until seat/session are verified; its family IS mapped as OpenAI in `phase-0a-authorization.md`; what is missing is executed-model/session verification and the drafter's family entry). Correction re-reviewer: `antigravity/gemini-4-neon` (executed `gemini-4-neon-high`, Google family; not yet in the owner-adopted family map → map addition required before family-independence credit; session `d5601f6c-f302-4fea-a8e9-d9b7777662fa`). Consultation runs recorded: Sonnet 5.5 batch 1 (1, authorized by standing instruction), Sonnet 5.5 batch 2 (1), GPT-6.1 Terra blocker probe (1) = 3 after the 53 baseline; plus 1 plan review and 1 correction re-review = provisional reported spend 58. Runs beyond the single authorized batch-1 run are disclosed but require owner ratification/charging disposition before gate credit. This revision is not independently re-approved.

## Execution Handoff

This document is a plan, not authorization to execute. Phase 0A pre-intake authorization and the clean census workspace are complete, and Phase 0 verification was completed and committed on 2026-12-20 (`f94ed19`). Next: complete the remaining Phase 1 owner rulings and the correction/re-review of this plan. Recommended execution mode: **subagent-driven**, with a fresh implementer and different-family reviewer per cluster because the spec, registry, evidence, and board surfaces share governance constraints and a mistake could falsify gate evidence.
