# Amendment A4 — owner rulings on the Project #6 / merged-repository evaluation

Status: **ADOPTED by the owner on 2026-12-12.** This amendment records rulings. It does not
implement them, and it edits no existing plan document in place: the amended texts
(architecture v1.2, the execution breakdown, plan v2, A1, A2, A3, `AGENTS.md`) keep their
current wording and are read subject to these rulings until a later change applies them.
The only file changed alongside A4 is the SDD ledger `docs/sdd/progress.md`.

Nothing described here is shipped. These are decisions about planned work, and the
platform remains design-stage and pilot-only.

## 1. Sources and method

The rulings respond to the read-only evaluation of GitHub Project #6 and the merged
repository. Each ruling below names the findings it disposes of and the exact text it
supersedes, cited as `file:line`. Every citation was checked first-hand against the
repository at the time of writing; where a ruling did not match what the file actually
says, that is recorded in §4 rather than written up as if it matched.

Finding identifiers (`C-xx`, `Bx`, `Nx`) are used only as keys. Their bodies live in the
private tracker and are not reproduced here; the repository is public.

## 2. Rulings

### A4-R1 · Signing locus (B2, C-02)

The Signing Service is the only signer in every profile. The Rust worker runner emits the
unsigned worker receipt; the kernel submits it to the Signing Service for signing. The
kernel never signs, and neither does the worker. `SUB-0042.3` is read as worker receipt
emission, the kernel submitting it, and the Signing Service signing on ingestion; its
done-when is restated as "the receipt verifies after signing by the Signing Service; an
unsigned or kernel-signed worker receipt is never accepted as evidence of record."

This agrees with `TASK-0042`'s own acceptance criterion, which already says the kernel
submits the worker receipt for signing and that neither the kernel nor the worker signs.

Supersedes: `docs/plans/2026-12-08-execution-breakdown.html:497` (`SUB-0042.3` title
"Worker receipt emission + kernel-side signing on ingestion" and its done-when "receipt
verifies after kernel signing").

### A4-R2 · R0 price and denominator (B7, C-15, C-16)

- The R0 denominator is **41 core R0 tasks and 164 agent-runs** (41 × 4). This replaces
  both the printed "30 tasks ≤ 120 agent-runs" and the interim ledger tracking of
  "~40 tasks / 160 agent-runs", which is marked superseded in `docs/sdd/progress.md`.
  The midpoint kill check is measured against 41 tasks.
- The 41 is recomputable as: the **30 R0 task cards** in the execution breakdown
  (`TASK-0001`–`TASK-0030`, every card tagged `Release R0`) plus the **ten v2 R0 tasks**
  (`TASK-0079`, `TASK-0080`, `TASK-0084`, `TASK-0085`, `TASK-0086`, `TASK-0091`,
  `TASK-0093`, `TASK-0094`, `TASK-0096`, `TASK-0097`) plus **`TASK-0081`**, the
  Component Domain modeling session, which is the R0→R1 gate and runs in R0.
  `TASK-0103` (Context-pack contract + R0 manual inscription discipline) is tagged
  `R0 / R4`; it is the R4 contract with an R0 discipline applied from the start, not a
  distinct R0 task, so it does not count.
- A2/A3 tasks that sit in or touch R0/M0 (`TASK-0106`–`TASK-0114`) are build-lane work
  and are tracked separately. They do not change the 41/164 core denominator.
- "There are no hour estimates anywhere in this plan" is superseded only as far as the
  R0 price block is concerned: R0 is budgeted in agent-runs and a 15-working-day
  time-box, not in hours, and the ops budget is stated in hours per week. The sentence
  still holds for per-task sizing (T-shirt sizes). It may not be quoted as evidence
  that the build has no budget.

Supersedes: `docs/plans/2026-12-08-execution-breakdown.html:54` (the "no hour estimates"
sentence), `docs/plans/2026-12-08-execution-breakdown.html:55` and
`docs/plans/2026-12-08-execution-plan-v2.html:335` (both "R0's 30 tasks ≤ 120 agent-runs").
Ledger: the D2 row in `docs/sdd/progress.md` now records the ruling; the D5 row was
refreshed to its verified state (see §3).

### A4-R3 · Task tags (C-53)

Correct the milestone/release tags on three task cards:

| Task | Current | Ruled |
|---|---|---|
| `TASK-0004` | M1 · R0 | **M0 · R0** |
| `TASK-0005` | M1 · R0 | **M0 · R0** |
| `TASK-0067` | M6 · R4 | **M7 · R4** |

`TASK-0004` and `TASK-0005` are CAP-0 foundation work that depends only on M0/R0 tasks.
`TASK-0067` aligns with its R4 peers and with `TASK-0065`, on which it depends.

Supersedes: `docs/plans/2026-12-08-execution-breakdown.html:111` (TASK-0004 meta),
`:121` (TASK-0005 meta), `:745` (TASK-0067 meta).

### A4-R4 · A2 confirmations

All five points listed under A2's **"§3.2 · Points decided on the owner's behalf,
pending confirmation"** heading (the paragraph at
`docs/plans/2026-12-12-runtime-amendment-a2.md:38`–`:39`) are confirmed as written: the
scope of "always installed" is the control-plane/agent profile and not the offline CLI
or gate; the AST-ingest trust-zone rule stands, including treating this repository as
owner-trusted; the licence scan is a deployment gate (`TASK-0111`); the milestone
placement keeps the supervisor at M4; and the build-lane persistence procedure is the
open item O5. The §4 "Resolved design" entries that carry a **[3.2-pending]** tag
(`docs/plans/2026-12-12-runtime-amendment-a2.md:44`, `:46` and `:47`) are therefore
unblocked by this ruling; the tag remains in A2's text until a later change removes it.

The §5.1 story anchors are also confirmed: `TASK-0106`, `TASK-0108`, `TASK-0109`,
`TASK-0110` and `TASK-0111` are INTERNAL under F4, and `TASK-0107` is anchored to US-9.9.

Supersedes: `docs/plans/2026-12-12-runtime-amendment-a2.md:3` ("points in §3.2 remain
pending"), `:39` (the §3.2 list), `:62` ("the controller's proposal and take effect on
the owner's confirmation").

### A4-R5 · Receipt naming, service cap, worker memory (N10 of this evaluation: C-21, C-22, C-23)

The key `N10` here is this evaluation's finding key. It is not the `N10` of
`docs/plans/2026-12-08-plan-amendments.html` (the receipt-side completion-gate re-census,
§7 and §5 line 98); the two are unrelated and share only a label.

- **C-21.** The run-level record in A1 §21.3 and `TASK-0099` is renamed: it is a run
  record, not a §2.2 Receipt. The §2.2 glossary defines Receipt as "the signed,
  canonical-serialised record of one gate evaluation" (`docs/plans/2026-12-08-execution-plan-v2.html:154`),
  which the run-level record is not. The §08 event contract
  (`docs/plans/2026-12-08-architecture-v1.2.html:170`–`:171`) lists generic event fields
  and no event types; A4 reads it as open to a pending-inscription event. A4 uses "run record" as the working name. Two
  coupled items move with the rename: the eval IDs `receipt-pointer-not-content` and
  `neurostrata-unavailable-no-context-marker`
  (`docs/plans/2026-12-08-runtime-amendment.html:223`–`:224`), and `TASK-0099`'s title
  "Run-start retrieval: context pack with pointers-not-content receipts"
  (`docs/plans/2026-12-08-runtime-amendment.html:175`). None of them is renamed here;
  the corrective re-issue fixes the final term across all of them.
- **C-22.** The "At most 2, time-boxed" cap in the deployment table counts pilot
  **domain stores** only (Dependency-Track first, SecObserve second). It does not count
  the control-plane binary, the Signing Service, or the NeuroStrata runtime process.
- **C-23.** Rust one-shot worker runs do not host the Go MCP client. Where a worker
  needs memory, it reaches it through the kernel broker over the worker boundary (IPC).
  The broker returns entry IDs and content hashes only, never memory content, and caps the
  number of entries per response. A1 §21.1's
  client claim is scoped to agent and kernel/control-plane runs.

Supersedes: `docs/plans/2026-12-08-runtime-amendment.html:126`, `:131`, `:223` ("run's
receipt"); `docs/plans/2026-12-08-architecture-v1.2.html:276` (the "At most 2, time-boxed"
row); `docs/plans/2026-12-08-runtime-amendment.html:79` (§21.1 "used by agent runs and
worker runs").

### A4-R6 · A3 adoption

A3 is formally adopted: FEAT-9.9 and `TASK-0112`–`TASK-0114` are registered. The skill
rows were already vendored when A3 was adopted, so adoption changes their status, not
their presence. The A3 eval IDs are not yet registered in `eval/index.json` (the OPEN GAP
recorded in the TASK-0008 ledger note, `docs/sdd/progress.md`); registering them is
separate work, not a claim of this amendment.

The items withheld in A3 §4 stay withheld: `agent_operations` (CC BY-SA share-alike),
`ste80-humanizer` (Python dependency), and all bundled scripts and code. `governed-exception`
stays vendored, as a reference-only (`R`) skill with the `defer_asp` flag
(`skills/aep/routing.tsv:58`): it is gated, never auto-selected, and never overrides ASP's
own exception authority (P2).

The licence sweep of 2026-12-12 (task T4) found **no skill to withhold**. It reported
these as permissive: ten skills whose text it found only in the AEP source
(`adopting-external-skills`, `direct_drive_execution`, `filing-upstream-prs`,
`filing-validated-issues`, `merging-gated-prs`, `planning-wringer`, `product-roadmapping`,
`readme-forge`, `shape_assumption_audit`, `skill_ingestion_gate`), and
`plan-review-integrator`, `open-code-review-delegate` and `delegate_code_review`, whose
licences it matched against their upstream repositories. A search that finds text in one
public place is evidence, not proof of authorship. Task T6 records the checks in
`docs/sdd/TASK-A3-licence-sweep.md`. `delegate_code_review` and `open-code-review-delegate`
need no `skills/aep/licenses.tsv` row: the index tooling already has their licence and
rejects a redundant override.
`api-only-flag-fallback-route`, `consumer-sweep-proof-boundary` and `opencode-runner` are
attributed to `Musebot-Astro`, which `skills/aep/lib/ralph_loop/SKILL.md:57` gives as the
owner's commit identity; they keep their owner-confirmed rows.

Supersedes: `docs/plans/2026-12-12-skills-amendment-a3.md:3` (DRAFT / registration
pending), `:55` ("owner may override each"), `:59`–`:61` (withheld table, now fixed
decisions), `:87` (anchor "owner confirmation pending").

### A4-R7 · Identity ownership and parser seam (C-14, C-48, C-30, C-34)

- Rust parsers emit validated raw DTOs only and mint no identity. They enforce
  output-amplification caps (normalized output bounded relative to input) in addition to
  the input-side size/depth/count limits. The parser seam is **subprocess-only**; the
  "library" option is deleted.
- The Go Identity context owns PURL normalization, alias resolution and quarantine.
  Component and Application findings both use the full §08 canonical-key conjunction,
  never a shortened per-domain key.
- `SUB-0012.1` is restated accordingly: its done-when is raw PURL capture plus digest,
  with normalization and canonical-key construction in the Identity context, not in the
  Rust parser.

Supersedes: `docs/plans/2026-12-08-execution-breakdown.html:236` (`SUB-0016.1`
"subprocess/library seam"), `:196` (`SUB-0012.1` "PURL normalization + digest capture",
whose done-when reads "golden with equivalent-but-reordered PURLs normalizes to one
canonical key set"), `docs/plans/2026-12-08-execution-breakdown.html:423` (`TASK-0035`,
"the canonical key the parser produced": the key is produced by the Go Identity context),
`:192` (`TASK-0012` acceptance, "keyed by PURL + version + digest": the parser emits these
as raw fields and Identity does the keying), `docs/plans/2026-12-08-execution-plan-v2.html:167`–`:168`
(per-domain key forms), and `docs/plans/2026-12-08-architecture-v1.2.html:161` (the §08
key is the single key for all findings).

### A4-R8 · Context boundaries (C-12, C-13, C-33)

`internal/` is organised by bounded context from the first real package. The boundary
guard is a Go import-graph test: it rejects cross-context imports except through declared
contracts, and rejects shared stores. It replaces the module-count scope guard. This
amendment is the decision record that `SUB-0039.1`'s removal clause requires, so the
scope guard's definition-of-done and the D5 traceability row are satisfied without
editing the breakdown.

Supersedes: `docs/plans/2026-12-08-execution-breakdown.html:467` (`SUB-0039.1` "a build
with any third module present fails the module-boundary fixture"), read with `:468` (its
definition of done, "removing it requires a decision record") and `:923` (the D5 row,
"One control-plane binary; Signing the only separate component").

### A4-R9 · Policy authority (C-11)

The mechanical Go-side checks are listed explicitly as D6-governed wrapper invariants
beside OPA: snapshot freshness (`TASK-0017`), high-water-mark monotonicity
(`TASK-0018`), coverage-attestation completeness (`TASK-0019`), bundle verification
(`TASK-0020`), the fail-closed outcome table in the Go evaluation wrapper
(`SUB-0021.1`, `TASK-0021`) and bundle age (`TASK-0024`).

The wrapper's authority is bounded: a named wrapper check may only **block**, by
returning `INDETERMINATE` or `EXECUTION_ERROR`. A wrapper may never return `ALLOW`, and
it may never clear the hard floor. `ALLOW` comes only from OPA, and the floor is cleared
only when the policy decision honours a signed disposition from the sole-writer domain store, so the
five-outcome contract's only pass comes from the policy decision, and a wrapper defect
can fail closed but never open.

"OPA is the sole policy authority" is read as "OPA decides policy; the named wrapper
checks can only block, and are not separate authorities". The earlier draft of this
ruling cited `TASK-0052` for "kernel ordering"; that citation was wrong. `TASK-0052` is
the §07 lexicographic prioritization queue (`docs/plans/2026-12-08-execution-breakdown.html:592`),
a different ordering from the gate-check ordering, and it owns no wrapper invariant.

Supersedes: `docs/plans/2026-12-08-architecture-v1.2.html:217` ("OPA is the sole policy
authority"), read with the D6 section at `:216`.

### A4-R10 · Toolchains

Pin Go **1.27.5** and stable Rust **1.100.1**. `TASK-0005` fuzzing may use a separately
dated nightly pin for libFuzzer only, isolated from the stable build and from every
non-fuzz target.

Supersedes: `go.mod:3` (`go 1.24`, with no `toolchain` directive) and the absence of a
`rust-toolchain.toml`; it closes the toolchain version-choice part of the "toolchains unpinned" item carried in the
ledger. Applying the pins is task T7 of the M0 close-out execution plan.

### A4-R11 · Project tracker authority

`docs/plans/` together with `docs/sdd/` is the single authority for plans and task state.
The private tracker (GitHub Project #6) is the single authority for the bodies of the
pre-implementation findings; the public register of their IDs and rulings is sections 1
and 2 of this amendment. Each domain therefore has one writer (P1). Projection runs one way, docs →
Project #6, for plan and task fields only, and never overwrites finding bodies.

Supersedes: `AGENTS.md:83` ("the SDLC planning store (GitHub Project #6 + `docs/plans/`)")
and `docs/plans/2026-12-12-runtime-amendment-a2.md:46` ("Project #6 and `docs/plans/`
remain the plan of record"). Also affected, and read subject to this ruling:
`docs/plans/2026-12-08-runtime-amendment.html:50` ("The SDLC plan of record") and `:232`
("Project #6 + `docs/plans/` remain the project-management layer"), plus the Project #6
lines of `docs/plans/2026-12-12-m0-closeout-execution-plan.md` (`:14`, `:27`, `:36`,
`:50`, `:55`, `:64`), which describe projection and private finding storage rather than
authority.

## 3. Ledger changes

`docs/sdd/progress.md`:

- **D2** now records the ruled denominator (41 core R0 tasks / 164 agent-runs; A2/A3
  tracked separately) in place of "Owner ruling needed: 30 vs ~40". The interim
  "~40 tasks / 160 agent-runs" line in the rulings section is marked superseded there.
- **D5** was checked and refreshed: the literal "Precedes: every implementation task" is
  no longer on `develop`; the F5 scoping is present in
  `docs/plans/2026-12-08-execution-plan-v2.html:319` and the amendments record
  (`docs/plans/2026-12-08-plan-amendments.html:77`). The row is marked resolved rather
  than left as an open defect.
- **I4** (the M0-validation item on unpinned toolchains) is annotated: the toolchain
  version choice is closed by A4-R10, while application of the pins stays open work.
- The I4 ledger row now also names **`TASK-0004`** and **`TASK-0005`**,
  which A4-R3 re-tags `M1 · R0` → `M0 · R0`: they are M0 exit items, not R0-only work.

## 4. Verification notes and carries

- Every file:line citation above was opened and read first-hand. The `SUB-0042.3`,
  `SUB-0012.1`, `SUB-0016.1`, `SUB-0039.1`, `SUB-0021.1`, tag and service-cap texts match
  the rulings' premises. The one citation that did not match, `TASK-0052` for "kernel
  ordering", is corrected in A4-R9 rather than kept.
- The C-15/C-16 and C-53 corrections are recorded as rulings only. The breakdown and
  plan v2 still print the old values; applying them is separate work.
- The toolchain pins are decisions, not applied changes: `go.mod` is still `go 1.24` and
  no Rust toolchain file exists yet.
- A2's §3.2 fifth point (build-lane persistence) stays an open procedure under O5; the
  ruling confirms the wording, not a completed procedure.
- The final name for the C-21 run-level record is a working name in A4; the corrective
  re-issue fixes it, together with the coupled eval IDs and the `TASK-0099` title.
- A3's eval IDs are not yet registered in `eval/index.json`; the 2026-12-12 licence sweep
  found nothing to withhold, and a further sweep is still what would decide any
  unverified row.
