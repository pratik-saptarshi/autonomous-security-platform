# Runtime Amendment A2 — NeuroStrata as a declared, pinned platform dependency

Status: **ADOPTED on the owner's decisions O1–O4, 2026-12-12** (given in session and recorded below in paraphrase; the points in §3.2 remain pending the owner's confirmation and the design items tagged **[3.2-pending]** in §4 depend on them). Amends A1 (PR #3, `docs/plans-amendments-a1`) where stated; A1, v1.1 and v1.2 are not edited. Nothing is vendored, built or wired yet: every implementation task below is eval-first and unstarted.

## 1 · The owner's instructions (as received) and how they are read
1. "Add latest NeuroStrata binary as a build runtime dependency for asp, for durable task management, persistent memory management and AST, taskgraph and memory graph capabilities at runtime."
2. "Check on github.com/cognilogical/neurostrata releases."
3. "Use both the [ledger?] and NeuroStrata runtime — one is persistent on local disk and the other is a runtime in-memory representation." The message was garbled; **read as**: use *both* the Canonical Event Ledger and NeuroStrata at runtime — the ledger as the durable on-disk record, NeuroStrata as the runtime working representation (task graph, memory graph, AST). Reading adopted with O1/O2; the "in-memory" wording is loose: NeuroStrata is a disk-backed daemon, and "runtime working representation" is meant.

## 2 · Verified facts about the upstream (read-only inspection, 2026-12-12)
| Item | Finding |
|---|---|
| Repo / licence | `Cognilogical/NeuroStrata`, MIT ("Copyright (c) 2026 Kenton"). Upstream is a third-party repo, not this project's. |
| Latest tagged release | **v1.19.1** (changelog dated 2026-11-24; tag object `3cffefe…`, commit `808e130…`). Highest tag present; releases UI/API not readable from this session, so "latest" = highest tag with published assets. `main` HEAD (`2641871`, 2026-12-11) is newer than the tag; a rolling nightly channel also exists (per its workflow). |
| Assets (SHA256SUMS) | linux-amd64 `1a5a7597…f205`, linux-arm64 `780be9df…432f`, darwin-arm64 `5b7ce90c…504a`, windows-amd64 `f66b2173…0340`. **No darwin-amd64.** |
| Linux binary | `neurostrata-mcp`, ELF x86-64, dynamically linked (glibc), 137,017,080 bytes, sha256 `441a1721…58f0`. Archive checksum verified against SHA256SUMS: OK. **Binary was not executed.** |
| Authenticity | Release assets (API listing, v1.19.1/v1.19.0/v1.18.1): binaries + `SHA256SUMS` + unsigned `test-receipt.txt` only. No signature, Sigstore bundle, provenance attestation or SBOM. Same-channel checksum = integrity only; under P3 this is hashing, not signing. Reported upstream: Cognilogical/NeuroStrata#750. |
| Build (from source read, not executed) | Rust 1.100.0 pinned, `cargo build --release --locked`, actions SHA-pinned, test receipt before publish. Embeds LadybugDB (C++), Tantivy, FastEmbed/ONNX, six-language Tree-sitter AST, W3C RDF/SPARQL/SHACL; local loopback daemon `127.0.0.1:34343`, MCP interface; installs harness plugins/hooks by default. |
| Capability match | Task management (claim/update/complete, gates), tri-strata memory, AST + rule graph, memory/task graph: all present upstream. |

## 3 · Owner decisions (adopted 2026-12-12)
| # | Decision |
|---|---|
| O1 | Use NeuroStrata **both** for the current build in the cloud (build lane) **and** for the control-plane agent surface (runtime). |
| O2 | The ledger stays authoritative for task state (A1 conflict rule stands). |
| O3 | NeuroStrata runs as an **independent, supervised, secondary** process. |
| O4 | Pinned upstream binaries are **non-platform code but a declared platform dependency, always installed during platform deployment** (ADR-0001). |

## 3.1 · What A2 amends (explicit; nothing below is silent)
| Prior text | Change |
|---|---|
| A1 §21 and v1.2 **D5**: NeuroStrata is a Go MCP client module, "not a new deployed component"; the Signing Service is the only separate deployment | **Amended**: the control-plane/agent profile also runs NeuroStrata as a second, supervised, secondary, non-authoritative process. P10 operability note required: it must be upgradable (re-vendor), backed up (export), restorable and explainable by one operator; TASK-0106/0107 evals must show this. |
| A1 §21: NeuroStrata is memory only | **Amended**: also hosts a task graph and AST graph as a rebuildable projection (O1/O3). |
| A1 §1(c)/conflict rule ("for what the platform knows or learned, NeuroStrata governs") | **Narrowed and split**: NeuroStrata still governs learned *memory* as memory, but it is never authoritative over ledger facts, and the graph projections it hosts are non-authoritative views. the task/memory/AST *graph projection* is rebuildable from the ledger; *learnings memory* is not rebuildable and stays pointer-linked to ledger facts. Neither is authoritative over the other's facts: the ledger governs what a task did; learned memory is never evidence. |
| A1 §4, §21.6, §21.7, R0 exit bullet, TASK-0103/0105 build-lane branch (namespace `asp`, inscription provenance `build-lane`) | **Superseded for the build lane**: the lane uses its own instance and namespace `asp-build`. Those A1 items are restated against `asp-build`; the R0 exit bullet's "verified asp inscription per closed task" is **unsatisfiable under ephemeral containers until O5 is resolved** and is suspended until then. A1 allowed manual inscription via the sanctioned route only; A2 permits build subagents to use the build-lane instance directly (broader contact, confined to that instance). |
| README/ARCHITECTURE: no persistent service for local use | **Unchanged for the CLI and gate**; text to be clarified to "CLI/gate: none; control-plane profile runs a secondary daemon" when TASK-0106 lands. |

## 3.2 · Points decided on the owner's behalf, pending confirmation
Scope of "always installed" = control-plane/agent profile deployment, not the offline CLI/gate (interpretation of O4); AST-ingest trust-zone rule (§4.6) including treating this repository as owner-trusted; licence scan as a deployment gate (TASK-0111); milestone placement (supervisor at M4, earlier than A1's M7 client); and the build-lane persistence procedure (O5). Silence is not adoption of these; they take effect when confirmed.

## 4 · Resolved design
1. **Two stores, two roles.** Ledger = signed, append-only, durable on local disk, authoritative for what a runtime task did. NeuroStrata = runtime working representation (task graph, memory graph, AST graph) and memory; populated from ledger events, rebuildable from them, never written back (P1). It holds no authority and is never evidence; the gate never calls it (A1 §21 unchanged).
2. **Declared dependency (O4).** NeuroStrata is declared in `docs/deps/DEPENDENCIES.md` and installed by the control-plane/agent deployment process, at the pinned digest only. "Latest" means the latest release **at the time of each deliberate re-vendor** (v1.19.1 today), never at build or deploy time. Deployment verifies the digest and fails closed on mismatch (P4).
3. **Scope.** **[3.2-pending]** "Always installed" applies to deployment of the control-plane/agent profile. The offline CLI and the gate do not require it, do not call it, and must work with it absent (offline promise; A1).
4. **Supervision (O3).** The control plane launches and supervises it as a secondary process: loopback only, namespace `asp` enforced client-side, one daemon per store. If it is down, runs proceed with the NO-CONTEXT marker (A1) and the gate is unaffected.
5. **Build lane (O1, amends A1's build-time rule).** **[3.2-pending]** The SDLC build lane may use NeuroStrata, but only an **instance and store separate from the platform runtime store**, under its own namespace (`asp-build`), with installers, hooks and harness plugins disabled, loopback only, run from an isolated home directory. Build subagents never touch the runtime `asp` store; repo content is never allowed to direct the daemon (injection surface). Build-lane memory is working memory for builders, not SDLC authority: Project #6 and `docs/plans/` remain the plan of record, and `docs/sdd/progress.md` the build ledger. Persistence caveat: cloud containers are ephemeral, so durable build-lane learnings must be exported (secret-scanned) or re-inscribed; **open item O5**.
6. **Trust zones.** **[3.2-pending]** AST ingest of scanned or untrusted repositories runs only inside isolated Zone 2 workers; ingest of owner-trusted repositories (including this one) may run in the build lane.
7. **Supply chain.** Upstream ships checksums only (reported: Cognilogical/NeuroStrata#750). Until signed provenance exists, our manifest records the digest and we sign it (P3), and the licence scan (C7) must pass before the first runtime deployment.

## 5 · Registered work (new FEAT-9.8, CAP-9; IDs follow TASK-0105; each eval-first, none started). Registration in the plan of record (PR #3 lineage) is pending; IDs are reserved here.
| Task | Scope | Milestone | First failing eval |
|---|---|---|---|
| TASK-0106 | Pin & verify the NeuroStrata artifact via the TASK-0007 apparatus: `PROVENANCE.md`, digest manifest, deploy-time verification | M0/R0 (extends 0007), enforced at deployment | wrong or modified digest fails closed; no "latest" resolution anywhere |
| TASK-0107 | Supervisor/launcher in the control plane: loopback only, namespace-locked, restart policy, secondary status | M4 | non-loopback and foreign-namespace refused; daemon down → NO-CONTEXT marker, gate unaffected |
| TASK-0108 | Ledger → NeuroStrata projection of the task graph and memory graph; replay-rebuildable; no write-back | M4/M7 | rebuild from ledger equals live view; write-attempt fixture fails |
| TASK-0109 | Isolated AST ingest (Zone 2 workers) and hook/plugin-install suppression | M6/M7 | hostile-repo ingest cannot reach keys; no hook/plugin file written |
| TASK-0110 | Build-lane instance: separate store, `asp-build` namespace, disabled installers, export/persistence procedure | build lane, now | build lane cannot read or write the runtime `asp` store; no files written outside its home |
| TASK-0111 | Licence scan of the pinned artifact and its transitive dependencies (P7) | before first runtime deployment | scan report reproducible against the pinned digest |
Traceability: CAP-9 → FEAT-9.8 → TASK-0106–0111; architecture v1.2 §21 (A1) plus this amendment. Modeling note: the projection (0108) touches the Evidence and Governance contexts; model-first per v2 §6.

### 5.1 Story anchoring (answers review finding on PR #5)
The anchor chain is CAP → FEAT → US (acceptance criteria) → TASK; INTERNAL features are anchored CAP → FEAT → TASK with task fixtures standing in for story criteria (amendment F4, only where ruled internal with a reason). A2 introduces FEAT-9.8; this table gives each task its anchor. **The INTERNAL rulings are the controller's proposal and take effect on the owner's confirmation; until then none of these tasks may start.** No new user story is invented: only TASK-0107 has an operator-observable edge, and A1's US-9.9 already covers it.
| Task | Anchor | Reason / story criterion it relies on |
|---|---|---|
| TASK-0106 pin & verify | CAP-9 → FEAT-9.8 → TASK (INTERNAL) | Deployment plumbing; no persona observes it except as a refused install; eval fixtures stand in (wrong digest fails closed). |
| TASK-0107 supervisor | CAP-9 → FEAT-9.8 → **US-9.9** (A1) → TASK | Observable edge: with NeuroStrata down, the run carries the NO-CONTEXT marker and outcomes are unaffected (US-9.9 criterion, eval `neurostrata-unavailable-no-context-marker`). Remaining supervisor behaviour is internal. |
| TASK-0108 projection | CAP-9 → FEAT-9.8 → TASK (INTERNAL) | Read-model rebuild; observable only through governance reports (existing stories). Fixtures: replay equality, write-attempt fails. |
| TASK-0109 isolated AST ingest + hook suppression | CAP-9 → FEAT-9.8 → TASK (INTERNAL) | Hardening of an internal boundary; fixtures: hostile-repo ingest cannot reach keys, no hook/plugin file written. |
| TASK-0110 build-lane instance | CAP-9 → FEAT-9.8 → TASK (INTERNAL) | Build tooling, not a product surface; fixtures: cannot read or write the runtime `asp` store. |
| TASK-0111 licence scan | CAP-9 → FEAT-9.8 → TASK (INTERNAL) | Pre-deployment gate evidence; fixture: reproducible report against the pinned digest. |

## 6 · Not verified
Runtime behaviour of the binary in a deployment, whether its embedding model downloads at run time (network need), memory and disk footprint, transitive licences, cross-platform parity, upstream build reproducibility, and the Releases page beyond API-listed assets.
