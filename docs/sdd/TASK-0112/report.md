# TASK-0112 report (run 1)

## Domain-model check
Build-lane tooling (Amendment A3 section 6). Touches no glossary term, bounded context or gate invariant. Relevant invariants honoured by design: P3 (hashes give identity only; the manifest is not a signature and nothing here is evidence), P4/P5 (verify and build fail closed), P7 (withheld copyleft and non-Go/Rust code), P9-style determinism (no timestamps, sorted output). No domain terms introduced beyond the brief.

## RED record
Stubs (`internal/skillindex/stub.go`: Build returns "not implemented", Verify returns one "not implemented" failure, ParseFrontmatter returns nil,false, Run returns 99) compile; `go vet ./internal/skillindex ./cmd/skillindex` is clean.

Command: `go test -count=1 ./internal/skillindex`

Failure reason: matches the brief. Every failure is an assertion on the stub's not-implemented result (for example `Build failed: not implemented`, `ok = false, want true`, `Verify = [not implemented], want failure containing ...`), not a compile error or panic. No test passes by accident except negative-only sub-cases listed in the output as absent from FAIL lines (e.g. ParseFrontmatter "no fence", "empty" cases, which legitimately expect ok=false; the stub agrees by coincidence, and are covered by the positive cases failing).

Verbatim output:

```
--- FAIL: TestParseFrontmatter (0.00s)
    --- FAIL: TestParseFrontmatter/scalar (0.00s)
        skillindex_test.go:218: ok = false, want true
    --- FAIL: TestParseFrontmatter/quotes (0.00s)
        skillindex_test.go:218: ok = false, want true
    --- FAIL: TestParseFrontmatter/folded (0.00s)
        skillindex_test.go:218: ok = false, want true
    --- FAIL: TestParseFrontmatter/literal (0.00s)
        skillindex_test.go:218: ok = false, want true
    --- FAIL: TestParseFrontmatter/comment (0.00s)
        skillindex_test.go:218: ok = false, want true
    --- FAIL: TestParseFrontmatter/unknown_keys_kept_harmlessly (0.00s)
        skillindex_test.go:218: ok = false, want true
    --- FAIL: TestParseFrontmatter/crlf (0.00s)
        skillindex_test.go:218: ok = false, want true
--- FAIL: TestBuildManifestContent (0.01s)
    skillindex_test.go:231: Build failed: not implemented
--- FAIL: TestIndexContents (0.00s)
    skillindex_test.go:348: Build failed: not implemented
--- FAIL: TestBuildDeterministic (0.00s)
    skillindex_test.go:395: Build failed: not implemented
--- FAIL: TestBuildRemovesStaleOutput (0.00s)
    skillindex_test.go:418: Build failed: not implemented
--- FAIL: TestBuildRejects (0.06s)
    --- FAIL: TestBuildRejects/gpl_licence_in_readme (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "license"
    --- FAIL: TestBuildRejects/missing_licence_everywhere (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "license"
    --- FAIL: TestBuildRejects/frontmatter_gpl_with_no_readme_row (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "license"
    --- FAIL: TestBuildRejects/id_path_traversal (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "invalid skill id"
    --- FAIL: TestBuildRejects/id_with_slash (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "invalid skill id"
    --- FAIL: TestBuildRejects/unknown_tier (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "tier"
    --- FAIL: TestBuildRejects/unknown_phase (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "phase"
    --- FAIL: TestBuildRejects/duplicate_routing_id (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "duplicate"
    --- FAIL: TestBuildRejects/routing_id_missing_in_source (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "ghost"
    --- FAIL: TestBuildRejects/source_skill_not_in_routing (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "stray"
    --- FAIL: TestBuildRejects/symlink_escaping_src (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "escapes"
    --- FAIL: TestBuildRejects/relative_symlink_escaping_src (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "escapes"
    --- FAIL: TestBuildRejects/symlinked_skill_dir_escaping (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "escapes"
    --- FAIL: TestBuildRejects/short_pin (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "pin"
    --- FAIL: TestBuildRejects/uppercase_pin (0.00s)
        skillindex_test.go:506: error = "not implemented", want it to contain "pin"
    --- FAIL: TestBuildRejects/index_over_budget (0.03s)
        skillindex_test.go:506: error = "not implemented", want it to contain "budget"
--- FAIL: TestBuildNeverReadsOutsideOrExecutes (0.00s)
    skillindex_test.go:524: Build with fifo: not implemented
--- FAIL: TestBuildMalformedFrontmatterNoPanic (0.01s)
    skillindex_test.go:542: case 0: Build: not implemented
    skillindex_test.go:542: case 1: Build: not implemented
    skillindex_test.go:542: case 2: Build: not implemented
    skillindex_test.go:542: case 3: Build: not implemented
    skillindex_test.go:542: case 4: Build: not implemented
    skillindex_test.go:542: case 5: Build: not implemented
--- FAIL: TestDescriptionTruncation (0.00s)
    skillindex_test.go:552: Build failed: not implemented
--- FAIL: TestVerifyClean (0.00s)
    skillindex_test.go:565: Build failed: not implemented
--- FAIL: TestVerifyFailures (0.07s)
    --- FAIL: TestVerifyFailures/hash_drift (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/hash_drift_companion (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/skill_dir_without_manifest_entry (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/manifest_entry_without_files (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/vendored_file_not_in_manifest (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/disallowed_extension (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/disallowed_extension_upper_case (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/disallowed_extension_even_if_in_manifest (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/symlink_in_lib (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/W_tier_present (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/licence_not_allowed (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/licence_missing (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/index_missing (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/index_too_big (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/index_lists_R_skill (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/index_lists_W_skill (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/index_differs_from_regenerated (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/manifest_not_canonical (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/manifest_compact (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/extra_auto-listed_skill_dir (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/extra_file_in_.claude/skills (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_missing (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_too_many_lines (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_too_many_tokens (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_wrong_name (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_empty_description (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_long_description (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_no_frontmatter (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_lacks_AGENTS.md (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_lacks_index_path (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_omits_owner_gated_skill (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/master_mentions_owner_gated_id_only_as_substring (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/routing_id_without_manifest_entry (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/manifest_skill_not_in_routing (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/routing_tier_differs_from_manifest (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/manifest_absent (0.00s)
        skillindex_test.go:723: Build failed: not implemented
    --- FAIL: TestVerifyFailures/manifest_path_traversal (0.00s)
        skillindex_test.go:723: Build failed: not implemented
--- FAIL: TestVerifyListsEveryFailure (0.00s)
    skillindex_test.go:744: Build failed: not implemented
--- FAIL: TestRunCLI (0.00s)
    skillindex_test.go:762: build exit = 99, stderr = 
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/skillindex	0.168s
FAIL
```
