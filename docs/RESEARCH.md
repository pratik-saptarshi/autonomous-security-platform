# Related Projects & Research

Survey of open-source projects and papers relevant to the Autonomous Security Platform, mapped to the roadmap (R0–R5 / M0–M7) and to the architecture's invariants. Compiled 2026-12-12.

**Verification convention.** Items marked **[checked]** were returned by a web search during this survey (title/identifier/claim seen in results). Items marked **[recall]** come from the author's prior knowledge and were *not* re-verified here — confirm the link, version and licence before relying on them or adding them to the plan. Secondary blog claims are not used as evidence.

**Scope note.** This is a pilot-stage, single-operator, Go/Rust-only, fail-closed design. Recommendations below are filtered through that: anything that adds mandatory services, Python in the core, or composite risk scores conflicts with adopted decisions and is flagged as *reference only*.

**Limits.** GitHub Project #6 ("Autonomous Security Platform — Planning") was not readable from this session (Projects v2 needs GraphQL, which the session blocks), so capabilities were taken from the plan documents in the repo and PR #1/#3 branches instead. Re-run the mapping against the Project board if it has diverged.

---

## 1. Open-source projects

### 1.1 Evidence, signing, transparency (M3 — signing & evidence store)

| Project | Relevance | Roadmap fit | Status |
|---|---|---|---|
| [Sigstore (cosign, Fulcio, Rekor)](https://blog.sigstore.dev/rekor-v2-ga/) | Cosign-compatible envelopes are already the chosen signing format. Rekor v2 is GA (tile-backed, per-year shards, witnessing planned), but the Sigstore public-good instance keeps Rekor v1 as the default for the foreseeable future, so signers are not switched automatically (see `docs/spikes/FINDINGS-REGISTER.md` S3). | M3. Decide whether receipts are logged to a public/private transparency log; if so target Rekor v2, not v1. Offline verification needs the trust root bundle (aligns with the TUF-style freshness rules). | [checked] |
| [Tile-based transparency logs](https://transparency.dev/articles/tile-based-logs/) / Trillian-Tessera / C2SP tlog-tiles | Cheap, static, content-addressed log layout. A design reference for the Canonical Event Ledger (append-only, signed, rebuildable) and for evidence-store layout. | M3/M4 ledger design | [checked] |
| in-toto + SLSA attestations | Attestation envelope/predicates (provenance, test results). GUAC ingests SLSA and in-toto attestations ([in-toto integrations](https://in-toto.io/ecosystem/integrations/)). Close the "platform's own build provenance" residual (T-list in `ARCHITECTURE.md`). | M0/M3, residual "own build provenance" | [checked] |
| [Chainloop](https://helpnetsecurity.com/2026/08/10/chainloop-open-source-supply-chain-security/) | Open-source *evidence store + policy engine* for the supply chain — the closest functional neighbour to this platform's evidence+gate pairing. Study its attestation-collection model and contract design; compare its policy layer to the OPA-only decision. | Reference / competitive analysis | [checked] (single secondary article; read the project's own docs) |
| [GUAC](https://in-toto.io/ecosystem/integrations/) (OpenSSF) | Already planned as a deferred, demand-gated read-only projection. Keep the "pre-registered query" gate. | R5 / M7 | [checked] (maturity claims in blogs unverified — check project status page) |
| TUF / go-tuf | Metadata-expiry, threshold and rollback-protection model maps directly onto the trust-root bundle, monotonic version rule, and freshness bounds. | M3 key lifecycle & air-gap revocation | [recall] |
| [OpenSSF Scorecard](https://github.com/ossf/scorecard) , SLSA verifier, slsa-github-generator | Scorecard already core (governance track only). SLSA generator is a candidate for the platform's own build provenance. | M0/M6 | [recall] |

### 1.2 Policy (M2 — kernel + OPA gate)

| Project | Relevance | Status |
|---|---|---|
| OPA / Rego, Conftest | Chosen authority. Conftest is a reference for bundle-testing ergonomics; OPA's built-in `opa test` + capabilities file already cover the "golden test suite incl. floor-bypass" requirement. | [recall] |
| Cedar (AWS) / OpenFGA | Alternative authorization languages with formal-analysis stories. *Reference only*: the decision is a single policy authority (OPA). Cedar's verification-guided development is a useful model for proving the "no approve/sign/policy-write scope" structural absence. | [recall] |
| Kyverno, Gatekeeper | Admission-time consumers of the same attestations; useful if the platform later emits receipts consumable by Kubernetes admission. Out of current scope. | [recall] |

### 1.3 Scanners, inventory and vulnerability intelligence (M1/M5)

| Project | Relevance | Status |
|---|---|---|
| OSV / OSV-Scanner / osv.dev schema | Aliased vuln IDs (CVE/GHSA/OSV) — direct input to the Identity & Alias Registry; Go-friendly. | [recall] |
| Syft + Grype (Anchore), Trivy | SBOM generation and vuln matching as signal *producers* (run in ephemeral workers). Pin and verify every producer artifact; check each tool's current security advisories before adopting. | [recall] |
| Semgrep CE, CodeQL, gitleaks/TruffleHog, Checkov/KICS | SAST / secrets / IaC producers (CAP-7). Licence terms differ (e.g. CodeQL restrictions on non-open-source use) — run the P7 licensing pass per exact artifact. | [recall] |
| CISA KEV, FIRST EPSS | Already the prioritization inputs (KEV boolean override, EPSS as band). | [recall] |
| OpenVEX / vexctl, CSAF | Standard formats for the VEX record (P2). Prefer a format the Component Domain ACL can translate to/from without leaking types. | [recall] |
| OWASP Dependency-Track, SecObserve, DefectDojo, ZAP, Faraday | Already in the portfolio. | — |

### 1.4 Autonomous discovery & repair (R4 — agent surface)

| Project / paper | Relevance | Status |
|---|---|---|
| [OSS-CRS (arXiv 2603.08566)](https://arxiv.org/abs/2603.08566) (OpenSSF *Sandbox* maturity; Atlantis port reports 10 new bugs, self-reported) | Framework to run and combine the open-sourced AIxCC finalist cyber reasoning systems with budget-aware resource management; reported under $50 per bug found. The best current route to *reuse* AIxCC work instead of rebuilding it. Treat each CRS as an untrusted, isolated worker whose output is a *proposal* (patch + PoV) entering the gate as evidence. | [checked] |
| [FuzzingBrain (arXiv 2509.07225)](https://arxiv.org/abs/2509.07225) | Fully open-source LLM-powered CRS; reports 28 vulns found (6 zero-day), 14 patched. | [checked] |
| [PatchIsland (arXiv 2601.17471)](https://www.arxiv.org/pdf/2601.17471) | Continuous vulnerability repair tied to continuous fuzzing; reports 31/43 patched in AIxCC. Relevant to a post-release "re-evaluate and propose fix" loop. | [checked] |
| OSS-Fuzz / ClusterFuzz | Fuzzing infrastructure underlying the above; candidate Rust/Go-adjacent producer for CAP-7. | [recall] |
| OpenHands, SWE-agent, Aider-style repair agents | Reference designs for sandboxed patch-proposing agents. *Reference only*: Python-based, so run isolated per the language policy. | [recall] |

Design implication: agent-produced patches should be validated by the platform's own evals (compile, tests, PoV no longer reproduces, no new findings) and enter the ledger as `remediation:propose` artifacts — never self-approved (P6).

### 1.5 Agent security & MCP (M7)

| Project / paper | Relevance | Status |
|---|---|---|
| [CaMeL — "Defeating Prompt Injections by Design" (arXiv 2503.18813)](https://arxiv.org/abs/2503.18813) | Capability + provenance-tracked data flow enforced outside the LLM, evaluated on AgentDojo; code at `google-research/camel-prompt-injection`. Closest published analogue to "repository text is data, never instructions" and structurally absent scopes. Note the reported utility cost. | [checked] |
| [Design Patterns for Securing LLM Agents against Prompt Injections (arXiv 2506.08837)](https://arxiv.org/html/2506.08837v3) | Six patterns (e.g. plan-then-execute, dual-LLM, action-selector) with ten case studies; maps well onto the R4 MCP surface (constrained, allowlisted actions). | [checked] |
| [Open Challenges in Multi-Agent Security (arXiv 2505.02077)](https://arxiv.org/pdf/2505.02077) | Threat taxonomy for interacting agents; useful for the abuse-story set. | [checked] |
| AgentDojo (benchmark) | Ready-made eval harness idea for an *agent-surface eval corpus* (R4 exit: 0 successful approve/sign/bypass attempts). Build a Go/Rust equivalent with the same attack classes; do not adopt Python tooling in core. | [recall] |

---

## 2. Papers

| Paper | Why it matters here | Status |
|---|---|---|
| [SoK: DARPA's AI Cyber Challenge (arXiv 2602.07666)](https://arxiv.org/html/2602.07666v1) | First systematic analysis of AIxCC; seven finalist CRSs, 53 challenge projects (C and Java). Source for realistic expectations on autonomous patch quality and cost. | [checked] |
| [OSS-CRS (WOOT '26)](https://www.usenix.org/node/320148) | See §1.4. | [checked] |
| CaMeL; Design Patterns for Securing LLM Agents | See §1.5. | [checked] |
| Ladisa et al., "SoK: Taxonomy of Attacks on Open-Source Software Supply Chains" (IEEE S&P 2023) | Attack taxonomy to check the threat model and abuse stories against. | [recall] |
| Ohm et al., "Backstabber's Knife Collection" (DIMVA 2020) | Empirical malicious-package review; supports treating dependencies as hostile data. | [recall] |
| Jacobs et al., "Exploit Prediction Scoring System (EPSS)" (2021) | Basis for using EPSS as a band, not a score. | [recall] |
| Reproducible-builds literature (e.g. Lamb & Zacchiroli, "Reproducible Builds: Increasing the Integrity of Software Supply Chains", IEEE Software 2021) | Supports independently re-verifiable builds as the platform's own provenance stretch goal. | [recall] |
| Samuel et al., "Survivable Key Compromise in Software Update Systems" (TUF/CCS 2010) and the TUF specification | Theory behind key rotation, threshold signing and rollback protection used in M3. | [recall] |

---

## 3. Recommendations by roadmap item

1. **R0/M0 — platform's own provenance.** Adopt SLSA provenance via in-toto attestations for the platform's own releases; sign with cosign. Closes the "own build provenance" residual.
2. **M3 — transparency.** Decide explicitly whether to log receipts/events to Rekor v2 (or a private tile log). If yes, record the ADR; design offline verification with an inclusion proof bundled in the receipt. Model trust-root metadata after TUF (expiry, thresholds, rollback protection) — it already matches the monotonic-version and freshness rules.
3. **M2 — policy.** Keep OPA as sole authority. Borrow Cedar-style *structural* proofs only as an eval idea: a fixture that enumerates the agent scope allowlist and fails if any approve/sign/policy-write capability is reachable.
4. **M5 — intelligence.** Use OSV schema as the alias-registry source; keep VEX in OpenVEX/CSAF behind the Component Domain ACL.
5. **R4/M7 — agent surface.** Treat AIxCC-style CRSs (via OSS-CRS) as isolated, budget-capped workers producing *proposals*. Apply CaMeL/design-pattern principles: plan-then-execute, no tool-output-driven action selection, provenance labels on data. Build an agent-surface eval corpus (AgentDojo-style attack classes) as the R4 exit fixture.
6. **Competitive baseline.** Read Chainloop's docs and compare data model/policy semantics; record where this platform deliberately differs (single policy authority, fail-closed INDETERMINATE, exception budget).
7. **Follow-ups not done in this survey.** Dedicated searches for reachability analysis literature, SBOM/VEX accuracy studies, and reproducible-build tooling returned nothing usable and should be re-run separately; verify every **[recall]** row before citing it in a plan document.
