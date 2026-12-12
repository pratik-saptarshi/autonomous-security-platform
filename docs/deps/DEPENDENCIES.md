# Declared platform dependencies

Declarative registry (ADR-0001). Enforcement (digest verification at deploy, fail closed) lands in TASK-0106 via the TASK-0007 vendor-pinning apparatus; until those tasks pass their evals this file is **a declaration, not an enforced gate**, and nothing is installed from it.

## NeuroStrata (`neurostrata-mcp`)
| Field | Value |
|---|---|
| Upstream | https://github.com/Cognilogical/NeuroStrata |
| Pinned version | v1.19.1 (tag object 3cffefe…, commit 808e130…; published 2026-11-24) |
| Licence | MIT (transitive licence scan pending: TASK-0111) |
| Role | Independent, supervised, secondary runtime process: memory, task graph, memory graph, AST graph. Not authoritative, not evidence; the gate never calls it. |
| Installed by | Control-plane/agent profile deployment, always (owner's O4); that this excludes the offline CLI/gate is the author's reading, pending owner confirmation (A2 §3.2) |
| Artifacts (sha256 of the archive) | linux-amd64 `1a5a75981f40d7f9c546cda0cb577631671bb9dae6d71229ff231af81597f205` · linux-arm64 `780be9df7ac68555faef6cd5d5d75c0d57af9701af116cb166dbac2a4bba432f` · darwin-arm64 `5b7ce90c9398ffe8f49b2f3a1103aea6be9589b7a1176774d1b3363a3595504a` · windows-amd64 `f66b2173dd53fffa3199f7b25cbd5499cf7d22c57d801b6ff3b73df453c80340` (no darwin-amd64) |
| Extracted linux-amd64 binary | `441a17212542d48d7a269f51d1eea48fab080f20d94c3fbbb98cd7975ee158f0` (137,017,080 bytes) |
| Authenticity | Upstream publishes checksums only (no signature/provenance): Cognilogical/NeuroStrata#750. Our manifest is the trust anchor and must be signed by us. |
| Upgrade | Deliberate re-vendor only, with an eval; never "latest" at build or deploy. |

### NeuroStrata embedding model (owner-approved 2026-12-12)
| Field | Value |
|---|---|
| Model | `NomicEmbedTextV15` (nomic-embed-text v1.5, 768 dimensions; NeuroStrata's default) |
| Approval | The owner approved this model as trusted, in session, 2026-12-12 |
| Source | Hugging Face hub, fetched by NeuroStrata (fastembed) on first use; hosts allowed in the owner's Default cloud environment: `huggingface.co`, `cdn-lfs.huggingface.co`, `cas-bridge.xethub.hf.co` |
| Integrity | NeuroStrata verifies the ONNX weights against a SHA-256 pinned in its source (`src/embed.rs`) and refuses a mismatch. Our TASK-0106 must additionally record that digest in our own manifest and, for deployments, pre-seed the model cache from a verified copy so production never fetches at run time. |
| Not verified | The download itself has not been run; model licence terms not yet reviewed (TASK-0111 scope); size and cache location in a deployment. |
