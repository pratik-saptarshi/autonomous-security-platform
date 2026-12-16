# M0 → R0 → R1 execution plan (revised after adversarial review)

Status: **PROPOSED for owner ratification (2026-12-16).** Revision of the 2026-12-16 draft
after a five-seat adversarial panel (feasibility/dependencies, architecture/invariants,
security/governance, testing/acceptance, devil's-advocate/risk). It edits no adopted plan
document in place. Pending rulings are batched in
[`docs/sdd/owner-decisions-2026-12-16.md`](../sdd/owner-decisions-2026-12-16.md).

Baseline: `origin/develop` at `5ba95f4` (TASK-0004 merged via PR #21). **PR #22
(`feat/task-0005-fuzz-infrastructure`) is OPEN and CONFLICTING** because it contains the
pre-squash TASK-0004 lineage under a merged squash; TASK-0005 is not on `develop` until
PR #22 is restacked and merged. Evidence and run-budget policy for this plan are in
[`docs/sdd/evidence-and-gates.md`](../sdd/evidence-and-gates.md) and
[`docs/sdd/run-budget.md`](../sdd/run-budget.md).

## 0 · Gate evidence and completion records (binding policy)

A stage can be credited only from a controller-authored **task completion record** containing
spec anchor, base..head commits, eval/RED/GREEN evidence, reviewer seat/verdict, run count,
and `not verified` limits. A passing registry status, a ledger word or a summary alone is
never a completion record. `MET`, `MET WITH OWNER WAIVER (date, scope)`, `NOT MET` and
`NOT VERIFIABLE` are recorded per criterion in a stage evidence manifest (see
`docs/sdd/evidence-and-gates.md`). Platform signed Receipts are distinct and do not exist
until TASK-0022/0025.

## 1 · Stage 0 — Stabilize state (before any further task dispatch)

1. **Restack PR #22, do not content-merge the old TASK-0004 lineage.**
   - Confirm the current PR #22 head/base and that the baseline pre-TASK-0005 commit's tree
     equals `origin/develop` (`git diff --stat origin/develop <base>` empty; currently
     `eb146c1`).
   - Preferred: `git rebase --onto origin/develop <base> feat/task-0005-fuzz-infrastructure`.
     Verify the residual exactly matches TASK-0005: `git diff --name-only origin/develop..HEAD`
     contains only TASK-0005-owned paths; `git diff origin/develop..HEAD -- rust/` is empty;
     record before/after tree and diff deltas. Re-run Go/Rust/bootstrap/promotion and
     approval checks; get a scoped independent review of the restacked residual. Pushing a
     rewritten branch needs the owner's explicit word (D1).
   - Alternative if rewrite is declined: create a fresh branch from `origin/develop` with
     only TASK-0005 commits/delta, prove the same residual properties, review it, and close
     #22 as superseded.
   - Exercise the failed-campaign CI artifact path on GitHub at the actual pushed head
     (planted crasher fixture or controlled probe), or record it as an explicit gate
     limitation; a local 76/0 result is not GitHub upload evidence.
2. **Sync Project #6 only after the merged/restacked ledger is authoritative.** From clean
   `develop`: run `projectsync diff` and inspect exact updates, then
   `projectsync apply -owner OWNER -project 6 -apply`, then `verify`. Expect TASK-0004 →
   Done after #21 and TASK-0005 → Done after #22; verify no unintended updates. Decide D11
   on the six missing cards (TASK-0106–0111; board currently has 108/114 tasks).
3. **Reconcile the budget and midpoint before dispatching Stage 0/1 work.** Reported charges:
   **39 on develop** (27 original + TASK-0004 12); **51 including pending PR #22**
   (TASK-0005 12), leaving **at most 113 conditional runs** before unknown charges. TASK-0004
   and TASK-0005 each used 12 runs against the ≤4 cap; obtain owner disposition (D2).
   Enforce: **no fifth run of a task without a prior dated owner ruling in the ledger**;
   overruns never authorize later overruns; unknown/unattributed work is unknown, not zero.
   Owner confirms the working calendar/cutoff and pre-agrees, by day 6 (assumed
   2026-12-21), one midpoint option: (A) a vertical-slice re-scope, (B) extend the box with
   a new denominator, or (C) continue with a recorded override. Stop/re-scope triggers:
   fewer than 21 of 41 core tasks with evidenced completion records, or 124+ core runs with
   CAP-0 incomplete; exactly 123 is 75%; unknown spend does not clear either trigger.

## 2 · Stage 1 — Finish M0 (12 core tasks) and pass M0 exit

Core M0 per A5-R1: TASK-0001–0008, TASK-0079, TASK-0080, TASK-0096, TASK-0097.
TASK-0103, TASK-0106, TASK-0110 and TASK-0112–0114 are build-lane obligations tracked
separately; they do not change the 12-task core inventory.

| Task | Current / required closure evidence |
|---|---|
| 0002, 0003, 0004 | Complete. Retain completion records; TASK-0004 is a M0 task per A4-R3/A5; selector/registry promotion evidence already merged in #21. |
| 0005 | Complete on PR #22 only. Restack and merge; exercise/record CI retention and `eval/fuzz/budget-run` acceptance. No live decoder fuzz claim (A5-R1 split). |
| 0001 | In progress. Fresh clean-clone offline build evidence (root + workspace modules, exact commands/output), main promotion/protection evidence, and SUB-0001.4 reproducibility evidence: a recorded comparable run or explicit dated owner disposition (D6). No criterion closes by a ledger word. |
| 0006 | In progress. Record live branch-protection evidence; close SUB-0006.2 boot-gate wiring; resolve SUB-0006.1 overlap/vet duplication by owner disposition (D7); policy-delta disposition D5 (dated, bounded bootstrap-only deferral if chosen; real policy gate before first policy/bundle path). |
| 0007 | In progress. Second real pinned tree (SUB-0007.1) with source/artifact/digest/provenance limits; decide TASK-0106 as carrier if applicable; schedule freshness record or explicit waiver (D8). |
| 0008 | In progress. Retention of historical pre-registration and same-PR discrepancies with dated owner disposition; exercise base/head promotion audit and validator (D8); no backdating. |
| 0079 | After 0001: context map + `GLOSSARY-MAP.md`; `eval/model/glossary-map-coverage`. |
| 0080 | After 0079: per-context `GLOSSARY.md`; `eval/model/glossary-completeness`. |
| 0097 | After 0079 + 0008, **before 0096**: pillar-gate templates; apply templates retroactively to the bootstrap set (0001–0008, 0079, 0080) and file defects; include CAP-10 INTERNAL fixture-anchor positive/negative cases. |
| 0096 | After 0080 + 0006: terminology lint; `eval/model/terminology-lint`. |
| Build-lane parallel closure | TASK-0113 independent real-pin rebuild comparison; TASK-0114 independent routing review against A3 §4; record TASK-0112 complete exception; D9/D10 profile decisions as applicable. |

Every task brief names implementer and reviewer seats **before dispatch**; TDD/eval-first
with RED before GREEN; separate-family reviewer; max five fix rounds then adjudication; ≤4
runs/task unless prior owner ruling. Wave M0-1: PR #22 restack/merge + 0001/0006/0007/0008
closure. Wave M0-2: 0079 → 0080 → 0097 → 0096.

**M0 exit gate:** stage evidence manifest (per `docs/sdd/evidence-and-gates.md`) showing
12/12 core tasks `MET` or dated owner waiver; eval registry/M0 evals verified; D2–D8
resolved; fresh clean-clone offline bootstrap result recorded (expectation derived from
the actual tree, not hard-coded); live `ci-required` protection evidence and main
protection disposition; board/ledger sync verified; budget/midpoint ruling recorded;
README/AGENTS/deps docs honest; independent M0 validator verdict; owner tap M1.

## 3 · Stage 2 — R0 foundation (41 core tasks), then R0 exit

R0 core = 41 tasks:
- **M0 (12, above):** 0001–0008, 0079, 0080, 0096, 0097.
- **M1 (9):** 0009, 0010, 0011, 0012, 0013, 0014, 0081, 0086, 0093.
- **M2 (12):** 0015–0024, 0085, 0094.
- **M3 (8):** 0025–0030, 0084, 0091.

### Dependency joins (must not be flattened)

- `0002 → 0009 → 0010`; `{0004, 0009} → 0011, 0012, 0013`; `0086 → 0093`; `{0010, 0093} → 0014`;
  `0079 + 0080` precede all domain modeling sessions.
- Modeling precedes implementation: `0081` before TASK-0031 (R1); `0086 + 0093` before
  `0014`; `0085 + 0094` before `0020/0021/0023`; `0084 + 0091` before `0025/0028/0029`.
- `0010 → 0015`; `{0011, 0012, 0013, 0015} → 0016 → {0017, 0018, 0019}`;
  `{0015, 0094} → 0020 → 0024`; `{0017, 0019, 0020, 0094} → 0021 → 0022`;
  `{0006, 0021, 0094} → 0023`; join `0018` high-water and `0024` age warnings before
  integrated payload acceptance.
- `0084 → 0091`; `{0010, 0091} → 0025 → 0026 → 0027`; `0025 → 0028`;
  `{0022, 0025, 0028, 0091} → 0029 → 0030`.
- `{0036, 0041} → 0043` integration join; `0093 → 0039`; R1 `0088` needs the pinned
  payload captured by `0031`; `0034` needs `0014`, `0033`, `0088`.

### R0 waves

- **R0-Wave 1 (M1):** 0009 → 0010; 0086 → 0093 → 0014; 0081; after 0009 run 0011 SARIF,
  0012 CycloneDX, 0013 attestation/VEX. At **each decoder introduction** add its mandatory
  live fuzz targets and golden seed corpora (snapshot/receipt decoders included when
  introduced; A5-R1).
- **R0-Wave 2 (M2):** 0085 → 0094; 0015 → 0016; 0017 snapshot/freshness, 0018 high-water
  store, 0019 coverage attestation; 0020 OPA embedding/bundle verification → 0021 policy
  core/five outcomes/hard floor → 0022 receipt generation; 0023 policy governance and 0024
  bundle-age policy.
- **R0-Wave 3 (M3):** 0084 → 0091; 0025 Signing Service → 0026 trust-root ceremony → 0027
  rotation/revocation including air-gap; 0028 evidence store → 0029 second-machine
  verification → 0030 preservation/re-verification.
- Parallelism only at reviewed contract seams (models/contracts frozen), one shared-tree
  writer, serialized heavy work, fresh review each task.

### R0 exit gate (falsifiable, service-free proof)

- [ ] **41/41 core R0 tasks** have `MET` completion records; R0 eval registry entries due
  at R0 are passing and mapped to their task/fixture. The R0 gate manifest classifies every
  `R0`-tagged registry row and excludes build-lane/M4 tags not due at R0 (do not require
  0103/0106–0114 deployment work inside the 41-task denominator; resolve separately).
- [ ] **Service-free local proof:** a real pinned-corpus CLI path works with network denied
  and no persistent services (no posture store, monitor, ledger or NeuroStrata); export
  evidence and trust material; verify every receipt on a clean **second machine**
  offline; exact five outcomes/codes (`ALLOW 0`, `REVIEW 10`, `DENY 20`, `INDETERMINATE
  30`, `EXECUTION_ERROR 40`); no agent approve/sign/policy-write path.
- [ ] **Security/trust matrix:** wrong signer/key/domain/subject, payload type swap,
  replay, stale/missing revocation or trust material, invalid/noncanonical envelope,
  mutated/rolled-back evidence, unsigned or wrong-origin floor disposition, forbidden OPA
  built-ins and missing coverage must each produce the documented fail-closed outcome.
- [ ] **Determinism/receipt identity (A5-R4):** two isolated evaluators against an
  independently fixed byte golden, binding canonicalization/schema/profile, evidence,
  snapshots, attestations, trust/revocation inputs, policy bundle, explicit time and
  authenticated starting per-domain high-water vector/digest; field-order/time negatives
  fail; signed envelopes verified independently under rotation; snapshot below prior mark
  blocks `INDETERMINATE` (30); never lower a real mark or reuse a stale ALLOW.
- [ ] Required fixtures green: TASK-0029 second-machine verification, TASK-0027
  tamper/revocation, TASK-0030 preservation (3-year verification path), TASK-0006 gate
  semantics; live fuzz targets exist for introduced decoders.
- [ ] Independent R0 release review + security/supply-chain review; stage evidence
  manifest; honest docs; budget/midpoint gate recorded; **owner tap R0 exit → R1 entry**.

## 4 · Stage 3 — R1 entry, component-domain pilot, R1 exit

### R1 entry gate (after R0 exit; corrects the draft's gate confusion)

- R0 exit passed and owner tap recorded.
- **OD-1:** owner names the pilot repository.
- R1 tasks' subtasks confirmed; R1 pilot deployment profile/authorization resolved (D10),
  including whether the control-plane profile deploying A2/A4 dependencies (TASK-0103,
  0106, 0110, 0111, NeuroStrata) is in scope; otherwise keep R1 to local/fixture proof.
- **Modeling entry condition (v2 §6):** TASK-0081 complete; resolve **TASK-0092 → TASK-0082**
  (D9): schedule TASK-0082 design-only before R1 outside the 41-task denominator, or adopt
  an amendment splitting TASK-0092 into Component (0081/0088) and Application (0082)
  halves with downstream gates preserved. Do not enter R1 with unresolved modeling
  evidence.
- **V1/V3 are R1 exit criteria, not entry prerequisites** (uniform entry-gate rule). They
  must be executed within R1; **V1 evidence must precede dependent deployment (TASK-0033)**.
  V1 failure reopens artifact selection; V3 failure requires a recorded scoped-secret
  fallback with rotation/retest date.

### R1 waves and joins

1. **Verification/modeling:** TASK-0031 V1 (exact DT 5.2.x patch, anchored release date,
   100 MiB cap answer); TASK-0032 V3 (workload identity + signed webhooks against the
   pinned patch, or explicit scoped-secret fallback); TASK-0088 ACL (needs 0081 + 0009 +
   pinned payload); TASK-0092/tasks per D9 resolution.
2. **Dependency-Track pilot:** TASK-0033 deployment (after V1, separate PostgreSQL DB/role
   + sentinel isolation) → TASK-0034 adapter (needs 0014, 0033, 0088) → TASK-0035 SBOM
   ingestion (needs 0012, 0034) → TASK-0036 component snapshot producer (needs 0017, 0034,
   0092) → TASK-0037 post-release CVE re-evaluation (needs 0035) → TASK-0038 freshness
   (needs 0017, 0037). TASK-0045 timed restore drill (needs 0028, 0033).
3. **Control plane and GitHub surface in parallel:** TASK-0039 control-plane binary v1
   (needs 0014, and `0093` before consumer); TASK-0040 freshness monitor (needs 0017, 0039);
   TASK-0041 GitHub surface handoff (needs 0025); TASK-0042 worker runner v1 (needs 0011);
   TASK-0043 commit-bound required check (needs 0041, and integration needs 0036/0038);
   TASK-0044 fork-PR trust drill (needs 0041, 0042).
4. **Boundaries:** Dependency-Track owns component inventory, component findings,
   dispositions, VEX; SecObserve is not in R1; adapters submit commands and record only
   after authoritative confirmation; only OPA clears the floor on a proved signed
   sole-writer disposition; R1 keeps signed, versioned, durable event/evidence records and
   redelivery tests; full genesis-to-cutoff authoritative replay remains the R3/TASK-0060
   boundary unless the owner pulls it forward. No exception authority, MCP/agent approval
   path, or production deployment in R1.

### R1 exit gate

- [ ] All R1 tasks (15 v1 tasks TASK-0031–0045 plus modeling gates resolved via D9) have
  `MET` completion records.
- [ ] **Six R1 criteria fixtures:** TASK-0037 (post-release CVE drill), TASK-0043
  (commit-bound required check), TASK-0044 (fork-PR trust drill), TASK-0045 (timed restore
  drill), plus **four weeks of operation within the ≤3 h/week operator budget**; **V1
  (TASK-0031) and V3 (TASK-0032) evidence filed**.
- [ ] Trust/security evidence: affected release identified within one polling cycle of new
  intel; zero receipts accepted for wrong commit; forged/replayed/wrong-tenant/expired
  identity/webhook rejected; wrong signer/domain/subject/type/replay/stale revocation
  rejected; commit/workflow/run/artifact digest bound to check; fork PR captures evidence
  only; missing/malformed handoff fails closed; unsigned/wrong-origin disposition cannot
  clear floor; forbidden OPA built-ins/partial coverage blocked.
- [ ] Freshness/freshness clocks explicit: snapshot/disposition ≤4h connected, intelligence
  ≤24h connected/≤7d offline, revocation feed ≤15 min connected, clock skew ≤5 min,
  stale/missing/conflicting ⇒ `INDETERMINATE`; exact boundary tests.
- [ ] Recovery: dedicated DB/role isolation, sentinel denial, backup/restore drill,
  RPO ≤24h/RTO ≤4h, inventory digest match, 100% receipt re-verification, corrupt backup
  refused, other DB untouched; owner exit/operations record.
- [ ] Independent R1 release review + security review; stage evidence manifest; honest
  docs; budget reconciled; **owner tap R1 exit → R2 entry**.

## 5 · Panel improvement opportunities adopted here

- Gate evidence manifests and explicit completion-record policy rather than ledger status
  words.
- Reconciled run budget (51/113 including #22), fifth-run owner approval tripwire, and
  pre-agreed midpoint options.
- Exact restack/CLI-safe state repair rather than content-merge of squashed lineage.
- Separated release-entry vs deployment gates and explicit dependency joins.
- Falsifiable security/trust matrices, negative controls, second-machine offline demo,
  freshness clocks, rollback/high-water tests, and live decoder fuzz-target mapping.
- Batched owner decisions (D1–D11) instead of serial one-off blocks on the critical path.
- Scope-safe R1 pilot profile and four-week operator-budget trial before claiming viability.
