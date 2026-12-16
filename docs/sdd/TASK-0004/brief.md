# Implementer brief — TASK-0004 (bootstrap protocol; run 1 of ≤4)

Process: follow `docs/sdd/TEMPLATE-implementer.md` exactly. Anchor: CAP-0 → FEAT-0.1 → TASK-0004 (INTERNAL). Milestone M0 · Release R0 per A4-R3; release reading subject to Amendment A5-R1. Report: `docs/sdd/TASK-0004/report.md`.

## Task card (verbatim from the breakdown)

TASK-0004 Golden-file harness (Rust): parser-output goldens on the same corpus
CAP-0 · FEAT-0.1 · FN-0.1.2 | Size S | Language Rust | Milestone M1 · Release R0 | Depends on: TASK-0002, TASK-0003
Acceptance criteria:
- Rust tests read the same `testdata/` corpus and manifest as the Go harness (one corpus, two harnesses).
- The harness compares recorded normalized-output bytes against the same pinned goldens the Go side uses, in the harness's byte-exact mode (TASK-0003): the pinned goldens are the canonical serialization of the normalized records, so the comparison is over raw bytes.
- Limitation, stated explicitly: this task's gate exercises the harness against the corpus's recorded normalized-output bytes and tampered variants of them — it does not parse, and no parser exists yet at this task (the Rust parsers land downstream: TASK-0011, TASK-0012, TASK-0013). The live parse-to-golden asserts live in those tasks (for SARIF, SUB-0011.2) and are not a completion condition of this task.
- Manifest expected-outcome parsing is shared by contract, not by copied code (schema is the contract).
Eval first — authored before any implementation: `eval/harness/rust-golden-selftest` · `cargo test -p parsers golden_selftest` (the card's `asp-parsers` selector is superseded by Amendment A5-R1 to the current workspace package name `parsers`).
Asserts: Rust harness, fed the recorded seed SARIF normalized-output bytes, passes against the pinned golden and fails on the tampered copy — a recorded-bytes replay only; the live parse of the seed SARIF fixture is asserted downstream in TASK-0011 (SUB-0011.2), not in this task's completion gate.
TDD posture:
- RED: implement the eval above and watch it fail because the Rust harness cannot read/agree with the manifest on seed fixtures initially.
- GREEN: smallest implementation that makes the eval pass — nothing beyond it.
- REFACTOR: clean up with the eval (and the full suite) green.
Commit: Conventional Commit, eval + implementation in the same PR, per-task review gate (§8).
Subtasks:
- SUB-0004.1 Manifest reader (Rust, schema-validated) — done when: rejects a manifest entry with an unknown format tag.
- SUB-0004.2 Golden compare over recorded output bytes — done when: the recorded seed SARIF normalized-output bytes equal the pinned golden byte-for-byte (byte-exact mode, TASK-0003 — the golden is the canonical serialization; no canonicalization is applied at comparison time). This done-when exercises the compare over recorded bytes only — it does not run a parser; the live parse-to-golden assert is SUB-0011.2's, downstream in TASK-0011, and is not a completion condition of this task.
- SUB-0004.3 Cross-harness agreement test — done when: Go and Rust harnesses report the same outcome set for the seed corpus in CI.
Definition of done: the §1.6 standard checklist, plus — No second corpus copy exists anywhere in the Rust tree.

## Independently stated RED reason (D4)

Before implementation `cargo test -p parsers golden_selftest` fails because the Rust `parsers` crate is an empty stub with no manifest reader, no golden comparator and no `golden_selftest` test; it cannot read the shared manifest or compare recorded bytes. The eval-first RED commit adds tests only and fails for that reason; nothing implementing may precede it.

## Task-specific notes

- A5-R1 corrections are binding: package selector is `parsers` (not `asp-parsers`); recorded-byte replay is the task boundary; the full task requires schema-validated manifest reading (case-sensitive keys, duplicate rejection, 1 MiB bound, unknown format tag rejection), shared corpus, tampered negative, raw-byte comparison without reserialization, Go/Rust outcome parity in CI, and no copied corpus.
- Zero third-party Rust dependencies; stable pinned Rust 1.100.1; builds/tests must work `--locked --offline`.
- Read `testdata/README.md`, `testdata/manifest.json` and the Go harness `internal/goldentest`/`internal/evalcorpus` for the contract. Do not add new top-level `testdata/` directories or mutate the existing golden bytes; use the manifest's `excluded_dirs`/fixtures as the schema contract.
- Use `docs/sdd/TASK-0003/report.md` and `docs/sdd/progress.md` TASK-0004 entry-gate notes for context. A5-R1 repairs the registry selector and any literal-card expectation together when the task is promoted, without editing adopted plan HTML in place.
- Update `eval/index.json`/its tests only as needed by the A5-R1 selector ruling and per the repo's eval-first/promotion rules: do not claim a passing promotion without witnessed RED and files in the same change. Update `docs/sdd/progress.md` only through a factual completion report; the orchestrator/controller records completion after independent review.
- Report in `docs/sdd/TASK-0004/report.md`: domain-model check, tests/expected failures, RED record (command, output, reason match), GREEN output, commits, mutation/negative proofs where practical, honest not-verified list.
