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

`eval/harness/rust-golden-selftest` is registered `passing` under the A5-R1
selector `cargo test -p parsers golden_selftest`, with its files (Rust harness
source and tests, shared ledger, eval README, Go agreement test). Promotion
evidence:

- `internal/evalcorpus/runnertie.go` now ties a Cargo runner to the actual Rust
  workspace (`rust/Cargo.toml` members and package names), a CI `cargo test`
  invocation of that workspace (`rust-checks` runs
  `cargo test --locked --manifest-path rust/Cargo.toml`), and the tests the
  filter selects (static `#[test]`/`#[ignore]` scan; no match, an ignored match,
  a filtered-out CI invocation, a wrong package or workspace, and unsupported
  flags are all refused).
- `TestEvalIndexAssertsAndRunnersMatchBreakdown` and `TestEvalIndexPreRegistration`
  apply a narrowly checked A5-R1 substitution: only for
  `eval/harness/rust-golden-selftest` with the exact historical runner
  `cargo test -p asp-parsers golden_selftest`; asserts text stays historical
  and `TestA5R1RunnerSubstitutionIsNarrow` proves the substitution does not
  apply to another eval or another runner. The adopted plan HTML is unchanged.
- `TestEvalIndexSeedStatuses` now expects `passing`.
- `go run ./cmd/evalpromote audit d3666ae HEAD` prints `evalpromote: ok`: the
  base/head diff touches `eval/index.json` and the eval's own files, so this is
  not a promotion-only diff.
- Both suites pass, and `bash scripts/eval/bootstrap.sh` ends
  `74 passed, 0 failed` on the committed tree.

The eval directory `eval/harness/rust-golden-selftest/` exists and is
registered, so `CheckIndex` stays consistent.

## Commit list

- `a58f319` `docs(sdd): add TASK-0004 implementer brief (Rust golden harness)` (controller commit, pre-existing)
- `6754d22` `test(parsers): add Rust golden harness selftest eval` (RED)
- `dbb773f` `test(parsers): correct the uppercase-sha256 fixture after RED`
- `7aecab9` `feat(parsers): read the shared corpus manifest and compare goldens byte-exactly` (GREEN)
- `04b50fe` `docs(sdd): record TASK-0004 Rust golden harness report`
- `f8279b6` `test(evalcorpus): add Cargo runner-tie cases` (fix-round RED)
- `8a62b3f` `feat(evalcorpus): tie Cargo test runners to CI` (fix-round GREEN)
- `36d45dd` `test(evalcorpus): expect the A5-R1 selector and a passing Rust harness eval` (fix-round RED)
- `afeda50` `feat(eval): promote the Rust golden harness eval` (fix-round GREEN)
- `bf4d66e` `docs: record the Rust golden harness and the promoted eval count`
- `8554a63` `test(parsers): cover scanner edges, loader bounds and ledger line endings` (fix-round RED)
- `9abc635` `fix(parsers): bound manifest loading and linearize duplicate-key detection` (fix-round GREEN)
- `6c75839` `test(evalcorpus): align Cargo mutant expectations with the guard's messages`
- `docs(sdd): record the TASK-0004 fix round` (this report update)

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

## Fix round 1 (review: REQUEST CHANGES)

0 Critical, 5 Important, 3 Minor. Every Important is fixed or recorded; every
Minor has a disposition.

### Seat record (late correction, not backdated)

The brief carried no implementer or reviewer seat before dispatch, although
A5-R1 requires the assignment there. Recorded here on 2026-12-16, after the
review returned, without backdating anything:

- Implementer: `subq/subq-savant-1.4`, session `ses_d8256fc63ffe2K9Xe0GjqMqIXo`.
- Independent reviewer: `openai/gpt-6.3-astra`, session
  `ses_d824595afffeet14xeE4ZZrOnN`.
- Dispatch order: the implementer ran first; the reviewer was dispatched on
  the hand-back, as the independent review seat.
- Process defect: the brief template must assign the seats before dispatch.
  That needs an owner/controller disposition; it is not something this task
  can fix, and it is not backdated into the brief.

### RED (test-only commits)

1. `f8279b6`, Cargo runner-tie cases. `go test -count=1 ./internal/evalcorpus
   -run TestRunnerTie`: the ten new Cargo cases and
   `TestRunnerTieAcceptsCargoForms` fail, each because the guard refused the
   runner: `runner "cargo test -p parsers golden_selftest" is not a form this
   guard can tie to CI (only go test <pkgs> and scripts/eval/<script>.sh)`.
2. `36d45dd`, registry expectations. `go test -count=1 ./internal/evalcorpus
   -run 'TestA5R1|TestEvalIndexSeedStatuses|TestEvalIndexPreRegistration|TestEvalIndexAssertsAndRunnersMatchBreakdown'`:
   `TestEvalIndexPreRegistration` fails, `TestEvalIndexSeedStatuses` fails
   (`eval/harness/rust-golden-selftest: status "planned", want "passing"`), and
   `TestEvalIndexAssertsAndRunnersMatchBreakdown` fails
   (`runner "cargo test -p asp-parsers golden_selftest" != source ... (A5-R1 current "cargo test -p parsers golden_selftest")`).
   `TestA5R1RunnerSubstitutionIsNarrow` passes as a positive control.
3. `8554a63`, scanner and loader hardening. `cargo test --locked --offline
   -p parsers --test golden_selftest` fails to compile:
   `error[E0432]: unresolved import parsers::manifest::read_capped`, and the
   build reports `warning: field 0 is never read --> parsers/src/manifest.rs:138 Bool(bool)`
   (the Important 4 prediction, confirmed locally without clippy).

### GREEN

- `8a62b3f`: Cargo tie support; `go test ./internal/evalcorpus -run TestRunnerTie` ok.
- `afeda50`: registry promotion; the whole `internal/evalcorpus` suite ok,
  including the real-repository runner tie for the promoted Cargo entry.
- `9abc635`: bounded reader, keyed duplicate detection, unit `Bool`; `cargo
  test -p parsers golden_selftest` -> 18 passed, 0 failed, and the build emits
  no dead-code warning. `rustfmt --check` clean.
- `6c75839`: two Cargo mutant expectations aligned with the guard's actual
  messages. The clean-clone bootstrap caught them: they were test-side text
  corrections that had been left uncommitted, not a guard defect.

Final battery on the committed tree: `cargo test --locked --offline` (from
`rust/`) -> 18 passed, 0 failed across the workspace; `go vet ./...` -> ok;
`go test -count=1 ./...` -> every package ok; `go run ./cmd/doclint` ->
`doclint: ok`; `go run ./cmd/evalpromote audit d3666ae HEAD` -> `evalpromote: ok`;
`bash scripts/eval/bootstrap.sh` -> `== result: 74 passed, 0 failed ==`.

### Finding dispositions

| Finding | Disposition |
|---|---|
| Important 1: registry selector/promotion | FIXED. Registry promoted with files; A5-R1 substitution applied narrowly in both source comparisons (`TestA5R1RunnerSubstitutionIsNarrow`); seed status updated; Cargo support added to `runnertie.go` with workspace/package identity, a CI invocation of the workspace, selected non-ignored tests, and refusals for missing/filtered-out CI invocations, wrong workspace/package, unknown or empty filters, ignored-only matches, unsupported flags and multiple filters. The Go agreement test stays covered: `go-checks` runs the whole `internal/evalcorpus` package with no `-run` filter. |
| Important 2: seat record | RECORDED above, without backdating; the missing brief assignment is flagged as a process defect for owner/controller disposition. |
| Important 3: stale docs | FIXED. `README.md` (status table, building section, verification comment) and `AGENTS.md` (§1 Rust line, eval counts, §9 command comment) now state the harness support and 10 passing / 107 planned while keeping parsers unimplemented and planned. |
| Important 4: Clippy dead code | FIXED. `Json::Bool` is a unit variant; the `cargo test` build emits no dead-code warning. Clippy itself still cannot run locally (below); CI's `rust-checks` runs it with `-D warnings`. |
| Important 5: resource limits | FIXED. `load_manifest` reads through `read_capped` (limit + 1) after the regular-file check; `object()` detects duplicates with a `HashSet`; tests cover the cap+1 read, a real oversize file, a file exactly at the cap, a symlinked manifest and a 10k-key wide object. The Go loader has the same whole-file-read limit as before; it is recorded below, not changed here. |
| Minor 1: contract differences | DOCUMENTED and PINNED. Rust's stricter treatment of absent/null fixtures and exclusions and of present-but-empty reject pins is intentional (the schema says arrays and forbids reject pins); it is pinned in the Rust tests and the Go behavior is pinned in `TestManifestCaseRulesGoSide`. Unicode case divergence (Go `EqualFold`/simple lowercase vs Rust ASCII match/full lowercase) is documented, pinned on both sides, and cannot be aligned with Rust's stdlib. |
| Minor 2: scanner coverage | FIXED. Tests added for escape-equivalent duplicate keys, valid and lone surrogate pairs, malformed UTF-8 (including an overlong encoding), the exact depth boundary (126 accepted / 127 rejected), fractional/exponent/string/bool/null schema versions, nested case variants, and positive controls. |
| Minor 3: ledger line endings | FIXED. Both readers accept CRLF and preserve a bare CR inside a column (which then fails the outcome check); the ledger is pinned to LF in `.gitattributes` and both tests assert the checked-in file has no CR. |

Also done from the review's body: the seed SARIF golden path is now asserted
explicitly (`normalized/sarif-valid.json`) in the recorded-bytes test.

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
  job runs it. `rustfmt --check` was run directly and is clean, and the
  dead-code warning the review predicted is gone from the `cargo test` build.
- The Go loader still reads the whole manifest file before enforcing its 1 MiB
  cap (`internal/evalcorpus.Load`); the Rust bounded reader does not change
  that Go-side limitation. Follow-up for the Go harness, not done here.
- Unicode case rules still differ between the two readers (Go full case
  folding and simple lowercase vs Rust ASCII matching and full lowercase).
  Documented and pinned on both sides; Rust's stdlib cannot reproduce Go's
  exactly.
- The Cargo tie's Rust test scan is static: it cannot evaluate `cfg`
  attributes or multi-line attributes, and the guard parses single-line
  `run: cargo test ...` CI steps only (`ci.yml` uses one). All under-counting
  fails closed.
- The wide-object test (10k keys) pins correctness, not a resource
  measurement; no stress run was performed.
- The Rust reader rejects case-variant JSON keys that Go's `encoding/json`
  would accept; that strictness is the documented A5-R1 requirement, and
  agreement with Go is asserted on the valid seed corpus.
- Windows path/symlink semantics are untested; `load_manifest` refuses a
  symlinked manifest via `symlink_metadata` (Linux/macOS semantics).
- The Deep nesting bound (128) is stricter than Go's `encoding/json`; no valid
  manifest approaches it.
