# TASK-0006 implementer report (run 1)

Status: GREEN. Full suite 64 passed, 0 failed (was 59). Independent review not yet done.

## Domain-model check

No glossary term, invariant or context boundary is introduced. The task touches P4/P5 (fail closed: missing/skipped/errored evidence blocks, SKIP is never a pass) and the exit-1 boot/scan-gate convention of the card. No domain types are named; TASK-0079/0080 glossary does not exist yet.

## RED records

### Part 1: vendor-integrity carry-over and TASK-0007 minors

Brief's independently stated reasons: (1) `VerifyAll` does not look for PROVENANCE.md outside registered trees; (2) `generate` only checks `CI`; (3) `.gitignore` line `vendor/   # ...` is a literal pattern.

```
$ go test -count=1 ./internal/vendorpin
--- FAIL: TestVerifyAllRejectsUnregisteredProvenance (0.00s)
    vendorpin_test.go:668: no failure contains all of ["third_party/other/PROVENANCE.md" "unregistered"]; got []
--- FAIL: TestVerifyAllRejectsUnregisteredProvenanceCaseVariant (0.00s)
    vendorpin_test.go:674: no failure contains all of ["third_party/other/Provenance.MD" "unregistered"]; got []
--- FAIL: TestVerifyAllRejectsSymlinkNamedProvenance (0.00s)
    vendorpin_test.go:686: no failure contains all of ["third_party/other/PROVENANCE.md" "unregistered"]; got []
--- FAIL: TestVerifyAllRejectsTreeWhoseManifestWasDeleted (0.00s)
    vendorpin_test.go:702: no failure contains all of ["third_party/second/PROVENANCE.md" "unregistered"]; got []
--- FAIL: TestVerifyAllProvenanceScanScope (0.00s)
    vendorpin_test.go:716: no failure contains all of ["eval/vendor/other/PROVENANCE.md" "unregistered"]; got []
--- FAIL: TestRunGenerateRefusedUnderGithubActions (0.00s)
    vendorpin_test.go:743: GITHUB_ACTIONS generate: 0 ""
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/vendorpin	0.085s
FAIL

$ bash scripts/eval/vendor_test.sh | grep -v ^PASS
== TASK-0007 vendor-pin eval (eval/vendor/broken-pin) ==
-- clean tree
-- one deliberate defect at a time
-- read-only verifier
-- generate is deliberate, never from CI
FAIL: generate must refuse under GITHUB_ACTIONS=true and write nothing
-- real vendored tree(s)
-- byte-exact checkout (no EOL translation) for pinned trees
-- .gitignore: /vendor/ is anchored (TASK-0007 Minor b)
FAIL: root vendor/x.go is not ignored (pattern matches nothing)
FAIL: .gitignore vendor line has a trailing comment (literal pattern)
-- Dependabot scoping (vacuous while no config exists)
== result: 26 passed, 3 failed ==
```

Failure reasons match the brief: the five unregistered-PROVENANCE tests report `got []` (no failure raised), the GITHUB_ACTIONS test reports exit 0 instead of refusal, and the two .gitignore assertions fail on the literal pattern. The existing tests that clear `CI` were changed to also clear `GITHUB_ACTIONS` (otherwise they would break on a real Actions runner once the guard exists).

### Parts 2-4: boot/scan gate, ci.yml shape, docs-lint

Brief's independently stated RED reason: the boot-gate and scan-gate programs do not exist, so the eval cannot run its first assertion (missing policy blob must give a named FAIL, exit 1). For ci.yml and docs-lint the reasons are likewise "the required jobs / the doclint package do not exist yet".

```
$ bash scripts/eval/bootgate_test.sh
== TASK-0006 boot/scan gate eval (eval/ci/bootgate-fixtures) ==
-- build the gate
FAIL: bootgate builds (control-plane/cmd/bootgate does not exist yet or does not compile)
    | github.com/pratik-saptarshi/autonomous-security-platform/control-plane/cmd/bootgate: no non-test Go files in /home/user/autonomous-security-platform/control-plane/cmd/bootgate
== result: 0 passed, 1 failed ==
exit=1

$ (cd control-plane && go test ./cmd/bootgate)
# github.com/pratik-saptarshi/autonomous-security-platform/control-plane/cmd/bootgate [github.com/pratik-saptarshi/autonomous-security-platform/control-plane/cmd/bootgate.test]
cmd/bootgate/main_test.go:49:8: undefined: run
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/control-plane/cmd/bootgate [build failed]
FAIL

$ go test -count=1 ./internal/ciworkflow
--- FAIL: TestRealWorkflowShape (0.00s)
    ciworkflow_test.go:246: ci.yml: missing job go-checks
          missing job rust-checks
          missing job security
          missing job vendor-integrity
          missing job docs-lint
          missing job shell-lint
          missing job policy-delta
--- FAIL: TestCheckerCatchesMutants (0.00s)
    ciworkflow_test.go:254: mutation tests need a clean base workflow: [missing job go-checks missing job rust-checks missing job security missing job vendor-integrity missing job docs-lint missing job shell-lint missing job policy-delta]
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/ciworkflow	0.002s
FAIL

$ go test -count=1 ./internal/doclint
# github.com/pratik-saptarshi/autonomous-security-platform/internal/doclint [github.com/pratik-saptarshi/autonomous-security-platform/internal/doclint.test]
internal/doclint/doclint_test.go:43:10: undefined: Check
internal/doclint/doclint_test.go:51:9: undefined: Check
internal/doclint/doclint_test.go:57:7: undefined: Check
internal/doclint/doclint_test.go:66:10: undefined: Check
internal/doclint/doclint_test.go:70:9: undefined: Check
```

Match with the brief: `bootgate_test.sh` fails at its first step (no gate program to build), as stated; the Go test for the gate fails to compile (`undefined: run`); `ciworkflow` fails with `missing job ...` for exactly the seven new jobs (the four existing jobs and the PR-only conditions pass); `doclint` fails to compile (`undefined: Check`).

Honest limit of this RED: for the gate, the eval stops at the build step, so its individual assertions and its mutation proofs (accept-everything stub; SKIP printed as PASS; scanner warn-and-continue; aggregate accepting SKIP) were not seen failing individually yet. They are exercised, and the mutants must be caught, in the GREEN run below.

`scripts/eval/bootstrap.sh` was extended in the same RED commit with the new checks (they fail until GREEN).

## Skills pack (autonomous-secure-SDLC)

Role im, task type "implement a planned task": skills/aep/lib/test-driven-development and skills/aep/lib/verification-before-completion (2 skills, per the brief). No steps skipped other than owner-gated ones (none arose). The master skill was invoked first.

## Design, in short

- `control-plane/cmd/bootgate` (Go stdlib only): `boot` (specs `blob:NAME=PATH`, `skip:NAME`), `scan` (runs a scanner without a shell; any start failure, non-zero exit, signal, timeout, missing/empty/unparsable/non-object output, or a pre-existing output file blocks), `aggregate` (a required name passes only with PASS; SKIP, absence, unknown tokens, FAIL block), `notrun` (policy-delta placeholder: SKIP and exit 0 while the target is absent, FAIL if it appears). Tokens: PASS / SKIP / FAIL per check, OK for a whole gate. Exit 0 / 1 / 2 (usage).
- `scripts/ci/bootgate.sh`: locate (`ASP_BOOTGATE` or `<repo>/bin/bootgate`, never PATH), self-check (empty gate must FAIL with exit 1; a real non-empty file must pass), exec. Exit 2 otherwise.
- Policy blob is modelled as a placeholder fixture file; no policy content was invented.
- `.github/workflows/ci.yml`: the four existing jobs and the `on:`/`permissions:` blocks are untouched; seven jobs appended.
- `internal/ciworkflow`: text-shape test with 20 mutants, each required to produce a specific reason.
- `internal/doclint` + `cmd/doclint`: relative links, images, reference definitions and heading anchors in README.md, AGENTS.md and docs/**/*.md; symlink on any path component is a failure; code is ignored.
- vendorpin: `VerifyAll` now fails any PROVENANCE.md (any case, any file type) outside a registered tree, except the exact path eval/vendor/broken-pin/tree/PROVENANCE.md; the walk skips only the top-level .git; walk errors are failures. `generate` refuses when CI or GITHUB_ACTIONS is non-empty. `.gitignore` uses anchored /vendor/.

## GREEN record

Commands and real output (full suite run from the committed HEAD 0a8d3c6; the bootstrap eval clones the committed tree):

```
$ bash scripts/eval/bootstrap.sh   (non-PASS lines, then the TASK-0006 block and tail)
== TASK-0001 bootstrap-clean-clone eval ==
repo HEAD: 0a8d3c6 (committed files only)
-- structure
-- Go workspace
-- Rust workspace (independent of Go)
-- TASK-0002 fixture corpus integrity (root module)
-- TASK-0008 eval registry (index <-> filesystem <-> manifest)
-- TASK-0003 golden-file harness
-- TASK-0007 vendor pinning (library tests + eval/vendor/broken-pin)
-- TASK-0006 CI gate wiring (boot/scan gates, ci.yml shape, docs-lint, vendor-integrity)
-- zero third-party deps, no Python
-- documented commands appear verbatim in README
-- commit-subject check (Conventional Commits)
-- reproducible build (two clean clones, different directories, -trimpath)
    sha256 #1: c7f086bed9e9bea33816a0621b72570d85bead0bbab7f440511c74ddaab36583
    sha256 #2: c7f086bed9e9bea33816a0621b72570d85bead0bbab7f440511c74ddaab36583
-- README honesty
-- CI workflow wiring
== result: 64 passed, 0 failed ==

-- TASK-0006 CI gate wiring (boot/scan gates, ci.yml shape, docs-lint, vendor-integrity)
PASS: boot/scan gate eval (scripts/eval/bootgate_test.sh)
PASS: ci.yml text shape (go vet + go test ./internal/ciworkflow)
PASS: docs-lint library (go vet + go test ./internal/doclint ./cmd/doclint)
PASS: docs-lint on this repository (go run ./cmd/doclint)
PASS: vendor-integrity on this repository (go run ./cmd/vendorpin verify -all)
...
== result: 64 passed, 0 failed ==
```

Eval alone (`bash scripts/eval/bootgate_test.sh`): 33 passed, 0 failed, including four mutants caught by named assertions (accept-everything stub, SKIP printed as PASS, scanner warn-and-continue, aggregate accepting SKIP).

Also run and clean (output seen): `gofmt -l` on all tracked .go (no output), `go vet` and `go test ./... ./control-plane/... ./kernel/... ./gateway/...`, `cargo fmt --all --manifest-path rust/Cargo.toml -- --check` (rc 0), `cargo clippy --locked --all-targets -- -D warnings` (rc 0), `cargo test --locked` (0 tests exist yet: "0 passed"), `go run ./cmd/vendorpin verify -all` ("vendorpin verify: ok"), `go run ./cmd/doclint` ("doclint: ok"), the Go tests and vendor eval again with CI=true GITHUB_ACTIONS=true (all ok, 29 passed in vendor eval).

Local tool runs outside the repo (downloaded to the scratchpad, not installed): gitleaks 8.28.0 (archive sha256 recomputed locally, equals the pinned value) `dir` and `git` scans: "no leaks found" (113 commits); shellcheck 0.10.0 with `-S warning` on the 5 tracked .sh files: rc 0 (at default severity it reports info-level SC2015/SC2016 in old and new scripts, which CI does not use).

## Deviations from a clean RED-then-GREEN, stated plainly

- The gate eval's RED stopped at the build step, so the individual assertions and the mutants were first seen only at GREEN. Bugs found in the tests themselves during GREEN, fixed in the GREEN commits (not hidden): the eval's `fresh_out` ran in a subshell so every scan reused one output path and the gate correctly refused it as stale (the first GREEN run showed 8 failures for that reason); the ciworkflow "xargs -r" mutant anchored on the wrong job. Both are test-side fixes; no assertion was weakened.
- The doclint mutation check was done by hand (4 sed mutants on a backup copy: three made tests fail, one did not compile and was redone as a compiling mutant that then failed 3 tests); that is not committed as a test.
- Existing vendorpin tests that clear CI were changed to also clear GITHUB_ACTIONS (needed once the guard exists); this change is in the RED commit.

## Commit list

```
0a8d3c6 ci: add go, rust, security, vendor, docs, shell and policy-delta job families; register bootgate eval (TASK-0006)
56f2b8a feat(docs): doclint checks relative links and anchors in README, AGENTS and docs (TASK-0006)
eede0a1 feat(ci): fail-closed boot and scan gates with honest SKIP, plus bootgate shim (TASK-0006)
7b2d92a test(ci): RED eval and tests for boot/scan gates, ci.yml shape and docs-lint (TASK-0006)
269cbf4 fix(vendorpin): fail unregistered PROVENANCE.md, refuse generate under GITHUB_ACTIONS, anchor /vendor/ ignore (TASK-0006)
cd600c2 test(vendorpin): RED tests for unregistered PROVENANCE, GITHUB_ACTIONS guard, anchored vendor ignore (TASK-0006)
```

## Acceptance criteria, mapped

- CI jobs go-checks, rust-checks, security (checksum-verified gitleaks), vendor-integrity, docs-lint, shell-lint, policy-delta exist (ciworkflow test). Required-check status on develop is an owner action: docs/deps/REQUIRED-CHECKS.md lists the names. Not applied.
- Boot gate: first failure prints `FAIL: NAME: reason`, exit 1; skipped check prints SKIP, never PASS, and blocks (eval + Go tests).
- Scan gate: scanner error of every kind blocks (eval + Go tests, including a failing scanner whose output file is valid).
- SUB-0006.3: aggregate with SKIP or missing result blocks (eval + Go tests).
- SUB-0006.2: shim exits 2 when the binary is missing, non-executable or fails self-check; a decoy on PATH is never used (eval).
- SUB-0006.1: "a PR with a deliberate Go vet failure fails go-checks and only go-checks" is NOT fully true: bootstrap-eval (TASK-0001) also runs go vet, so both fail. Among the seven new family jobs, each is single-toolchain (asserted textually).
- policy-delta: not a vacuous pass in the sense that it fails when policy/ appears, but while policy/ is absent it exits 0 with a SKIP line, and GitHub shows it green. It is therefore left OUT of the required list. This is the one place the card ("each a required check") is not met, on purpose.
- Carried from TASK-0007: unregistered PROVENANCE.md, GITHUB_ACTIONS guard, anchored /vendor/ ignore: done with RED tests first.

## Not verified / gaps (honest list)

1. The workflow has never run on GitHub. Not exercised: runner availability of cargo fmt/clippy and shellcheck on ubuntu-latest (assumed preinstalled; shellcheck version unpinned, new warnings on a newer version would fail the job); actions/checkout fetch-depth for gitleaks history; the `run` quoting of `"$RUNNER_TEMP/gitleaks"`; the install step's curl against the real runner network. I ran the same download, sha256 check, extract and scan steps by hand, not through Actions.
2. The ciworkflow test is a text check; it cannot prove GitHub treats a job as I expect. Skipped-job-counts-as-success on GitHub is documented, not tested.
3. Required checks are not set (owner action). Until then nothing blocks a merge.
4. The gitleaks checksum comes from the same release channel as the archive: integrity, not authenticity (same limitation as NeuroStrata #750). I recomputed the hash myself from a download over the same channel, so that is not independent either.
5. Scan gate does not interpret findings: PASS means "scanner exited 0 with parseable JSON object/array output". Whether findings block is left to the scanner's exit code (gitleaks exits non-zero on leaks) and to future policy.
6. vendorpin: a tree deleted together with its manifest and PROVENANCE.md is still not detected (nothing independent records what should exist). The carried item as written ("manifest deleted with its tree") is only closed for a manifest deleted while its tree stays. A pinned "required trees" list would close it; that is a design choice for the owner. The exempt fixture path is a Go constant.
7. doclint: Setext headings, raw HTML anchors, undefined reference-style links, links inside indented code blocks and HTML files in docs/plans are not handled; the GitHub slug rule is approximated (checked on the existing docs, not exhaustively).
8. bootstrap-eval overlaps go-checks/rust-checks (see above). The policy/ path for `notrun` is my assumption; no spec names the bundle location.
9. Rust has no tests yet, so rust-checks' "cargo test" runs zero tests.
10. README status table and AGENTS.md section 9 were not edited (no user-facing command was added; `bootgate` is CI tooling). The reviewer may want one line in the README status table.
11. Fixture shell commands in the eval rely on `cp`, `false`, `true`, `sh`, `env`, bash 4 associative arrays; Linux only.
12. Independent review has not been done; this report is not a review.
