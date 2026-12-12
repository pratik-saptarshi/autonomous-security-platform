# Runtime Amendment A2 (DRAFT) — NeuroStrata binary as a pinned runtime dependency

Status: **DRAFT for owner adoption. Not adopted. Nothing is vendored, built or wired.** Amends A1 (PR #3, `docs/plans-amendments-a1`) by proposal only; A1 and v1.1/v1.2 are untouched. Date: 2026-12-12.

## 1 · The owner's instructions (as received) and how they are read
1. "Add latest NeuroStrata binary as a build runtime dependency for asp, for durable task management, persistent memory management and AST, taskgraph and memory graph capabilities at runtime."
2. "Check on github.com/cognilogical/neurostrata releases."
3. "Use both the [ledger?] and NeuroStrata runtime — one is persistent on local disk and the other is a runtime in-memory representation." The message was garbled; **read as**: use *both* the Canonical Event Ledger and NeuroStrata at runtime — the ledger as the durable on-disk record, NeuroStrata as the runtime working representation (task graph, memory graph, AST). **Owner to confirm (O1).**

## 2 · Verified facts about the upstream (read-only inspection, 2026-12-12)
| Item | Finding |
|---|---|
| Repo / licence | `Cognilogical/NeuroStrata`, MIT ("Copyright (c) 2026 Kenton"). Upstream is a third-party repo, not this project's. |
| Latest tagged release | **v1.19.1** (changelog dated 2026-11-24; tag object `3cffefe…`, commit `808e130…`). Highest tag present; releases UI/API not readable from this session, so "latest" = highest tag with published assets. `main` HEAD (`2641871`, 2026-12-11) is newer than the tag; a rolling nightly channel also exists (per its workflow). |
| Assets (SHA256SUMS) | linux-amd64 `1a5a7597…f205`, linux-arm64 `780be9df…432f`, darwin-arm64 `5b7ce90c…504a`, windows-amd64 `f66b2173…0340`. **No darwin-amd64.** |
| Linux binary | `neurostrata-mcp`, ELF x86-64, dynamically linked (glibc), 137,017,080 bytes, sha256 `441a1721…58f0`. Archive checksum verified against SHA256SUMS: OK. **Binary was not executed.** |
| Authenticity | Release assets (API listing, v1.19.1/v1.19.0/v1.18.1): binaries + `SHA256SUMS` + unsigned `test-receipt.txt` only. No signature, Sigstore bundle, provenance attestation or SBOM. Same-channel checksum = integrity only; under P3 this is hashing, not signing. Reported upstream: Cognilogical/NeuroStrata#750. |
| Build | Rust 1.100.0 pinned, `cargo build --release --locked`, actions SHA-pinned, test receipt before publish. Embeds LadybugDB (C++), Tantivy, FastEmbed/ONNX, six-language Tree-sitter AST, W3C RDF/SPARQL/SHACL; local loopback daemon `127.0.0.1:34343`, MCP interface; installs harness plugins/hooks by default. |
| Capability match | Task management (claim/update/complete, gates), tri-strata memory, AST + rule graph, memory/task graph: all present upstream. |

## 3 · Conflicts with adopted decisions, and proposed resolutions
| # | Conflict | Proposed resolution |
|---|---|---|
| C1 | "Latest" vs pinning, determinism (P9, TASK-0007). | Pin the latest release **by digest at vendoring time** (v1.19.1 today). Upgrade = deliberate re-vendor through TASK-0007's apparatus, with an eval. Never "latest at build". |
| C2 | A1 §1(b): the runtime task record is the **ledger**, not NeuroStrata; NeuroStrata holds no authority and its entries are never evidence. | Keep A1's conflict rule. Reconcile by role: **ledger = durable, signed, authoritative record on local disk; NeuroStrata = runtime working representation** (task graph, memory graph, AST graph), populated from ledger events and rebuildable from them, never written back (P1, consistent with "read models are rebuilt from the ledger"). "Durable task management" is satisfied by the ledger; NeuroStrata supplies the runtime task *graph/queue view*. If the owner wants NeuroStrata to hold authoritative task state, that is an A1 reversal and a spec-version event (O2). |
| C3 | A1/D5: a Go MCP client inside the control-plane binary, "not a new deployed component". A bundled binary is a second process (137 MB, Rust/C++, embeds ONNX). | Ship the pinned binary as an **optional runtime dependency of the control-plane/agent profile**, supervised by the control plane, loopback only. The Signing Service stays the only new separately deployed component (D5) unless the owner rules otherwise (O3). One daemon per store. |
| C4 | `asp` CLI promises offline operation with zero mandatory persistent services; the gate never calls NeuroStrata (A1). | Dependency applies to the control-plane/agent runtime profile (M4/M7 and R3/R4), **not** to the offline CLI or gate. "Dependency for asp" is scoped to that profile (O1). |
| C5 | AST ingest parses hostile repo code with a trusted-zone daemon (trust zones; Rust confined to the untrusted-input boundary). | AST ingest of scanned repositories runs **only inside isolated Zone 2 workers** or on owner-trusted repos; never in the trusted zone against untrusted code. Eval: hostile-repo ingest cannot reach keys/credentials. |
| C6 | Upstream auto-installs plugins/hooks into harnesses and git. | Run with installers/hooks disabled for platform use; A1's rule stands that repo-directed daemon use is an injection surface. Eval: no hook or plugin files written. |
| C7 | P7 licensing pass on the exact artifact; dependency tree is large (vendored OpenSSL, ONNX Runtime, LadybugDB). | Transitive licence scan of the pinned build before adoption (not done). Language policy: upstream Rust is consumed unmodified like upstream Python services — needs a one-line ADR clarifying "upstream binaries" (O4). |
| C8 | Supply-chain trust: no signature/provenance upstream. | Our manifest records the digest and is signed by us (P3). Either build from the pinned tag with `--locked` and record our own provenance, or request signed upstream provenance; reproducibility of upstream binaries is unproven. |

## 4 · Proposed work (unregistered; IDs assigned at adoption, after TASK-0105)
Eval-first for each; none starts before A2 adoption and TASK-0007 exist.
1. Pin & verify: `PROVENANCE.md` + digest manifest for the NeuroStrata artifact; eval: a one-byte change or wrong digest fails integrity; build never downloads "latest".
2. Supervisor/launcher in the control plane: loopback only, namespace `asp` enforced client-side; evals: refuses non-loopback, refuses other namespaces, daemon down → run proceeds with the NO-CONTEXT marker (A1) and the gate is unaffected.
3. Ledger→NeuroStrata projection: task graph and memory graph rebuilt from ledger events; evals: projection is replayable and cannot write back; divergence is reported, never repaired (P1).
4. AST ingest in isolated workers only (C5), plus hook/plugin-install suppression (C6).
5. Licence scan of the pinned artifact (C7); ADR for "upstream binaries" (C7/O4).

## 5 · Owner decisions required
- **O1** Confirm the reading of instruction 3 and that the dependency is scoped to the control-plane/agent runtime profile, not the offline CLI/gate.
- **O2** Confirm ledger stays authoritative for task state (recommended), or rule that NeuroStrata becomes authoritative (reverses A1).
- **O3** Accept NeuroStrata as a supervised second process for that profile (recommended) or require embedding via the Go MCP client only.
- **O4** Approve an ADR treating pinned upstream binaries (not only Python services) as non-platform code.

## 6 · Not verified
Runtime behaviour of the binary (never executed), whether its embedding model downloads at run time (network need), memory/disk footprint, transitive licences, cross-platform parity, performance, reproducibility of upstream builds, the Releases page contents beyond tags and SHA256SUMS.
