# Architecture Brief (Condensed) — Autonomous Security Platform

*Condensed from the adopted architecture brief v1.1 (2026-12-08). Status: **adopted, pilot-only** — production deployment is not authorized. Where this summary and the full brief disagree, the full brief governs.*

## Principles

| # | Principle | Forbidden pattern |
|---|---|---|
| P1 | **One authoritative writer per domain.** | Bidirectional sync or "reconciliation" between writable stores. |
| P2 | **VEX ≠ business exception.** Technical applicability and business risk acceptance are separate records from separate authorities. | An exception that changes a VEX status; a VEX assertion that results from an exception. |
| P3 | **Hashing is not signing.** Hashes identify content; asymmetric signatures authenticate a producer — for receipts *and* events. | Calling a SHA-256 digest a signature. |
| P4 | **Fail closed on the unknown.** Missing, stale, invalid, or conflicting required evidence returns INDETERMINATE and blocks release. | Treating an unavailable check, store, or snapshot as a pass. |
| P5 | **Unknown is not pass** — for scanner coverage, Scorecard checks, provenance, and licensing alike. | Default-allow on absent data anywhere in the gate path. |
| P6 | **Agents propose; humans and policy dispose.** Agents scan, correlate, draft remediation, request exceptions. They never approve, sign, or bypass policy. | Agent self-approval, agent-held signing keys, agent access to exception approval. |
| P7 | **Permissive core, isolated copyleft.** Kernel, contracts, and gate are permissively licensed; copyleft/edition-limited components sit behind adapters in separate processes, after a licensing pass on the exact artifact. | Linking copyleft code into the core; assuming a process boundary alone settles a legal question. |
| P8 | **Backend-neutral exit.** Durable value lives in backend-neutral schemas and the evidence store. | Exposing an upstream schema directly to the CLI, agents, or policy inputs. |
| P9 | **Deterministic gate.** Same inputs + same bundle + same explicit evaluation time → same decision, any machine, online or offline. | Wall-clock reads, network calls, or unpinned bundles inside policy evaluation. |
| P10 | **Single-operator operability is a design constraint.** If one person cannot upgrade, back up, restore, and explain it, it does not ship. | Mandatory service sprawl, unowned components, undocumented manual steps. |

## Logical architecture

```mermaid
flowchart TD
    P["Producers: SAST / Secrets / IaC · SBOM · ZAP (ephemeral) · Scorecard"]
    C["Canonical contracts: SARIF · CycloneDX · SLSA · signed events"]
    K["Go assurance kernel: normalize · identity resolution · evaluate"]
    CP["Control-plane binary (Go): Exception Authority · Event Ledger · Identity & Alias Registry · Freshness Monitor"]
    DT["Dependency-Track — component domain (pilot 1)"]
    SO["SecObserve — application domain (pilot 2)"]
    OPA["OPA — single policy authority"]
    EV[("Signed evidence store: originals + signed manifests + receipts")]
    SIGN["Signing Service (separate, trust boundary)"]
    GUAC["GUAC — read-only projection, deferred & demand-gated"]

    P --> C --> K
    K --> CP -->|"signed, versioned, freshness-checked snapshot"| OPA
    K --> DT --> OPA
    K --> SO --> OPA
    OPA -->|"decision receipt"| EV
    K --> EV
    SIGN -.->|"signs receipts, manifests, events"| EV
    CP -.->|"ledger events"| GUAC

    style K fill:#00ADD8,color:#fff
    style OPA fill:#7d5ba6,color:#fff
    style EV fill:#2e7d32,color:#fff
    style GUAC fill:#999,color:#fff,stroke-dasharray: 5 5
```

Local scans and policy evaluation require no persistent service. Persistent stores receive one-way events; read models and GUAC are rebuilt from the ledger, never written back.

## Components

| Component | Role | Notes |
|---|---|---|
| OPA | Single policy authority / gatekeeper | Embedded Go SDK & CLI; pinned bundle, restricted built-ins, pinned capabilities file |
| OpenSSF Scorecard | Repo governance & dependency health | Separate governance track — never an input to finding risk |
| Dependency-Track | SBOM inventory, post-release CVE tracking, VEX | Pilot 1 (component domain) |
| SecObserve | App vulnerability aggregation & triage | Pilot 2 (application domain) |
| OWASP ZAP | DAST | Ephemeral worker only |
| Control-plane binary *(new, Go)* | Exception Authority, Event Ledger, Identity & Alias Registry, Freshness Monitor | One deployed binary with modules — not five services |
| Signing Service *(new, Go)* | Signs receipts, manifests, events; key custody/rotation/revocation | Only separately deployed new component (trust boundary) |
| GUAC | Supply-chain graph / blast radius | Deferred; read-only; two pre-registered demand queries only |
| DefectDojo CE | App-domain fallback | Activated only by a recorded decision at a gate, never silently |

## The gate: five outcomes

Required inputs: normalized findings snapshot, exception snapshot, provenance status, licensing status, and a **signed scanner-coverage completeness attestation**. A missing required input is INDETERMINATE, not an empty list.

| Outcome | Meaning | Enforcement | Exit code |
|---|---|---|---|
| ALLOW | All required controls satisfied on complete, fresh evidence | Proceed, subject to other required checks | 0 |
| REVIEW | An authorized human decision is required | Hold until the decision is recorded | 10 |
| DENY | Policy violation on complete, fresh evidence | Block | 20 |
| INDETERMINATE | Evidence absent, stale, invalid, conflicting, or coverage incomplete | Block by default | 30 |
| EXECUTION_ERROR | The evaluation itself failed (engine, bundle, input decoding) | Block; alert the operator; never a policy result | 40 |

Exit codes are part of the versioned CLI contract; automation branches on the code, not message text. There is no outcome that means "proceed despite missing evidence."

**Prioritization** (no composite score): lexicographic ordering — KEV → reachable Critical → reachable High → non-excepted before excepted at equal severity → EPSS band → age; exception expiry is a final tiebreaker with its own review queue. **Hard floor:** an unaccepted Critical or KEV-listed finding blocks regardless of ordering; only a *signed disposition from the sole-writer domain store* clears the floor, and that disposition is surfaced on the receipt. Base risk is fully specified: CVSS v4 preferred, v3.1 as fallback, never numerically blended; EPSS used as a band only; KEV as a boolean override; Scorecard never counted in finding risk.

**Policy governance:** author ≠ approver for Rego changes (approval is a separate, ledger-recorded action); every bundle ships a golden test suite including floor-bypass attempts; CI fails if a restricted built-in appears in bundle source; a pinned OPA capabilities file bounds what the evaluator can run. Bundle age (pilot values): warn > 90 days, block *evaluation* > 180 days — old evidence still *verifies* under its original bundle indefinitely.

## State ownership

| Domain | Sole writer | Everyone else |
|---|---|---|
| Application findings & dispositions | SecObserve (pilot 2) | Read-only / events |
| Component inventory & VEX | Dependency-Track (pilot 1) | Read-only / events |
| Business exceptions | Central Exception Authority (control-plane module) | Native-tool suppressions are advisory only |
| Domain events | Canonical Event Ledger (append-only, versioned, signed; polling-first transport) | Consumers never write back |
| Blast-radius / graph views | Nobody — GUAC is a rebuildable read-only projection | Rebuilt from the ledger |

Entity identity: repo + commit/digest + PURL (with version) + vulnerability ID + location/rule for first-party findings. Vulnerability aliases (CVE/GHSA/OSV) are mapped by the Identity & Alias Registry; ambiguous aliases are quarantined, never guessed.

## Evidence & signing

- Originals are **hashed** (content identity) and manifests, decision receipts, and ledger events are **asymmetrically signed** (producer authenticity) by the Signing Service, using Cosign-compatible envelopes (exact artifacts pass a licensing/trust-material verification before use).
- Evidence store is content-addressed and retention-controlled, with a WORM option for release evidence. **Retention: 3 years** for originals, signed manifests, and receipts.
- Signatures do not prevent deletion — retention, replication, and access control are separate controls. Restore is tested, not assumed.
- Key lifecycle: rotation at least annually and immediately on suspected compromise or custody change; successor keys are published into the trust-root bundle before the old key stops signing. Connected revocation ships with the trust-root bundle; air-gap revocation lists ride the same signed-media channel as intelligence bundles, and the CLI refuses to verify with a trust bundle older than the freshness bound. A leaked offline key is treated as able to forge receipts until retained evidence is re-verified under the successor root — the brief states this rather than pretending revocation reaches a disconnected machine instantly.
- Long-term verifiability is a budgeted, recurring cost: schema/envelope migrations must preserve the ability to verify evidence written under every earlier version for the full retention period.

## Freshness (numeric bounds)

| Input | Connected | Offline / air-gap |
|---|---|---|
| Bulk exception snapshot | ≤ 4 hours | Inside signed validity window, ≤ 24 hours |
| Signed revocation feed | ≤ 15 minutes, checked independently | From latest signed bundle; age printed on the receipt |
| Disposition snapshot (per domain) | ≤ 4 hours | ≤ 24 hours, from a signed snapshot bundle |
| Component vulnerability intelligence | ≤ 24 hours | ≤ 7 days from a signed bundle; age printed on every receipt |
| Scorecard remote results | ≤ 7 days | Deferred mode: recorded UNKNOWN beyond 7 days |

Clock-skew rule: producer and evaluator clocks may differ by at most 5 minutes; an input timestamped > 5 minutes in the future is invalid (INDETERMINATE), never silently clamped. Monotonic version rule: every snapshot carries a strictly increasing version per domain; an evaluation accepts only a version ≥ the last seen — a lower version is stale by definition, whatever its timestamps say. Ages are computed from the snapshot's signed `issued_at` against the explicit evaluation time; both are recorded on the receipt.

## Exceptions

- Contents: exact finding/component scope (never a whole repository by default), rationale, compensating control, requester, approver, issue date, expiry. No compensating control → not issuable for Critical/KEV.
- **TTL:** 30 days max (Critical/KEV); 90 days max (High and below); nothing exceeds 90 days. **One renewal maximum**, as a fresh decision with fresh evidence — then fix or escalate to pilot review.
- **Budget (hard rule):** ≤ 3 active Critical/KEV exceptions, ≤ 15 total active, no repo-wide Critical exceptions. Breach is a governance defect: no new exceptions until remedied.
- **Expiry** is evaluated by OPA against the explicit evaluation time on every gate run — no grace period, no stale-snapshot path around it.
- **Emergency exceptions:** max 72 hours; hardware-token two-step ceremony by the operator, recorded in the ledger, mandatory post-hoc review; can never waive signing or evidence-integrity controls.
- **Drift reporting is detective only:** a scheduled divergence report compares local annotations against the authority's record (and carries the exceptions-vs-remediations trend). It changes nothing by itself.

## Trust & agents (summary)

Three zones: untrusted repository code → isolated ephemeral workers (no keys, validated artifacts out only) → trusted publisher, policy, signing, and exception authority. Fork PRs produce evidence, never receipts. OIDC is scoped per workflow (issuer, audience, subject, repo/branch/environment claims); unverified federation falls back to a scoped, short-lived, rotated secret held by one adapter — never a broad token, never a silent downgrade. MCP scopes are allowlisted (`findings:read`, `evidence:read`, `scan:request`, `remediation:propose`, `exception:request`); there is structurally no approve/sign/policy-write scope. Repository text and scanner output are data, never instructions.

## Language policy (summary)

Go for the kernel, CLI, control plane, signing, adapters, and gateway; Rust confined to the untrusted-input boundary (worker runner, SBOM/SARIF/CycloneDX parsers); shell for fail-closed shims only; **Python prohibited for platform code** — upstream Python services run isolated, pinned, and unmodified, and any other exception requires an ADR plus owner approval. This is deliberately stricter than the autonomous engineering platform this project takes its build discipline from.

## Tracked residuals (Phase 0)

Open items carried openly from the independent review, assigned to milestones in the architecture roadmap: trust-root bootstrap ceremony; REVIEW-outcome recording surface; queue-drain SLAs/WIP limits; monotonic high-water-mark store for stateless CI; the platform's own build provenance; backup key custody and ledger-specific restore verification; a numeric gate availability budget.

---

*License: this repository is MIT licensed (Copyright (c) 2026 Pratik Saptarshi). Upstream components keep their own licenses.*
