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

## Tests and expected failures (RED)
All tests in `internal/skillindex/skillindex_test.go` (synthetic `t.TempDir()` fixtures only; nothing from the AEP checkout was read or run): TestParseFrontmatter, TestBuildManifestContent, TestIndexContents, TestBuildDeterministic, TestBuildRemovesStaleOutput, TestBuildRejects (licence x3, id traversal x2, tier, phase, duplicate, missing/stray ids, three symlink-escape forms, short/uppercase pin, over-budget index; each also asserts no output left behind), TestBuildNeverReadsOutsideOrExecutes (FIFO must not block), TestBuildMalformedFrontmatterNoPanic, TestDescriptionTruncation, TestVerifyClean (source deleted before verify), TestVerifyFailures (one case per verify rule 1-9 plus variants, each asserting the specific message, deterministic and sorted), TestVerifyListsEveryFailure, TestRunCLI. All failed in RED for the stated reason (stub returned not-implemented). The one RED edit after the stub run was correcting an expected line count in the test (506 to 508) before the RED commit.

## Mutation proof (run after GREEN, each reverted)
- case-sensitive extension compare: 1 test fails
- index renders R/W skills: 3 fail
- hash comparison disabled: hash-drift cases fail
- symlink-escape check disabled in walk: 3 fail
- verify index size check disabled: 2 fail
- RenderIndex budget check disabled: 2 fail
- owner_gated id matched as bare substring: `master_mentions_owner_gated_id_only_as_substring` fails
- licence check disabled: 4 fail
- `.claude/skills` check disabled: 4 fail
- vendor-everything (classification bypassed): 3 fail

## GREEN output
`go test -count=1 -v ./internal/skillindex` (also clean under `-race`; `go vet` and `gofmt -l` clean):

```
--- PASS: TestParseFrontmatter (0.00s)
--- PASS: TestBuildManifestContent (0.01s)
--- PASS: TestIndexContents (0.00s)
--- PASS: TestBuildDeterministic (0.01s)
--- PASS: TestBuildRemovesStaleOutput (0.00s)
--- PASS: TestBuildRejects (0.07s)
--- PASS: TestBuildNeverReadsOutsideOrExecutes (0.00s)
--- PASS: TestBuildMalformedFrontmatterNoPanic (0.02s)
--- PASS: TestDescriptionTruncation (0.00s)
--- PASS: TestVerifyClean (0.00s)
--- PASS: TestVerifyFailures (0.23s)
--- PASS: TestVerifyListsEveryFailure (0.01s)
--- PASS: TestRunCLI (0.01s)
PASS
ok  	github.com/pratik-saptarshi/autonomous-security-platform/internal/skillindex	0.381s
```

Real repository: `go run ./cmd/skillindex verify` currently exits 1 with `MANIFEST.json: missing` and `master SKILL.md: missing`. Expected: the library and master do not exist yet (TASK-0113/0114). The new CI job `skills-verify` will therefore fail on this branch until the controller commits them; verify was not weakened.

## Design notes
- Domain: no glossary term touched. Manifest hashes give identity only (P3); nothing here is evidence or signing.
- Layout: `-out` default `skills/aep`; verify root default `.` reads `<root>/skills/aep/{MANIFEST.json,routing.tsv,lib,index}` and `<root>/.claude/skills`. Build never writes or deletes `routing.tsv`; it removes only `<out>/lib` and `<out>/index` just before writing, after everything validated in memory (a failed build leaves prior output untouched).
- Paths: manifest `files` and `withheld_files` paths are relative to the skill (or attribution) directory.
- Licence source: README table row (Skill | Source | License | Notes; header-detected, id may be backticked or a link), else frontmatter `license`.
- Extra verify checks beyond the brief: manifest schema, `path` shape, routing phases/roles equality, unexpected files under `index/`, non-regular files under `lib/`, unsafe manifest paths.

## Commits
fb2b56c ci(skillindex): wire skillindex eval into bootstrap and add skills-verify job
84a3f96 feat(skillindex): build and verify the vendored AEP skill library
b61c2f0 test(skillindex): RED tests and not-implemented stubs for TASK-0112
(plus the final report commit)

## Not verified / honest gaps
- The real library has not been built; no real AEP checkout was read. Behaviour on the real 142-skill tree (README table shape, real phase index sizes against the 10,000-byte budget, licence strings such as variant spellings of Apache-2.0) is unproven. Any README licence spelling other than exactly `MIT` or `Apache-2.0` will fail the build by design.
- Frontmatter parser handles only the documented subset; inline `# comments` after a value are NOT stripped (only full-line comments), quoted-string escapes are not interpreted, nested YAML maps are flattened into their key's value.
- Symlinks inside `-src` that do not leave it are recorded as withheld `other`, never followed. Hard links, case-insensitive filesystem collisions and files over 8 MiB (build error) are only lightly handled.
- `est_tokens` is bytes/4; "heavy" threshold per brief.
- Verify reads `routing.tsv` from `<root>/skills/aep/` (committed alongside); if the controller places it elsewhere, verify must be told.
- CLI exit code for build failure is 1 and usage errors 2 (brief only specified verify).
- The new CI job has not run; the workflow file was only edited by pattern from existing jobs.
- Independent review not performed (implementer only).

## Follow-up 1: licenses.tsv override (RED record)
Change request: optional hand-authored `<root>/skills/aep/licenses.tsv` (id, license, basis); precedence README (exactly allowed) > frontmatter > override; `—` is missing; build errors for unknown/W/duplicate/disallowed/empty-basis/redundant/shadowing rows; verify checks override rows against the manifest and flags stale rows. No stubs needed: the existing code compiles and the new tests fail on assertions (real-data failure mode reproduced: `license "—" not allowed`, no override support). Command: `go test -count=1 ./internal/skillindex`. Failure reason matches the stated one. Verbatim output:

```
--- FAIL: TestLicensePrecedence (0.02s)
    --- FAIL: TestLicensePrecedence/em_dash_is_missing,_frontmatter_used (0.00s)
        licenses_test.go:42: Build failed: skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored)
    --- FAIL: TestLicensePrecedence/disallowed_readme_falls_to_frontmatter (0.00s)
        licenses_test.go:42: Build failed: skill "delta": license "GPL-3.0" not allowed (only MIT, Apache-2.0 may be vendored)
    --- FAIL: TestLicensePrecedence/em_dash_and_no_frontmatter_uses_override (0.00s)
        licenses_test.go:42: Build failed: skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored)
    --- FAIL: TestLicensePrecedence/disallowed_frontmatter_falls_to_override (0.00s)
        licenses_test.go:42: Build failed: skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored)
    --- FAIL: TestLicensePrecedence/basis_sanitized_and_cut_to_120 (0.00s)
        licenses_test.go:42: Build failed: skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored)
--- FAIL: TestLicenseOverrideBuildErrors (0.03s)
    --- FAIL: TestLicenseOverrideBuildErrors/unknown_id (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "unknown skill id"
    --- FAIL: TestLicenseOverrideBuildErrors/W-tier_id (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "W-tier"
    --- FAIL: TestLicenseOverrideBuildErrors/duplicate (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "duplicate"
    --- FAIL: TestLicenseOverrideBuildErrors/licence_outside_allowlist (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "not allowed"
    --- FAIL: TestLicenseOverrideBuildErrors/empty_licence (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "not allowed"
    --- FAIL: TestLicenseOverrideBuildErrors/empty_basis (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "empty basis"
    --- FAIL: TestLicenseOverrideBuildErrors/blank_basis (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "empty basis"
    --- FAIL: TestLicenseOverrideBuildErrors/missing_basis_field (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "3 tab-separated"
    --- FAIL: TestLicenseOverrideBuildErrors/redundant_same_licence (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "redundant override"
    --- FAIL: TestLicenseOverrideBuildErrors/shadows_other_licence (0.00s)
        licenses_test.go:89: err = skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored), want licenses.tsv error containing "shadows"
--- FAIL: TestLicenseOverrideNeverWritten (0.00s)
    licenses_test.go:101: Build failed: skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored)
--- FAIL: TestLicenseOverrideDeterministic (0.00s)
    licenses_test.go:115: Build failed: skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored)
--- FAIL: TestVerifyLicenseOverride (0.00s)
    licenses_test.go:133: Build failed: skill "delta": license "—" not allowed (only MIT, Apache-2.0 may be vendored)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/skillindex	0.409s
FAIL
```

### Follow-up 1: GREEN
Implemented in `internal/skillindex/licenses.go` plus small edits to `build.go` and `verify.go`. Licence precedence: README value only if exactly allowed (so `—` and disallowed values count as missing), then frontmatter if allowed, then `licenses.tsv` (`license_source` = `override:<basis>`, basis whitespace-collapsed and cut to 120 runes). Build errors: unknown id, W-tier id, duplicate, licence outside allowlist, empty basis, wrong field count, redundant override (same licence) and shadowing (different licence). Build reads `<out>/licenses.tsv` and never writes it; a missing file means no overrides. Verify: every `override:` skill needs a row with the same licence and basis; unused rows are `stale override`. `go test -count=1 ./internal/skillindex`: ok (also under `-race`). Mutation proof: redundant check off, stale check off, and "any README value wins" each make tests fail (counts in the run above were non-zero).

Gaps: the override file lives at `<out>/licenses.tsv`, which equals `<root>/skills/aep/licenses.tsv` in the default layout; with a custom `-out` that differs from the routing location it is read from `-out`. Not exercised against the real 142-skill tree. If an override basis is cut at 120 runes, the file's basis is compared in its sanitized form, so a longer basis in the file still verifies. The em dash is handled by the generic "not exactly allowed" rule rather than a special case.

## Review fix round 1 (RED record)
Items: (A) verify compares routing flags with manifest flags and rejects unknown flags (real flag set checked against routing.tsv: owner_gated defer_asp needs_env scripts_withheld copyleft python; no_frontmatter is build-added; heavy allowed); (1) override must not shadow a declared disallowed licence; (2) UTF-8/NUL check and 16 MiB aggregate cap; (3) master dir exactly SKILL.md, `ASP wins` and `Owner-gated` in first 40 lines; (4) verify recomputes bytes/lines/est_tokens/heavy, totals, commit shape, license_source shape; (5) SOURCES.md marker and drift check; (6) NOTICES files. Existing-test edits (necessary, behaviour changed by the review): masterOK gains "ASP wins"; fixtures write NOTICES; the "frontmatter GPL falls to override" precedence case moved to the shadow-error test; the malformed-frontmatter case with raw \x00\xff removed (now a build error, covered by TestBuildRejectsBadContent). Command: `go test -count=1 ./internal/skillindex`. All earlier tests still pass; only the seven new tests fail, on assertions (missing failures / no error), not compile errors. Verbatim output:

```
--- FAIL: TestVerifyFlags (0.04s)
    --- FAIL: TestVerifyFlags/owner_gated_dropped_from_manifest (0.01s)
        review1_test.go:62: Verify failures:
            MANIFEST.json: not in canonical form
            index/release.md: differs from regenerated
            want one containing "manifest: skill hotel: flags"
    --- FAIL: TestVerifyFlags/R-tier_flag_dropped_from_manifest (0.01s)
        review1_test.go:62: Verify failures:
            MANIFEST.json: not in canonical form
            want one containing "manifest: skill golf: flags"
    --- FAIL: TestVerifyFlags/flag_added_to_manifest_only (0.01s)
        review1_test.go:62: Verify failures:
            index/build.md: differs from regenerated
            want one containing "manifest: skill alpha: flags"
    --- FAIL: TestVerifyFlags/flag_dropped_from_routing_only (0.01s)
        review1_test.go:62: Verify failures:
            
            want one containing "manifest: skill hotel: flags"
    --- FAIL: TestVerifyFlags/unknown_flag_in_manifest_and_routing (0.01s)
        review1_test.go:62: Verify failures:
            index/build.md: differs from regenerated
            want one containing "unknown flag \"bogus\""
    --- FAIL: TestVerifyFlags/copyleft_on_non-W (0.01s)
        review1_test.go:62: Verify failures:
            index/build.md: differs from regenerated
            want one containing "flag \"copyleft\" is only allowed on W-tier"
    --- FAIL: TestVerifyFlags/flag_order_is_irrelevant (0.00s)
        review1_test.go:58: want clean, got [index/release.md: differs from regenerated]
--- FAIL: TestBuildOverrideShadowsDisallowed (0.02s)
    --- FAIL: TestBuildOverrideShadowsDisallowed/readme_GPL (0.00s)
        review1_test.go:78: err = <nil>
    --- FAIL: TestBuildOverrideShadowsDisallowed/frontmatter_GPL,_readme_dash (0.00s)
        review1_test.go:78: err = <nil>
    --- FAIL: TestBuildOverrideShadowsDisallowed/frontmatter_GPL,_no_readme_row (0.01s)
        review1_test.go:78: err = <nil>
--- FAIL: TestBuildRejectsBadContent (0.14s)
    --- FAIL: TestBuildRejectsBadContent/invalid_utf8_SKILL.md (0.01s)
        review1_test.go:100: err = <nil>, want "not valid UTF-8"
    --- FAIL: TestBuildRejectsBadContent/NUL_in_SKILL.md (0.01s)
        review1_test.go:100: err = <nil>, want "NUL"
    --- FAIL: TestBuildRejectsBadContent/invalid_utf8_companion_md (0.01s)
        review1_test.go:100: err = <nil>, want "not valid UTF-8"
    --- FAIL: TestBuildRejectsBadContent/invalid_utf8_txt (0.01s)
        review1_test.go:100: err = <nil>, want "not valid UTF-8"
    --- FAIL: TestBuildRejectsBadContent/NUL_in_LICENSE (0.01s)
        review1_test.go:100: err = <nil>, want "NUL"
    --- FAIL: TestBuildRejectsBadContent/invalid_utf8_attribution (0.01s)
        review1_test.go:100: err = <nil>, want "not valid UTF-8"
    --- FAIL: TestBuildRejectsBadContent/aggregate_size_cap (0.10s)
        review1_test.go:116: err = <nil>
--- FAIL: TestVerifyMasterHardening (0.05s)
    --- FAIL: TestVerifyMasterHardening/extra_file_in_master_dir (0.01s)
        review1_test.go:162: Verify failures:
            
            want one containing "master SKILL.md: unexpected entry \"extra.md\""
    --- FAIL: TestVerifyMasterHardening/subdirectory_in_master_dir (0.01s)
        review1_test.go:162: Verify failures:
            
            want one containing "master SKILL.md: unexpected entry \"sub\""
    --- FAIL: TestVerifyMasterHardening/symlink_in_master_dir (0.01s)
        review1_test.go:162: Verify failures:
            
            want one containing "master SKILL.md: unexpected entry \"ln\""
    --- FAIL: TestVerifyMasterHardening/lacks_ASP_wins (0.01s)
        review1_test.go:162: Verify failures:
            
            want one containing "master SKILL.md: first 40 lines do not contain \"ASP wins\""
    --- FAIL: TestVerifyMasterHardening/lacks_Owner-gated (0.01s)
        review1_test.go:162: Verify failures:
            
            want one containing "master SKILL.md: first 40 lines do not contain \"Owner-gated\""
    --- FAIL: TestVerifyMasterHardening/phrases_only_after_line_40 (0.01s)
        review1_test.go:162: Verify failures:
            
            want one containing "master SKILL.md: first 40 lines do not contain \"ASP wins\""
--- FAIL: TestVerifyRecompute (0.09s)
    --- FAIL: TestVerifyRecompute/bytes (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: skill alpha: bytes"
    --- FAIL: TestVerifyRecompute/lines (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: skill alpha: lines"
    --- FAIL: TestVerifyRecompute/est_tokens (0.01s)
        review1_test.go:193: Verify failures:
            index/build.md: differs from regenerated
            want one containing "manifest: skill alpha: est_tokens"
    --- FAIL: TestVerifyRecompute/heavy (0.01s)
        review1_test.go:193: Verify failures:
            index/build.md: differs from regenerated
            want one containing "manifest: skill alpha: heavy"
    --- FAIL: TestVerifyRecompute/totals_skills (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: totals.skills"
    --- FAIL: TestVerifyRecompute/totals_est_tokens (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: totals.est_tokens"
    --- FAIL: TestVerifyRecompute/totals_vendored_files (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: totals.vendored_files"
    --- FAIL: TestVerifyRecompute/totals_withheld_files (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: totals.withheld_files"
    --- FAIL: TestVerifyRecompute/commit_short (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: source.commit"
    --- FAIL: TestVerifyRecompute/commit_uppercase (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: source.commit"
    --- FAIL: TestVerifyRecompute/license_source_empty (0.01s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: skill alpha: license_source"
    --- FAIL: TestVerifyRecompute/license_source_bogus (0.00s)
        review1_test.go:193: Verify failures:
            
            want one containing "manifest: skill alpha: license_source"
    --- FAIL: TestVerifyRecompute/license_source_empty_basis (0.01s)
        review1_test.go:193: Verify failures:
            licenses.tsv: no row for override skill alpha
            want one containing "manifest: skill alpha: license_source"
--- FAIL: TestSourcesMarkerAndDrift (0.03s)
    review1_test.go:212: SOURCES.md lacks marker/footnote:
        # Sources and licences
        
        Vendored from pratik-saptarshi/autonomous-engineering-platform, branch develop, pinned at commit d7ee79f2b696fb1880ecf71e8887e7c3479734ff. Generated by skillindex build; do not edit.
        
        | id | upstream source | license |
        |---|---|---|
        | alpha | upstream/alpha | MIT |
        | bravo | upstream/bravo | MIT |
        | charlie | upstream/charlie | Apache-2.0 |
        | delta | upstream/delta | MIT |
        | golf | upstream/golf | MIT |
        | hotel | upstream/hotel | MIT |
        
        Not vendored (withheld):
        
        | id | flags |
        |---|---|
        | echo | copyleft |
--- FAIL: TestVerifyNotices (0.08s)
    --- FAIL: TestVerifyNotices/apache_file_missing (0.01s)
        review1_test.go:275: Verify failures:
            
            want one containing "NOTICES/apache-2.0.LICENSE: missing"
    --- FAIL: TestVerifyNotices/apache_file_empty (0.01s)
        review1_test.go:275: Verify failures:
            
            want one containing "NOTICES/apache-2.0.LICENSE: empty"
    --- FAIL: TestVerifyNotices/apache_file_wrong_text (0.01s)
        review1_test.go:275: Verify failures:
            
            want one containing "NOTICES/apache-2.0.LICENSE: does not contain \"Version 2.0\""
    --- FAIL: TestVerifyNotices/apache_file_lacks_title (0.02s)
        review1_test.go:275: Verify failures:
            
            want one containing "NOTICES/apache-2.0.LICENSE: does not contain \"Apache License\""
    --- FAIL: TestVerifyNotices/mit_readme_missing (0.01s)
        review1_test.go:275: Verify failures:
            
            want one containing "NOTICES/README.md: missing"
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/skillindex	1.022s
FAIL
```

### Review fix round 1: GREEN
`go test -count=1 ./internal/skillindex` ok (also `-race`); `go vet`, `gofmt` clean. Implemented:
- (A) verify compares routing and manifest flags as sets (the build-added `no_frontmatter` ignored); flag names must be in {owner_gated, defer_asp, needs_env, scripts_withheld, no_frontmatter, heavy, copyleft, python} with copyleft/python only on W-tier (checked against the real routing.tsv spellings). Applies to R-tier skills too.
- (1) an override on a skill with a declared non-allowed README or frontmatter licence is a build error; README `—` still counts as missing.
- (2) build rejects NUL and invalid UTF-8 in every vendored file (SKILL.md, companions, attribution, LICENSE/NOTICE) and caps total vendored bytes at 16 MiB; nothing is written on error.
- (3) master directory must hold exactly the regular file SKILL.md; `ASP wins` and `Owner-gated` must appear in its first 40 lines.
- (4) verify recomputes bytes, lines, est_tokens, heavy from the vendored SKILL.md; recomputes totals from manifest entries; checks commit is 40 lowercase hex and license_source shape.
- (5) SOURCES.md marks licence cells of overrides whose basis contains `unverified upstream` (case-insensitive) with ` †` plus a footnote; verify checks SOURCES.md against the manifest: pin, one row per skill, licence cell (with marker), no extra rows, footnote present.
- (6) verify requires `NOTICES/apache-2.0.LICENSE` (regular, non-empty, containing `Apache License` and `Version 2.0`) when any skill is Apache-2.0, and `NOTICES/README.md` when any is MIT. Build does not create NOTICES files (the controller must author them).

Mutation proof (each mutation made 1 or more tests fail): flags compare, shadow-disallowed, UTF-8, NUL, size cap, master-dir check, 40-line window, bytes recompute, totals, SOURCES marker, apache notice, mit notice, commit shape.

Gaps: SOURCES.md `upstream source` column cannot be regenerated offline (it comes from the AEP README), so verify checks everything in SOURCES.md except that column's text. Heavy aggregate cap counts vendored content only. The `†` marker depends on the exact phrase `unverified upstream` in the basis. Not run against the real library; TASK-0113 must add the NOTICES files and routing/flags must match the set above or verify fails.

## Fix round (PR #8): symlinked roots bypass verify (RED record)
Defect: `filepath.WalkDir(lib)` does not descend into a symlinked `lib`, and the `p == lib` early return skipped the symlink check, so verify printed ok for a `lib` symlinked to a copy containing `injected.sh`. Same class found elsewhere: `skills`, `skills/aep`, `index`, `NOTICES`, `.claude`, `.claude/skills`, the master directory, and every file verify reads (MANIFEST.json, routing.tsv, licenses.tsv, SOURCES.md, index/*.md, NOTICES files, master SKILL.md), plus build writing MANIFEST.json/SOURCES.md through a pre-existing symlink and reading a symlinked licenses.tsv. Tests: `internal/skillindex/symlink_test.go`. Command: `go test -count=1 ./internal/skillindex`. Failure reason is as stated: Verify returns no failures for the symlinked trees (`Verify failures: (empty) want one containing "skills/aep/lib: not a real directory"`), and Build returns nil and writes through the symlink. Summary of FAIL lines (verbatim):

```
--- FAIL: TestVerifyRejectsSymlinkedDirectories (0.05s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/lib_symlink_to_copy_with_injected.sh (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/lib_symlink_to_identical_copy (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/skills/aep_symlink (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/skills_symlink (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/index_symlink (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/NOTICES_symlink (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/.claude_symlink (0.00s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/.claude/skills_symlink (0.00s)
    --- FAIL: TestVerifyRejectsSymlinkedDirectories/master_directory_symlink (0.00s)
--- FAIL: TestVerifyRejectsSymlinkedFiles (0.04s)
    --- FAIL: TestVerifyRejectsSymlinkedFiles/skills/aep/MANIFEST.json (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedFiles/skills/aep/routing.tsv (0.00s)
    --- FAIL: TestVerifyRejectsSymlinkedFiles/skills/aep/licenses.tsv (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedFiles/skills/aep/SOURCES.md (0.00s)
    --- FAIL: TestVerifyRejectsSymlinkedFiles/skills/aep/index/plan.md (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedFiles/skills/aep/NOTICES/README.md (0.01s)
    --- FAIL: TestVerifyRejectsSymlinkedFiles/skills/aep/NOTICES/apache-2.0.LICENSE (0.00s)
    --- FAIL: TestVerifyRejectsSymlinkedFiles/.claude/skills/autonomous-secure-SDLC/SKILL.md (0.01s)
--- FAIL: TestBuildRefusesToWriteThroughSymlinks (0.01s)
    --- FAIL: TestBuildRefusesToWriteThroughSymlinks/MANIFEST.json (0.00s)
    --- FAIL: TestBuildRefusesToWriteThroughSymlinks/SOURCES.md (0.00s)
    --- FAIL: TestBuildRefusesToWriteThroughSymlinks/licenses.tsv_symlink_is_not_read (0.00s)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/skillindex	0.868s
FAIL
```

### Fix round (PR #8): GREEN
Fix: verify now runs `checkTree` first. Every fixed directory it reads or walks (`skills`, `skills/aep`, `lib`, `index`, `NOTICES`, `.claude`, `.claude/skills`, the master directory) must be a real directory by `Lstat`, and every fixed file (MANIFEST.json, routing.tsv, licenses.tsv, SOURCES.md, index/*.md, the two NOTICES files, master SKILL.md) a regular file; failures read `<path>: not a real directory ...` or `<path>: not a regular file ...`, and nothing beneath a failed entry is read (`readSafe`/`underBad`). Build refuses to write MANIFEST.json or SOURCES.md over an existing symlink/non-regular entry (checked before anything is removed or written) and refuses a symlinked licenses.tsv. Other instances found and fixed: all of the above, including a symlinked master directory and master SKILL.md. Not changed: the user-supplied `-src`, `-routing` and `-out` roots and the `verify -root` path itself may be symlinks (they are operator input; `-src` is already resolved and confined), and the lib walk's own handling of nested symlinks is unchanged.
Gates: `go run ./cmd/skillindex verify` ok; `go vet ./...` clean; `gofmt -l .` empty; `go test -count=1 -race ./internal/...` ok; a clean build from the AEP checkout into a scratch copy is byte-identical to the committed `skills/aep` (`diff -r` empty). Mutation: checkTree off fails 19 tests; build pre-check off fails 3.

## Independent re-review of the symlink fix (HEAD f387ec1): APPROVE
No Critical or Important findings. Bypass attempts (absolute, relative, dangling, self-loop and in-tree symlinks; mid-path symlinks; FIFOs; symlinked files) all fail closed; a clean rebuild is byte-identical; gates green (eval 56/0).
Minor, ledgered for a later task, not blocking:
- `verify` does not yet require or byte-compare the three MIT notice files and `open-code-review.LICENSE`; a symlink or deletion there passes (same gap as noted for TASK-0113).
- TOCTOU between `Lstat` and `ReadFile`: needs a concurrent local writer on the checkout; `O_NOFOLLOW` or open-then-`fstat` would close it.
- A symlinked `routing.tsv` in the build output directory is still followed on read (operator-supplied, never written).
