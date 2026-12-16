# Brief — TASK-0109 (build-lane)

TASK-0109 Isolated AST ingest (Zone 2 workers) and hook/plugin-install suppression

Anchor: CAP-9 → FEAT-9.8 → TASK-0109 (INTERNAL under F4; A2 §5.1, confirmed by A4-R4).
Milestone/release: M6/M7 (A2 §5); eval registered R0 as a derived ID.
Eval: `eval/memory/ast-ingest-zone-isolation` (planned; runner `cargo test -p asp-worker ast_ingest_isolation`). Asserts: hostile-repository AST ingest inside a Zone 2 worker cannot reach keys and no hook or plugin file is written.

## Scope and constraints

- AST ingest of untrusted repositories runs only inside isolated Zone 2 workers; owner-trusted repositories (including this one) may ingest in the build lane.
- Hook/plugin-install suppression is enforced at the worker boundary; hostile-repo ingest cannot reach keys or write hook/plugin files.
- Owner D11 created this authoritative brief and ledger row. Implementer and independent reviewer seats must be recorded here before dispatch; TDD/eval-first and Conventional Commits apply.
