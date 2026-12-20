# Implementer brief — TASK-0005 (bootstrap protocol; run 1 of ≤4)

Process: follow `docs/sdd/TEMPLATE-implementer.md` exactly. Anchor: CAP-0 → FEAT-0.2 → TASK-0005 (INTERNAL). Milestone M0 · Release R0 per A4-R3, with the M0 scope split ruled in Amendment A5-R1. Report: `docs/sdd/TASK-0005/report.md`.

## Task card (verbatim from the breakdown)

TASK-0005 Fuzz harnesses: Go fuzz targets + cargo-fuzz targets with bounded CI budget
CAP-0 · FEAT-0.2 · FN-0.2.1 | Size M | Language Go + Rust | Milestone M1 · Release R0 | Depends on: TASK-0002
Acceptance criteria:
- Fuzz targets exist for every parser and for snapshot/receipt decoding; seed corpora are the golden fixtures.
- CI runs each target for a bounded budget (pilot value: 60s/target) and fails on any panic, limit-escape, or non-contract error.
- Any fuzz-found crasher is promoted to a golden fixture with a manifest entry before the fix lands.
Eval first — authored before any implementation: `eval/fuzz/budget-run` · `scripts/eval/fuzz-budget.sh`
Asserts: All targets complete within budget; zero panics; a planted panicking input (self-test target) is caught and reported.
TDD posture:
- RED: implement the eval above and watch it fail because the budget runner detects the planted crasher — before targets exist it reports 'no targets' and fails.
- GREEN: smallest implementation that makes the eval pass — nothing beyond it.
- REFACTOR: clean up with the eval (and the full suite) green.
Commit: Conventional Commit, eval + implementation in the same PR, per-task review gate (§8).
Subtasks:
- SUB-0005.1 Go fuzz targets for decoders — done when: go test -fuzz runs 60s clean on seed corpus.
- SUB-0005.2 cargo-fuzz targets for the three Rust parsers — done when: each target's seed corpus is the format's golden set.
- SUB-0005.3 Crasher-promotion check script — done when: a crasher file without a manifest entry fails the corpus integrity check.
Definition of done: the §1.6 standard checklist, plus — Fuzz budget values are recorded in the eval registry as pilot values, revisited at R0 exit.

## Amendment A5-R1 scope split (binding; supersedes the M0 completion clause)

- **At M0 (this task's current scope):** a nonempty explicit working target inventory (including a self-test/planted-crasher target); golden-seed presence/coverage for applicable targets; failure on a missing or zero-selected target; a bounded positive run (pilot 60 seconds per target); detection and reporting of a synthetic planted panic; failure on any unexpected panic, limit escape, or non-contract error; and the crasher-promotion check rejecting a crasher without a manifest entry.
- **SUB-0005.1 (Go decoder fuzz targets) and SUB-0005.2 (Rust parser fuzz targets):** live decoder fuzz targets are mandatory R0 blockers at each decoder's introduction (TASK-0011, TASK-0012 and later; snapshot/receipt decoding when introduced), not required as M0 infrastructure ahead of the decoders. Do not claim live parser coverage from the M0 infrastructure.
- **SUB-0005.3:** the crasher-promotion check script stays at M0.
- **Toolchain:** normal TASK-0005 work uses pinned stable Go 1.27.5 and Rust 1.100.1. Only a separately dated, isolated libFuzzer-nightly pin is permitted for fuzz runs; never add nightly to `rust-toolchain.toml` or ordinary builds. `cargo-fuzz` dependencies/tooling require a separately approved pinned offline workflow and are not added to the stable lockfile by this task.

## Independently stated RED reason (D4)

Before implementation, `scripts/eval/fuzz-budget.sh` does not exist and no fuzz target inventory exists; the eval reports "no targets" (or is absent) and fails. The eval-first RED commit adds the failing eval/tests and self-test fixture before any implementation; nothing implementing may precede it.

## Task-specific notes

- The testing evaluation `docs/sdd/testing-evaluation.md` and A5-R1 are binding context: stdlib-first; native Go `testing.F` targets with deterministic seeds; no new third-party libraries now; do not claim the registered eval driver exists until it does.
- The budget runner and any eval test logic must obey the shell policy/ADR-0002 (`scripts/eval/*.sh` is the permitted test-only exception; fail closed). Keep seed corpora under the shared `testdata/` manifest contract; do not add unmanifested dirs or duplicate corpora.
- Record the 60s/target pilot budget in the eval registry/notes; ensure targets themselves complete deterministically (the planted-crasher self-test must be isolated so ordinary `go test` stays green while the eval catches the panic).
- Update `eval/index.json`/its tests only per the registry/promotion rules with witnessed RED and listed files; do not edit adopted plan HTML. Update `docs/sdd/progress.md` only through the factual completion record; the controller records completion after independent review.
- Report in `docs/sdd/TASK-0005/report.md`: domain-model check, tests/expected failures, RED record (command, output, reason match), GREEN output, commits, mutation/negative proofs, honest not-verified list.
