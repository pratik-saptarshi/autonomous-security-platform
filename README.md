# Autonomous Security Platform

### An autonomous security & software supply-chain assurance platform — a portable Go assurance kernel, one policy authority, signed evidence, and a gate that fails closed.

![License](https://img.shields.io/badge/license-MIT-blue)
![Status](https://img.shields.io/badge/status-pilot%20%2F%20pre--alpha-orange)
![Core (planned)](https://img.shields.io/badge/core-Go%20%2B%20Rust%20%28planned%29-grey)
![Policy (planned)](https://img.shields.io/badge/policy-OPA%20%2F%20Rego%20%28planned%29-grey)
![Evidence (planned)](https://img.shields.io/badge/evidence-signed%20receipts%20%28planned%29-grey)

> **Honest status, up front:** this is a **design-stage, pilot-only** project. The architecture below is adopted and independently reviewed; the code is at the start of its roadmap (R0/M0). Production deployment is **not authorized**. Everything marked *planned* is a design target, not a shipped feature — see [Status & honesty](#status--honesty-whats-real-whats-planned).

---

## Why this exists

Security scanning today is fragmented and point-in-time: a SAST tool here, an SBOM spreadsheet there, a dashboard nobody checks after release day, and a "pass" that quietly meant *the scanner didn't run*.

This platform replaces that with **continuous, evidence-driven assurance**:

- Every scan produces **evidence**, not just a report.
- Every release decision is made by **one deterministic policy authority** from that evidence.
- Every decision comes with a **signed receipt** that explains *why* — and can be re-verified later, offline, by someone else.
- Missing, stale, or unverifiable evidence **blocks the release**. It never silently passes.

No proprietary ASPM. No server required for local work. No operations team required to run it.

## The idea: one answer, three surfaces

A developer, an autonomous agent, and a GitHub workflow should all get **the same security answer, from the same evidence, with a receipt that proves why.**

| Surface | Who it's for | What it does |
|---|---|---|
| **CLI-first (offline-capable)** | Developers, air-gapped teams | Scan locally, evaluate policy fully offline against a signed pinned bundle, produce and verify a signed receipt. Zero mandatory persistent services. |
| **Embeddable platform (API / MCP)** | Platform engineering, autonomous agents | Versioned REST/Go interfaces with the same semantics as the CLI; MCP tools for agents with least-privilege scopes — agents can *propose*, never approve. |
| **GitHub-native** | Repo maintainers, DevSecOps | Reusable workflows, commit-bound required status checks as the enforcement point, PR annotations drawn from the receipt — not raw scanner noise. |

## Architecture at a glance

```mermaid
flowchart TD
    subgraph Surfaces["Surfaces"]
        CLI["CLI-first<br/>(offline-capable)"]
        API["Platform API / MCP<br/>(agents propose only)"]
        GH["GitHub-native<br/>(required checks)"]
    end

    subgraph Producers["Signal producers & workers (isolated, ephemeral)"]
        SAST["SAST / Secrets / IaC"]
        SBOM["SBOM generation"]
        ZAP["OWASP ZAP<br/>(ephemeral DAST worker)"]
        SC["OpenSSF Scorecard"]
    end

    Contracts["Canonical contracts<br/>SARIF · CycloneDX · SLSA · signed events"]
    Kernel["Go assurance kernel<br/>normalize · resolve identity · evaluate"]
    CP["Control-plane binary (Go)<br/>Exception Authority · Event Ledger<br/>Identity & Alias Registry · Freshness Monitor"]
    DT["Dependency-Track<br/>component domain — pilot 1"]
    SO["SecObserve<br/>application domain — pilot 2"]
    OPA["Open Policy Agent<br/>single policy authority"]
    EV[("Signed evidence store<br/>originals + signed manifests + receipts<br/>3-year retention")]
    GUAC["GUAC<br/>read-only projection — deferred, demand-gated"]
    SIGN["Signing Service<br/>(separate: trust boundary)"]

    Surfaces --> Producers
    Producers --> Contracts --> Kernel
    Kernel --> CP
    Kernel --> DT
    Kernel --> SO
    CP -- "signed, versioned,<br/>freshness-checked snapshot" --> OPA
    DT --> OPA
    SO --> OPA
    OPA -- "5-outcome decision" --> EV
    Kernel --> EV
    SIGN -. "signs receipts, manifests & events" .-> EV
    CP -. "ledger events" .-> GUAC

    style Kernel fill:#00ADD8,color:#fff
    style OPA fill:#7d5ba6,color:#fff
    style EV fill:#2e7d32,color:#fff
    style GUAC fill:#999,color:#fff,stroke-dasharray: 5 5
```

Local scans and policy evaluation need **no persistent service**: producers feed the kernel, the kernel evaluates against a local snapshot, and the receipt is signed locally. Persistent stores, when deployed, receive one-way events — read models and GUAC are *rebuilt from the ledger*, never written back into a domain store.

### Trust zones

Untrusted code is scanned constantly — so the platform is built so that the thing being scanned can never reach the things that decide.

```mermaid
flowchart LR
    subgraph Z1["Zone 1 — Untrusted"]
        REPO["Repository code<br/>PRs, forks, scanner output<br/>(data, never instructions)"]
    end
    subgraph Z2["Zone 2 — Isolated workers"]
        WORK["Ephemeral scan workers<br/>one-shot · no keys · no credentials<br/>validated artifacts out, nothing else"]
    end
    subgraph Z3["Zone 3 — Trusted"]
        PUB["Trusted publisher"]
        POL["Policy (OPA) + bundles"]
        KEY["Signing Service<br/>key custody · rotation · revocation"]
        EXC["Exception Authority<br/>sole writer of exceptions"]
    end

    REPO -->|"artifacts only"| WORK
    WORK -->|"validated artifacts"| PUB
    PUB --> POL
    KEY -. "signs" .-> PUB
    EXC -. "signed snapshots" .-> POL

    style Z1 fill:#b71c1c,color:#fff
    style Z2 fill:#e65100,color:#fff
    style Z3 fill:#2e7d32,color:#fff
```

Fork PRs produce *evidence, never receipts*. There is **no `exception:approve` scope, no signing scope, and no policy-write scope anywhere in the agent surface** — those absences are structural, not permissions that could be granted by mistake.

## Key design decisions

These are the positions that make this platform different — each one was contested in an independent architecture review, and each survived on evidence (see [How this was designed](#how-this-was-designed)).

| Decision | Position | Why |
|---|---|---|
| **State ownership** | **One authoritative writer per domain.** No bidirectional sync, no accepted drift between writable stores. | Drift between two writable stores is a suppression channel: suppress a finding in one, and "reconciliation" makes it disappear everywhere. Drift *reporting* survives — as a detective control that changes nothing by itself. |
| **VEX ≠ business exception** | Technical applicability (VEX) and business risk acceptance are different records, written by different authorities. Granting an exception never changes a VEX status, and vice versa. | Conflating them lets a business decision silently rewrite a technical fact. |
| **Hash ≠ sign** | Artifacts are **hashed** for identity and **asymmetrically signed** for authenticity — receipts, manifests, *and* events. | A SHA-256 digest authenticates nobody. An earlier design specified "signed JSON (SHA-256)" with no signer, key, or verifier anywhere; the review rejected it on that sentence alone. |
| **The gate fails closed** | Missing, stale, invalid, or conflicting required evidence returns **INDETERMINATE** and blocks release. Unknown is never a pass — for findings, scanner coverage, provenance, and licensing alike. | A partial scan must never be able to masquerade as a clean one. Every run therefore emits a *signed scanner-coverage attestation*, and the gate requires it. |
| **No composite risk score** | Prioritization is a **lexicographic ordering** (KEV → reachable Critical → reachable High → …) plus a **hard floor**: an unaccepted Critical or KEV-listed finding blocks, regardless of any ordering. | A weighted formula with undefined inputs is not implementable twice with the same answer — and a score can always dilute a single-source critical. Ordering you can explain beats a number you can't. |
| **Exception budget: 3 / 15** | At most **3 active Critical/KEV exceptions** and **15 total** may exist at any time. No repo-wide Critical exceptions, ever. Breaching the budget is a governance defect and blocks new exceptions. | A machine limit on the operator's own authority. The realistic failure mode of a fail-closed gate run by one tired person is exception inflation — this is the countermeasure. |
| **Exceptions expire** | 30 days max for Critical/KEV, 90 days for High and below, **one renewal maximum** — then fix it or escalate it. Emergency exceptions: 72 hours max, granted via a hardware-token ceremony recorded in the ledger, with mandatory post-hoc review. They can never waive signing or evidence controls. | Accepted risk that never expires isn't a decision; it's an accumulation. |
| **Agents propose, never approve** | Agents may scan, correlate, draft remediation, and *request* exceptions. They never approve, sign, merge past a gate, edit policy, or widen their own scopes. | Automation should scale the work, not the authority. |
| **Deterministic gate** | Same inputs + same policy bundle + same explicit evaluation time → same decision, on any machine, online or offline. No wall-clock reads, no network calls, no randomness inside policy evaluation. | A gate you can't reproduce is a gate you can't audit. |

## Excerpts from the adopted architecture brief (v1.1)

> **On evidence** — "Hashes identify content; asymmetric signatures authenticate a producer — for receipts *and* events."

> **On the gate** — "Missing, stale, invalid, or conflicting required evidence returns INDETERMINATE and blocks release."

> **On operability** — "Single-operator operability is a design constraint. If one person cannot upgrade, back up, restore, and explain it, it does not ship."

> **On the exit** — "Durable value lives in backend-neutral schemas and the evidence store."

> **On drift** — "Drift reporting is detective only: a scheduled divergence report compares local annotations against the authority's record (and carries the exceptions-vs-remediations trend). It changes nothing by itself."

*Full brief: [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) (condensed).*

## Component portfolio

Built on permissively licensed, best-of-breed open source — composed, not monolithic. Copyleft components sit isolated behind adapters, never in the core.

| Component | Role | Posture |
|---|---|---|
| **Open Policy Agent (OPA)** | Single policy authority and release gatekeeper | Core — embedded Go SDK & CLI |
| **OpenSSF Scorecard** | Repository governance & dependency health | Core — CLI & GitHub Action (separate governance track; never an input to finding risk) |
| **OWASP Dependency-Track** | Continuous SBOM inventory, post-release CVE tracking, VEX | **Pilot 1** — component domain, proven first |
| **SecObserve** | Application vulnerability aggregation & triage | **Pilot 2** — application domain, after Pilot 1 |
| **OWASP ZAP** | Dynamic testing (DAST) for web/APIs | Ephemeral container worker — runs, reports, dies |
| **Control-plane binary** *(new, Go)* | Exception Authority · Canonical Event Ledger · Identity & Alias Registry · Freshness Monitor | Core — one binary, four modules (not five services) |
| **Signing Service** *(new, Go)* | Signs receipts, manifests, and ledger events; owns key custody, rotation, revocation | Core — the only separately deployed new component, because it sits on a trust boundary |
| **GUAC** | Supply-chain graph & blast radius | **Deferred** — read-only projection, activated only when a pre-registered query is actually asked and the kernel can't answer it |
| **DefectDojo CE** | Fallback for the application domain | Named fallback — proven by export/replay test, never silently substituted |
| **Faraday CE** | Specialist offensive-assessment workspaces | Demand-gated only |
| **ArcherySec** | — | **Excluded** — redundant orchestration, maturity concerns |

## Language policy

- **Go** — the assurance kernel, CLI, control-plane binary, Signing Service (Sigstore/cosign ecosystem), adapters, and gateway tooling. One static binary, fully offline-capable.
- **Rust** — confined to the untrusted-input boundary: the isolated worker runner and the SBOM/SARIF/CycloneDX parsers that handle hostile artifacts, where memory safety is a security property, not a preference.
- **Shell** — thin, fail-closed shims only. Never logic.
- **Python — prohibited for platform code.** Upstream services that *are* Python (SecObserve, DefectDojo CE, Faraday CE) run isolated, pinned, and **unmodified**; we consume them, we don't extend them. Any other exception requires an Architecture Decision Record proving no viable Go/Rust path, plus the owner's approval.

> **An honest note:** this policy is deliberately *stricter* than the [autonomous engineering platform](https://github.com/pratik-saptarshi/autonomous-engineering-platform) this project learns its build discipline from — that repo's durable core is Go, but much of its automation is Python. We copy its placement rule (compiled core for durable artifacts), its receipts, gates, vendor pinning, and runner strategy — not its language mix. Where its patterns are adopted, they are reimplemented in Go, not copied.

## Roadmap

Two roadmaps, one train: **product releases (R0–R5)** describe what users get; **build milestones (M0–M7)** describe what gets built, in dependency order. Each release ends at a measurable, demo-able exit gate — and the next one starts only on the owner's tap.

```mermaid
flowchart LR
    R0["R0 · Foundations<br/>a receipt you can trust,<br/>nothing to run"] --> R1["R1 · Component pilot<br/>Dependency-Track first"]
    R1 --> R2["R2 · Application pilot<br/>SecObserve + hard floor"]
    R2 --> R3["R3 · Exceptions & governance<br/>budget 3/15 · TTLs ·<br/>emergency ceremony"]
    R3 --> R4["R4 · Agent surface<br/>agents propose only"]
    R4 --> R5["R5 · Demand-gated extensions<br/>GUAC / Faraday —<br/>only when actually needed"]

    style R0 fill:#00ADD8,color:#fff
    style R5 fill:#999,color:#fff,stroke-dasharray: 5 5
```

### Product releases

| Release | Outcome | Exit criteria (flavour) |
|---|---|---|
| **R0 · Foundations** | A trustworthy local tool: scan, evaluate offline, signed receipt — no server | 100% of receipts verify on a second machine; identical inputs → identical decisions |
| **R1 · Component-domain pilot** | Dependencies watched *after* release, on one pilot repo | Affected release identified within one polling cycle of new intel; 0 receipts accepted for the wrong commit |
| **R2 · Application-domain pilot** | First-party findings through the same gate; hard floor live | Dedup precision ≥ 95% / recall ≥ 90% on labelled fixtures; 0 unaccepted Critical/KEV findings passing |
| **R3 · Exceptions & governance** | Accepted risk with a budget and an expiry | Exceptions ≤ budget (3/15) at all times; 0 expired exceptions honoured; 100% of emergency grants post-hoc reviewed |
| **R4 · Agent surface** | Agents scan, correlate, and draft fixes through MCP | 0 successful agent approval/sign/bypass attempts in drills and logs |
| **R5 · Demand-gated extensions** | GUAC / Faraday — only when a real question demands them | Pre-registered query answered better than the kernel baseline, inside its ops budget — or the item is dropped |

### Build milestones

| Milestone | Deliverable | Language |
|---|---|---|
| **M0** | Repo, toolchain, CI and gate skeleton; vendor-pinning apparatus | Go |
| **M1** | Canonical contracts + untrusted-input parsers, golden fixtures | Rust (parsers) · Go (schemas) |
| **M2** | Kernel + OPA gate: 5-outcome contract, exit codes, freshness & revocation, coverage attestation | Go |
| **M3** | Signing & evidence store: receipts *and* events, key lifecycle incl. air-gap revocation, 3-year retention | Go |
| **M4** | Control plane: one binary — exception authority + budget, ledger, identity/alias registry, freshness monitor | Go |
| **M5** | Domain adapters + pilot stores: Dependency-Track first, SecObserve second | Go |
| **M6** | Worker runners + GitHub-native surface: reusable workflows, OIDC, optional SARIF publishing | Rust (workers) · Go |
| **M7** | Agent surface (MCP, least-privilege) + demand-gated GUAC projection | Go |

Ops discipline is part of the roadmap, not an afterthought: a stated hours-per-week budget per release for the single operator, and when a release can't be operated inside it, the answer is to **cut scope, not add hours**.

## How this was designed

This architecture wasn't written in one pass and it wasn't reviewed by its own author.

1. **Two competing architecture briefs** were written: a *parallel triangulation* design (three posture stores run concurrently, consensus-tiered, with a composite risk score) and a *single-writer, pilot-first* design.
2. **Five independent review seats** — Architecture Critic, Security Auditor, Risk/Feasibility, Devil's Advocate, and an output-only seat that graded the documents as delivered — reviewed both briefs blind to each other.
3. **A verification audit** then checked every P0/P1 finding against the source text first-hand. It found **zero hallucinated findings**, and downgraded five overstated severities.
4. **An independent judge** — who had written none of the reviews — ruled item by item on the verified record only: the triangulation brief was **rejected as written (3.5/10)**; the single-writer brief was approved **for pilot only (7.5/10)**, under conditions.
5. **A different-family model review** (an OpenCode Go free model, run as an adversarial seat) scored the resulting synthesis **8/10** and caught seven more real problems — including a dual-control rule a single operator could never satisfy, and an inverted prioritization rule. The adopted v1.1 fixes them.

The surviving design is the one above. The rejected ideas — consensus tiering across tools that observe different things, a composite score with undefined inputs, accepted drift between writable stores — are rejected *in writing*, with reasons, so they don't quietly come back.

## Status & honesty: what's real, what's planned

| | |
|---|---|
| **Real today** | The adopted architecture brief (v1.1), the product and architecture roadmaps, the decision record, and this repository's design documentation. Also real, but scaffolding only: a Go workspace (mostly empty stubs; `control-plane` holds only the CI gate helpers) and a Rust workspace whose `parsers` crate carries the shared-corpus manifest reader and the byte-exact golden comparator with their harness tests (`worker-runner` is still an empty stub; no Rust parser exists), both of which build, a fixture corpus and eval registry (14 of 117 entries `passing`, the rest `planned`), golden-file harnesses on both sides (Go and Rust), a fuzz budget runner with native Go fuzz targets and a planted-crasher self-test (M0 infrastructure only; no decoder target is claimed), a vendor-pinning verifier, a vendored skills library for the build lane, a bounded-context map with seven per-context glossaries (definitions and their completeness check only; no domain model is implemented), a doc-link linter, SDD pillar templates with a validator, brief generator and ledger completion helper (`cmd/sddgate`; form checks only, not run in CI), a one-way tool that projects plan documents and the SDD ledger onto the planning board, and a CI workflow definition. None of this is platform functionality. |
| **In progress** | R0 / M0 — repository, toolchain, and gate skeleton. M0 is not complete: the Go and Rust toolchains are pinned in-repo, but cross-runner reproducibility has been observed only once and several M0 tasks are not started. The CI workflow (`.github/workflows/ci.yml`, 16 jobs) first ran on GitHub in PR #9, where its then-12 jobs passed; on 2026-12-13 all 15 jobs then defined passed on PR #11, and the Ubuntu and macOS runners produced the same kernel hash. `eval-promotion` (SUB-0008.3) was added later in PR #17 and runs on pull requests only. That is one run of an empty kernel stub, not a general reproducibility claim. `ci-required` is the required status check on both `develop` and `main` (applied 2026-12-16, admin enforcement enabled), and `.github/CODEOWNERS` routes nothing until branch protection requires code-owner review (see [`docs/deps/REQUIRED-CHECKS.md`](docs/deps/REQUIRED-CHECKS.md)). `policy-delta` remains a reported-only SKIP under the D5 bounded deferral (activation gate TASK-0023). |
| **Planned (design targets)** | The CLI, kernel, control plane, signing service, adapters, and every capability described above. None of it is shipped yet, and nothing in this repository is production-ready. |
| **Not authorized** | Production deployment. This is a pilot, for one operator's own repositories. Graduating, staying a pilot, shrinking, or retiring is a separate decision, made on pilot evidence. |
| **Not claimed** | No compliance certification, no CNAPP/SIEM/GRC replacement, no enterprise/multi-tenant readiness. |

If a feature isn't listed as real today, assume it doesn't exist yet — and if you find a place where this README implies otherwise, that's a bug; please file it.

## Building (R0 skeleton)

The repository contains a Go workspace (`kernel`, `control-plane`, `gateway`; the first and last are empty stubs, and `control-plane` holds only the CI gate helpers `bootgate`, `ciguard` and `securityscan`), a root Go module with the verification tools (`cmd/doclint`, `cmd/vendorpin`, `cmd/skillindex`, `cmd/projectsync`), and a separate Rust workspace (`rust/`: `parsers` holds the shared-corpus manifest reader and the byte-exact golden comparator with their harness tests, `worker-runner` is an empty stub; no Rust parser exists yet). They build but implement no platform functionality, and nothing here changes the status table above. Both have zero third-party dependencies, so no network is needed beyond the pinned toolchains.

Both toolchains are pinned in-repo: `go.work` and every `go.mod` declare Go 1.27.5 (in the `go` and `toolchain` directives), every Go CI step installs 1.27.5, and the root [`rust-toolchain.toml`](rust-toolchain.toml) pins Rust 1.100.1. The Rust pin sits at the repository root because rustup resolves the toolchain from the working directory and searches upward, so every Cargo invocation (from the root or from `rust/`) finds it; a second pin under `rust/` could disagree with it.

```bash
go build ./kernel/... ./control-plane/... ./gateway/...
(cd rust && cargo build --locked --offline)
```

Verification (each was run once and passed locally on 2026-12-12; each also runs in CI, green on PR #9):

```bash
go vet ./... && go test ./...                 # root module; repeat inside kernel/, control-plane/, gateway/ (separate modules)
(cd rust && cargo test --locked --offline)    # golden-harness tests only; no parser tests yet
go run ./cmd/doclint                          # links and anchors in README, AGENTS, docs
go run ./cmd/vendorpin verify -all            # vendored-tree hash manifests
go run ./cmd/skillindex verify                # skills library index
bash scripts/eval/bootstrap.sh                # full clean-clone eval; must end "0 failed"
```

The last is the full check (clean clone, both builds, commit-subject rejection, same-machine reproducible-build check). The CI jobs `reproducible-build` (ubuntu + macos matrix) and `cross-runner-compare` are the cross-runner form of SUB-0001.4: two clean kernel builds per runner on one fixed target, then the per-runner hashes are compared. On 2026-12-13 (PR #11) they passed once, for the empty kernel stub; reproducibility across different runners is **not** established beyond that. Branch and commit rules are in [`docs/BRANCHING.md`](docs/BRANCHING.md).

## Getting started

> ⚠️ **Design target — not yet runnable.** The invocations below are the planned CLI contract from the adopted architecture. They describe the shape R0 will ship, not commands that work today.

```bash
# Scan a repository and normalize findings to the canonical schema (planned)
asp scan ./my-repo --profile standard --out evidence/

# Evaluate policy fully offline against a signed, pinned bundle (planned)
asp evaluate --evidence evidence/ --bundle policy-bundle.tar.gz

# Verify a decision receipt — on any machine, offline (planned)
asp receipt verify receipt.json
```

The gate's contract is five outcomes, and automation branches on the exit code, never on message text:

| Outcome | Meaning | Exit code |
|---|---|---|
| `ALLOW` | All required controls satisfied on complete, fresh evidence | 0 |
| `REVIEW` | An authorized human decision is required | 10 |
| `DENY` | Policy violation on complete, fresh evidence | 20 |
| `INDETERMINATE` | Evidence absent, stale, invalid, conflicting, or coverage incomplete — **blocks by default** | 30 |
| `EXECUTION_ERROR` | The evaluation itself failed — never rendered as a policy result | 40 |

There is no outcome that means "proceed despite missing evidence."

## Contributing

This is a single-operator pilot, built in the open. The working conventions are inherited from the platform discipline it follows:

- **Plans ship in the repo** under `docs/plans/` — a plan that reaches a pull request travels with it.
- **Conventional Commits** for commits, PR titles, and branch names.
- **Feature → PR pipeline:** spec/plan first, tests and eval fixtures before the implementation they gate, independent review, hygiene pass, CI green, all review threads resolved — merge only on the owner's explicit word.
- **Eval-first, TDD, verification-gated:** a milestone's exit criteria are fixtures that run, not claims that read well.
- **Language policy applies to contributions:** Go or Rust for platform code (see above); Python only by ADR.

## Security

This platform handles security evidence and signing keys, so its own security posture is part of the design: signing keys never co-locate with untrusted workers, evidence access is audit-logged, and secrets are redacted before reports are shared. Please **do not** file suspected vulnerabilities in this project's own code as public issues — report them privately through GitHub Private Vulnerability Reporting, as described in [`SECURITY.md`](SECURITY.md).

## License

MIT License — Copyright (c) 2026 **Pratik Saptarshi**. See [`LICENSE`](LICENSE).

Upstream components composed by this platform keep their own licenses (for example, Open Policy Agent and Dependency-Track are Apache-2.0, SecObserve is BSD-3-Clause); the MIT license above covers this repository's own code and documentation only.

---

*Designed by panel, verified by audit, ruled by a judge, and cross-checked by a different model family — then adopted, pilot-only, by its owner.*
