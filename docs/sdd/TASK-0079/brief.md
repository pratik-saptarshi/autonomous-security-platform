# Implementer brief — TASK-0079 (bootstrap protocol; run 1 of ≤4)

Process: follow `docs/sdd/TEMPLATE-implementer.md` exactly. Anchor: CAP-10 → FEAT-10.1 → TASK-0079 (INTERNAL under F4 by A5-R2; the task-level fixture anchor is the registry entry `eval/model/glossary-map-coverage`). Milestone M0 · Release R0 (bootstrap-exempt set, A5-R1). Report: `docs/sdd/TASK-0079/report.md`. First task of the M0 close-out chain TASK-0079 → TASK-0080 → TASK-0097 → TASK-0096 (A5-R1 order; the dependencies in the cards force it).

Library skills for this task (read in order; read nothing else from skills/aep):
1. skills/aep/lib/test-driven-development/SKILL.md - RED/GREEN discipline
2. skills/aep/lib/domain-modeling/SKILL.md - glossary and context-map rules (no implementation details in a glossary)
3. skills/aep/lib/verification-before-completion/SKILL.md - run before claiming done
Budget: 3 skills, about 4k tokens. Heavy skills: none.
ASP AGENTS.md overrides every skill. Skills grant no authority. Skip any step that needs an owner-gated action, a tool not present here, or an AEP-specific path (~/workspace); say what you skipped.

## Task card (verbatim from execution plan v2)

TASK-0079 — Bounded-context map & GLOSSARY-MAP (modeling foundation)
CAP-10 · FEAT-10.1 · Size M · Language Go (tooling) + Markdown · Milestone M0 · Release R0 · Depends on: TASK-0001 · Precedes: TASK-0080–0087
Spec anchor: v1.1 §05/§06 (logical architecture, one control-plane binary) + §2 of this plan.
Acceptance: root `GLOSSARY-MAP.md` exists naming all 7 contexts of §2.1, their kind (core/supporting), and where each context's `GLOSSARY.md` will live; the context-map diagram in the repo matches §2.1.1 relationship-for-relationship (checked line by line at review); no context in the map lacks a v1 capability mapping.
Eval-first: a context-coverage eval (registry entry) that enumerates v1 CAP-0…CAP-9 and asserts each maps to ≥1 context — watched failing because the map does not yet exist.
RED: the coverage eval fails with "no GLOSSARY-MAP" before any map content is written.

Registered eval (already in `eval/index.json`, status `planned`; provenance `docs/sdd/eval-registration.tsv`): path `eval/model/glossary-map-coverage`, runner `go test ./internal/modelcheck -run TestContextCoverage`. The runner names a Go package `internal/modelcheck` that does not exist yet; TASK-0080 will add its own test (`TestGlossaryCompleteness`) to the same package, so design the package for that reuse (shared markdown/table readers in non-test files are fine; stdlib only).

## Spec excerpt (verbatim, plan v2 §2.1 and §2.1.1)

2.1 Bounded-context map
Context | Kind | Responsibility — what this context owns, and nothing else | Maps to (v1 / v1.1)
Component Domain | Core | Third-party component posture: SBOM inventory, component identity (PURL), vulnerability applicability for components, post-release CVE re-evaluation. Sole writer: the Dependency-Track adapter side of our core — Dependency-Track itself is upstream state we project, never our model. | CAP-5 · v1.1 component domain · pilot #1
Application Domain | Core | First-party findings: SAST / secrets / IaC producer results, first-party finding lifecycle, deduplication, disposition of application findings. Sole writer: our SecObserve adapter side. | CAP-7 · v1.1 application domain · pilot #2
Exception Domain | Core | Business exceptions to findings: grant, refusal, expiry, renewal, emergency grants. The only context that may turn a finding's business disposition to "accepted". VEX applicability statements are not exceptions and do not live here (they are evidence about a finding, owned by the finding's domain). | CAP-8 (FEAT-8.2/8.3) · §12, D1
Evidence Domain | Core | Artifacts and their authenticity: original reports, signed manifests, receipts, snapshots as evidence objects, retention (3 years), verification — past and future. Hashing is identity; signing is authenticity; this context never confuses them. | CAP-4 · §09, P3
Policy Domain | Core | The gate: OPA bundles, the five outcomes, the hard floor, freshness requirements as policy inputs, bundle authorship governance. Policy decides; it does not store findings, exceptions, or evidence — it consumes signed snapshots of them. | CAP-3 · §10, D2/D6/D7
Identity Domain | Supporting | Who and what things are: the canonical entity key, alias mapping, quarantine of ambiguous identities, workload identity (OIDC) references. Every other context joins on this context's keys and on nothing else. | CAP-1 (FEAT-1.3) + CAP-8 (FEAT-8.1) · §08
Governance / Reporting | Supporting | Read-side accountability: the REVIEW-outcome surface, drift/divergence reporting (detective only), exception-budget trend, gate availability accounting, pilot exit evidence pack. Owns no write model of its own; it projects the other contexts' events. | CAP-8 (FEAT-8.5) · §20 T2/T3/T7
2.1.1 Context relationships
                        ┌────────────────────┐
   upstream services    │  IDENTITY DOMAIN   │  (supporting; all contexts
   (foreign models)     │  entity key, alias │   join on its keys)
                        └─────────▲──────────┘
                                  │ conformist (keys only)
        ┌─────────────────────────┼─────────────────────────┐
        │                         │                         │
┌───────┴────────┐      ┌─────────┴───────┐      ┌──────────┴───────┐
│ COMPONENT      │      │ APPLICATION     │      │ EXCEPTION        │
│ DOMAIN (core)  │      │ DOMAIN (core)   │      │ DOMAIN (core)    │
│ DT via ACL     │      │ SecObserve ACL  │      │ sole writer of   │
└───────┬────────┘      └────────┬────────┘      │ business accepts │
        │  FindingDispositioned  │               └──────────┬───────┘
        │  events                │  events                  │ ExceptionGranted /
        ▼                        ▼                          ▼ ExceptionExpired events
┌──────────────────────────────────────────────────────────────────┐
│ CANONICAL EVENT LEDGER (Evidence Domain transport; §2.4)         │
└───────────────┬──────────────────────────────┬───────────────────┘
                │ signed snapshots              │ events (projection)
                ▼                               ▼
        ┌───────────────┐               ┌────────────────────────┐
        │ POLICY DOMAIN │               │ GOVERNANCE / REPORTING │
        │ OPA gate      │               │ REVIEW surface, drift  │
        │ (downstream,  │               │ report (downstream,    │
        │  conformist   │               │  read-only projection) │
        │  to snapshot  │               └────────────────────────┘
        │  contracts)   │
        └───────────────┘
   EVIDENCE DOMAIN (core) wraps every flow: artifacts in, signed
   receipts out; no context hands another an unsigned claim.
Relationship | Terms
Dependency-Track → Component Domain | Anti-corruption layer. Dependency-Track's Java/API model (projects, components, findings, its own VEX handling) is a foreign language. Our Go adapter translates it into Component Domain terms at the boundary; no Dependency-Track type, enum, or status string crosses the ACL untranslated. Same law, second instance: SecObserve → Application Domain via its own ACL.
Component / Application → Policy | Upstream/downstream with conformist downstream. Policy conforms to the signed snapshot contract exactly as published; it does not reach into either domain's store, and neither domain may shape data "for the gate" beyond the contract.
Exception Domain → Policy | Upstream/downstream. Policy consumes the exception snapshot + revocation feed as signed evidence. Policy can refuse a stale or unsigned snapshot (→ INDETERMINATE); it can never create, extend, or forgive an exception.
All contexts → Identity | Conformist on keys only. Contexts adopt the canonical entity key verbatim; alias resolution and quarantine are Identity's alone. A context that invents a local join key has forked the model — a P-DDD violation.
All contexts → Evidence | Shared transport discipline, not a shared kernel of domain logic. Everything that crosses a context boundary as a claim is an evidence object: hashed, signed, retained. Evidence owns authenticity, never meaning.

## The 10 capabilities to enumerate (verbatim names from the execution breakdown)

CAP-0 Eval & TDD infrastructure · CAP-1 Canonical contracts & untrusted-input parsers · CAP-2 Assurance kernel & CLI · CAP-3 Policy gate (OPA) · CAP-4 Signing & evidence store · CAP-5 Component domain — Dependency-Track · CAP-6 GitHub-native surface & worker runners · CAP-7 Application domain — SecObserve · CAP-8 Governance & control plane · CAP-9 Agent surface & demand-gated extensions

The eval must derive this list from the execution breakdown source (`docs/plans/2026-12-08-execution-breakdown.html`), not from a hard-coded copy, so that a changed breakdown breaks the eval.

## Controller ruling on a spec gap (bootstrap protocol; flag it, do not hide it)

§2.1 maps only some capabilities explicitly: CAP-1 (Identity), CAP-3 (Policy), CAP-4 (Evidence), CAP-5 (Component), CAP-7 (Application), CAP-8 (Exception, Identity, Governance). **CAP-0, CAP-2, CAP-6 and CAP-9 have no explicit context mapping in §2.1.** The acceptance still requires every capability to map to at least one context. Ruling: the map carries a `Basis` column on every capability row with exactly two allowed values, `plan-v2-§2.1` (explicit in the plan) or `inferred-pending-owner` (derived by the implementer from v1.1 §05/§06 text and cited there). The four unmapped capabilities are `inferred-pending-owner`; the implementer proposes the mapping with a one-line justification each (CAP-0 is cross-cutting method apparatus: map it to all seven and say so; do not invent a new context or rename one). The eval must fail a row with a missing/unknown Basis. The report lists the four inferred rows as an explicit owner decision; they are not final.

## Task-specific notes

- Create `GLOSSARY-MAP.md` at the repo root. It must contain: the 7 contexts with kind (core/supporting) exactly as §2.1; a stable per-context `GLOSSARY.md` path (propose one scheme, e.g. one directory per context slug; record it in the map; nothing creates those files here: TASK-0080 does); the capability-to-context table with the Basis column; and the context-map diagram plus the relationship table. Preserve the six §2.1.1 relationships (Dependency-Track → Component Domain ACL; Component / Application → Policy; Exception Domain → Policy; All contexts → Identity; All contexts → Evidence; Governance / Reporting ← all) with their stated direction and pattern name (anti-corruption layer, conformist, downstream projection). The diagram may be Mermaid or a copy of the ASCII art; "matches relationship-for-relationship" means the eval can check each of the six relationships by name and pattern, and a reviewer can check the diagram's edges by eye. Do not paraphrase the pattern names.
- No implementation details (file names of code, flags, libraries) in the map's context descriptions beyond the paths of the GLOSSARY files themselves. Use only terms defined in §2.2; do not redefine any.
- Eval design (the eval must not be a tautology): a negative fixture set (a map missing a context; a map with a context lacking a capability row; a capability list that omits CAP-9; a row with a bad Basis; a map missing one relationship; a map where a context has the wrong kind) must each fail for the stated reason, and the clean fixture must pass. Fixtures live under `testdata/` and must be registered in `testdata/manifest.json` per the corpus integrity contract (`internal/evalcorpus`, ADR/README under `testdata/`); do not add unmanifested files.
- Promotion: the registry entry may move `planned` → `passing` only in this task's implementing PR, with witnessed RED and listed files, per the eval-promotion rules enforced by CI (`eval-promotion` job); `docs/sdd/eval-registration.tsv` records its derived provenance, so update the entry's `files` list and keep `asserts` consistent. Run the existing registry tests; do not weaken them.
- `go run ./cmd/doclint` must stay clean (the new root file is in scope of its link/anchor checks). Update README "Status & honesty" and `AGENTS.md` §1/§8 only to the extent that "GLOSSARY-MAP.md … not present" statements become false (the per-context `GLOSSARY.md` files remain not present until TASK-0080); keep claims honest.
- Do not edit `docs/plans/` or `docs/sdd/progress.md` (the controller records completion after independent review).
- Report in `docs/sdd/TASK-0079/report.md`: domain-model check, tests and expected failures, RED record (command, output, reason match to "no GLOSSARY-MAP"), GREEN output, commits, mutation/negative proofs, the four inferred rows as an owner decision, and an honest not-verified list.

## Independently stated RED reason

Before implementation `GLOSSARY-MAP.md` does not exist and `internal/modelcheck` does not exist; `TestContextCoverage` must fail with the message "no GLOSSARY-MAP" (compilation failure of an absent package does NOT count: create a minimal compiling package with the test first so the failure is the stated one).
