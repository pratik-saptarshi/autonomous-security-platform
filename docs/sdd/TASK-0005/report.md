# TASK-0005 report — fuzz infrastructure (M0 scope per Amendment A5-R1)

Implementer: `subq/subq-savant-1.4`. Branch `feat/task-0005-fuzz-infrastructure`
(stacked on the approved TASK-0004 branch). Process:
`docs/sdd/TEMPLATE-implementer.md`. Scope: brief `docs/sdd/TASK-0005/brief.md`
and Amendment A5-R1 (`docs/plans/2026-12-16-plan-amendment-a5.md` §2), which is
binding over the card's original M0 completion clause.

Library skills read for this task (selected by the `autonomous-secure-SDLC`
master, pack recorded here): `skills/aep/lib/test-driven-development/SKILL.md`
(RED before implementation, verify the failure reason) and
`skills/aep/lib/verification-before-completion/SKILL.md` (claims only from
fresh output). ASP `AGENTS.md` and the brief override both.

## Domain-model check

The task introduces no domain term, invariant or context boundary beyond those
the brief names. It serves P4/P5 (fail closed: a missing inventory, a
zero-selected target, an unexpected panic/limit escape/non-contract error or an
unpromoted crasher is a failure, never a pass) and touches P9 only indirectly
(the fuzz targets are deterministic seed-driven tests in ordinary `go test`).
It is an INTERNAL CAP-0 task (A5-R2/F4): the registered eval is its fixture
anchor. No bounded-context package is touched; `internal/fuzzbudget`,
`internal/fuzztargets` and `internal/fuzzselftest` are repository test
infrastructure, not platform runtime, and no glossary term is coined.

## Eval and tests (RED)

Eval: `eval/fuzz/budget-run`, runner `scripts/eval/fuzz-budget.sh`. The
registry's runner and asserts text are unchanged from the breakdown card
(`TestEvalIndexAssertsAndRunnersMatchBreakdown` and
`TestEvalIndexPreRegistration` still pass); only its status and files changed.

A5-R1 M0 scope delivered: an explicit non-empty target inventory including a
self-test/planted-crasher target; golden-seed presence and coverage; failure on
a missing or zero-selected target; a bounded positive run (pilot 60 s per
working target); detection and reporting of planted panic, limit-escape and
non-contract failures; failure on any unexpected failure; and the
crasher-promotion check refusing a crasher without a shared corpus manifest
entry (SUB-0005.3). No live decoder target is added or claimed, no
`cargo-fuzz` dependency is introduced and no Rust toolchain changes.

RED-commit files:

- `b7d216b` (eval RED): `scripts/eval/fuzz-budget.sh`,
  `eval/fuzz/budget-run/README.md`, this report's RED record.
- `8fc4413` (library RED): `internal/fuzzbudget/fuzzbudget_test.go`.
- `406feb6` (CLI RED): `cmd/fuzzbudget/main_test.go`.

Independently stated RED reason (brief D4): before implementation the eval
driver/runner and the fuzz target inventory do not exist, so the eval reports
"no targets" (or is absent) and fails.

### RED run 1 — the eval (b7d216b)

```
$ bash scripts/eval/fuzz-budget.sh
FAIL: no targets: inventory eval/fuzz/budget-run/targets.tsv is missing
exit=1
```

Matches the brief's stated reason exactly: the eval fails because no target
inventory exists yet, before any fuzz runner or target code.

### RED run 2 — the library contract (8fc4413)

```
$ go test ./internal/fuzzbudget
# github.com/pratik-saptarshi/autonomous-security-platform/internal/fuzzbudget [...]
internal/fuzzbudget/fuzzbudget_test.go:26:47: undefined: Inventory
internal/fuzzbudget/fuzzbudget_test.go:28:14: undefined: ParseInventory
internal/fuzzbudget/fuzzbudget_test.go:102:17: undefined: ParseInventory
internal/fuzzbudget/fuzzbudget_test.go:111:15: undefined: LoadInventory
...
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/fuzzbudget [build failed]
```

The failure is the missing runner/inventory package, not a typo or a test bug.

### RED run 3 — the CLI (406feb6)

```
$ go test ./cmd/fuzzbudget
# github.com/pratik-saptarshi/autonomous-security-platform/cmd/fuzzbudget [...]
cmd/fuzzbudget/main_test.go:24:10: undefined: run
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/cmd/fuzzbudget [build failed]
```

### Test-side correction (894a0d8)

`RunAll` takes the selected targets; two runner tests passed `nil`, which is an
empty selection (correctly refused), not "all". The tests now pass
`inv.Targets`. Intent unchanged; no behavior was weakened.

## GREEN

### The eval (final run, full budget)

```
$ bash scripts/eval/fuzz-budget.sh
PASS: FuzzManifestParse completed 60s with no panic, limit escape or non-contract error
PASS: FuzzEvalIndexParse completed 60s with no panic, limit escape or non-contract error
PASS: FuzzSelfTest completed 1s with no panic, limit escape or non-contract error
PASS: planted panic detected and reported
PASS: planted limit detected and reported
PASS: planted noncontract detected and reported
fuzzbudget: 3 target(s) green; crasher promotion clean
PASS: crasher-promotion check refused an unpromoted crasher
exit=0
```

Wall time of the earlier identical run (before the crasher probe was added):
2:08.83 at 1334% CPU. The 60 s working budget is the A5-R1 pilot value,
declared in `eval/fuzz/budget-run/targets.tsv` and revisited at R0 exit; the
self-test uses a 1 s control budget because it exists to exercise detection,
not coverage.

### Root module

```
$ go vet ./... && go test -count=1 ./...
ok  .../cmd/fuzzbudget        0.122s
ok  .../internal/ciworkflow   0.372s
ok  .../internal/doclint      0.356s
ok  .../internal/evalcorpus   2.409s
ok  .../internal/fuzzbudget   0.126s
ok  .../internal/fuzzselftest 0.079s
ok  .../internal/fuzztargets  0.105s
ok  .../internal/goldentest   0.303s
ok  .../internal/projectsync  1.110s
ok  .../internal/skillindex   7.323s
ok  .../internal/vendorpin    1.137s
```

`gofmt -l` over the changed Go files is empty. `go run ./cmd/doclint` is `ok`.
`shellcheck -S warning scripts/eval/fuzz-budget.sh scripts/eval/bootstrap.sh`
is clean.

### Full repository eval (final code tree)

```
$ bash scripts/eval/bootstrap.sh
...
PASS: fuzz budget library and targets (go vet + go test)
PASS: fuzz budget run (scripts/eval/fuzz-budget.sh)
...
== result: 76 passed, 0 failed ==
```

76/0 (was 74/0 before this task), including both Rust workspace tests and the
Go workspace checks in a clean clone. Bootstrap now takes about two minutes
longer because the registered fuzz eval runs inside it.

## Registry disposition (eval/index.json)

`eval/fuzz/budget-run` moved `planned` → `passing` with its files listed.
Promotion rule (SUB-0008.3): the change is in the PR that implements the eval,
and the diff touches both `eval/index.json` and the eval's own files.

Witnessed RED before updating the test pin and bootstrap wiring:

```
$ go test -count=1 ./internal/evalcorpus -run TestEvalIndex
--- FAIL: TestEvalIndex (0.05s)
    evalindex_test.go:101: passing runners not tied to CI: [eval/fuzz/budget-run: scripts/eval/bootstrap.sh does not invoke scripts/eval/fuzz-budget.sh]
--- FAIL: TestEvalIndexSeedStatuses (0.00s)
    evalindex_test.go:428: eval/fuzz/budget-run: status "passing", want "planned"
FAIL
```

After `scripts/eval/bootstrap.sh` invokes the driver and its library tests, and
the status pin is updated:

```
$ go test -count=1 ./internal/evalcorpus
ok
$ go run ./cmd/evalpromote audit aaf62da HEAD
evalpromote: ok
```

## Commit list (`aaf62da..HEAD`, then this report)

- `b7d216b` `test(fuzz): add the budget-run eval driver` (RED)
- `8fc4413` `test(fuzzbudget): pin the budget runner contract` (RED)
- `894a0d8` `test(fuzzbudget): pass the selected targets explicitly` (test correction)
- `98f3fe9` `feat(fuzzbudget): run bounded native-Go fuzz targets` (GREEN)
- `406feb6` `test(fuzzbudget): pin the CLI usage and fail-closed exits` (RED)
- `4eef301` `feat(fuzzbudget): add the budget runner CLI` (GREEN)
- `20f5b13` `feat(fuzz): add the M0 target inventory and native Go fuzz targets` (GREEN)
- `abf20ff` `feat(eval): promote the fuzz budget-run eval`
- `0e31da0` `test(fuzz): probe the crasher-promotion refusal end to end`
- this report commit (`docs(sdd): record the TASK-0005 fuzz infrastructure report`)

## Mutation and negative proofs

Every mutation was applied by hand to the committed implementation, the named
check was run, and the file was restored with `git checkout` (final tree clean).

| Mutation | Killed by | Result |
|---|---|---|
| M1: rename the panic marker in its single source | shared `MarkerForMode` in the runner and the fixture | **survived, equivalent mutant**: both sides rename together, so detection is unchanged. Recorded, not counted as a kill. |
| M1b: runner expects `WRONG-MARKER` | eval: `FuzzSelfTest: planted panic: unexpected failure: wanted the planted marker WRONG-MARKER`, exit 1 | killed |
| M2: a planted run that passes treated as detected | `TestRunnerRefusesUndetectedOrUnexpected` | killed |
| M3: every crasher assumed promoted | `TestCheckCrashers` | killed |
| M4: self-test row removed from the inventory | eval: `inventory: 0 self-test targets, want exactly 1`, exit 1 | killed |
| M5: `Selected` weakened to a substring match | `TestSelected` | killed |

Negative controls also run:

- `bash scripts/eval/fuzz-budget.sh -target FuzzNope` →
  `no target "FuzzNope" in the inventory (0 selected)`, exit 1.
- an empty inventory → `inventory: no targets`, exit 1.
- the eval's planted crasher (no manifest entry) → refused.
- a missing golden seed is refused before any fuzz run (`TestCLIRunFailsClosed`).

## Not verified / limitations

- No live decoder fuzz target exists (A5-R1 moves SUB-0005.1 to each decoder's
  introduction) and no Rust parser target exists (SUB-0005.2 deferred, no
  `cargo-fuzz`, no nightly). None is claimed.
- The 60 s budget is a pilot, not a measured coverage target; no fuzz coverage
  metric is produced or claimed.
- For working targets, "limit escape" and "non-contract error" are classified
  from panic/fatal-runtime text. The three classes are exercised precisely only
  by the self-test fixture, because no real decoder with limits exists at M0.
- The eval has only run locally on macOS/arm64; it has not run on GitHub's
  runners, and the cross-runner behaviour of Go fuzzing is not established.
- No real fuzz-discovered crasher occurred in the 60 s runs, so promotion was
  proven with a synthetic crasher and the planted self-test, not with a real
  crash of a working target. A real crash writes the crasher under the
  package's `testdata/fuzz/`, which the crasher check will refuse until it is
  promoted.
- The self-test's positive run is 1 s, not 60 s: it is a detection control, not
  a coverage target (stated in the inventory and its README).
- The added bootstrap time (~2 minutes locally) was not measured on CI.
- Rust `fmt`/`clippy` were not run separately (no Rust file changed);
  `bootstrap.sh` ran the Rust build and tests in the clone.
