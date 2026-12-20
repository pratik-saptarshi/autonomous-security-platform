# Evaluation: fuzz, mutation and invariants testing (2026-12-16)

Status: **advisory evaluation; not an adopted ruling and not implemented work.** This
records the assessment of whether to add fuzz, mutation and invariant test cases or
libraries for general and security testing, as reviewed by the independent reviewer and
validator of the 2026-12-16 recommendations. It adds no tasks, evals or dependencies.

## Current state

- `eval/index.json` already registers `eval/fuzz/budget-run` (`TASK-0005`, runner
  `scripts/eval/fuzz-budget.sh`), `eval/fuzz/sarif-target` (`TASK-0011`), and
  `eval/fuzz/cyclonedx-target` (`TASK-0012`). All are **planned**: no driver script,
  fuzz job, or Rust parser target exists yet.
- Planned invariant evals already exist for `TASK-0090` (Exception), `TASK-0091`
  (Evidence), `TASK-0092` (Finding/Disposition), `TASK-0093` (Identity) and `TASK-0094`
  (Policy); their packages/fixtures are future work.
- The Go tree is stdlib-only with the pinned Go 1.27.5; the Rust workspace is two empty
  crates with zero third-party packages. `cargo-fuzz` would add libFuzzer tooling and
  dependencies outside the stable lockfile.
- Existing review history relies on manually seeded mutation checks by reviewers (for
  example 31, 49 and 24 mutants in ledger/review records). That practice is useful but
  was not automated and must not be cited as reconstructing a witnessed RED.

## Recommendation

Adopt a **phased, stdlib-first** testing program; do not add third-party libraries or
tools now.

1. **Go fuzzing — do now as small, bounded work.** Use native `testing.F` targets for
   existing Go input boundaries (for example the manifest parser
   `internal/evalcorpus/evalcorpus.go` and eval-index parser
   `internal/evalcorpus/evalindex.go`). Curated seed inputs run deterministically in
   ordinary `go test`; active fuzz campaigns use a bounded per-target time budget under
   the TASK-0005 harness (`scripts/eval/fuzz-budget.sh`, not yet implemented) with
   explicit failure reporting and a synthetic planted-crash self-test. Do not claim
   platform decoder coverage from these scaffolding targets.
2. **Invariants and properties — use deterministic generators, not a new library.** Write
   table-driven and seeded/reported-counterexample tests with explicit evaluation times
   against each package's public operations and an independent expected result.
   `testing/quick` is optional and optional seeding is fine; a failing case must print
   its seed/input. Reserve `TASK-0090–0094` for the actual domain contracts once their
   fixtures/aggregates exist; only `TASK-0091`, `0093` and `0094` are core R0 invariants.
   Never inject random inputs into policy evaluation. Security-focused properties should
   assert fail-closed behaviour (path containment, canonical round trips, duplicate and
   malformed input rejection, monotonic high-water state, allowlist boundaries). Do not
   create duplicate evals or claim future domains are implemented.
3. **Mutation testing — keep reviewer-selected negative controls for now.** Continue
   isolated-copy mutation proofs in reviews, recording original pass, expected failure,
   surviving/equivalent mutants and restored pass. They supplement, never reconstruct,
   RED. Defer third-party mutation tools (`gremlins`, `cargo-mutants`, etc.): they need an
   adoption evaluation, licence/pin/offline review and owner decision because they add
   supply-chain and runtime cost. Revisit an automated non-gating local job only after
   the core test suites mature.
4. **Rust and libraries — defer until decoders exist, with a separate approval.** Keep
   stable offline/locked deterministic fixture tests for M0/TASK-0004; live fuzz targets
   for parsers and snapshot/receipt decoding are required at decoder introduction
   (TASK-0011/0012 and later, per A5-R1), not as M0 infrastructure. `cargo-fuzz` needs
   libFuzzer tooling and a separately dated, isolated nightly; it is never added to the
   stable `rust-toolchain.toml` or ordinary builds, and must run through an approved
   pinned offline workflow rather than a custom host subcommand. Property crates such as
   `proptest`/`quickcheck` and mutation crates/binaries need the same dependency, licence
   and offline review before adoption. Meanwhile use deterministic boundary generation
   in ordinary tests without dependencies.

## Why this over adopting libraries now

Native Go fuzzing and table/seed-driven invariant tests cover the immediate security
boundary without new dependencies or toolchain drift; the registered eval inventory
already provides the task anchors. Third-party mutation and property libraries would add
tooling supply-chain surface, offline provisioning and substantial runtime before the
kernel/parsers exist, with no measured gain over the current reviewer mutation protocol.
Their adoption can be revisited through the normal adoption/licence/offline process once
real parsers and domain aggregates make the benefit measurable.
