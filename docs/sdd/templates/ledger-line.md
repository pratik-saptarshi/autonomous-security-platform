# Ledger completion line

The completion line recorded in `docs/sdd/progress.md` has this form:

```
Task <N>: complete (commits <base7>..<head7>, review clean)
```

`<N>` is the four-digit task number, `<base7>` and `<head7>` are the first seven hex digits of the commit before the task's first commit and of its last commit.

`go run ./cmd/sddgate complete -task TASK-NNNN -base <sha> -head <sha>` prints this line and never edits the ledger. It refuses (exit 1) unless `docs/sdd/TASK-NNNN/` holds a conforming `brief.md`, a conforming `report.md` and at least one `review-<n>.md`, every review file conforms, the latest review's spec-compliance and code-quality verdicts are both not REJECT, and `<base>..<head>` is a real commit range (base a strict ancestor of head) that contains the report's RED and GREEN commits.

The helper writes `review clean` only when both latest verdicts are APPROVE; when either is APPROVE WITH CORRECTIONS it writes `review approved with corrections` instead, so the line cannot overstate the review. The ledger row's prose carries the corrections.
