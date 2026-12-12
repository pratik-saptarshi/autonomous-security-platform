# Spike report — evidence envelope (rank 4) and Chainloop/Witness reuse (rank 6)

Date: 2026-12-12 · Status: findings only, **not an adopted decision** · Timebox: single session · Scope: design-stage repo, so nothing here is code in this repo.
Method: upstream repos cloned shallow and **read, never executed**; rank 4 prototype built and run in a scratch dir (source kept as `2026-12-12-dsse-spike.go.txt`, deliberately not `.go`: the repo has no Go module and the TDD/eval-first gate forbids landing code without a failing eval).

## Spike A — in-toto Statement + DSSE (+ SLSA provenance predicate)

Prototype: build an in-toto Statement v1 (SLSA provenance v1 predicate type), wrap in a DSSE envelope, sign (ed25519 test key), verify, then attack it.

| # | Case | Result |
|---|---|---|
| 1 | Valid envelope verifies | pass |
| 2 | Payload tampered | rejected |
| 3 | Wrong verification key | rejected |
| 4 | `payloadType` swapped | rejected |
| 5 | Replay of an old valid envelope, stale evidence, wrong subject, key-to-role binding, revocation | **not checked by the library** (by construction: DSSE authenticates bytes only; not separately tested) |

Findings
- Libraries used: `in-toto/attestation` v1.2.0 (Apache-2.0), `go-securesystemslib` v0.11.1 (MIT). Pure Go, 16 modules total including test deps, no cgo. Resolves with a Go 1.25 toolchain.
- Matches P3 exactly: signature = authenticity. Everything P4/P5/P9 care about (freshness, monotonic version, subject binding, revocation, who may sign what) is **ours to build**; rows of case 5 become the first eval fixtures.
- Not tested: cosign/ECDSA or keyless (Fulcio) signing, timestamping, offline trust-root verification, Rust-side envelope parsing, SLSA level claims. A provenance document does not by itself establish a SLSA level.

Recommendation: adopt Statement v1 + DSSE as the canonical envelope (candidate ADR-M3-01) and write the case 5 fixtures *first*.

## Spike B — Chainloop vs Witness/Archivista (read-only inspection)

| | Chainloop | Witness | Archivista |
|---|---|---|---|
| Licence | Apache-2.0 (repo root); `extras/dagger` and Helm chart carry their own LICENSE files, not audited | Apache-2.0 | Apache-2.0 |
| Last commit seen | 2026-12-12 | 2026-09-21 | 2026-09-04 |
| Shape | CLI + control plane + artifact CAS; ~96k / ~239k / ~10k lines of Go in `app/cli`, `app/controlplane`, `app/artifact-cas` (incl. tests/generated) | Single CLI, no server needed to attest | Server: needs MySQL or Postgres plus object storage; GraphQL |
| Runtime deps (README) | OIDC provider, PostgreSQL, secret manager (Vault/cloud), CAS backend | none for collection | SQL DB + file store |
| Policy | Embedded OPA/Rego, own contracts and policies | Own policy language; OPA module in go.mod | n/a |
| Offline / local | CLI has `--dry-run` and local state; default flow records to a control plane (README: Chainloop Cloud by default). End-to-end offline not verified | CLI-local | server |
| Commercial layer | "Platform" adds PR merge check, LLM reviewers, AI Session Score; README says OSS is complete alone | TestifySec offers managed hosting | same |
| AI-session evidence | Yes: `pkg/attestation/crafter/materials/aicodingsession` and AI security-context materials | no | no |

Findings
- Chainloop's value sits in its control plane, which is the part ASP is building. Importing its `pkg/` drags a ~480-line `go.mod` and requires a very new Go toolchain; reuse by import is poor value. Reuse by **schema/pattern** (evidence contracts, AI-session material, redaction) is realistic.
- Running it means ≥4 services (control plane, CAS, Postgres, secret store, OIDC) against P10 (single-operator operability). Embedded Rego means a second policy authority if its results ever gate (P1/OPA-sole-authority).
- Witness is the closest to P10 (CLI-only collector) but ships its own policy engine; use it, if at all, strictly as a collector. Archivista adds a DB-backed service we would not otherwise need.
- Last-commit dates only; no activity-rate or maintainer-health analysis was done (shallow clones).

Recommendation
1. Native Go evidence store on in-toto/DSSE remains the default.
2. Chainloop: **Option B only** (external evidence-provider adapter, translated at an ACL, its policy results advisory) and demand-gated; study its AI-session material for R4 schema ideas.
3. Witness: candidate collector only if a producer needs it; not a dependency of the kernel.
4. Do not adopt a full Chainloop deployment.

Not done: running any upstream code, transitive-dependency licence scan, docs.chainloop.dev review, performance or storage testing.
