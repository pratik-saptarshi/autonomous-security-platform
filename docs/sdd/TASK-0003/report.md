# TASK-0003 report — golden-file harness

## Domain-model check
Touches no glossary term, invariant or context boundary beyond P9 (determinism: canonical output has no volatile fields, no wall clock) and P4/P5 (the harness fails closed: missing golden, invalid JSON, duplicate keys, trailing data all FAIL). INTERNAL task; no domain terms introduced.

## Tests and expected failures (RED)
Eval: `go test ./internal/goldentest -run TestSelf` (TestSelfCanonicalizing, TestSelfCanonicalize, TestSelfByteExact, TestSelfDiffFormat, TestSelfUpdateGuard, TestSelfUpdateRefusedUnderCI, TestSelfUpdateByteExactWritesRaw). Goldens: internal/goldentest/testdata/canonical/finding.golden.json, internal/goldentest/testdata/bytes/payload.golden (plain files, no wrapper; reusable by TASK-0004 in byte-exact mode).

Independently stated RED reason (brief D4): the package and comparison functions do not exist (compile failure), then, after a naive always-equal stub, assertion failures on the mismatch cases.

### RED run 1: no implementation (compile failure) — matches stated reason
```
$ go test ./internal/goldentest -run TestSelf
internal/goldentest/goldentest_test.go:31:18: undefined: T
internal/goldentest/goldentest_test.go:71:24: undefined: CompareCanonical
... (too many errors)
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/goldentest [build failed]
```

### RED run 2: compiling naive stub (everything compares equal, update never refused) — assertion failures
Stub: internal/goldentest/goldentest.go (Canonicalize returns input, diffs return "", CheckUpdate returns false,nil). Failing tests (verbatim from `go test -count=1 ./internal/goldentest -run TestSelf`):
```
--- FAIL: TestSelfCanonicalizing (0.00s)
    --- FAIL: TestSelfCanonicalizing/one-field_change_fails_with_unified_diff_and_field_path (0.00s)
    --- FAIL: TestSelfCanonicalizing/nested_array_element_path (0.00s)
    --- FAIL: TestSelfCanonicalizing/missing_and_extra_fields_reported (0.00s)
    --- FAIL: TestSelfCanonicalizing/non-volatile_timestamp-like_field_is_not_stripped (0.00s)
    --- FAIL: TestSelfCanonicalizing/fails_closed_on_bad_input (0.00s)
    --- FAIL: TestSelfCanonicalizing/missing_golden_fails (0.00s)
--- FAIL: TestSelfCanonicalize (0.00s)
--- FAIL: TestSelfByteExact (0.00s)
    --- FAIL: TestSelfByteExact/reordered_keys_fail_byte-exact_but_pass_canonicalizing (0.00s)
    --- FAIL: TestSelfByteExact/timestamp_differing_from_fixture_value_fails_(never_normalized) (0.00s)
    --- FAIL: TestSelfByteExact/one-byte_differences_canonicalization_would_hide (0.00s)
    --- FAIL: TestSelfByteExact/missing_golden_fails (0.00s)
--- FAIL: TestSelfDiffFormat (0.00s)
--- FAIL: TestSelfUpdateGuard (0.00s)
    --- FAIL: TestSelfUpdateGuard/flag_without_env_guard_refused (0.00s)
    --- FAIL: TestSelfUpdateGuard/flag_with_env_guard_allowed (0.00s)
    --- FAIL: TestSelfUpdateGuard/wrong_env_guard_value_refused (0.00s)
    --- FAIL: TestSelfUpdateGuard/CI=true_refused_even_with_guard (0.00s)
    --- FAIL: TestSelfUpdateGuard/CI=false_still_refused_(fail_closed) (0.00s)
    --- FAIL: TestSelfUpdateGuard/GITHUB_ACTIONS_refused (0.00s)
--- FAIL: TestSelfUpdateRefusedUnderCI (0.01s)
--- FAIL: TestSelfUpdateByteExactWritesRaw (0.00s)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/goldentest	0.011s
FAIL
```
Sample assertion messages:
```
        goldentest_test.go:80: expected failure on one-field change
        goldentest_test.go:89: expected failure
        goldentest_test.go:97: expected failure
        goldentest_test.go:105: observed_at is not in the strip list and must differ
        goldentest_test.go:117: empty: expected failure
        goldentest_test.go:117: invalid json: expected failure
        goldentest_test.go:117: trailing data: expected failure
        goldentest_test.go:117: duplicate keys: expected failure
        goldentest_test.go:124: missing golden must fail, never pass
    goldentest_test.go:139: canonical forms differ:
        goldentest_test.go:162: byte-exact must fail on reordered keys
        goldentest_test.go:174: byte-exact must fail on a differing timestamp
```
Failure reason matches the brief: the always-equal stub misses the deliberate one-field mismatch, the byte-exact one-byte differences, and the CI refusal. Passing sub-tests under the stub (identical output passes, byte-exact identical passes) are the expected trivially-passing cases the card warns about; the mismatch/refusal assertions are what discriminate.

## GREEN
Commit: feat(goldentest) (internal/goldentest/goldentest.go, doc.go). Design: stdlib only. JSON parsed via token stream (rejects duplicate keys, trailing data, depth >256); canonical form = volatile keys stripped at any depth, sorted keys, 2-space indent; both golden and output are canonicalized in canonical mode; DiffCanonical reports differing JSON paths (`$.detail.a[1]`) then a unified diff (LCS, 3 lines context, "\ No newline at end of file"); DiffExact = first differing byte offset + unified diff, no normalization. CheckUpdate: flag AND ASP_GOLDEN_UPDATE=1, refused if CI or GITHUB_ACTIONS is non-empty (any value, fail closed). Missing golden fails; update is the only path that writes (canonical mode writes canonical form, byte-exact writes raw bytes).

Test-side correction after RED: TestSelfDiffFormat originally expected the exact diff string, but DiffExact prepends a "first difference at byte N" line; the assertion was changed to prefix+suffix check (test bug, not weakened intent). Added TestSelfCanonicalizeRejects after mutation testing showed the duplicate-key test was weak (the duplicate case also differed from the golden).

Self-test GREEN: `go test -count=1 ./internal/goldentest -run TestSelf` => ok; also ok under `CI=true`.

## Mutation proofs (manual, each reverted; self-test run)
- byte-exact canonicalizes first: FAILS (reordered keys, one-byte differences)
- CI check removed: FAILS (TestSelfUpdateGuard CI cases)
- env guard removed: FAILS (TestSelfUpdateGuard)
- field paths dropped from diff: FAILS (3 canonical subtests)
- missing golden passes: FAILS (canonical and byte-exact)
- duplicate-key rejection disabled: initially SURVIVED, test strengthened, now FAILS (TestSelfCanonicalizeRejects)
- strip not recursing into nested maps: first attempt did not compile (not a valid proof); retry was mis-scripted and not re-run to a verified result, so nested-map stripping has only the array-nested assertion in TestSelfCanonicalize (see not-verified).

## Wiring
scripts/eval/bootstrap.sh: new "TASK-0003 golden-file harness" section: self-test, and self-test under CI=true (the self-test itself re-executes the test binary with -update-golden under CI=true/CI=1 and asserts failure with "refused" and an unmodified golden, and success outside CI with the guard). Eval is not registered in an eval registry (TASK-0008).

## Not verified
- Nested-map volatile stripping mutation (see above); TASK-0004 Rust harness not written, so cross-language byte agreement is untested.
- Unified diff is LCS with a size fallback; not compared against GNU diff output; line-ending-only differences are visible only via the byte offset line.
- Floats/large numbers are compared as their literal text (json.Number), so 1.0 vs 1 differ in canonical mode (deliberate, undocumented elsewhere).
- Update-mode file writes are not atomic.
- Strip list is a package-level default; no per-call override is exposed (YAGNI).
- Windows not tested.
