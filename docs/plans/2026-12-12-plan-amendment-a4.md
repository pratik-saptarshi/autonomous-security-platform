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

The Signing Service is the only signer in every profile. The kernel emits the worker
receipt and submits it for signing; the kernel never signs. `SUB-0042.3` is read as
"worker receipt emission; the Signing Service signs on ingestion", and its done-when is
"the receipt verifies after signing by the Signing Service; an unsigned or kernel-signed
worker receipt is never accepted as evidence of record."

Supersedes: `docs/plans/2026-12-08-execution-breakdown.html:497` (`SUB-0042.3` title
"kernel-side signing on ingestion" and its done-when "receipt verifies after kernel
signing").

### A4-R2 · R0 price and denominator (B7, C-15, C-16)

- The R0 denominator is **41 core R0 tasks and 164 agent-runs** (41 × 4). This replaces
  both the printed "30 tasks ≤ 120 agent-runs" and the interim ledger tracking of
  "~40 tasks / 160 agent-runs". The midpoint kill check is measured against 41 tasks.
- A2/A3 tasks that sit in or touch R0/M0 (`TASK-0106`–`TASK-0114`) are build-lane work
  and are tracked separately. They do not change the 41/164 core denominator.
- "There are no hour estimates anywhere in this plan" is superseded by the R0 price
  block: R0 is budgeted in agent-runs and a 15-working-day time-box, not in hours. The
  sentence may not be quoted as evidence that the build has no budget.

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

All five points listed in A2 §3.2 are confirmed as written: the scope of "always
installed" is the control-plane/agent profile and not the offline CLI or gate; the
AST-ingest trust-zone rule stands, including treating this repository as owner-trusted;
the licence scan is a deployment gate (`TASK-0111`); the milestone placement keeps the
supervisor at M4; and the build-lane persistence procedure is the open item O5.

The §5.1 story anchors are also confirmed: `TASK-0106`, `TASK-0108`, `TASK-0109`,
`TASK-0110` and `TASK-0111` are INTERNAL under F4, and `TASK-0107` is anchored to US-9.9.

Supersedes: `docs/plans/2026-12-12-runtime-amendment-a2.md:3` ("points in §3.2 remain
pending"), `:39` (the §3.2 list), `:62` ("the controller's proposal and take effect on
the owner's confirmation").

### A4-R5 · Receipt naming, service cap, worker memory (N10: C-21, C-22, C-23)

- **C-21.** The run-level record in A1 §21.3 and `TASK-0099` is renamed: it is a run
  record, not a §2.2 Receipt (which is the signed record of one gate evaluation). The
  §08 event contract admits the pending-inscription event type. A4 uses "run record" as
  the working name; the corrective re-issue fixes the final term.
- **C-22.** The "At most 2, time-boxed" cap in the deployment table counts pilot
  **domain stores** only (Dependency-Track first, SecObserve second). It does not count
  the control-plane binary, the Signing Service, or the NeuroStrata runtime process.
- **C-23.** Rust one-shot worker runs do not host the Go MCP client. Where a worker
  needs memory, it reaches it through the kernel broker over the worker boundary (IPC).
  A1 §21.1's client claim is scoped to agent and kernel/control-plane runs.

Supersedes: `docs/plans/2026-12-08-runtime-amendment.html:126`, `:131`, `:223` ("run's
receipt"); `docs/plans/2026-12-08-architecture-v1.2.html:276` (the "At most 2, time-boxed"
row); `docs/plans/2026-12-08-runtime-amendment.html:79` (§21.1 "used by agent runs and
worker runs").

### A4-R6 · A3 adoption

A3 is formally adopted: FEAT-9.9 and `TASK-0112`–`TASK-0114` are registered. The items
withheld in A3 §4 stay withheld: `agent_operations` (CC BY-SA share-alike),
`ste80-humanizer` (Python dependency), and all bundled scripts and code. Licence rows
that cannot be verified will be withheld after a separate licence sweep (T4) rather than
resting on the owner's word.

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

Supersedes: `docs/plans/2026-12-08-execution-breakdown.html:236` (`SUB-0016.1`
"subprocess/library seam"), `:196` (`SUB-0012.1` PURL normalization in the Rust parser),
`docs/plans/2026-12-08-execution-plan-v2.html:167`–`:168` (per-domain key forms), and
`docs/plans/2026-12-08-architecture-v1.2.html:161` (the §08 key is the single key for all
findings).

### A4-R8 · Context boundaries (C-12, C-13, C-33)

`internal/` is organised by bounded context from the first real package. The boundary
guard is a Go import-graph test: it rejects cross-context imports except through declared
contracts, and rejects shared stores. It replaces the module-count scope guard.

Supersedes: `docs/plans/2026-12-08-execution-breakdown.html:467` (`SUB-0039.1` "a build
with any third module present fails the module-boundary fixture").

### A4-R9 · Policy authority (C-11)

The mechanical Go-side checks are listed explicitly as D6-governed wrapper invariants
beside OPA: snapshot freshness (`TASK-0017`), bundle age (`TASK-0024`), missing-input
fail-closed (`SUB-0021.1`), and kernel ordering (`TASK-0052`). "OPA is the sole policy
authority" is read as "OPA decides policy; these wrapper invariants are enumerated,
governed exceptions, not separate authorities".

Supersedes: `docs/plans/2026-12-08-architecture-v1.2.html:217` ("OPA is the sole policy
authority"), read with the D6 section at `:216`.

### A4-R10 · Toolchains

Pin Go **1.27.5** and stable Rust **1.100.1**. `TASK-0005` fuzzing may use a separately
dated nightly pin for libFuzzer only, isolated from the stable build and from every
non-fuzz target.

Supersedes: `go.mod:3` (`go 1.24`, with no `toolchain` directive) and the absence of a
`rust-toolchain.toml`; it closes the "toolchains unpinned" item carried in the ledger.

### A4-R11 · Project tracker authority

`docs/plans/` together with `docs/sdd/` is the sole authority for plans, findings and
task state. GitHub Project #6 is a one-way projection of private DraftIssues: it is
never a second writer, and no bidirectional sync is permitted.

Supersedes: `AGENTS.md:83` ("the SDLC planning store (GitHub Project #6 + `docs/plans/`)")
and `docs/plans/2026-12-12-runtime-amendment-a2.md:46` ("Project #6 and `docs/plans/`
remain the plan of record").

## 3. Ledger changes

`docs/sdd/progress.md`:

- **D2** now records the ruled denominator (41 core R0 tasks / 164 agent-runs; A2/A3
  tracked separately) in place of "Owner ruling needed: 30 vs ~40".
- **D5** was checked and refreshed: the literal "Precedes: every implementation task" is
  no longer on `develop`; the F5 scoping is present in
  `docs/plans/2026-12-08-execution-plan-v2.html:319` and the amendments record
  (`docs/plans/2026-12-08-plan-amendments.html:77`). The row is marked resolved rather
  than left as an open defect.

## 4. Verification notes and carries

- Every file:line citation above was opened and read first-hand. The `SUB-0042.3`,
  `SUB-0012.1`, `SUB-0016.1`, `SUB-0039.1`, `SUB-0021.1`, tag and service-cap texts match
  the rulings' premises.
- The C-15/C-16 and C-53 corrections are recorded as rulings only. The breakdown and
  plan v2 still print the old values; applying them is separate work.
- The toolchain pins are decisions, not applied changes: `go.mod` is still `go 1.24` and
  no Rust toolchain file exists yet.
- A2's §3.2 fifth point (build-lane persistence) stays an open procedure under O5; the
  ruling confirms the wording, not a completed procedure.
- The final name for the C-21 run-level record is a working name in A4; the corrective
  re-issue fixes it.
- The licence sweep that decides which A3 rows are withheld is separate work (T4) and
  has not run here.
