# Brief — TASK-0111 (build-lane)

TASK-0111 Licence scan of the pinned artifact and its transitive dependencies (P7)

Anchor: CAP-9 → FEAT-9.8 → TASK-0111 (INTERNAL under F4; A2 §5.1, confirmed by A4-R4).
Milestone/release: before first runtime deployment (A2 §5; build-lane gate); eval registered R0 as a derived ID.
Eval: `eval/memory/licence-scan-reproducible` (planned; runner `scripts/eval/neurostrata_licence_scan.sh`). Asserts: the licence scan of the pinned artifact and its transitive dependencies is reproducible against the pinned digest, and must pass before the first runtime deployment.

## Scope and constraints

- Licence scan is a deployment gate (A4-R4 confirms the A2 scope); the report must be reproducible against the pinned digest.
- The model licence review is folded into this task (see `docs/sdd/progress.md` and `docs/deps/DEPENDENCIES.md`); no deployment before the scan passes.
- Owner D11 created this authoritative brief and ledger row. Implementer and independent reviewer seats must be recorded here before dispatch; TDD/eval-first and Conventional Commits apply.
