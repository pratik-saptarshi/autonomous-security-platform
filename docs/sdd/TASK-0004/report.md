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

RED-commit files (`6754d22`):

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

### Test-side correction after RED (`dbb773f`)

The first RED fixture uppercased an all-zero hash, which has no letters to
uppercase, so the case could not discriminate. It now uses an all-`"A"` hash
(and rustfmt formatting). Test bug only; the intent (uppercase hex is
rejected, as the Go loader's lowercase-only regex requires) is unchanged.

## GREEN (`7aecab9`)

`feat(parsers)`: `rust/parsers/src/manifest.rs`, `rust/parsers/src/golden.rs`,
`rust/parsers/src/lib.rs`. Stdlib only, zero third-party dependencies.

- `manifest`: a strict JSON scanner (duplicate keys rejected, trailing data
  rejected, 128-level nesting bound, invalid UTF-8 and lone surrogates
  rejected, numbers kept as literal text so `1.0 != 1`) and the schema v1
  reader. Keys are matched case-sensitively; unknown fields are rejected;
  the document is capped at 1 MiB; `schema_version` must be 1; `excluded_dirs`
  may not shadow a corpus path; fixture ids and paths (including normalized
  paths) are unique case-insensitively; a fixture's format must be one of the
  seven dirs and its path clean, relative and under that dir; sha256 must be
  64 lowercase hex; an `accept` fixture must pin a `normalized/` path and hash,
  a `reject` fixture must pin neither.
- `golden`: `compare_exact(golden, got)` returns `Ok(())` only on byte
  equality, else the first differing offset and both lengths. No
  canonicalization at comparison time.

The eval does a recorded-bytes replay: it reads `sarif-valid`'s recorded
normalized bytes from the corpus and compares them byte-exactly with the
pinned golden, then flips one byte and truncates the copy and requires both to
fail. At this task the recorded bytes and the pinned golden are the same
artifact (no parser exists yet); the tampered copy is what makes the comparison
non-vacuous. The live parse-to-golden assert is SUB-0011.2's and is not a
completion condition here.

### GREEN runs (real output)

```
$ cd rust && cargo test --locked --offline -p parsers golden_selftest
running 10 tests
test golden_selftest_manifest_rejects_case_variant_keys ... ok
test golden_selftest_manifest_rejects_unknown_field_and_trailing_data ... ok
test golden_selftest_manifest_rejects_duplicate_keys ... ok
test golden_selftest_manifest_rejects_unknown_format_tag ... ok
test golden_selftest_manifest_rejects_like_the_go_loader ... ok
test golden_selftest_manifest_reads_shared_corpus ... ok
test golden_selftest_tampered_copy_fails ... ok
test golden_selftest_recorded_output_matches_pinned_golden ... ok
test golden_selftest_cross_harness_outcomes_agree ... ok
test golden_selftest_manifest_rejects_oversize ... ok
test result: ok. 10 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out
```

```
$ cd rust && cargo test --locked --offline     # whole workspace
test result: ok. 10 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out
(plus the empty unit and doc-test targets: ok)
```

```
$ go vet ./... && go test -count=1 ./...
ok  .../internal/evalcorpus  1.952s
ok  .../internal/goldentest  0.291s
(all packages ok)
```

```
$ bash scripts/eval/bootstrap.sh
== result: 74 passed, 0 failed ==
```

`rustfmt --check` on the four changed Rust files is clean. `cargo fmt`/`cargo
clippy` cannot be run locally: the governed cargo dispatcher rejects both as
unsupported managed commands, and the host's bare cargo is not used (see Not
verified). CI's `rust-checks` job runs `cargo fmt --check` and
`cargo clippy -D warnings`.

## Registry disposition (eval/index.json)

The entry `eval/harness/rust-golden-selftest` is **left unchanged** (`planned`,
runner `cargo test -p asp-parsers golden_selftest`). It is not promoted, and no
registry test was weakened. The exact blockers:

1. **Runner-tie guard.** `internal/evalcorpus/runnertie.go` ties a `passing`
   entry's runner to CI only for `go test <pkgs>` or `scripts/eval/<script>.sh`
   forms; `cargo test ...` falls to "not a form this guard can tie to CI". A
   promotion would fail `TestPassingEvalRunnersAreExecutedByCI` and
   `TestEvalIndex`.
2. **Literal-card tests.** `TestEvalIndexAssertsAndRunnersMatchBreakdown` requires
   the entry's runner and asserts text to equal the breakdown HTML card verbatim
   (`cargo test -p asp-parsers golden_selftest`), and `TestEvalIndexPreRegistration`
   compares against `docs/sdd/TASK-0008/evals-extract.tsv`, which carries the same
   selector. Applying A5-R1's selector supersession to the registry therefore
   needs one of those tests edited (not weakened) and a recorded source update,
   or the adopted plan HTML edited (forbidden).
3. **Pinned status.** `TestEvalIndexSeedStatuses` pins this path to `planned`.

The eval directory `eval/harness/rust-golden-selftest/` now exists and is
registered by the existing entry, so `CheckIndex` stays consistent (proven by
`go test ./internal/evalcorpus` passing). The runner itself does run in CI:
`rust-checks` runs `cargo test` over the workspace and `bootstrap.sh` runs it in
the clean clone.

## Commit list

- `6754d22` `test(parsers): add Rust golden harness selftest eval` (RED)
- `dbb773f` `test(parsers): correct the uppercase-sha256 fixture after RED`
- `7aecab9` `feat(parsers): read the shared corpus manifest and compare goldens byte-exactly` (GREEN)
- `docs(sdd): record TASK-0004 Rust golden harness report` (this report)

## Mutation and negative proofs

Each mutation was applied by hand to the implementation, the named eval test
was run, and the file was restored (nine for nine killed):

| Mutation | Killed by |
|---|---|
| `compare_exact` always returns `Ok` | `golden_selftest_tampered_copy_fails` |
| `compare_exact` accepts a golden prefix (truncation blind) | `golden_selftest_tampered_copy_fails` |
| One ledger row flipped (`sarif-valid` accept -> reject) | both `golden_selftest_cross_harness_outcomes_agree` (Rust) and `TestCrossHarnessSeedOutcomeAgreement` (Go) |
| Unknown format tag accepted | `golden_selftest_manifest_rejects_unknown_format_tag` |
| Duplicate-key detection removed | `golden_selftest_manifest_rejects_duplicate_keys` |
| Keys matched case-insensitively (Go-lenient) | `golden_selftest_manifest_rejects_case_variant_keys` |
| 1 MiB cap removed | `golden_selftest_manifest_rejects_oversize` |
| Clean-path check removed | `golden_selftest_manifest_rejects_like_the_go_loader` |
| Lowercase-only sha256 check weakened | `golden_selftest_manifest_rejects_like_the_go_loader` |

No-second-corpus-copy proof: `git ls-files rust` contains only the two crate
manifests, `Cargo.toml`/`Cargo.lock`, `worker-runner/src/main.rs` and the four
parsers files above; no SARIF/SBOM/manifest/normalized file exists anywhere
under `rust/`.

## Not verified

- No SHA-256 implementation exists in Rust (zero dependencies), so the Rust
  side validates hash *syntax* only; corpus content integrity remains the Go
  eval's (`TestManifestIntegrity`, TASK-0002) over the same corpus.
- Because no parser exists, the recorded normalized bytes and the pinned
  golden are the same artifact today. The tampered copy is the only
  non-vacuous comparison; the live parse-to-golden assert is SUB-0011.2.
- Cross-harness agreement is proven through the shared ledger, not by one
  harness invoking the other. Both halves run in CI over the same corpus.
- `cargo clippy -D warnings` was not run locally: the governed cargo
  dispatcher rejects `clippy` (and `fmt`) as unsupported managed commands, and
  the policy forbids falling back to the host's bare cargo. CI's `rust-checks`
  job runs it. `rustfmt --check` was run directly and is clean.
- The Rust reader rejects case-variant JSON keys that Go's `encoding/json`
  would accept; that strictness is the documented A5-R1 requirement, and
  agreement with Go is asserted on the valid seed corpus.
- Windows path/symlink semantics are untested; `load_manifest` refuses a
  symlinked manifest via `symlink_metadata` (Linux/macOS semantics).
- The Deep nesting bound (128) is stricter than Go's `encoding/json`; no valid
  manifest approaches it.
