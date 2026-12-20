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
- `77f0a18` `docs(sdd): record the TASK-0004 fix round`
- `e5e941a` `test(evalcorpus): close Cargo runner-tie counterexamples` (round-2 RED)
- `dec25a6` `feat(evalcorpus): model Cargo workspace selection and test eligibility` (round-2 GREEN)
- `7cb90a1` `test(evalcorpus): align the no-match expectation with the runnable message`
- `9044672` `test(parsers): require an exclusive temp directory` (round-2 RED)
- `3500577` `fix(parsers): create test temp directories exclusively` (round-2 GREEN)
- `65f35d1` `test(evalcorpus): pin Go manifest zero-value acceptance`
- `210416d` `docs: drop the volatile Rust test count`
- `6683c6c` `docs(evalcorpus): state the runner-tie condition limit`
- `783a8df` `docs(sdd): record the TASK-0004 round-two fixes`
- `b9fb080` `test(evalcorpus): restrict Cargo evidence to compiled runnable tests` (round-3 RED)
- `0d8a5b9` `feat(evalcorpus): narrow Cargo evidence to compiled, runnable tests` (round-3 GREEN)
- `05fbe3b` `test(evalcorpus): assert raw-string masking and a post-comment test`
- `f277483` `test(parsers): stage the temp-dir collision in an owned directory`
- `b9fb6a7` `docs(sdd): record the TASK-0004 round-three fixes`
- `b66d105` `test(evalcorpus): confine Cargo reads and normalize attributes` (round-4 RED)
- `b1c06b1` `feat(evalcorpus): confine Cargo source reads and normalize attributes` (round-4 GREEN)
- `98d36bb` `docs(sdd): record the TASK-0004 round-four fixes`
- `9a09a62` `test(evalcorpus): refuse autolib and unsupported root manifest shapes` (round-5 RED)
- `c61372c` `feat(evalcorpus): refuse autolib and unsupported root manifest shapes` (round-5 GREEN)
- `docs(sdd): record the TASK-0004 round-five fixes` (this report update)
- `docs(sdd): record the TASK-0004 round-four fixes` (this report update)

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

- `8a62b3f`: Cargo tie support. **Working-tree result only**: the two Cargo
  mutant expectations were still uncommitted at this commit, so its committed
  snapshot could not pass the advertised tests (corrected below).
- `afeda50`: registry promotion. **Working-tree result only** for the same
  reason; the registry promotion itself was verified independently by the
  base/head audit.
- `9abc635`: bounded reader, keyed duplicate detection, unit `Bool`; `cargo
  test -p parsers golden_selftest` -> 18 passed, 0 failed, and the build emits
  no dead-code warning. `rustfmt --check` clean.
- `6c75839`: **the first corrected committed Go result.** The two Cargo mutant
  expectations now match the guard's actual messages, so
  `go test ./internal/evalcorpus` passes from a clean checkout. The clean-clone
  bootstrap caught the earlier mismatch: it was a test-side text correction
  left uncommitted, not a guard defect.

Final battery on the committed tree: `cargo test --locked --offline` (from
`rust/`) -> 18 passed, 0 failed across the workspace; `go vet ./...` -> ok;
`go test -count=1 ./...` -> every package ok; `go run ./cmd/doclint` ->
`doclint: ok`; `go run ./cmd/evalpromote audit d3666ae HEAD` -> `evalpromote: ok`;
`bash scripts/eval/bootstrap.sh` -> `== result: 74 passed, 0 failed ==`.

### Finding dispositions

| Finding | Disposition |
|---|---|
| Important 1: registry selector/promotion | FIXED in round 2, then RE-OPENED by the round-three review (guard false positives) and closed in round 3 (see below). Registry promoted with files; A5-R1 substitution applied narrowly in both source comparisons (`TestA5R1RunnerSubstitutionIsNarrow`); seed status updated; Cargo support added to `runnertie.go` with workspace/package identity, a CI invocation of the workspace, selected non-ignored tests, and refusals for missing/filtered-out CI invocations, wrong workspace/package, unknown or empty filters, ignored-only matches, unsupported flags and multiple filters. The Go agreement test stays covered: `go-checks` runs the whole `internal/evalcorpus` package with no `-run` filter. |
| Important 2: seat record | RECORDED above, without backdating; the missing brief assignment is flagged as a process defect for owner/controller disposition. The round-three review records this as closed for the requested late record. |
| Important 3: stale docs | FIXED. `README.md` (status table, building section, verification comment) and `AGENTS.md` (§1 Rust line, eval counts, §9 command comment) now state the harness support and 10 passing / 107 planned while keeping parsers unimplemented and planned. The round-three review closed the remaining count issue after `210416d` removed the volatile test counts. |
| Important 4: Clippy dead code | FIXED. `Json::Bool` is a unit variant; the `cargo test` build emits no dead-code warning. Clippy itself still cannot run locally (below); CI's `rust-checks` runs it with `-D warnings`. Closed by the round-two review for this warning. |
| Important 5: resource limits | FIXED. `load_manifest` reads through `read_capped` (limit + 1) after the regular-file check; `object()` detects duplicates with a `HashSet`; tests cover the cap+1 read, a real oversize file, a file exactly at the cap, a symlinked manifest and a 10k-key wide object. The Go loader has the same whole-file-read limit as before; it is recorded below, not changed here. Closed by the round-two review. |
| Minor 1: contract differences | DOCUMENTED and PINNED. Rust's stricter treatment of absent/null fixtures and exclusions and of present-but-empty reject pins is intentional (the schema says arrays and forbids reject pins); it is pinned in the Rust tests and the Go behavior is pinned in `TestManifestCaseRulesGoSide` and `TestManifestZeroValueAcceptanceGoSide`. Unicode case divergence (Go's `EqualFold`, which is simple Unicode case folding, and simple lowercase vs Rust ASCII matching and Unicode lowercase) is documented, pinned on both sides, and cannot be aligned with Rust's stdlib. Closed by the round-three review. |
| Minor 2: scanner coverage | FIXED. Tests added for escape-equivalent duplicate keys, valid and lone surrogate pairs, malformed UTF-8 (including an overlong encoding), the exact depth boundary (126 accepted / 127 rejected), fractional/exponent/string/bool/null schema versions, nested case variants, and positive controls. |
| Minor 3: ledger line endings | FIXED. Both readers accept CRLF and preserve a bare CR inside a column (which then fails the outcome check); the ledger is pinned to LF in `.gitattributes` and both tests assert the checked-in file has no CR. |
| New Important: temp-dir ownership (round 2) | FIXED for the loader helper in round 2, then RE-OPENED because the sentinel test itself still adopted a predictable path; closed in round 3 (see below). |

Also done from the review's body: the seed SARIF golden path is now asserted
explicitly (`normalized/sarif-valid.json`) in the recorded-bytes test.

## Fix round 2 (re-review: REQUEST CHANGES)

0 Critical. Open: Important 1 (Cargo guard holes), Important 3 (remaining
test counts), a new Important (temp-directory ownership), Minor 1 (Go
controls) and a Minor on report claims. Important 2, 4 and 5 and Minors 2
and 3 were closed by the reviewer.

### RED / GREEN commits

- `e5e941a` (RED, tests only): seven new Cargo cases plus
  `TestRunnerTieCargoWorkspaceSelection` fail against the round-one guard
  (foreign/empty/repeated runner manifest, `default-members`,
  `autotests = false`, false `cfg`, `cfg_attr` ignore, block-comment test).
- `dec25a6` (GREEN): the guard now validates the runner's own
  `--manifest-path`, models `default-members`, refuses unsupported target
  tables and keys, honours `autotests`/`[lib] test`, strips line and nested
  block comments with string awareness, and distinguishes `cfg(test)` from
  unevaluable `cfg`/`cfg_attr`.
- `7cb90a1`: the first committed Go result for the hardened guard (one
  expected message aligned; the case still requires the rejection).
- `9044672` (RED, tests only): `error[E0425]: cannot find function
  create_exclusive_dir in this scope`.
- `3500577` (GREEN): exclusive temp directories; `cargo test -p parsers
  golden_selftest` -> 19 passed, 0 failed.
- `65f35d1`: Go zero-value controls and the EqualFold wording.
- `210416d`: volatile Rust test counts dropped from README, AGENTS and the
  eval README.

### Mutation re-runs (round 2; each applied by hand, run, reverted)

| Mutation | Killed by |
|---|---|
| Runner manifest-path check removed | `cargo_runner_names_a_foreign_manifest` |
| `default-members` ignored | `TestRunnerTieCargoWorkspaceSelection` |
| `cfg` exclusion removed | `cargo_test_behind_a_false_cfg_is_not_runnable` (the first mutation attempt was a silent no-op; the corrected run kills it) |
| Block-comment stripping removed | `cargo_test_in_a_block_comment_is_not_a_test` |
| `autotests` ignored | `cargo_test_hidden_by_autotests_=_false` |

Five for five killed.

### Finding dispositions

| Finding | Disposition |
|---|---|
| Important 1: Cargo guard holes | FIXED. The guard parses a narrow Cargo form only: `-p/--package`, one optional filter, `--workspace/--all`, `--locked/--offline/--frozen` and a validated single `--manifest-path`; everything else is refused. It models workspace members and `default-members`, auto-discovered lib/integration targets only (target tables, `harness`, `required-features` and non-`test` `[lib]` keys are refused), `autotests = false` and `[lib] test = false`, comment-stripped attribute scanning, and runnable-vs-unevaluable `cfg`/`cfg_attr`. A filter must select at least one runnable non-ignored test, ignored selections are refused, and CI's filter must select every runnable selected test. The tie is a static text check and does not evaluate GitHub Actions conditions; `internal/ciworkflow` pins the ci.yml job shape and its `if:` rules separately, and CI's rust-checks command stays pinned there. The Go agreement test remains covered by the go-checks whole-package run. |
| Important 3: stale counts | FIXED. The volatile Rust test count is removed from `README.md`, `AGENTS.md` and the eval README; the registry counts are unchanged (10 passing / 107 planned). |
| New Important: temp-dir ownership | FIXED. `create_exclusive_dir` uses `create_dir` with retry on `AlreadyExists`; a pre-existing directory and its sentinel are never adopted or removed (tested). |
| Minor 1: Go divergence controls | FIXED. Go controls now pin acceptance of missing/null fixtures, null exclusions and empty reject pins; `EqualFold` is described as simple Unicode case folding. |
| Minor: report claims | CORRECTED here without rewriting history: round-one GREEN labels now distinguish working-tree runs from committed snapshots, and `6c75839` is named as the first corrected committed Go result. `8554a63` is recorded as not literally test-only (`.gitattributes` is operative fixture configuration, and the ledger reader helpers landed with their tests); no production Rust loader code preceded RED, and the recorded unresolved import establishes loader RED only, not a separately witnessed line-ending failure. |

### Final battery (round 2, committed tree)

- `cargo test --locked --offline` (from `rust/`): 19 passed, 0 failed (empty
  unit and doc-test targets ok).
- `rustfmt --check` on the four Rust files: clean.
- `go vet ./...`: ok.
- `go test -count=1 ./...`: every package ok.
- `go run ./cmd/doclint`: `doclint: ok`.
- `go run ./cmd/evalpromote audit d3666ae HEAD`: `evalpromote: ok`.
- `bash scripts/eval/bootstrap.sh`: `== result: 74 passed, 0 failed ==`.

## Fix round 3 (re-review: REQUEST CHANGES)

0 Critical. Open: Important 1 (Cargo tie false positives), a new Important
(the temp-dir sentinel test, re-opened) and a Minor report omission.

### RED / GREEN commits

- `b9fb080` (RED, tests only): ten new Cargo cases; nine fail against the
  round-two guard (quoted TOML keys, an unreferenced `src/unused.rs`, a nested
  `tests/support/` directory, crate-level `cfg`, `#[ignore="slow"]` without
  spaces, one gated test among active matches, test-looking lines in a
  multiline string, and the raw-string case as then worded). The nested-block
  comment pin passes from the start (the round-two mask already nested).
- `0d8a5b9` (GREEN for the production guard): the narrow model described
  below. Its committed Go snapshot still carried the original raw-string
  expectation (a blanket refusal), which the masking guard cannot satisfy, so
  it is a **working-tree** GREEN only.
- `05fbe3b`: the **first committed Go snapshot compatible** with the final
  guard. It changes only the raw-string case (the fake function inside the
  string is selected and must yield no runnable match), not the assertion's
  intent. The post-nested-comment positive control was already in `b9fb080`,
  not in this commit.
- `f277483`: the sentinel test stages its collision inside an exclusively
  owned parent and removes only directories it created.

### Mutation re-runs (round 3; applied by hand to the committed guard, run,
reverted)

| Mutation | Killed by |
|---|---|
| Quoted-key refusal removed | `cargo_quoted_default-members_is_not_modeled` |
| An extra source root scanned | `cargo_test_in_an_unreferenced_source_file_is_not_evidence` |
| Crate-level cfg check removed | `cargo_crate-level_cfg_is_not_runnable` |
| Ignore spelling narrowed back | `cargo_ignore_without_spaces_is_still_ignored` |
| Gated-selected rule weakened | `cargo_one_gated_test_among_matches_rejects` |
| String masking removed | `cargo_test_in_a_multiline_string_is_not_a_test` |

Six for six killed.

### Finding dispositions

| Finding | Disposition |
|---|---|
| Important 1: remaining false positives | FIXED in round 3 for the listed cases by narrowing, not by broadening parsing; the round-four review then found further cases, closed in round 4 (see below). Manifests: quoted TOML keys are refused in both the workspace and member manifests, and `[workspace]` accepts only `resolver`, `members` and `default-members`; member target tables, `harness`, `required-features` and non-`test` `[lib]` keys stay refused. Targets: evidence comes only from the recognized compiled roots `src/lib.rs`, `src/main.rs` and direct `tests/*.rs`; any directory under `tests/` is refused, and files in unreferenced source trees are never scanned. Eligibility: crate-level `#![cfg(...)]`/`#![cfg_attr(...)]` is refused, and a selected test carrying `cfg` (other than `cfg(test)`), `cfg_attr` or `ignore` rejects the tie. Ignore attributes are recognized after whitespace normalization for the forms `#[ignore]`, `#[ignore = ...]`, `#[ignore=...]` and `#[ ignore ]`; other spellings are not enumerated. Masking: line comments, nested block comments, strings (including multiline), raw strings and char literals are blanked before the scan; nested-comment and multiline-string controls are added. The CI text-vs-`ciworkflow` distinction stays documented in the guard header; `internal/ciworkflow` and ci.yml are unchanged. |
| New Important: temp-dir sentinel test | FIXED. The test now takes an exclusively created parent from `test_temp_dir`, creates the colliding child inside it, and removes only those owned directories; a pre-existing directory with a sentinel still survives the helper call. |
| Minor: report inventory | FIXED. `6683c6c` is added to the commit inventory, and the re-opened closure claims above are revised. |

The tie remains deliberately narrow: tests in submodules are not followed
(under-count), GitHub Actions conditions are not evaluated (`ciworkflow` pins
them), and a required test deleted outright is not detectable from a filter
that still matches another test. Under-counting can reject a tie when it
removes every match, but it does not reject one while another test is
credited; the tie never proves that every selected test runs.

### Final battery (round 3, committed tree)

- `cargo test --locked --offline` (from `rust/`): 19 passed, 0 failed (empty
  unit and doc-test targets ok).
- `rustfmt --check` on the four Rust files: clean.
- `go vet ./...`: ok.
- `go test -count=1 ./...`: every package ok.
- `go run ./cmd/doclint`: `doclint: ok`.
- `go run ./cmd/evalpromote audit d3666ae HEAD`: `evalpromote: ok`.
- `bash scripts/eval/bootstrap.sh`: `== result: 74 passed, 0 failed ==`.

## Fix round 4 (re-review: REQUEST CHANGES)

0 Critical. Important 1 stayed open for further Cargo counterexamples, the
sentinel-ownership finding was CLOSED, and the Minor report claims stayed open.

### RED / GREEN commits

- `b66d105` (RED, tests only): new Cargo cases and `TestMaskRustNonCode`.
  Against the round-three guard, seven Cargo cases fail (non-virtual root,
  `autobins`, symlinked tests directory, symlinked source root, spaced
  `#[ ignore ]`, spaced `#![cfg (any())]`, a second attribute on an
  inner-attribute line) and the mask test fails on the Unicode char literal.
  The symlinked test-file case passes from the start (the entry-type check
  already refused it) and is a pin.
- `b1c06b1` (GREEN): the narrow, confined model described below.

### Mutation re-runs (round 4; applied by hand to the committed guard, run,
reverted)

| Mutation | Killed by |
|---|---|
| Non-virtual root check removed | `cargo_root_package_plus_workspace_is_not_virtual` |
| `autobins` refusal removed | `cargo_autobins_is_not_modeled` |
| Regular-file check in `readRepoText` neutralized | `cargo_symlinked_src_root_is_refused` |
| Tests-directory symlink check removed | `cargo_symlinked_tests_dir_is_refused` |
| Attribute whitespace normalization removed | `cargo_spaced_ignore_attribute_is_still_ignored` |
| Inner-attribute line skipped after the first | `cargo_second_attribute_on_an_inner-attribute_line_is_seen` |
| Char-literal brace advance removed | `TestMaskRustNonCode` |

Seven for seven killed. Two first attempts were invalid mutants (one did not
compile because the mutated variable became unused; one substitution did not
match), so only the corrected valid runs are recorded.

### Finding dispositions

| Finding | Disposition |
|---|---|
| Configuration | FIXED in round 4 for the ordinary `[package]` root and `autobins`-family keys, RE-OPENED by the round-five review for `autolib` and quoted root headers, and closed in round 5 (see below). |
| Target roots | FIXED. Every `src/lib.rs`, `src/main.rs` and `tests/*.rs` read goes through `readRepoText` (which uses `lstatUnder`), and the `tests/` directory itself is `Lstat`-checked as a real directory before enumeration. Symlinked tests directory, symlinked test file, symlinked source root and nested directories are refused; no unrestricted `os.ReadFile`/`os.ReadDir` bypass remains in the Cargo path. |
| Eligibility | FIXED. Attributes are classified after whitespace normalization (`#[ ignore ]`, `#![cfg (any())]`); every inner attribute on a line is inspected; crate-level `cfg`/`cfg_attr` is refused; a selected test carrying `cfg` (other than `cfg(test)`), `cfg_attr` or `ignore` rejects the tie, including a mixed ignored/active selection. |
| Masking | FIXED. `charLiteralEnd` advances past the `}` of a Unicode escape; `TestMaskRustNonCode` exercises char literals (including `'\u{41}'`), lifetimes, ordinary/raw/multiline strings and nested comments directly; a raw-string-containing file with real tests (including one under a spaced `cfg(test)`) is a positive control. |
| CI distinction | Unchanged and documented: the guard matches command text and does not evaluate job/step `if:` conditions or `continue-on-error`; `internal/ciworkflow` pins the ci.yml shape and conditions. No workflow change. |

### Final battery (round 4, committed tree)

- `cargo test --locked --offline` (from `rust/`): 19 passed, 0 failed (empty
  unit and doc-test targets ok).
- `rustfmt --check` on the four Rust files: clean.
- `go vet ./...`: ok.
- `go test -count=1 ./...`: every package ok.
- `go run ./cmd/doclint`: `doclint: ok`.
- `go run ./cmd/evalpromote audit d3666ae HEAD`: `evalpromote: ok`.
- `bash scripts/eval/bootstrap.sh`: `== result: 74 passed, 0 failed ==`.

## Fix round 5 (re-review: REQUEST CHANGES)

0 Critical. One Important remained: the configuration leg of the Cargo tie.
The round-five review closed source confinement, eligibility for the reported
cases, Unicode masking and the historical report claims.

### RED / GREEN commits

- `9a09a62` (RED, tests only): three cases fail against the round-four guard:
  `autolib = false` in a binary-backed package still credits `src/lib.rs`; a
  quoted `["package"]` root header with a valid root target is read as a virtual
  workspace; a top-level assignment is read as a virtual workspace.
- `c61372c` (GREEN): `autolib` is refused with the other auto-discovery
  selectors, and the workspace manifest is read as exactly one bare
  `[workspace]` table with bare keys.

### Mutation re-runs (round 5; applied by hand to the committed guard, run,
reverted)

| Mutation | Killed by |
|---|---|
| `autolib` refusal removed | `cargo_autolib_is_not_modeled` |
| Root table check weakened | `cargo_quoted_root_package_header_is_not_virtual` |
| Top-level assignment check removed | `cargo_top-level_assignment_in_the_workspace_manifest` |

Three for three killed. The first top-level mutant was syntactically invalid
(unbalanced braces), so only the corrected valid run is recorded. These are
implementer evidence, not independently reproduced.

### Finding dispositions

| Finding | Disposition |
|---|---|
| `autolib = false` credited `src/lib.rs` | FIXED. `autolib` joins `autobins`/`autoexamples`/`autobenches`/`default-run` as a refused selector (any value), so a disabled library target cannot be credited. The negative fixture is binary-backed (`src/main.rs` present) and the current repository configuration is unaffected. |
| Quoted root header / top-level assignments | FIXED. The root manifest must be exactly one bare `[workspace]` table: any other table header (including a quoted `["package"]`), `[[...]]` arrays, top-level assignments and quoted keys are refused. The quoted-header negative includes a valid root target (`rust/src/lib.rs`), and the current virtual workspace still passes. |

### Final battery (round 5, committed tree)

- `cargo test --locked --offline` (from `rust/`): 19 passed, 0 failed (empty
  unit and doc-test targets ok).
- `rustfmt --check` on the four Rust files: clean (no Rust changed this round).
- `go vet ./...`: ok.
- `go test -count=1 ./...`: every package ok.
- `go run ./cmd/doclint`: `doclint: ok`.
- `go run ./cmd/evalpromote audit d3666ae HEAD`: `evalpromote: ok`.
- `bash scripts/eval/bootstrap.sh`: `== result: 74 passed, 0 failed ==`.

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
- Unicode case rules still differ between the two readers (Go's simple Unicode
  case folding and simple lowercase vs Rust's ASCII reserved-name matching and
  Unicode lowercase). Documented and pinned on both sides; Rust's stdlib has no
  case folding, so it cannot reproduce Go's exactly.
- The Cargo tie's Rust test scan is a narrow static model: it reads only the recognized target roots (`src/lib.rs`, `src/main.rs`, direct `tests/*.rs`), so tests in submodules or nested `tests/` layouts are not counted (under-count); it masks strings, raw strings and char literals but is not a Rust parser; and the guard parses single-line `run: cargo test ...` CI steps only (`ci.yml` uses one). A non-virtual workspace root and unmodeled target selectors (`autobins`, `autoexamples`, `autobenches`, `default-run`, target tables, `harness`, `required-features`) are refused rather than modeled. It does not evaluate GitHub Actions `if:` conditions or `continue-on-error`; `internal/ciworkflow` pins the ci.yml shape separately. Under-counting can reject a tie when it removes every match, but it does not reject one while another test is credited; the tie never proves every selected test runs.
- The wide-object test (10k keys) pins correctness, not a resource
  measurement; no stress run was performed.
- The Rust reader rejects case-variant JSON keys that Go's `encoding/json`
  would accept; that strictness is the documented A5-R1 requirement, and
  agreement with Go is asserted on the valid seed corpus.
- Windows path/symlink semantics are untested; `load_manifest` refuses a
  symlinked manifest via `symlink_metadata` (Linux/macOS semantics).
- The Deep nesting bound (128) is stricter than Go's `encoding/json`; no valid
  manifest approaches it.
