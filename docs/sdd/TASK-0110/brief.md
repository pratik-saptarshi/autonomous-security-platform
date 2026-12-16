# Brief — TASK-0110 (build-lane)

TASK-0110 Build-lane instance: separate store, `asp-build` namespace, disabled installers, export/persistence procedure

Anchor: CAP-9 → FEAT-9.8 → TASK-0110 (INTERNAL under F4; A2 §5.1, confirmed by A4-R4).
Milestone/release: build lane, now (A2 §5; A5-R1 tracks it separately from core M0).
Eval: `eval/memory/build-lane-store-isolation` (planned; runner `go test ./internal/memory -run TestBuildLaneStoreIsolation`). Asserts: the build-lane instance cannot read or write the runtime `asp` store, runs under namespace `asp-build` with installers and hooks disabled, and writes no file outside its isolated home.

## Scope and constraints

- Build-lane instance uses a separate store and namespace `asp-build`, loopback only, isolated home, installers/hooks/harness plugins disabled.
- Persistence/export procedure for build-lane memory is explicit; O5 persistence across ephemeral containers remains an open item from A2.
- Build-lane memory is working memory for builders, never SDLC authority or gate evidence; builders never touch the runtime `asp` store.
- Owner D11 created this authoritative brief and ledger row. Implementer and independent reviewer seats must be recorded here before dispatch; TDD/eval-first and Conventional Commits apply.
