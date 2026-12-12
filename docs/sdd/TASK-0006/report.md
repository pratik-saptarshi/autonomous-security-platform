# TASK-0006 implementer report (run 1)

Status: IN PROGRESS (RED part 1 recorded; later sections are appended as each part is done).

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
