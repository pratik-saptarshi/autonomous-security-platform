# TASK-0005 report — fuzz infrastructure (M0 scope per Amendment A5-R1)

Implementer: `subq/subq-savant-1.4`. Branch `feat/task-0005-fuzz-infrastructure`
(stacked on the approved TASK-0004 branch). Process:
`docs/sdd/TEMPLATE-implementer.md`. Scope: brief `docs/sdd/TASK-0005/brief.md`
and Amendment A5-R1 (`docs/plans/2026-12-16-plan-amendment-a5.md` §2), binding
over the card's original M0 completion clause. Fix round 1 answers the
independent review (`REQUEST CHANGES`, 0 Critical / 7 Important / several
Minor) at `fe07473`.

Library skills read (selected by the `autonomous-secure-SDLC` master, pack
recorded here): `skills/aep/lib/test-driven-development/SKILL.md` (RED before
implementation, verify the failure reason) and
`skills/aep/lib/verification-before-completion/SKILL.md` (claims only from
fresh output). ASP `AGENTS.md` and the brief override both.

## Seat record (late correction, not backdated)

Recorded 2026-12-16, after the review, without backdating anything:

- Implementer: `subq/subq-savant-1.4`, session
  `ses_d81e9a5a1ffewySLbN69y01qe9`.
- Independent reviewer: `openai/gpt-6.2-sol`, session
  `ses_d81c68f9affeAdgRu4yVJzpwiX` (supplied by the controller; the reviewer
  implemented nothing).

A5-R1 requires both seat assignments in the brief **before** work starts.
Neither `docs/sdd/TASK-0005/brief.md` nor its committed version named either
seat. That is a process defect; it needs an owner/controller disposition and is
not repaired by this note. The note establishes the assignments for review, not
the required prior record or allowlist enforcement. The brief is not edited.

Controller disposition (2026-12-16, recorded without backdating): the late seat
record is accepted for TASK-0005 as a process defect. Corrective action: future
task briefs name the implementer and reviewer seats before dispatch. The owner
may overrule this disposition.

## Domain-model check

The task introduces no domain term, invariant or context boundary beyond those
the brief names. It serves P4/P5 (fail closed: a missing inventory, a
zero-selected target, an unexpected panic/limit escape/non-contract error, a
timeout or an unpromoted crasher is a failure, never a pass) and touches P9
only indirectly (the fuzz targets are deterministic seed-driven tests in
ordinary `go test`). It is an INTERNAL CAP-0 task (A5-R2/F4): the registered
eval is its fixture anchor. No bounded-context package is touched;
`internal/fuzzbudget`, `internal/fuzztargets` and `internal/fuzzselftest` are
repository test infrastructure, not platform runtime, and no glossary term is
coined.

## Eval and tests (RED)

Eval: `eval/fuzz/budget-run`, runner `scripts/eval/fuzz-budget.sh`. The
registry's runner and asserts text are unchanged from the breakdown card
(`TestEvalIndexAssertsAndRunnersMatchBreakdown` and
`TestEvalIndexPreRegistration` still pass); only status, files and the linked
metadata changed.

A5-R1 M0 scope delivered: an explicit non-empty target inventory including a
self-test/planted-crasher target and at least one working target; golden-seed
presence and coverage; failure on a missing or zero-selected target; a bounded
positive run (pilot 60 s per working target) under an enforced parent
deadline; detection and reporting of planted panic, limit-escape and
non-contract failures; failure on any unexpected failure; and the
crasher-promotion check refusing a crasher that is not verifiably promoted
(SUB-0005.3). No live decoder target is added or claimed, no `cargo-fuzz`
dependency is introduced and no Rust toolchain changes.

Independently stated RED reason (brief D4): before implementation the eval
driver/runner and the fuzz target inventory do not exist, so the eval reports
"no targets" (or is absent) and fails.

### Initial RED runs

- `b7d216b` (eval RED; files: `scripts/eval/fuzz-budget.sh`,
  `eval/fuzz/budget-run/README.md`, this report):

  ```
  $ bash scripts/eval/fuzz-budget.sh
  FAIL: no targets: inventory eval/fuzz/budget-run/targets.tsv is missing
  exit=1
  ```

  Matches the brief's stated reason exactly.

- `8fc4413` (library RED, `internal/fuzzbudget/fuzzbudget_test.go`):

  ```
  $ go test ./internal/fuzzbudget
  # .../internal/fuzzbudget [...]
  internal/fuzzbudget/fuzzbudget_test.go:26:47: undefined: Inventory
  internal/fuzzbudget/fuzzbudget_test.go:28:14: undefined: ParseInventory
  ...
  FAIL ... [build failed]
  ```

- `406feb6` (CLI RED, `cmd/fuzzbudget/main_test.go`):

  ```
  $ go test ./cmd/fuzzbudget
  cmd/fuzzbudget/main_test.go:24:10: undefined: run
  FAIL ... [build failed]
  ```

- `894a0d8` is a test-side correction: four `RunAll(nil)` calls across two
  runner tests passed an empty selection (correctly refused) where "all
  targets" was meant; they now pass `inv.Targets`. The explicit
  empty-selection assertion is retained.

### Fix-round RED run (`0ec9d9e`)

Files: `internal/fuzzbudget/fuzzbudget_test.go`,
`internal/fuzzbudget/exec_test.go`, `cmd/fuzzbudget/main_test.go`.

```
$ go test -count=1 ./internal/fuzzbudget
# .../internal/fuzzbudget [...]
internal/fuzzbudget/exec_test.go:42:9: undefined: ExecBounded
internal/fuzzbudget/exec_test.go:42:21: undefined: ExecOptions
internal/fuzzbudget/exec_test.go:89:7: undefined: newTailBuffer
internal/fuzzbudget/fuzzbudget_test.go:217:14: undefined: TargetDir
...
FAIL ... [build failed]

$ go test -count=1 ./cmd/fuzzbudget
--- FAIL: TestCLIRunRefusesControlsOnlyInventory (0.03s)
    main_test.go:62: controls-only inventory: code 1, stderr "fuzzbudget: FuzzSelfTest: existence probe failed (exit 1): go: go.mod file not found ..."
FAIL
```

The CLI failure is the defect itself: a controls-only inventory was accepted by
the parser and reached a run.

### Round-2 RED run (`71495cd`)

Files: `internal/fuzzbudget/exec_test.go`,
`internal/fuzzbudget/fuzzbudget_test.go`, `cmd/fuzzbudget/main_test.go`,
`internal/ciworkflow/ciworkflow_test.go`.

```
$ go test -count=1 ./internal/fuzzbudget ./cmd/fuzzbudget ./internal/ciworkflow
cmd/fuzzbudget/main_test.go:25:48: too many arguments in call to run
internal/fuzzbudget/exec_test.go:96:9: res.Canceled undefined (type RunResult has no field or method Canceled)
internal/fuzzbudget/exec_test.go:116:3: unknown field Ctx in struct literal of type ExecOptions
internal/fuzzbudget/fuzzbudget_test.go:304:39: too many arguments in call to CampaignEvidence
...
--- FAIL: TestRealWorkflowShape (0.00s)
    ciworkflow_test.go:636: ci.yml: job bootstrap-eval: lacks "actions/upload-artifact@..."
          job bootstrap-eval: lacks "name: fuzz-crashers"
          job bootstrap-eval: lacks "path: ${{ runner.temp }}/asp-fuzz-crashers"
          job bootstrap-eval: lacks "if-no-files-found: ignore"
```

The failures are the round-2 gaps: no cancellation/descendant handling, no
completion check, no artifact export.

### Round-3 RED run (`2ba5da2`)

Files: `internal/fuzzbudget/exec_test.go`,
`internal/fuzzbudget/exec_unix_test.go` (new),
`internal/ciworkflow/ciworkflow_test.go`.

```
$ go test -count=1 ./internal/fuzzbudget ./internal/ciworkflow
--- FAIL: TestExecBoundedCancellationPrecedence (0.01s)
    --- FAIL: TestExecBoundedCancellationPrecedence/deadline (0.00s)
        exec_test.go:133: precedence lost: {ExitCode:-1 Output: TimedOut:false Canceled:true}
--- FAIL: TestExecBoundedCancellationKillsDescendantAfterLeaderExit (0.35s)
    exec_unix_test.go:84: want a deadline with no cancellation: {ExitCode:-1 Output:PASS
FAIL
--- FAIL: TestRealWorkflowShape (0.00s)
    ciworkflow_test.go:666: ci.yml: job bootstrap-eval: lacks "bootstrap-verdict"
          job bootstrap-eval: lacks "scripts/eval/apply-verdict.sh"
          job bootstrap-eval: the bootstrap verdict is not recorded
--- FAIL: TestApplyVerdictScript (0.07s)
    ciworkflow_test.go:992: exit 127, want 0 (output "bash: ../../scripts/eval/apply-verdict.sh: No such file or directory")
```

The precedence case failed exactly as the review described (a fired deadline
was published as cancellation), and the upload handoff and verdict helper did
not exist.

### Round-4 RED run (`e305384`)

Files: `internal/fuzzbudget/exec_test.go`,
`internal/fuzzbudget/exec_unix_test.go`,
`internal/evalcorpus/runnertie_test.go`,
`internal/ciworkflow/ciworkflow_test.go`.

```
$ go test -count=1 ./internal/fuzzbudget ./internal/evalcorpus ./internal/ciworkflow
internal/fuzzbudget/exec_test.go:183:27: undefined: publicationState
...
--- FAIL: TestRunsScriptDoesNotCountMentions (0.00s)
    runnertie_test.go:50: runsScript("      - run: |\n          if scripts/eval/bootstrap.sh; then\n            echo 0\n          fi\n") = true, want false
--- FAIL: TestRunnerTieFollowsOneEvalHelperHop (0.01s)
    runnertie_test.go:64: helper chain not followed: [runner ties: ci.yml: does not invoke scripts/eval/bootstrap.sh ...]
--- FAIL: TestRealWorkflowShape (0.00s)
    ciworkflow_test.go:674: ci.yml: job bootstrap-eval: lacks "scripts/eval/record-verdict.sh"
          job bootstrap-eval: lacks the exact invocation "scripts/eval/record-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\""
--- FAIL: TestApplyVerdictScript (0.06s)
    --- FAIL: TestApplyVerdictScript/NUL_byte_after_the_digit (0.01s)
        ciworkflow_test.go:1003: exit 0, want 1 (output "")
```

The NUL case is the review's malformed-verdict control reproduced (exit 0
before the fix).

### Round-5 RED run (`ebee3f8`)

Files: `internal/fuzzbudget/exec_test.go`,
`internal/evalcorpus/runnertie_test.go`,
`internal/ciworkflow/ciworkflow_test.go`.

```
$ go test -count=1 ./internal/fuzzbudget ./internal/evalcorpus ./internal/ciworkflow
internal/fuzzbudget/exec_test.go:175:9: undefined: monotonicNow
internal/fuzzbudget/exec_test.go:176:2: undefined: monotonicNow
internal/fuzzbudget/exec_test.go:183:21: undefined: monotonicNow
FAIL	.../internal/fuzzbudget [build failed]
--- FAIL: TestRunnerTieFollowsOneEvalHelperHop (0.02s)
    runnertie_test.go:82: helper body "# bash scripts/eval/bootstrap.sh\n" was accepted as an invocation
--- FAIL: TestCheckerCatchesMutants (0.23s)
    --- FAIL: TestCheckerCatchesMutants/bootstrap-eval:_apply_command_only_printed (0.00s)
        ciworkflow_test.go:898: no problem containing "lacks the exact invocation"; got []
    --- FAIL: TestCheckerCatchesMutants/bootstrap-eval:_apply_command_only_commented (0.00s)
        ciworkflow_test.go:898: no problem containing "lacks the exact invocation"; got []
```

The helper-body comment case is the review's second-hop false tie, and the two
shape mutants are the printed/commented apply commands it said the substring
check would accept.

## GREEN

### The eval (final run at `c153969`, full budget)

```
$ bash scripts/eval/fuzz-budget.sh
PASS: FuzzManifestParse: campaign ran 60s, 2146532 execs, no panic, limit escape or non-contract error
PASS: FuzzEvalIndexParse: campaign ran 60s, 155557 execs, no panic, limit escape or non-contract error
PASS: FuzzSelfTest: campaign ran 1s, 16953 execs, no panic, limit escape or non-contract error
PASS: planted panic detected and reported
PASS: planted limit detected and reported
PASS: planted noncontract detected and reported
fuzzbudget: 3 target(s) green; crasher promotion clean
fuzzbudget: crasher promotion clean
PASS: crasher-promotion check refused an unpromoted crasher
standalone eval exit=0
```

The PASS lines now carry the measured exec count, not the configured seconds.
The 60 s working budget is the A5-R1 pilot value, declared in
`eval/fuzz/budget-run/targets.tsv` and revisited at R0 exit; the self-test uses
a 1 s control budget because it exists to exercise detection, not coverage.
Exec counts vary between runs (random campaign); the earlier run at `f73bf24`
reported 2059377/1028980/16744.

### Root module and static checks (final tree)

```
$ go vet ./...
VET OK
$ go test -count=1 ./...
ok  .../cmd/fuzzbudget        0.116s
ok  .../internal/ciworkflow   0.354s
ok  .../internal/doclint      0.255s
ok  .../internal/evalcorpus   2.361s
ok  .../internal/fuzzbudget   0.802s
ok  .../internal/fuzzselftest 0.092s
ok  .../internal/fuzztargets  0.096s
ok  .../internal/goldentest   0.252s
ok  .../internal/projectsync  1.089s
ok  .../internal/skillindex   7.310s
ok  .../internal/vendorpin    1.265s
$ go run ./cmd/doclint
doclint: ok
$ go run ./cmd/evalpromote audit eb146c1 HEAD
evalpromote: ok
$ shellcheck -S warning scripts/eval/fuzz-budget.sh scripts/eval/bootstrap.sh
SHELLCHECK OK
```

`gofmt -l` over the changed Go files is empty.

### Full repository eval

```
$ bash scripts/eval/bootstrap.sh
== result: 76 passed, 0 failed ==
```

On the final tree (`c153969`), including both Rust workspace tests, the Go
workspace checks and the registered fuzz eval in a clean clone. Honest note:
the first fix-round bootstrap was `75 passed, 1 failed` because the two
test-side corrections (tail marker, symlink wording) were not yet committed;
the clean clone caught it. After `c153969` it is 76/0. Bootstrap now takes
about two minutes longer because the fuzz eval runs inside it.

### Round-2 verification (final tree `930620b`)

```
$ go test -count=1 -race ./internal/fuzzbudget ./cmd/fuzzbudget
ok  .../internal/fuzzbudget  4.842s
ok  .../cmd/fuzzbudget       1.133s

$ bash scripts/eval/fuzz-budget.sh
PASS: FuzzManifestParse: campaign measured 1m1s, 831150 execs, no panic, limit escape or non-contract error
PASS: FuzzEvalIndexParse: campaign measured 1m2s, 204991 execs, no panic, limit escape or non-contract error
PASS: FuzzSelfTest: campaign measured 1s, 17480 execs, no panic, limit escape or non-contract error
PASS: planted panic detected and reported
PASS: planted limit detected and reported
PASS: planted noncontract detected and reported
fuzzbudget: 3 target(s) green; crasher promotion clean
fuzzbudget: crasher promotion clean
fuzzbudget: crasher promotion clean
PASS: crasher-promotion check refused an unpromoted crasher
standalone eval exit=0

$ bash scripts/eval/bootstrap.sh
== result: 76 passed, 0 failed ==
```

The PASS lines now carry the measured elapsed interval and exec count. The
elapsed time can exceed the budget by a second or two (observed 1m1s/1m2s);
the completion check accepts the budget within a one-second tolerance.

### Round-3 verification (final tree `3717456`)

```
$ go vet ./... && go test -count=1 ./...
VET OK
ok  .../cmd/fuzzbudget        0.140s
ok  .../internal/ciworkflow   0.437s
ok  .../internal/evalcorpus   2.422s
ok  .../internal/fuzzbudget   1.929s
ok  .../internal/fuzzselftest 0.099s
ok  .../internal/fuzztargets  0.103s
(all packages ok)

$ go test -count=1 -race ./internal/fuzzbudget ./cmd/fuzzbudget
ok  .../internal/fuzzbudget  4.054s
ok  .../cmd/fuzzbudget       1.200s

$ go run ./cmd/doclint
doclint: ok
$ go run ./cmd/evalpromote audit eb146c1 HEAD
evalpromote: ok
$ shellcheck -S warning scripts/eval/*.sh
(clean)

$ bash scripts/eval/fuzz-budget.sh -target FuzzSelfTest
PASS: FuzzSelfTest: campaign measured 1s, 18646 execs, no panic, limit escape or non-contract error
PASS: planted panic detected and reported
PASS: planted limit detected and reported
PASS: planted noncontract detected and reported
fuzzbudget: 1 target(s) green; crasher promotion clean
PASS: crasher-promotion check refused an unpromoted crasher
exit=0

$ bash scripts/eval/bootstrap.sh
== result: 76 passed, 0 failed ==
```

The full-inventory 60 s campaigns were last run green at `930620b`
(1m1s/831150 execs and 1m2s/204991 execs); this round's standalone run uses the
one-second self-test selector plus the full bootstrap, which runs the full
registered eval.

### Round-4 verification (final tree `3b8f11b` plus the bootstrap-check fix)

```
$ go vet ./... && go test -count=1 ./...
VET OK
ok  .../cmd/fuzzbudget        0.114s
ok  .../internal/ciworkflow   0.601s
ok  .../internal/evalcorpus   2.401s
ok  .../internal/fuzzbudget   2.794s
(all packages ok)

$ go test -count=1 -race ./internal/fuzzbudget ./cmd/fuzzbudget
ok  .../internal/fuzzbudget  6.982s
ok  .../cmd/fuzzbudget       1.128s

$ go run ./cmd/doclint
doclint: ok
$ go run ./cmd/evalpromote audit eb146c1 HEAD
evalpromote: ok
$ shellcheck -S warning scripts/eval/*.sh
(clean)
$ go test -count=1 ./internal/ciworkflow
ok  .../internal/ciworkflow  0.688s

$ bash scripts/eval/fuzz-budget.sh -target FuzzSelfTest
PASS: FuzzSelfTest: campaign measured 1s, 18825 execs, no panic, limit escape or non-contract error
PASS: planted panic detected and reported
PASS: planted limit detected and reported
PASS: planted noncontract detected and reported
fuzzbudget: 1 target(s) green; crasher promotion clean
PASS: crasher-promotion check refused an unpromoted crasher
standalone selftest exit=0

$ bash scripts/eval/bootstrap.sh
== result: 76 passed, 0 failed ==
```

The first bootstrap of this round was `75 passed, 1 failed`: the TASK-0001
driver still grepped ci.yml for a direct `scripts/eval/bootstrap.sh`. The check
now follows the one-hop verdict helper; the final run is 76/0.

### Round-5 verification (final tree `b6a9683`)

```
$ go vet ./... && go test -count=1 ./...
VET OK
ok  .../cmd/fuzzbudget        0.142s
ok  .../internal/ciworkflow   0.598s
ok  .../internal/evalcorpus   2.437s
ok  .../internal/fuzzbudget   2.816s
(all packages ok)

$ go test -count=1 -race ./internal/fuzzbudget ./cmd/fuzzbudget
ok  .../internal/fuzzbudget  8.031s
ok  .../cmd/fuzzbudget       1.203s

$ go run ./cmd/doclint
doclint: ok
$ go run ./cmd/evalpromote audit eb146c1 HEAD
evalpromote: ok
$ shellcheck -S warning scripts/eval/*.sh
(clean)
$ go test -count=1 ./internal/ciworkflow
ok  .../internal/ciworkflow  0.863s

$ bash scripts/eval/fuzz-budget.sh -target FuzzSelfTest
PASS: FuzzSelfTest: campaign measured 1s, 18224 execs, no panic, limit escape or non-contract error
PASS: planted panic detected and reported
PASS: planted limit detected and reported
PASS: planted noncontract detected and reported
fuzzbudget: 1 target(s) green; crasher promotion clean
PASS: crasher-promotion check refused an unpromoted crasher
standalone selftest exit=0

$ bash scripts/eval/bootstrap.sh
== result: 76 passed, 0 failed ==
```

## Registry disposition (eval/index.json)

`eval/fuzz/budget-run` is `passing` with its files listed (all 17 TASK-0005
paths, including `cmd/fuzzbudget/main_test.go` and both package declarations
`internal/fuzztargets/doc.go` / `internal/fuzzselftest/doc.go`). Promotion rule
(SUB-0008.3): the change is in the PR that implements the eval, and the diff
touches both `eval/index.json` and the eval's own files.

Witnessed RED before the promotion was completed:

```
$ go test -count=1 ./internal/evalcorpus -run TestEvalIndex
--- FAIL: TestEvalIndex (0.05s)
    evalindex_test.go:101: passing runners not tied to CI: [eval/fuzz/budget-run: scripts/eval/bootstrap.sh does not invoke scripts/eval/fuzz-budget.sh]
--- FAIL: TestEvalIndexSeedStatuses (0.00s)
    evalindex_test.go:428: eval/fuzz/budget-run: status "passing", want "planned"
FAIL
```

After bootstrap wiring and the status pin: `go test ./internal/evalcorpus` ok
and `evalpromote: ok`. The 60-second pilot is traceable through the linked
`eval/fuzz/budget-run/targets.tsv` and README; the registered asserts text is
unchanged.

## Commit list (pre-restack range `aaf62da..HEAD`, then this report update)

- `b7d216b` `test(fuzz): add the budget-run eval driver` (RED)
- `8fc4413` `test(fuzzbudget): pin the budget runner contract` (RED)
- `894a0d8` `test(fuzzbudget): pass the selected targets explicitly` (test correction)
- `98f3fe9` `feat(fuzzbudget): run bounded native-Go fuzz targets` (GREEN)
- `406feb6` `test(fuzzbudget): pin the CLI usage and fail-closed exits` (RED)
- `4eef301` `feat(fuzzbudget): add the budget runner CLI` (GREEN)
- `20f5b13` `feat(fuzz): add the M0 target inventory and native Go fuzz targets` (GREEN)
- `abf20ff` `feat(eval): promote the fuzz budget-run eval`
- `0e31da0` `test(fuzz): probe the crasher-promotion refusal end to end`
- `fe07473` `docs(sdd): record the TASK-0005 fuzz infrastructure report` (reviewed head)
- `0ec9d9e` `test(fuzzbudget): pin the review fix-round contract` (fix-round RED)
- `c973cd4` `feat(fuzzbudget): enforce deadlines, campaign evidence and verified promotion` (fix-round GREEN)
- `40529a1` `test(fuzz): isolate the campaign and assert the exact promotion rejection`
- `f73bf24` `docs(eval): reflect the promoted fuzz eval and its full file set`
- `c153969` `test(fuzzbudget): align tail and symlink expectations with the bounded executor` (test correction caught by bootstrap)
- `71495cd` `test(fuzzbudget): pin group reaping, cancellation and completion evidence` (round-2 RED)
- `c4d286f` `test(fuzzbudget): fix the round-2 fake signatures and matrix upload anchor` (test correction)
- `4ec87c5` `feat(fuzzbudget): reconcile process groups and require campaign completion` (round-2 GREEN)
- `782676f` `ci: upload retained fuzz crashers from the bootstrap eval`
- `930620b` `test(fuzz): whitelist -target and run the campaign from one isolated source`
- `2ba5da2` `test(fuzzbudget): pin owned-group teardown and the CI verdict handoff` (round-3 RED)
- `9cf9c5d` `test(fuzzbudget): let the deadline fire before the I/O drain bound` (test correction)
- `a51b13e` `feat(fuzzbudget): own the process group until teardown` (round-3 GREEN)
- `aadb512` `test(fuzzbudget): gofmt the round-3 test file`
- `1c69efc` `test(eval): add the fail-closed bootstrap verdict helper`
- `bfcb70a` `ci: export fuzz crashers before applying the bootstrap verdict`
- `ae731f3` `test(evalcorpus): recognize a conditional eval invocation` (RED)
- `3717456` `feat(evalcorpus): recognize a conditional eval invocation` (GREEN)
- `e305384` `test(fuzzbudget): pin survivor teardown, one publication snapshot and byte verdicts` (round-4 RED)
- `21e4f8a` `test(fuzzbudget): align round-4 expectations after RED` (test correction)
- `2a1114f` `feat(fuzzbudget): reconcile group survivors and classify one snapshot` (round-4 GREEN)
- `51ea57e` `feat(evalcorpus): follow one eval helper hop for the CI tie`
- `3b8f11b` `test(eval): record the bootstrap verdict byte-preservingly`
- `8ce99c0` `test(bootstrap): check the bootstrap eval through its verdict helper`
- `ebee3f8` `test(fuzzbudget): pin monotonic deadline adjudication and exact command pins` (round-5 RED)
- `51cb797` `test(ciworkflow): pin exact bootstrap-eval step commands and their order`
- `17f600a` `feat(fuzzbudget): adjudicate the local deadline from its monotonic instant` (round-5 GREEN)
- `beb71b1` `feat(evalcorpus): require an exact command at both helper hops`
- `ab762e0` `refactor(eval): decode the validated verdict record without a second read`
- `b6a9683` `test(bootstrap): match the verdict chain exactly, not by mention`
- this report update (`docs(sdd): record the TASK-0005 round-5 review fixes`)

## Fix round 1 dispositions (review at `fe07473`)

| Finding | Disposition |
|---|---|
| I1: the budget is not an enforced command deadline | **FIXED.** `ExecBounded` (`internal/fuzzbudget/exec.go`) runs the whole child under a hard parent deadline `FuzzDeadline(budget) = budget + 60 s startup + 15 s teardown`; on expiry it SIGINTs the process group, then SIGKILLs it after a 10 s grace, with `WaitDelay` bounding the output drain. `ClassifyRun` reports a timeout as a failure before anything else, even on exit 0. Output is drained into a 256 KiB tail, never buffered whole. Tests: `TestExecBoundedKillsStuckCommand` (the child ignores SIGINT, so escalation is exercised), `TestExecBoundedBoundsOutput`, `TestExecBoundedRefusesInvalidDeadline`, `TestTailBuffer`, `TestFuzzDeadline`, and the timeout cases of `TestClassifyRun`. |
| I2: a positive budget can be reported with no active campaign | **FIXED.** `CampaignEvidence` requires at least one `fuzz: elapsed ... execs: N` line with N > 0 and refuses skip, cancellation, hung-worker and backup-timeout markers; empty output (including `F.Skip` before `F.Fuzz`) is refused. `ParseInventory` now requires at least one working row, so a controls-only inventory fails. PASS lines report the measured exec count (round 1 still printed the configured seconds; round 2 reports the measured elapsed time and exec count). Tests: `TestCampaignEvidence`, `TestParseInventoryRejects` (`controls only`), `TestCLIRunRefusesControlsOnlyInventory`, and the no-work/skip cases of `TestRunnerRefusesUndetectedOrUnexpected`. |
| I3: the shell promotion probe accepts any nonzero | **FIXED.** The driver builds one binary, reuses it, and requires the probe to exit exactly 1 with the `no manifest entry` diagnostic (usage/build errors are rejected). Witness of the old defect: `check-crashers -root /nonexistent` exits 1 for an infrastructure error, which the old `if ...; then fail; fi` would have accepted as a rejection. |
| I4: promotion trusts a declared digest | **FIXED.** `CheckCrashers` now requires the matching manifest entry's fixture path to exist (via `lstatUnder`) and streams its sha256: a missing or mismatched fixture is a problem. A symlinked root or a symlinked `testdata`/`fuzz` path is refused instead of silently skipped, and crasher/fixture hashes are streamed, never read whole. Tests: `TestCheckCrashers` (success fixture now creates the file; missing and mismatched fixtures covered), `TestCheckCrashersRefusesSymlinkedCorpus`. |
| I5: the standalone eval can dirty the worktree; CI discards the repro | **FIXED.** The driver runs the campaign on a disposable clone and keeps a bounded retention path (`<tree>/retained`, 16 files × 1 MiB) only when a crasher was actually retained; the temp tree is kept and printed in that case. The promotion check runs against both the campaign output and the gate source, read-only. End-to-end proof in a throwaway mutated clone (never this branch): a panicking target produced a crasher in the isolated clone, it was retained under the private tree's `retained/`, and the invoking clone's `git status` stayed clean. Round 2 corrects the retention design: on CI it defaults to `$RUNNER_TEMP/asp-fuzz-crashers`, which the bootstrap job uploads as an artifact, and the disposable clone is no longer preserved merely because a crasher was kept. ADR-0002 conditions kept: temp dir, local clone, offline read-only Go env, no secrets. |
| I6: validation and execution can use different inputs; containment | **FIXED.** The unsupported `-inventory` override is removed: one inventory is validated, seeded and run. `LoadInventoryFile` validates `validRepoRel`, refuses a symlinked root, and reads at most 1 MiB + 1 through a limit reader. Package operands resolve through `lstatUnder` to one real in-root directory (no `...`, no symlink, no escape), and every command runs with that directory as its working directory and `.` as the operand, so no path operand can escape. Tests: `TestLoadInventoryFailsClosed`, `TestLoadInventoryRefusesSymlinkedRoot`, `TestLoadInventoryBoundsRead`, `TestTargetDirIsContained`, `TestFuzzArgs`. |
| I7: the A5-R1 pre-work seat record is absent | **RECORDED, not repaired.** Dated late disposition in the seat record above, not backdated; the process defect needs an owner/controller disposition. |

Minor dispositions:

- Registry/README/AGENTS counts and scaffolding: fixed (17 files listed; 11
  passing / 106 planned; fuzz tooling named in AGENTS.md and README.md; the 60 s
  value stays traceable through the linked TSV/README while the registered
  asserts text is literal).
- Offline/pinned standalone environment, trusted execution assumptions,
  bounded child output and a bounded inventory read: fixed as described above.
- Report corrections: the `894a0d8` entry now says four calls, the mutation
  results below are labelled implementer observations, and the failure classes
  are described precisely.

## Fix round 2 dispositions (review at `88d9d12`)

| Finding | Disposition |
|---|---|
| I1: process-group cleanup after the leader exits; no CLI cancellation | **FIXED.** `ExecBounded` carries a context, reports cancellation separately from a deadline, and reconciles the child's process group after `Wait` (`reapGroup`), so a descendant that outlives the leader and ignores SIGINT is killed. The CLI installs SIGINT/SIGTERM cancellation and treats interruption as a failure. Tests: `TestExecBoundedReapsDescendantAfterLeaderExit` (leader spawns a SIGINT-ignoring heartbeat descendant then exits; the heartbeat stops), `TestExecBoundedCancellationKillsGroup`, the canceled cases of `TestClassifyRun`, and `TestCLICanceledContextIsFailure`. |
| I2: interrupted campaign with progress can pass | **FIXED.** `CampaignEvidence` returns the measured elapsed interval and exec count, refuses a run whose last elapsed is more than one second short of the budget (an interrupt exits 0 with statistics), and treats `interrupted` as a refusal marker; cancellation is propagated from the executor, not inferred from console text. PASS lines report measured values. Tests: quiet-interrupt-after-progress rejected, one-second tolerance accepted, normal completion accepted, and the runner-level `TestRunnerRejectsInterruptedCampaignWithProgress`. |
| I5: shell isolation, retention, export | **FIXED.** Only the documented `-target` selector is accepted at the shell boundary (no repeated/overriding `-root`/`-retain` or arbitrary flags); the runner is built from the same disposable clone the campaign runs in; the campaign output and the gate source are both checked on both paths; retained reproducers default to `$RUNNER_TEMP/asp-fuzz-crashers` on CI; the clone is no longer preserved merely because a crasher was kept **for the default CI destination** (the local fallback still keeps all of `$TMP`). **Correction (round 3):** the round-2 upload step was still skipped on failure by GitHub's default `success()` condition, so the reproducer was still lost on the failure that creates it. Round 3 records the verdict in an intermediate step, uploads, then applies the verdict in a mandatory final step. |
| I7: explicit disposition | **RECORDED.** The controller disposition is in the seat record above, dated 2026-12-16 and not backdated; A5-R1's prior record cannot be satisfied retroactively. |
| Minor: exact Go pin | **FIXED.** The standalone driver asserts `go version` is exactly go1.27.5 under `GOTOOLCHAIN=local`. |
| Minor: dropped direct ClassifyRun cases | **FIXED.** The working fatal-runtime and runner-error `-1` cases are restored. |
| Minor: report overstatements | **CORRECTED in this revision**: measured duration, CI retention/artifact, both-path gate checks, and clone-only source provenance are stated; the `-retain` path is no longer described as only the private tree. |

## Fix round 3 dispositions (review at `e971767`)

| Finding | Disposition |
|---|---|
| I1: process-group ownership after `Wait` | **FIXED.** The executor starts a sentinel that leads the child's group and stays unreaped until teardown, so the group id cannot be reused while it can still be signalled; the watchdog is ours and a group kill happens only while that ownership is held. Tests: `TestExecBoundedCancellationKillsDescendantAfterLeaderExit` (Unix only) and `TestExecBoundedCancellationPrecedence`. **Round-4 correction:** the claim that normal completion signals no group was true then but left same-group survivors alive; round 4 reconciles the group on every path. The pre-canceled/pre-expired regression does not establish a successful child exit (the child may be killed first); round 4 adds a single-snapshot count test around a genuinely successful wait. |
| I2: cancellation/deadline precedence | **FIXED.** `ctx.Err()` is checked at publication after the wait: a done context forces `Canceled`/`TimedOut` and a non-success code even when the child exited 0. **Round-4 correction:** it read `ctx.Err()` twice, so an expiry between the reads could still publish a clean result; round 4 takes exactly one snapshot. |
| I5: failed-run export | **FIXED.** bootstrap-eval records the eval verdict (that step always succeeds), uploads the bounded artifact (pinned action, `if-no-files-found: ignore`), then applies the verdict in a mandatory final step (`scripts/eval/apply-verdict.sh`, tested for success, propagated failure, missing, empty, non-numeric and out-of-range). The shape test pins the ordered handoff, and mutants cover removed upload, reordered upload, removed verdict record, removed final step, changed no-files policy and a swallowed verdict. **Round-4 correction:** those text pins did not verify the failure status itself was recorded (`$?`); the recording now lives in `scripts/eval/record-verdict.sh`, whose failed-bootstrap path and a `status=0` mutation are tested functionally, and the inline shell was removed from the workflow. |
| I7 | **CLOSED** by the round-2 controller disposition; no action. |
| Minor: report claims | **CORRECTED** above: the failed-run upload claim, the local fallback, the seat disposition, measured elapsed/execs and provenance. |
| Minor: Unix descendant test | Moved to `exec_unix_test.go` with `//go:build unix`; the heartbeat helper has a 30-second self-terminating backstop and the heartbeat-size reads no longer dereference a nil `FileInfo`. |

Shared change: `internal/evalcorpus/runnertie.go` now recognizes `if <script>;`
as an eval invocation. It is strictly required by the verdict handoff and was
made test-first (`ae731f3` RED, `3717456` GREEN). **Round-4 correction:** that
matcher was too broad and has been reverted; the tie now follows one exact
helper hop instead (below).

## Fix round 4 dispositions (review at `eee5bc6`)

| Finding | Disposition |
|---|---|
| I1: same-group survivors on early return | **FIXED.** Teardown kills the owned group on every path (early success, early failure, deadline, cancellation) while the sentinel is unreaped, then reaps the sentinel. Tests: early success, early failure (exit 3) and the pipe-holding timeout each prove the descendant's heartbeat stops. |
| I2: publication precedence | **FIXED.** `publicationState` takes exactly one snapshot; a fired deadline (established with `timer.Stop`) wins over a parent cancellation, and a parent deadline is a timeout. Tests count `Err` reads (exactly one) around a successful wait and pin deadline-over-cancel. The existing pre-canceled/pre-expired tests remain. **Round-5 correction:** `timer.Stop()` does not establish that the interval elapsed on the pinned Go's synchronous timer channel; adjudication now uses the monotonic expiration instant, with a regression for a successful wait whose deadline is due but unconsumed. |
| I5.1: malformed verdict bytes | **FIXED.** `apply-verdict.sh` validates the writer's exact record with `od` (one to three ASCII digits and one newline) before any lossy conversion; a NUL byte and a second record are refused. |
| I5.2: status recording not pinned | **FIXED.** Recording moved to `scripts/eval/record-verdict.sh`; `TestVerdictHandoffPreservesFailure` runs the real record/apply helpers around a synthetic failing bootstrap (7 → apply 7) and a success (0 → 0), and shows that a `status=0` mutation is observable. **Round-5 correction:** the workflow handoff now pins the exact `run:` lines rather than substrings, so a step that prints or comments a command is refused. |
| I5.3: matcher breadth and inline logic | **FIXED.** The inline conditional is gone from ci.yml; `runsScript` is back to its conservative prefixes; `CheckRunnerTies` follows one exact helper hop (an invocation regex, with the helper's content read from the repository). Tests cover the hop and reject comment/argument mentions. **Round-5 correction:** the outer hop was exact but the helper body still used the legacy matcher; both hops are exact now, and the workflow handoff pins exact `run:` lines. |
| I7 | Closed; no action. |
| Report accuracy | **CORRECTED:** the stale pid-reuse-window line is removed, and the round-3 claims about a successful-exit regression, shape pins and normal-completion teardown are annotated with the round-4 corrections. |

## Fix round 5 dispositions (review at `ca63bc5`)

| Finding | Disposition |
|---|---|
| I2: timer adjudication | **FIXED.** The deadline is decided from a monotonic expiration instant at publication (`monotonicNow`); `timer.Stop` is cleanup only. `TestExecBoundedDeadlineDueButUnconsumed` runs a successful wait with the clock past the deadline and the timer receive unconsumed, and requires a timeout. The one-read and precedence tests remain. |
| I5: workflow shape pins | **FIXED.** `checkBootstrapHandoff` anchors the exact `run:` lines for record and apply and the exact upload step line, in order; printed and commented apply mutants are refused. |
| I5: helper-hop exactness | **FIXED.** Both hops use `evalInvoked` over exact command lines; helper-body comment and argument cases are tested. The bootstrap wiring check uses whole-line `grep -Fxq` on the exact record line and the exact `$?` capture. |
| I5: verdict decode | **FIXED.** The value is decoded from the validated `od` bytes rather than re-read, with two-digit and 255 cases added; the NUL and two-record negatives are retained. |
| I7 | Closed; no action. |
| Report accuracy | **CORRECTED:** the round-4 timer, shape-pin and helper-hop claims are annotated above, and this section records the round-5 evidence. |

## Mutation and negative proofs

These are implementer observations (hand-applied mutants on the committed
implementation, restored with `git checkout`), not fresh independent evidence.

| Mutation | Killed by | Result |
|---|---|---|
| M1: rename the panic marker in its single source | shared `MarkerForMode` in the runner and the fixture | **survived, equivalent mutant**: both sides rename together, so detection is unchanged. Not counted as a kill. |
| M1b: runner expects `WRONG-MARKER` | eval: `planted panic: unexpected failure: wanted the planted marker WRONG-MARKER`, exit 1 | killed |
| M2: a planted run that passes treated as detected | `TestRunnerRefusesUndetectedOrUnexpected` | killed |
| M3: every crasher assumed promoted | `TestCheckCrashers` | killed |
| M4: self-test row removed from the inventory | eval: `inventory: 0 self-test targets, want exactly 1`, exit 1 | killed |
| M5: `Selected` weakened to a substring match | `TestSelected` | killed |

Negative controls also run: `-target FuzzNope` → `no target "FuzzNope" in the
inventory (0 selected)`, exit 1; an empty inventory → `inventory: no targets`,
exit 1; a missing golden seed is refused before any run
(`TestCLIRunFailsClosed`); a crasher with no entry, a missing fixture and a
mismatched fixture are each refused.

## Not verified / limitations

- No live decoder fuzz target exists (A5-R1 moves SUB-0005.1 to each decoder's
  introduction) and no Rust parser target exists (SUB-0005.2 deferred, no
  `cargo-fuzz`, no nightly). None is claimed.
- The 60 s budget is a pilot, not a measured coverage target; no fuzz coverage
  metric is produced or claimed.
- The failure classes are not equally real. The self-test **simulates** them:
  the planted panic is a real panic with a marker, the planted limit escape is
  a real panic carrying a limit marker (no decoder limit exists), and the
  non-contract case is an explicitly marked `t.Fatalf`. Working targets are
  checked for panics, fatal-runtime text and non-zero exits; there is no real
  decoder error contract at M0 to distinguish "contract" from "non-contract".
- The eval has only run locally on macOS/arm64; it has not run on GitHub's
  runners, and cross-runner behaviour of Go fuzzing is not established.
- The retention path was proven with a deliberately mutated throwaway clone,
  not with a real fuzz-discovered platform crasher.
- Process-group cleanup is Unix-only; the non-Unix fallback signals only the
  direct child and is untested there.
- The CLI signal handler is thin: its canceled-context path is unit-tested, but
  a real terminal SIGINT during a long campaign was not exercised.
- The CI artifact upload is pinned by the `ciworkflow` text test but has never
  run on GitHub for this eval; its runtime behaviour is unverified.
- Campaign completion is judged from Go's console statistics with a
  one-second tolerance; a future output-format change fails closed as "no
  campaign evidence" rather than being silently accepted.
- The reads still lstat then open (a narrow TOCTOU remains); containment comes
  from per-component checks and executing with `.` in the verified directory,
  not from an open file descriptor held across exec.
- Uncommitted edits are not part of the isolated campaign (it clones the
  committed source); the unit tests cover the working tree.
- The added bootstrap time was not measured on CI.
- Rust `fmt`/`clippy` were not run separately (no Rust file changed);
  `bootstrap.sh` ran the Rust build and tests in the clone.
- The CI failure-path export is tested locally through the real record/apply
  helpers (a synthetic exit 7 is recorded, then applied as 7) and structurally
  pinned, but the workflow has never run on GitHub; a real failed run
  exporting the artifact and staying red is unverified.
- The byte-preserving verdict validation depends on POSIX `od`; it is tested
  for NUL and two-record inputs but not for every malformed byte sequence.
- The single-snapshot test counts `Err` reads on a context double around a
  successful wait; it does not reproduce a real timer race. The deadline
  regression replaces the clock function; it does not reproduce a real
  synchronous-timer race either.
- The helper-hop runner tie is a text-level check with repository reads; it
  does not prove the helper executes or that its own run is reached.
- Process-group ownership depends on the `sleep` sentinel being startable; if
  it is missing on a Unix host every command fails closed. The non-Unix
  fallback has no group and is untested.
- A descendant that leaves the group (`setsid`) escapes any group kill.
- Publication precedence is intentional: a command that finishes exactly as the
  deadline fires is reported as a timeout.
- The Unix descendant test is excluded on non-Unix platforms by build tag and
  has not run there.

## Stage 0 restack onto develop (D1, 2026-12-16)

Seat record before review dispatch: restack implementer/controller is
`opencode/deepseek-v4.1-flash` (this build-lane session); the independent
reviewer seat is `codex/gpt-6.2-sol` (review dispatched after this record; the
reviewer implemented nothing here). The earlier TASK-0005 implementation and
review seats remain as recorded above.

The owner authorized D1: restack `feat/task-0005-fuzz-infrastructure` onto
`origin/develop` without content-merging the pre-squash TASK-0004 lineage,
prove the residual is exactly TASK-0005, and push with lease after independent
review. Executed on the branch after PR #23 merged to `origin/develop`:

- Pre-restack: base `eb146c1` (tree `0d0d4e3`), head `304a04a` (tree `61ebb2b`),
  47 TASK-0005 commits.
- Rebased with `git rebase --onto origin/develop eb146c1 feat/task-0005-fuzz-infrastructure`
  onto base `f62e79e` (tree `7ba50eb`), producing head `7bcda7b` (tree
  `1d3a843`), still 47 commits, no conflicts.
- Residual proof: `git diff --name-only eb146c1..304a04a` and
  `git diff --name-only origin/develop..7bcda7b` are the same 33 paths (all
  TASK-0005-owned); `git diff --stat origin/develop..7bcda7b -- rust/` is empty.
  `git diff --stat 304a04a 7bcda7b` equals `git diff --stat eb146c1 origin/develop`
  (6 files, +393/-11), which is only PR #23's plan/policy/budget/panel-note docs
  already on develop; the TASK-0005 residual itself is unchanged.
- SHA mapping (pre-restack -> restacked; the report's historical runs above
  retain their original pre-restack SHAs), all 47 commits in order:
  `aaf62da->7782a7c`, `b7d216b->2bdf688`, `8fc4413->da0b1a7`,
  `894a0d8->bb8c141`, `98f3fe9->880c441`, `406feb6->e8543c3`,
  `4eef301->ed38a1c`, `20f5b13->f49b727`, `abf20ff->b8c0645`,
  `0e31da0->49b9479`, `fe07473->43094e8`, `0ec9d9e->f93790e`,
  `c973cd4->d4f9ba4`, `40529a1->ffc8762`, `f73bf24->c3db2f7`,
  `c153969->a5c4e57`, `88d9d12->ea7dcf7`, `71495cd->15b0346`,
  `c4d286f->6fe760d`, `4ec87c5->fd36f92`, `782676f->094b30b`,
  `930620b->e297406`, `e971767->49abf6c`, `2ba5da2->534d9c5`,
  `9cf9c5d->777a8ba`, `a51b13e->3c5be49`, `aadb512->56d7c66`,
  `1c69efc->56ac4a7`, `bfcb70a->5e9b781`, `ae731f3->e29694f`,
  `3717456->a3f7ed2`, `eee5bc6->5fbf0ad`, `e305384->4b0149e`,
  `21e4f8a->33ea4c6`, `2a1114f->d7223e6`, `51ea57e->20329fc`,
  `3b8f11b->9c93f6b`, `8ce99c0->5252473`, `ca63bc5->ac526d7`,
  `ebee3f8->3e96023`, `51cb797->537b7a7`, `17f600a->e08825e`,
  `beb71b1->118087a`, `ab762e0->9d093b3`, `b6a9683->8ee1746`,
  `59a05b5->5df1ccb`, `304a04a->7bcda7b`.
- Verification on `7bcda7b` before review: `agent-safe cargo test --locked
  --offline` in `rust/` (19 passed, 0 failed, exit 0); `go vet ./...` exit 0;
  `go test -count=1 ./...` all packages ok, exit 0; `go test -count=1 -race
  ./internal/fuzzbudget ./cmd/fuzzbudget` ok, exit 0; `go run ./cmd/doclint`
  -> `doclint: ok`; `go run ./cmd/evalpromote audit origin/develop HEAD` ->
  `evalpromote: ok`; `agent-safe bash scripts/eval/bootstrap.sh` -> 76 passed,
  0 failed, exit 0. The restacked branch has not yet been pushed at this
  record; force-with-lease follows review. The GitHub CI artifact-upload path
  remains unverified live until a run occurs on the pushed head.
- Independent scoped review at `6957e46` (reviewer `codex/gpt-6.2-sol`,
  0 Critical / 0 Important): **APPROVE WITH NOTES**. Reviewer confirmed the
  47-commit range-diff match, same 33-path residual, empty `rust/` diff, PR #23
  six-file delta only, focused Go checks, `skillindex verify`, `doclint`, and
  `evalpromote audit f62e79e 6957e46`. Two Minor doc-label notes (historical
  SHAs in the progress row and the commit-list heading) were fixed in this
  follow-up docs commit. Reviewer skipped mutation/base-RED reruns, dispatcher
  allowlist validation, and forge thread checks; Rust/race/full bootstrap remain
  controller evidence at `7bcda7b`.
