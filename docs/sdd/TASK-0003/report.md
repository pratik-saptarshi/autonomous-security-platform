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
- strip not recursing into nested maps: first attempt did not compile (invalid); a corrected mutation was run afterwards and FAILS (TestSelfCanonicalize).
- TASK-0004 Rust harness not written, so cross-language byte agreement is untested.
- Unified diff is LCS with a size fallback; not compared against GNU diff output; line-ending-only differences are visible only via the byte offset line.
- Floats/large numbers are compared as their literal text (json.Number), so 1.0 vs 1 differ in canonical mode (deliberate, undocumented elsewhere).
- Update-mode file writes are not atomic.
- Strip list is a package-level default; no per-call override is exposed (YAGNI).
- Windows not tested.

## Fix round 1 (reviewer: PASS WITH CHANGES)

### RED (commit: test(goldentest) fix-round-1 tests)
New tests in internal/goldentest/fix1_test.go; fakeT gained Logf; the existing subprocess probes were adapted to run with cmd.Dir=tempdir and a relative golden name, because absolute golden paths will now be rejected (adaptation, no assertion weakened; verified passing against the current code before adding new tests). A stub `var renameFile = os.Rename` was added so the atomic-write test compiles.
Command: `go test -count=1 ./internal/goldentest`. Failing tests, verbatim:
```
--- FAIL: TestSelfFix1UpdateAtomic (0.00s)
--- FAIL: TestSelfFix1PathConfinement (0.00s)
--- FAIL: TestSelfFix1GoldensAreNotEOLTranslated (0.00s)
--- FAIL: TestSelfFix1InvalidUnicodeFailsClosed (0.00s)
--- FAIL: TestSelfFix1NestingBound (0.00s)
--- FAIL: TestSelfFix1UpdateIsLogged (0.00s)
--- FAIL: TestSelfFix1DiffFallbackBound (0.03s)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/goldentest	0.051s
FAIL
```
Assertion messages (failure reasons match the review findings):
```
    fix1_test.go:142: update absolute path: must fail
    fix1_test.go:142: update dangling symlink: must fail
    fix1_test.go:142: update dotdot after clean: must fail
    fix1_test.go:142: update dotdot escape: must fail
    fix1_test.go:142: update symlink to inside file: must fail
    fix1_test.go:142: update symlinked dir: must fail
    fix1_test.go:142: update symlinked file: must fail
    fix1_test.go:146: byte-exact update absolute path: must fail
    fix1_test.go:146: byte-exact update dangling symlink: must fail
    fix1_test.go:146: byte-exact update dotdot after clean: must fail
    fix1_test.go:146: byte-exact update dotdot escape: must fail
    fix1_test.go:146: byte-exact update symlink to inside file: must fail
    fix1_test.go:146: byte-exact update symlinked dir: must fail
    fix1_test.go:146: byte-exact update symlinked file: must fail
    fix1_test.go:150: symlink target modified: "raw"
    fix1_test.go:181: testdata/bytes/.gitattributes must mark goldens -text: open testdata/bytes/.gitattributes: no such file or directory ""
    fix1_test.go:181: testdata/canonical/.gitattributes must mark goldens -text: open testdata/canonical/.gitattributes: no such file or directory ""
    fix1_test.go:205: escaped backslash fakes: Canonicalize accepted "{\"v\":\"\\\\\xff\"}" -> "{\n  \"v\": \"\\\\�\"\n}\n"
    fix1_test.go:205: high then non-low: Canonicalize accepted "{\"v\":\"\\ud800A\"}" -> "{\n  \"v\": \"�A\"\n}\n"
    fix1_test.go:205: high then text: Canonicalize accepted "{\"v\":\"\\ud800x\"}" -> "{\n  \"v\": \"�x\"\n}\n"
    fix1_test.go:205: invalid utf8 key: Canonicalize accepted "{\"\xff\":1}" -> "{\n  \"�\": 1\n}\n"
    fix1_test.go:205: invalid utf8 value: Canonicalize accepted "{\"v\":\"\xff\"}" -> "{\n  \"v\": \"�\"\n}\n"
    fix1_test.go:205: lone high surrogate: Canonicalize accepted "{\"v\":\"\\ud800\"}" -> "{\n  \"v\": \"�\"\n}\n"
    fix1_test.go:205: lone low surrogate: Canonicalize accepted "{\"v\":\"\\udc00\"}" -> "{\n  \"v\": \"�\"\n}\n"
    fix1_test.go:205: lone surrogate in key: Canonicalize accepted "{\"\\ud800\":1}" -> "{\n  \"�\": 1\n}\n"
    fix1_test.go:210: \xff vs \xfe compared equal
    fix1_test.go:277: 257 levels must be rejected
    fix1_test.go:297: rewritten golden must be logged: failed=false logs=[]
    fix1_test.go:325: fallback must be a whole replacement with no context lines
    fix1_test.go:81: a failed write must fail the test
```
Notably `symlink target modified: "raw"` shows the pre-fix update mode really wrote through a symlink to a file outside the tree.
Tests that PASS at RED by design (they pin existing behavior the reviewer showed was unpinned; their value is shown by the mutation runs in the GREEN section): TestSelfFix1ArrayLength, TestSelfFix1ArrayLengthThroughCompare, TestSelfFix1NumberAndScalarSemantics, TestSelfFix1VolatileKeyInGolden, TestSelfFix1EmptyCIIsNotCI, TestSelfFix1UpdateSuccessLeavesNoTemp.

### GREEN (commit: fix(goldentest) atomic confined golden updates ...)
1. Array length: tests pin the length path entry in both directions, empty vs one, nested, and through compare(). DiffCanonical additionally never reports "equal" if canonical bytes differ (safety net, "$: canonical forms differ").
2. Update: writeAtomic (temp file beside the golden, fsync, chmod 0644, rename; temp removed on any error; original untouched on failure). checkPath applies to reads and updates: non-empty relative path, no ".." escape after Clean, Lstat of every existing component must not be a symlink (file, directory, dangling, symlink to an in-tree file, all refused). Absolute golden paths are now refused, so consumers pass package-relative paths.
3. .gitattributes (\`* -text\`) in testdata/bytes and testdata/canonical; test asserts the byte-exact golden has no CR and exact bytes; bootstrap asserts \`git check-attr text\` is unset and runs the self-test in a clone with core.autocrlf=true.
4. Canonical mode rejects invalid UTF-8 and lone/misordered surrogate escapes (checkStrings pre-scan); byte-exact unaffected (tested).
5. Pinned: 1.0/1, 1e2/100, -0/0, 2^53+1/2^53, "1"/1 and other type mismatches differ; golden-side volatile keys are stripped by design (documented in doc.go); nesting bound is 256 accepted / 257 rejected (check changed from > to >= so the stated bound is exact).
6. CI="" (empty) is treated as not-CI, pinned and documented by the test.
7. Each rewritten golden is t.Logf'd.
8. LCS bound lowered from 25M to 4M cells (~32 MiB); fallback path tested (whole-replacement hunk, no context lines) and the below-bound path keeps context.
All new tests are named TestSelfFix1* so the bootstrap \`-run TestSelf\` runs them.
Accepted, not fixed: dotted-key path ambiguity (key "a.b" vs nested a→b print the same path; the unified diff still disambiguates).

### Mutation re-runs (each applied by hand to goldentest.go, self-test run, then reverted)
- array length check removed: FAILS (TestSelfFix1ArrayLength, ...ThroughCompare)
- UseNumber removed: FAILS (NumberAndScalarSemantics)
- scalar type check removed: FAILS (NumberAndScalarSemantics)
- golden-side stripping removed: FAILS (VolatileKeyInGolden)
- depth limit raised to 1000: FAILS (NestingBound)
- symlink check removed / absolute-path check removed: FAILS (PathConfinement)
- non-atomic write: FAILS (UpdateAtomic, UpdateSuccessLeavesNoTemp)
- logging removed: FAILS (UpdateIsLogged); UTF-8 check removed / surrogate check removed: FAILS (InvalidUnicodeFailsClosed)
- LCS bound raised to 400M: FAILS (DiffFallbackBound); empty CI treated as CI: FAILS (EmptyCIIsNotCI)
- SURVIVES by construction: removing the "canonical forms differ" safety net (unreachable unless diffValues has a bug).

### Result
\`bash scripts/eval/bootstrap.sh\` (from a git clone): \`== result: 55 passed, 0 failed ==\`.

### Fix-round not verified
- Windows path/symlink semantics untested; checkPath has a TOCTOU window between Lstat and write (single-user local tool; rename replaces the final path component, so a symlink raced in at the final component is replaced, not followed, but a raced directory symlink is not caught).
- Hard links to the golden are not detected (rename breaks the link rather than writing through it).

## Fix round 2 (scoped re-review: APPROVE WITH CHANGES)

### RED (commit: test(goldentest) fix-round-2 tests)
Finding: checkPath Clean()ed the path and Lstat'd only cleaned components, but the filesystem operations used the original string, so `td/lnk/../x.json` (lnk -> dir outside the tree) read and rewrote outside files. New tests are in internal/goldentest/fix2_test.go (all TestSelfFix2*); the Skip on symlink creation in fix1_test.go now Fatals except on windows. Command: `go test -count=1 ./internal/goldentest`. Verbatim failing tests and messages:
```
--- FAIL: TestSelfFix2DotDotThroughSymlinkRefused (0.00s)
--- FAIL: TestSelfFix2UncleanPathsRefused (0.00s)
--- FAIL: TestSelfFix2UpdateFileMode (0.00s)
--- FAIL: TestSelfFix2UpdateDoesNotCreateDirectories (0.00s)
--- FAIL: TestSelfFix2GitignoreCoversTempFiles (0.00s)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/goldentest	0.027s
FAIL
    fix2_test.go:42: read via symlink/.. must fail closed even when content matches
    fix2_test.go:74: unclean path "./td/ok.json" must be refused
    fix2_test.go:74: unclean path "td//ok.json" must be refused
    fix2_test.go:74: unclean path "td/./ok.json" must be refused
    fix2_test.go:74: unclean path "td/real/../ok.json" must be refused
    fix2_test.go:126: existing golden mode must be preserved, got -rw-r--r--
    fix2_test.go:142: update of td/typo/g.json with a missing parent must fail
    fix2_test.go:142: update of nodir/g.json with a missing parent must fail
    fix2_test.go:142: update of td/typo/deeper/g.json with a missing parent must fail
    fix2_test.go:147: directory td/typo was created
    fix2_test.go:147: directory nodir was created
    fix2_test.go:161: .gitignore must list .golden-*.tmp: <nil>
```
The first run of the bypass test showed the update bypass but masked the read bypass (an earlier update had rewritten the outside file so the later read mismatched); the test was reordered (read-that-matches first) before the RED commit, and now shows both. TestSelfFix2SurrogateBoundaries passes at RED by design (it kills the reviewer's survivors; see mutation list).

### Test-fixture correction found during GREEN (commit: test(goldentest) build surrogate fixtures from escape halves)
The reviewer's surrogate survivors (`i += 6`, `r2 > 0xDFFF`) also survived my first Fix2 test, and investigation showed why: the text channel I author files through decodes complete JSON `\uXXXX` escapes (a full surrogate pair, ``) into literal characters, so the test files held literal emoji / U+E000 instead of escapes and never exercised checkStrings' pair logic (the same applied to one entry in fix1_test.go's accepted list). The tests now assemble escapes from halves (`\ud83d` + `\ude00`, `\u` + `e000`). Lesson recorded: fixtures that depend on escape sequences must be checked with od -c / grep in the written file.

### GREEN (commit: fix(goldentest) refuse unclean golden paths ...)
- checkPath refuses any path where filepath.Clean(p) != p (so `td/lnk/../x.json`, `./td/ok.json`, `td//ok.json`, `td/./ok.json`, trailing slash are all refused; pinned), and the validated string is the one used for every operation.
- Defence in depth with os.Root (Go 1.24, stdlib): reads (readGolden), the Lstat of the existing golden, temp-file creation (O_EXCL, random name) and temp removal go through an os.Root on ".", so the kernel refuses resolution outside the working directory even if checkPath were bypassed (test calls readGolden directly with escaping paths). os.Root has no Rename in 1.24, so the final rename is path-based. TOCTOU residual after this change: a local process with write access to the package tree that swaps a parent directory for a symlink between checkPath and the rename can redirect the rename; the temp file would already have been created inside the root, and the golden path's final component is replaced, never followed. Accepted for a local developer tool; CI refuses update mode entirely.
- Updated golden keeps the original's permission bits; a new golden is 0644 (explicit chmod, independent of umask).
- Update never creates directories (a typo'd path fails); a new golden in an existing directory works.
- `.golden-*.tmp` added to .gitignore; doc.go documents the path contract.
- fix1_test.go symlink Skip is now Fatal except on windows (fix2_test.go helper does the same).

### Mutation re-runs (applied by hand, reverted)
- `i += 6` -> `i += 7`: KILLED (SurrogateBoundaries). `i += 6` -> `i += 5`: SURVIVES; it is an equivalent mutant (the remaining characters are hex digits, which the scanner ignores inside a string).
- `r2 > 0xDFFF` removed: KILLED. `r2 < 0xDC00` removed: KILLED. `i += 4` -> 3: KILLED.
- clean-form check removed: KILLED (DotDotThroughSymlinkRefused, UncleanPathsRefused). Symlink check off: KILLED (Fix1 PathConfinement). Mode preservation off: KILLED. mkdir re-added: KILLED. readGolden via os.Open: KILLED (ReadGoldenKernelConfinement).

### Result
`bash scripts/eval/bootstrap.sh`: see final line in the hand-back (55 passed, 0 failed expected).

### Fix round 2 not verified
- Windows (path separators in the clean-form check, os.Root, symlinks) untested.
- Hard links to the golden are still not detected; rename replaces the link instead of writing through it.
