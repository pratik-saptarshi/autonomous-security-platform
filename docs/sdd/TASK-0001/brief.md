# Implementer brief — TASK-0001 (bootstrap protocol)

Anchor chain: CAP-0 → FEAT-0.1 → TASK-0001 (CAP-0 is INTERNAL: no user story; task fixtures stand in for story criteria, amendment F4). Spec: architecture v1.1 §build discipline; language policy (Go / Rust / Shell-shim only; **Python prohibited**); P10.

## Task card (verbatim from the breakdown)
TASK-0001 Repository skeleton: Go + Rust workspaces, branch model, commit discipline
CAP-0 · FEAT-0.1 · FN-0.1.1 | Size M | Language Go + Shell-shim | Milestone M0 · Release R0 | Depends on: — (entry task)

Acceptance criteria
- `asp` Go workspace and Rust workspace build from a clean clone with one documented command each
- develop is default branch; main accepts promotion merges only (branch rules documented + CI-enforced)
- A non-Conventional commit subject is rejected by CI

Eval first — authored before any implementation
eval/repo/bootstrap-clean-clone · scripts/eval/bootstrap.sh
Asserts: Clean clone → both workspaces build; no network beyond pinned toolchains

TDD posture — RED: the eval fails because no workspaces exist yet (card text is garbled; ledger defect D1). GREEN: smallest implementation that passes. REFACTOR under green. Commit: Conventional Commits, eval + implementation.

Subtasks
- SUB-0001.1 Go workspace layout (kernel, control-plane, gateway modules) — done when: `go build ./...` exits 0
- SUB-0001.2 Rust workspace layout (worker-runner, parsers) as a separate workspace — done when: `cargo build` exits 0 independently of Go
- SUB-0001.3 Branch + Conventional-Commits CI check — done when: fixture non-conventional subject is rejected
- SUB-0001.4 Reproducible-build fixture for the kernel binary (residual T5, first half) — done when: two clean builds from the same commit on different runners produce identical artifact hashes

Definition of done: §1.6 standard checklist, plus — Repo README states build commands verbatim.
§1.6: eval authored first, watched failing for the stated reason, now passes; full suite green; minimal implementation, no speculative generality, no second language; Conventional Commit; independent review is done by the controller's reviewer, not you; anything learned that changes a later task goes in that task's entry-gate notes.

## Process you MUST follow (pillars)
1. Domain-model check first: state in your report that TASK-0079/0080 (glossary) do not exist yet; you introduce no domain terms beyond directory names given here.
2. **RED commit first**: write `scripts/eval/bootstrap.sh` (+ any fixtures it needs, e.g. non-conventional subject fixtures), run it, record the failing run (command, output, reason match) in `docs/sdd/TASK-0001/report.md`, and commit ONLY the eval + failing record as `test(repo): add clean-clone bootstrap eval`. Nothing implementing may precede this commit.
3. Then GREEN commit(s): minimal implementation. Then REFACTOR only under green.
4. Eval is the proof: it must clone/copy the repo to a temp dir (clean tree, only committed files) and assert both builds with `GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local CARGO_NET_OFFLINE=true` (zero third-party dependencies in the skeleton, so no network at all), plus the commit-subject rejection fixture, plus the reproducible-build check (two clean builds in two different directories, `-trimpath`, identical sha256).
5. Language rules: Go workspace (`go.work`) with modules `kernel`, `control-plane`, `gateway`; a separate Cargo workspace (`worker-runner`, `parsers`); logic of the commit-subject check lives in Go (small tool), CI/shell is shim-only (locate/exec/self-check, fail closed if binary missing). No Python anywhere. Do not add dependencies.
6. CI: `.github/workflows/ci.yml` with jobs that run the eval and the commit-subject check; document branch rules (develop default; main accepts promotion merges only) in `docs/BRANCHING.md` and state honestly that branch protection itself is repository settings, not verifiable from the repo. Do NOT claim cross-runner reproducibility is proven; this session can only prove same-machine different-directory builds. Say so in README/report.
7. README: add a short "Building (R0 skeleton)" section stating the two build commands verbatim. Do not alter the honesty table to claim anything is shipped; the skeleton builds nothing functional.
8. Do not edit anything under `docs/plans/`. Do not push, do not open a PR. Commit trailers on every commit:
   Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
   Claude-Session: https://claude.ai/code/session_01XA1rNLDbmXfxfY78RtDHfb
9. Write `docs/sdd/TASK-0001/report.md`: domain-model check answer, each test + expected failure, RED record, GREEN full-suite output, commit list, what was NOT verified (e.g. CI execution, branch protection, cross-runner reproducibility). Be honest: a red run scrolled past unreported falsifies the report.
Run budget: this is run 1 of ≤4 for the task.
