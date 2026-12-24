# Glossary map — bounded contexts

The modelling foundation (TASK-0079): the seven bounded contexts, their kind, where each context's glossary lives, which v1 capability each context serves, and how the contexts relate. It is a map, not a glossary and not an implementation. No platform functionality exists; this file names a design.

**Status.** This map is real. The per-context `GLOSSARY.md` files named below are present (TASK-0080); they hold definitions only, and the eval `eval/model/glossary-completeness` re-derives the canonical terms from the plan on every run. Source: execution plan v2 §2.1 (context map) and §2.1.1 (relationships), `docs/plans/2026-12-08-execution-plan-v2.html`. The capability list is read from the execution breakdown, `docs/plans/2026-12-08-execution-breakdown.html`. The eval `eval/model/glossary-map-coverage` re-derives both from those documents on every run and fails if this file disagrees.

## Contexts

| Context | Slug | Kind | Glossary location | Responsibility |
|---|---|---|---|---|
| Component Domain | component-domain | Core | contexts/component-domain/GLOSSARY.md | Third-party component posture: SBOM inventory, component identity (PURL), vulnerability applicability for components, post-release CVE re-evaluation. |
| Application Domain | application-domain | Core | contexts/application-domain/GLOSSARY.md | First-party findings: SAST / secrets / IaC producer results, first-party finding lifecycle, deduplication, disposition of application findings. |
| Exception Domain | exception-domain | Core | contexts/exception-domain/GLOSSARY.md | Business exceptions to findings: grant, refusal, expiry, renewal, emergency grants. The only context that may turn a finding's business disposition to "accepted". VEX applicability statements are not exceptions and do not live here. |
| Evidence Domain | evidence-domain | Core | contexts/evidence-domain/GLOSSARY.md | Artifacts and their authenticity: original reports, signed manifests, receipts, snapshots as evidence objects, retention, verification. Hashing is identity; signing is authenticity. |
| Policy Domain | policy-domain | Core | contexts/policy-domain/GLOSSARY.md | The gate: policy bundles, the five outcomes, the hard floor, freshness requirements as policy inputs, bundle authorship governance. It consumes signed snapshots; it stores no findings, exceptions or evidence. |
| Identity Domain | identity-domain | Supporting | contexts/identity-domain/GLOSSARY.md | Who and what things are: the canonical entity key, alias mapping, quarantine of ambiguous identities, workload identity references. Every other context joins on this context's keys and on nothing else. |
| Governance / Reporting | governance-reporting | Supporting | contexts/governance-reporting/GLOSSARY.md | Read-side accountability: the REVIEW-outcome surface, drift/divergence reporting (detective only), exception-budget trend, gate availability accounting, pilot exit evidence pack. Owns no write model; it projects the other contexts' events. |

**Location scheme (proposal for owner confirmation).** One directory per context, named by the slug, at the repository root: `contexts/<slug>/GLOSSARY.md`. TASK-0080 created the files at these paths; the owner may still move them, and this map is the one place the paths are recorded. Kind, scope and responsibility are the plan's; the slugs and the directory scheme are this map's proposal.

## Capability coverage

Every v1 capability (CAP-0 to CAP-9) maps to at least one context, and every context serves at least one capability. `Basis` has exactly two allowed values: `plan-v2-§2.1` (the plan's own "Maps to" column names the capability for those contexts) or `inferred-pending-owner` (the plan maps nothing for it; the row is a proposal awaiting an owner ruling and is not final).

| Capability | Name | Contexts | Basis | Justification |
|---|---|---|---|---|
| CAP-0 | Eval & TDD infrastructure | Component Domain; Application Domain; Exception Domain; Evidence Domain; Policy Domain; Identity Domain; Governance / Reporting | inferred-pending-owner | Cross-cutting method apparatus (fixtures, harnesses, CI gates); it serves no single context, so it maps to all seven. |
| CAP-1 | Canonical contracts & untrusted-input parsers | Identity Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column (CAP-1, FEAT-1.3). |
| CAP-2 | Assurance kernel & CLI | Evidence Domain; Policy Domain | inferred-pending-owner | The kernel ingests and snapshots evidence, produces receipts, and runs the gate evaluation (docs/ARCHITECTURE.md, Logical architecture); those are the Evidence and Policy responsibilities. |
| CAP-3 | Policy gate (OPA) | Policy Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-4 | Signing & evidence store | Evidence Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-5 | Component domain — Dependency-Track | Component Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-6 | GitHub-native surface & worker runners | Evidence Domain | inferred-pending-owner | Isolated workers emit validated artifacts that a trusted publisher turns into signed evidence; the surface delivers evidence and carries no domain logic of its own. |
| CAP-7 | Application domain — SecObserve | Application Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-8 | Governance & control plane | Exception Domain; Identity Domain; Governance / Reporting | plan-v2-§2.1 | Plan §2.1 Maps-to column (FEAT-8.1 Identity, FEAT-8.2/8.3 Exception, FEAT-8.5 Governance / Reporting). |
| CAP-9 | Agent surface & demand-gated extensions | Evidence Domain; Exception Domain | inferred-pending-owner | The agent scopes read evidence and may only request exceptions (`evidence:read`, `exception:request`); agents propose and never decide. |

## Context map

Matches plan v2 §2.1.1. Solid arrows are flows, dotted arrows are conformist or wrapping relationships.

```mermaid
flowchart TD
  DT["Dependency-Track"]
  SO["SecObserve"]
  COMP["Component Domain"]
  APP["Application Domain"]
  EXC["Exception Domain"]
  ID["Identity Domain"]
  EVD["Evidence Domain"]
  LEDGER["Canonical Event Ledger"]
  POL["Policy Domain"]
  GOV["Governance / Reporting"]
  DT -->|"anti-corruption layer"| COMP
  SO -->|"anti-corruption layer"| APP
  COMP -->|"FindingDispositioned events"| LEDGER
  APP -->|"FindingDispositioned events"| LEDGER
  EXC -->|"ExceptionGranted / ExceptionExpired events"| LEDGER
  LEDGER -->|"signed snapshots"| POL
  LEDGER -->|"events (projection)"| GOV
  COMP -.->|"conformist, keys only"| ID
  APP -.->|"conformist, keys only"| ID
  EXC -.->|"conformist, keys only"| ID
  EVD -.->|"wraps every flow"| LEDGER
```

The Canonical Event Ledger is the Evidence Domain's transport. The Evidence Domain wraps every flow: artifacts in, signed receipts out; no context hands another an unsigned claim. The Identity Domain also supports the Policy Domain and the Governance / Reporting context through the same keys-only conformist relationship (table below); only the edges that appear in the plan's diagram are drawn.

## Relationships

| Relationship | Pattern | Terms |
|---|---|---|
| Dependency-Track → Component Domain | anti-corruption layer | Dependency-Track's model is a foreign language. The adapter translates it into Component Domain terms at the boundary; no Dependency-Track type, enum or status string crosses the layer untranslated. Same law, second instance: SecObserve → Application Domain via its own anti-corruption layer. |
| Component / Application → Policy | upstream/downstream, conformist downstream | Policy conforms to the signed snapshot contract exactly as published; it does not reach into either domain's store, and neither domain may shape data "for the gate" beyond the contract. |
| Exception Domain → Policy | upstream/downstream | Policy consumes the exception snapshot and revocation feed as signed evidence. It can refuse a stale or unsigned snapshot (INDETERMINATE); it can never create, extend or forgive an exception. |
| All contexts → Identity | conformist on keys only | Contexts adopt the canonical entity key verbatim; alias resolution and quarantine are the Identity Domain's alone. A context that invents a local join key has forked the model. |
| All contexts → Evidence | shared transport discipline | Not a shared kernel of domain logic. Everything that crosses a context boundary as a claim is an evidence object: hashed, signed, retained. Evidence owns authenticity, never meaning. |
| Governance / Reporting ← all | downstream projection, read-only | Consumes domain events only. It may detect drift (a projection disagreeing with a signed snapshot) and must report it; it may never resolve drift by writing back. |

## Owner decisions pending

The four `inferred-pending-owner` capability rows (CAP-0, CAP-2, CAP-6, CAP-9) are the implementer's proposal, not a ruling. Plan v2 §2.1 maps no context to those capabilities. Until the owner rules, they are not final and must not be cited as plan authority.
