# Brief — TASK-0106 (build-lane)

TASK-0106 Pin & verify the NeuroStrata artifact via the TASK-0007 apparatus: `PROVENANCE.md`, digest manifest, deploy-time verification

Anchor: CAP-9 → FEAT-9.8 → TASK-0106 (INTERNAL under F4; A2 §5.1, confirmed by A4-R4).
Milestone/release: M0/R0 artifact pin (extends TASK-0007; deployment verification remains later; A5-R1).
Eval: `eval/memory/neurostrata-artifact-pin` (planned; runner `go run ./cmd/vendorpin verify -all`). Asserts: a wrong or modified digest fails closed and nothing resolves "latest" at build or deploy time; the TASK-0007 apparatus records `PROVENANCE.md`, the digest manifest and deploy-time verification for the pinned artifact.

## Scope and constraints

- Pin the NeuroStrata artifact and record its provenance/digest manifest through the TASK-0007 vendor-pinning apparatus; deploy-time verification must fail closed.
- Record the model pre-seeding/digest obligation from `docs/deps/DEPENDENCIES.md` (do not fetch at runtime in deployment).
- No vendor or wiring before TASK-0106–0111 pass their evals (A2); this task is build-lane work tracked separately from the 41-task core denominator (A4-R2/A5-R1).
- Owner D11 created this authoritative brief and ledger row. Implementer and independent reviewer seats must be recorded here before dispatch; TDD/eval-first and Conventional Commits apply.
