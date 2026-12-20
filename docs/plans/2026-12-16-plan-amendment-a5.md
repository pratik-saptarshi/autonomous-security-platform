# Amendment A5 — owner rulings on M0 scope, CAP-10 traceability, store authority, receipt identity, budget and statuses

Status: **ADOPTED by the owner on 2026-12-16**, after independent review
(`APPROVE WITH AMENDMENTS`) and independent validation (`VALIDATED WITH CORRECTIONS`)
of the recommendations in the review panel follow-up. This amendment records rulings. It
implements none of the future tasks and edits no existing plan document in place: the
amended texts (execution plan v2, execution breakdown, user stories, architecture v1.1,
amendments A1–A4, `AGENTS.md`, and the M0 closeout plan) keep their current wording and
are read subject to these rulings until a later change applies them. Living records
updated alongside A5: `docs/sdd/progress.md`, `docs/sdd/run-budget.md`,
`docs/sdd/criterion-ledger.md`. The advisory testing evaluation is recorded in
`docs/sdd/testing-evaluation.md` (not adopted here).

Nothing described here is shipped. This remains a design-stage, pilot-only repository.

## 1 · Sources and method

The rulings answer the review-panel findings logged in the 2026-12-13 judge report
(J01, J02, J03, J05–J10, J13–J15) and the owner's 2026-12-16 instruction to proceed with
recommendations 2, 3, 4a, 5a, 6 and 7 after independent review. The independent reviewer
and validator checked the repository first-hand. Corrections from both are incorporated
below.

Rulings apply to citations by file and line; where a ruling supersedes a phrase, the
superseded text is named explicitly. Private finding bodies are not reproduced. No
adopted plan document is edited in place; a later change that carries a ruling into plan
text uses the versioned process in execution plan v2 §5.

## 2 · A5-R1 · M0 exit scope, fuzz sequencing and TASK-0004/0005

### Inventory and status

The core M0 set is **12 tasks: TASK-0001–0008, TASK-0079, TASK-0080, TASK-0096 and
TASK-0097**. TASK-0004 and TASK-0005 keep their ruled `M0 · R0` tags from A4-R3;
TASK-0079, 0080, 0096 and 0097 have explicit v2 `M0` tags. The core set is non-empty and is
the M0 inventory the judge's fuzz-sequencing ruling required.

Build-lane work is recorded separately and is not counted among the 12 core tasks:
TASK-0106 has an `M0/R0` artifact pin (deployment verification remains later);
TASK-0103's M0 discipline and TASK-0110's build-lane procedure remain as tagged;
TASK-0112–0114 follow A5-R6. No runtime deployment is moved into M0.
TASK-0103 is excluded from the 41-task R0 budget (A4-R2).

Status as of 2026-12-16, distinguishing scope from current status: TASK-0002 and
TASK-0003 are complete; TASK-0001, TASK-0006, TASK-0007 and TASK-0008 are in progress
(reopened by the owner on 2026-12-13); TASK-0004 and TASK-0005 have no completion and
are not started; TASK-0079, 0080, 0096 and 0097 are not started. Earlier status text in
`docs/sdd/progress.md` (the 2026-12-12 validation at lines 111/115) is a dated record,
not a current checklist: stable toolchains are pinned, boot-gate is wired, the
`eval-promotion` PR diff audit exists, and the freshness register has an on-demand stub;
still open are the second real vendor pin, scheduled freshness, the remaining
reproducibility evidence, and the criteria recorded in `docs/sdd/criterion-ledger.md`.

### Schedule

Scheduling is recorded in `docs/sdd/progress.md` and follows the repository's P-SDD rule:
each task gets a fresh implementer subagent and a fresh independent reviewer subagent,
with the model/seat assignment recorded in the task brief before work starts; an agent
never reviews its own work.

| Task | Depends on | Wave | Assignment rule |
|---|---|---|---|
| TASK-0004 Rust golden harness | TASK-0002, TASK-0003 | Next wave (Wave 4) | fresh implementer; independent reviewer |
| TASK-0005 fuzz infrastructure | TASK-0002, working CI and corpus checks | Next wave (Wave 4) | fresh implementer; independent reviewer |
| TASK-0079 Bounded-context map | TASK-0001 | After TASK-0001 closes | fresh implementer; independent reviewer |
| TASK-0080 Ubiquitous-language glossary | TASK-0079 | After TASK-0079 | fresh implementer; independent reviewer |
| TASK-0097 Pillar-gate templates | TASK-0079, TASK-0008 | After TASK-0079 and TASK-0008; **before TASK-0096** | fresh implementer; independent reviewer |
| TASK-0096 Terminology lint | TASK-0080, TASK-0006 | After TASK-0080 and TASK-0006 | fresh implementer; independent reviewer |

This resolves the sequencing conflict between `docs/plans/2026-12-12-m0-closeout-execution-plan.md:35`
(which wrote `0079 → 0080 → 0096 → 0097`) and execution plan v2:266/319: TASK-0097 precedes
TASK-0096, after TASK-0079 and TASK-0008. TASK-0004 follows TASK-0002/0003; TASK-0005
follows TASK-0002 once CI and corpus checks are working.

TASK-0097 is the method gate for every implementation task except the bootstrap set.
The bootstrap set is exactly **TASK-0001–0008, TASK-0079 and TASK-0080**; at TASK-0097
completion its five pillar fields are applied retroactively to that set and any defects
are filed in the ledger, without backdating prior records. No other task is
bootstrap-exempt.

### TASK-0004 boundary

Recorded-byte replay is the intended boundary for TASK-0004, not live parsing of real
artifacts. The task still requires schema-validated manifest reading (case-sensitive
keys, duplicate rejection, 1 MiB bound), a shared corpus, a tampered negative,
raw-byte comparison without reserialization, Go/Rust outcome parity in CI, and no
copied corpus. The planned runner selector `-p asp-parsers` in the breakdown card
(`docs/plans/2026-12-08-execution-breakdown.html:113`) and `eval/index.json` is
superseded for implementation by the current workspace package name `parsers`
(`rust/parsers/Cargo.toml`); the registry and literal-card tests are updated together
under this ruling when TASK-0004 starts. The SARIF seed bytes are placeholders and do
not establish parser coverage.

### TASK-0005 split and fuzz sequencing

A4-R3 retagged TASK-0005 without removing the original "every parser and snapshot/receipt
decoding" clause in `docs/plans/2026-12-08-execution-breakdown.html:122–127`. A5
supersedes that M0 completion clause as follows.

- **Subtask allocation:** SUB-0005.1 (Go decoder fuzz targets) and SUB-0005.2 (Rust
  parser fuzz targets) move with their decoders; SUB-0005.3 (crasher-promotion check
  script) stays at M0.
- **At M0 (TASK-0005 infrastructure):** a non-empty explicit working target inventory
  (including a self-test/planted-crasher target), golden-seed presence and coverage for
  applicable targets, failure on a missing or zero-selected target, a bounded positive run
  (pilot budget 60 seconds per target), detection and reporting of a synthetic planted
  panic, failure on any unexpected panic, limit escape or non-contract error, and a
  crasher-promotion check that rejects a crasher without a manifest entry.
- **At decoder introduction (mandatory R0 blockers):** live fuzz targets for each
  parser and for snapshot/receipt decoding are required when each decoder is introduced
  (TASK-0011 and TASK-0012 at minimum, and any later decoder). They are not moved before
  their decoders, and the M0 infrastructure run must not be claimed as live parser
  coverage.
- **Toolchain:** normal TASK-0005 work uses the pinned stable toolchains. A separately
  dated, isolated libFuzzer-nightly pin is permitted only for fuzz runs under A4-R10 and
  `AGENTS.md` §8; it never replaces the stable pin and is not added to
  `rust-toolchain.toml`.

## 3 · A5-R2 · CAP-10 traceability and the F4 INTERNAL rule

The user-story coverage matrix (`docs/plans/2026-12-08-user-stories.html:459–473`)
accounts for CAP-0 through CAP-9; the five CAP-10 features introduced by execution plan
v2 (`TASK-0079–0097`) have no story row. This amendment extends §4.1/§4.2 with five
reasoned **INTERNAL** classifications under F4. A feature marked INTERNAL in the story
layer or by this amendment may substitute a named task-level fixture anchor for the
story anchor; it still requires the exact spec excerpt, a registered eval, witnessed RED
and the full §4 loop. `AGENTS.md` §6 is updated to state that exception. No CAP-10
feature is turned into a supported product story or maintainer interface.

| Feature | Rationale | Task → registered eval (all derived, `planned`; not implemented fixtures) |
|---|---|---|
| FEAT-10.1 Builder vocabulary | Context map and glossary are build machinery for the platform, not a product-persona outcome | TASK-0079 → `eval/model/glossary-map-coverage`; TASK-0080 → `eval/model/glossary-completeness` |
| FEAT-10.2 Design records | Seven bounded-context modeling sessions produce design artifacts whose observable proof is in later contracts | TASK-0081 `eval/model/component-domain-scenarios`; 0082 `eval/model/application-domain-scenarios`; 0083 `eval/model/exception-domain-scenarios`; 0084 `eval/model/evidence-domain-state-machine`; 0085 `eval/model/policy-domain-outcomes`; 0086 `eval/model/identity-domain-alias-collision`; 0087 `eval/model/governance-readonly-projection` |
| FEAT-10.3 Internal translation and schema contracts | ACL boundaries and event schemas are internal contracts evidenced by import isolation, translation and schema coverage | TASK-0088 `eval/model/acl-dependency-track-translation`; 0089 `eval/model/acl-secobserve-translation`; 0095 `eval/model/event-schema-coverage` |
| FEAT-10.4 Aggregate invariant fixtures | Invariant suites are test suites for domain behaviour exposed elsewhere; their proof is the executable cases | TASK-0090 `eval/domain/exception-invariants`; 0091 `eval/domain/evidence-invariants`; 0092 `eval/domain/finding-disposition-invariants`; 0093 `eval/domain/identity-invariants`; 0094 `eval/domain/policy-invariants` |
| FEAT-10.5 Development checks | Terminology lint and pillar templates are platform-development gates, like CAP-0 | TASK-0096 `eval/model/terminology-lint`; TASK-0097 `eval/model/pillar-template-conformance` |

The 19 references correspond to the registered `eval/index.json` entries and their
provenance rows in `docs/sdd/eval-registration.tsv:9–27`; all are `planned` and none
lists implemented files. A planned reference permits specifying a brief; it does not
permit starting implementation without witnessed RED.

Enforcement now is manual refusal during the bootstrap wave and is specified as
positive/negative cases under TASK-0097: reject an unclassified storyless feature, an
absent or mismatched fixture anchor, and a missing spec excerpt. TASK-0079's coverage
assertion covers CAP-0–CAP-9 and does not by itself enforce CAP-10 classification.

## 4 · A5-R3 · Store authority and historical replay

This resolves the conflicting wording in execution plan v2:94–95 (which called the
adapter sides sole writers) in favour of the ownership table in `docs/ARCHITECTURE.md:86–92`
and v2:138,167–168,175–179: the designated domain store is authoritative, and its Go
adapter translates and publishes observations. Explicit assignments:

- **Dependency-Track** owns component inventory, component findings, component
  dispositions and VEX (the architecture table names component inventory and VEX; the
  component findings/dispositions ownership follows the sole-writer model and the
  breakdown).
- **SecObserve** owns application findings and dispositions.
- The **Central Exception Authority** owns business exceptions; native-tool
  suppressions are advisory only. **VEX** remains technical evidence, never an exception.
- The **Signing Service** alone signs under the appropriate domain scope; the
  **Canonical Event Ledger** records the signed events and their provenance; only OPA
  honors a signed sole-writer disposition to clear the hard floor, and surfaces that
  disposition on the receipt.

An adapter submits a command to its store and records a change only after authoritative
confirmation; it never becomes a second writer. Pilot proof (or no clearance) is required before a
disposition can clear the floor. **Historical replay** reconstructs what the gate saw at
a specified point from the verified record: replay from genesis through a signed cutoff;
capture a signed snapshot payload and digest at the cutoff; fold the authenticated,
complete prefix using recorded source versions,
issuance times, identity mappings and schema semantics; compare raw canonical payload
bytes and digest; reject gaps, invalid signatures or domain scope, and reordering; prove
idempotent redelivery. Replay performs no live store reads, no source writes and no new
signatures, and rebuilding a view confers no authority to change it.

## 5 · A5-R4 · Receipt byte identity and high-water state

This narrows the plan's unqualified "byte-identical" wording
(`docs/plans/2026-12-08-execution-plan-v2.html:154`;
`docs/plans/2026-12-08-user-stories.html:64–67`;
`docs/plans/2026-12-08-execution-breakdown.html:292–297,326,921`): a signed Receipt
remains the proof of issuance and contains a signature, key identity and envelope that
newly issued receipts are not promised to reproduce byte-for-byte. The **canonical
decision payload** is the byte-identical artifact for equal effective inputs.

The payload binds canonicalization and schema version, profile, normalized evidence,
snapshots, attestations, trust and revocation inputs, the policy bundle, the explicit
evaluation time, and the authenticated starting per-domain high-water vector (or its
canonical digest). Compare raw bytes including reasons, ages, warnings and any clearing
disposition; never parse and reserialize before comparing. Address the payload by digest
and retain the original signed issuance separately. Verify every signed envelope
independently against its applicable trust material (including key rotation), rejecting
byte flips, noncanonical payloads and untrusted signers; do not compare whole envelopes.

A different starting high-water vector changes the evaluation inputs and the bound
payload; it need not change the outcome. A snapshot version below the prior mark for
its domain blocks as `INDETERMINATE` (30), never as `ALLOW`. Real marks are never
lowered and a stale `ALLOW` is never reused. Acceptance tests belong to TASK-0022/0025/0029:
two isolated evaluators agree with each other and an independently fixed golden; field
order or evaluation-time changes fail; a rotation fixture verifies two authorized keys
against their trust material; a rollback fixture returns INDETERMINATE (30).

## 6 · A5-R5 · R0 budget reconciliation and midpoint

A4-R2 already fixes the denominator at **41 core R0 tasks / 164 agent-runs**
(41 × 4). The 41 IDs are TASK-0001–0030, plus TASK-0079, 0080, 0081, 0084, 0085, 0086,
0091, 0093, 0094, 0096 and 0097. TASK-0103 is excluded; TASK-0106–0114 are tracked
separately as build-lane work. `docs/sdd/run-budget.md` records the reconciliation.

The six existing task records report 0001=4, 0002=4, 0003=6, 0006=7 (reported later;
the earlier row implied 4, not added again), 0007=2 and 0008=4: **27 reported, leaving at
most 137 of 164 on that accounting before other charges**. These are reported charges,
not fully authenticated run receipts; TASK-0006's seven-versus-eight counting question
is recorded as unresolved. Follow-up panel/CI work and other execution are not fully
attributed; missing rows are unknown, not zero. A passing eval, mutation count, commit or
summary does not establish a run or a GREEN-with-receipt.

The midpoint checkpoint follows the 15-working-day R0 time-box from the 2026-12-12 entry
and is performed on time, without treating unknown spend as clearance. The calendar and
cutoff must be confirmed by the owner; under a Monday–Friday, no-holiday assumption with
2026-12-14 as day 1, day 7 is 2026-12-22 and day 8 is 2026-12-23. At midpoint the owner
re-scopes if fewer than 21 of 41 core tasks have evidenced GREEN-with-receipts, or if
124 or more core agent-runs (75% of 164) are consumed with CAP-0 incomplete (exactly 123
is 75%). The printed 30/120 checkpoints in plan v2, the breakdown and plan-amendments
remain historical text; active records cite A4-R2/A5 rather than editing adopted plans
in place.

## 7 · A5-R6 · TASK-0112–0114 dispositions and projection

The criterion ledger (`docs/sdd/criterion-ledger.md`) records all six TASK-0112 criteria
as MET within scope, TASK-0113 source equivalence/real-pin rebuild as NOT VERIFIABLE,
and TASK-0114 independent routing review as NOT VERIFIABLE. On the owner's 2026-12-16
instruction:

- **TASK-0112** stays `complete` on its A3:83 technical criteria, with an explicit,
  dated owner process disposition accepting the late/direct registration (the work landed
  in `61ea25a`; the eval was registered directly as `passing` in `6377762`, with no
  pre-registered planned state). This is a process exception, not precedent. The scoped
  review SHA for the symlink fix is retained; no whole-tool approval is claimed.
- **TASK-0113** is reopened to `in progress` pending an independent real-pin rebuild
  comparison against the actual upstream pin
  `d7ee79f2b696fb1880ecf71e8887e7c3479734ff` and a fresh rebuild of the corrected tree
  (recording revision, inputs and byte diff; `6da95c3` is an ASP revision, not the
  upstream pin). The passing synthetic determinism eval remains; the implementer report's
  claimed real comparison is not independently auditable evidence.
- **TASK-0114** is reopened to `in progress` pending a named, dated independent routing
  review against A3 §4 (role, budget, paths and owner gates) at the final SHA. The
  passing budget eval remains; it explicitly excludes that review.

Historical rows and notes are preserved with dated disposition text; nothing is
backdated. After the ledger revision, Project #6 is synced one way with a reviewed diff:
the board action is recorded in the ledger after `projectsync apply` and `verify`.

## 8 · Review and adoption record

Independent reviewer verdict: APPROVE WITH AMENDMENTS. Independent validator verdict:
VALIDATED WITH CORRECTIONS. Both reviewed the repository first-hand, without modifying
it; their amendments (M0 inventory/scheduling, TASK-0004/0005 boundaries, CAP-10
enforceable anchoring, store provenance/replay controls, high-water semantics, 27-run
subtotal and midpoint rule, status dispositions and projection controls) are
incorporated above. The owner adopted these rulings on 2026-12-16. This amendment
confers no execution authority on any agent and changes no gate evidence by itself.
