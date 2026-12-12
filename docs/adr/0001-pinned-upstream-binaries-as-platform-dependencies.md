# ADR-0001 — Pinned upstream binaries are non-platform code and declared platform dependencies

Status: **Accepted by the owner, 2026-12-12** (Amendment A2, decision O4). Supersedes nothing; clarifies AGENTS.md §4 and the language policy.

## Context
The language policy confines platform code to Go (and Rust at the untrusted-input boundary) and prohibits Python, with a carve-out only for upstream **Python services** (SecObserve, DefectDojo CE, Faraday CE) run pinned and unmodified. NeuroStrata is an upstream Rust daemon the platform depends on at runtime. The policy did not say how such a binary is classified.

## Decision
1. A third-party upstream binary consumed **unmodified** and pinned by digest is **not platform code**, whatever its implementation language. The language policy applies to code this project writes, not to dependencies it runs.
2. Such a binary is a **declared platform dependency**: listed in `docs/deps/DEPENDENCIES.md` with upstream, version, licence, digest and verification procedure; installed by the platform deployment process; verified before use; fail closed on mismatch.
3. It runs as an independent, supervised secondary process, with least privilege, and never as part of the gate, policy evaluation or evidence path unless a later ADR says so.
4. Modifying it, forking it, or linking it into platform binaries is **not** covered and needs its own ADR (P7 isolation and licensing pass).

## Consequences
- The deployment process gains an install-and-verify step (TASK-0106) and a supervisor (TASK-0107).
- "Latest" is resolved only at a deliberate, reviewed re-vendor; never at build or deploy.
- Upstream supply-chain weaknesses (checksum-only releases) are compensated by our own signed manifest until upstream signs releases.
