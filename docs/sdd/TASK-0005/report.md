# TASK-0005 report — fuzz infrastructure (M0 scope per Amendment A5-R1)

Implementer: `subq/subq-savant-1.4`. Branch `feat/task-0005-fuzz-infrastructure`
(stacked on the approved TASK-0004 branch). Process:
`docs/sdd/TEMPLATE-implementer.md`; scope: brief `docs/sdd/TASK-0005/brief.md`,
Amendment A5-R1 (`docs/plans/2026-12-16-plan-amendment-a5.md` §2).

## Domain-model check

The task introduces no domain term, invariant or context boundary beyond those
the brief names. It serves P4/P5 (fail closed: a missing inventory, a
zero-selected target, an unexpected panic/limit escape/non-contract error or an
unpromoted crasher is a failure, never a pass) and P9 only indirectly (the fuzz
targets are deterministic seed-driven tests in ordinary `go test`). It is an
INTERNAL CAP-0 task (A5-R2/F4): the eval registry entry is its fixture anchor.
No bounded-context package is touched; `internal/fuzzbudget`,
`internal/fuzztargets` and `internal/fuzzselftest` are repository test
infrastructure, not platform runtime, and no glossary term is coined.

## Eval and tests (RED)

Eval: `eval/fuzz/budget-run`, runner `scripts/eval/fuzz-budget.sh` (registered
in `eval/index.json`; runner and asserts text unchanged from the breakdown
card).

RED-commit files:

- `scripts/eval/fuzz-budget.sh` — the eval driver (thin, ADR-0002).
- `eval/fuzz/budget-run/README.md` — scope, inventory contract and crasher
  promotion procedure.
- this report (the RED record).

Independently stated RED reason (brief D4): before implementation the driver
does not exist and no fuzz target inventory exists; the eval reports "no
targets" (or is absent) and fails.

### RED run

```
$ bash scripts/eval/fuzz-budget.sh
FAIL: no targets: inventory eval/fuzz/budget-run/targets.tsv is missing
exit=1
```

The failure reason matches the brief's stated reason exactly: the eval fails
because no target inventory exists yet, before any fuzz runner or target code.
`shellcheck -S warning scripts/eval/fuzz-budget.sh` is clean at this commit.

## GREEN

To be completed after the implementation commits.

## Commit list

To be completed.

## Mutation and negative proofs

To be completed.

## Not verified

To be completed.
