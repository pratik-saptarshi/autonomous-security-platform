# TASK-0004 report — Rust golden-file harness

## Domain-model check

Touches no glossary term, invariant or context boundary beyond those the task
card names. It serves P9 (deterministic gate: byte-exact comparison, no
canonicalization or wall clock at comparison time) and P4/P5 (fail closed: a
missing golden, an unknown manifest field or format, a duplicate key or an
oversize manifest is an error, never a pass). INTERNAL task; no domain terms are
introduced beyond the brief's.

## Eval and tests (RED)

Eval: `eval/harness/rust-golden-selftest`, runner
`cargo test -p parsers golden_selftest`. The breakdown card says
`asp-parsers`; Amendment A5-R1 supersedes the selector to the current
workspace package name `parsers` (the adopted plan HTML is not edited).

RED-commit files:

- `rust/parsers/tests/golden_selftest.rs` — the eval's tests, all named
  `golden_selftest_*` so the card's filter runs them: shared-corpus manifest
  read, recorded-bytes replay against the pinned golden, tampered-copy and
  truncated-copy negatives, cross-harness outcome agreement, unknown format
  tag, case-variant keys, duplicate keys, 1 MiB cap, unknown field, trailing
  data, and the Go loader's schema rejections.
- `eval/harness/rust-golden-selftest/seed-outcomes.tsv` — the cross-harness
  outcome ledger (SUB-0004.3).
- `eval/harness/rust-golden-selftest/README.md` — the eval's description.
- `internal/evalcorpus/crossharness_test.go` — the Go half of SUB-0004.3: it
  derives the outcome set from `testdata/manifest.json` with the Go loader and
  must reproduce the same ledger.

Shared corpus: `testdata/manifest.json` and the pinned
`testdata/normalized/sarif-valid.json`, read through `CARGO_MANIFEST_DIR`
(`rust/parsers/../../testdata`). No corpus copy exists in the Rust tree; the
tampered copy is made in memory.

Independently stated RED reason (brief D4): before implementation the Rust
`parsers` crate is an empty stub with no manifest reader, no golden comparator
and no `golden_selftest` test; it cannot read the shared manifest or compare
recorded bytes.

### RED run

```
$ export PATH=/Volumes/Build/rust/tools/cargo-dispatcher-v2:$PATH
$ cd rust && cargo test --locked --offline -p parsers golden_selftest
```

Output (verbatim after the governed-cargo dispatcher banner):

```
   Compiling parsers v0.0.0 (/Users/neo/Git-SCM/autonomous-security-platform/rust/parsers)
error[E0432]: unresolved import `parsers::golden`
  --> parsers/tests/golden_selftest.rs:16:14
   |
16 | use parsers::golden::compare_exact;
   |              ^^^^^^ could not find `golden` in `parsers`

error[E0432]: unresolved import `parsers::manifest`
  --> parsers/tests/golden_selftest.rs:17:14
   |
17 | use parsers::manifest::{load_manifest, parse_manifest, Fixture, Manifest, Outcome};
   |              ^^^^^^^^ could not find `manifest` in `parsers`

error[E0432]: unresolved import `parsers::manifest`
   --> parsers/tests/golden_selftest.rs:223:18
    |
223 |     use parsers::manifest::MAX_MANIFEST_BYTES;
    |                  ^^^^^^^^ could not find `manifest` in `parsers`

For more information about this error, try `rustc --explain E0432`.
error: could not compile `parsers` (test "golden_selftest") due to 3 previous errors
```

Exit status 101. The failure reason matches the brief's stated reason: the only
errors are the missing `golden` and `manifest` modules of the empty stub crate.

The Go half at RED: `go test -count=1 ./internal/evalcorpus -run
TestCrossHarnessSeedOutcomeAgreement` passes. That is by design and not the
eval: it pins the shared expected set against the existing Go loader, while the
Rust test is the half that must independently agree with it.

## GREEN

(to be recorded by the GREEN commits)

## Commit list

- `test(parsers): add Rust golden harness selftest eval` (RED)

## Mutation and negative proofs

(to be recorded after GREEN)

## Not verified

(to be completed after GREEN)
