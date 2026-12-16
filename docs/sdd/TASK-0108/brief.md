# Brief — TASK-0108 (build-lane)

TASK-0108 Ledger → NeuroStrata projection of the task graph and memory graph; replay-rebuildable; no write-back

Anchor: CAP-9 → FEAT-9.8 → TASK-0108 (INTERNAL under F4; A2 §5.1, confirmed by A4-R4).
Milestone/release: M4/M7 (A2 §5); eval registered R0 as a derived ID.
Eval: `eval/memory/ledger-projection-replay` (planned; runner `go test ./internal/controlplane -run TestProjectionReplay`). Asserts: a rebuild of the task graph and memory graph from ledger events equals the live view, and the write-attempt fixture fails.

## Scope and constraints

- Projection is one-way from the authoritative ledger into NeuroStrata; replay rebuilds the same view; write-back attempts fail closed.
- The projection touches the Evidence and Governance contexts; model-first per v2 §6 applies before implementation.
- NeuroStrata remains memory only, never gate evidence; the ledger stays authoritative (P1/P3/A1/A2).
- Owner D11 created this authoritative brief and ledger row. Implementer and independent reviewer seats must be recorded here before dispatch; TDD/eval-first and Conventional Commits apply.
