# eval/harness/rust-golden-selftest (TASK-0004)

Runner: `cargo test -p parsers golden_selftest` (the breakdown card's
`asp-parsers` selector is superseded by Amendment A5-R1: the workspace package
is `parsers`).

Asserts: the Rust golden harness, fed the recorded seed SARIF normalized-output
bytes, passes against the pinned golden (`testdata/normalized/sarif-valid.json`)
and fails on a tampered copy. This is a recorded-bytes replay only: no parser
exists at this task, and the live parse of the seed SARIF fixture is asserted
downstream in TASK-0011 (SUB-0011.2), not in this task's completion gate.

The harness reads the shared corpus at `testdata/` (no copy lives in `rust/`):

- `rust/parsers/tests/golden_selftest.rs` - the eval's tests (manifest reader,
  byte-exact recorded-bytes replay, tampered-copy negative, cross-harness
  agreement, schema rejections).
- `seed-outcomes.tsv` - the cross-harness outcome ledger, read independently by
  this harness and by the Go harness (`internal/evalcorpus/crossharness_test.go`).

Registry note: `eval/index.json` carries this entry `passing` under the A5-R1
selector (`parsers`), tied to CI by the runner-tie guard's Cargo support
(`internal/evalcorpus/runnertie.go`): the `rust-checks` job runs the workspace
with `cargo test`, and the selftest filter selects the ten non-ignored
`golden_selftest_*` tests. TASK-0004's report records the promotion evidence.
