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

Registry note: `eval/index.json` keeps this entry `planned`. Promotion to
`passing` is blocked by the runner-tie guard (`internal/evalcorpus/runnertie.go`
ties only `go test` and `scripts/eval/*.sh` runners to CI) and by registry tests
that pin the breakdown card's literal selector and the `planned` status. The
TASK-0004 report records the exact blockers; no test was weakened.
