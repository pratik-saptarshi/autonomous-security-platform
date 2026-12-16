# Brief — TASK-0107 (build-lane)

TASK-0107 Supervisor/launcher in the control plane: loopback only, namespace-locked, restart policy, secondary status

Anchor: CAP-9 → FEAT-9.8 → US-9.9 (A1) → TASK-0107; the daemon-down edge is the named eval `neurostrata-unavailable-no-context-marker`.
Milestone/release: M4 supervisor/launcher (A2 §5; A4-R4 confirms the milestone placement); eval registered R0 as a derived ID.
Eval: `eval/memory/neurostrata-supervisor-boundary` (planned; runner `go test ./internal/controlplane -run TestSupervisorBoundary`). Asserts: the supervisor refuses a non-loopback bind and any foreign-namespace access; the daemon is launched and supervised as a secondary process with a restart policy and secondary status.

## Scope and constraints

- Control-plane supervisor/launcher: loopback only, namespace-locked, restart policy, secondary status; a down daemon yields the NO-CONTEXT marker and the gate is unaffected.
- Supervision is a declared secondary process under the A2/ADR-0001 boundary; no platform authority or gate evidence is granted to NeuroStrata.
- Owner D11 created this authoritative brief and ledger row. Implementer and independent reviewer seats must be recorded here before dispatch; TDD/eval-first and Conventional Commits apply.
