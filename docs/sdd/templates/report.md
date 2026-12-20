# TASK-<NNNN> report — <title>

<!-- TASK-0097 report template; checked by `go run ./cmd/sddgate check-report PATH`. Required: every "## " heading below with non-placeholder content, the keyed lines, the fenced output blocks, and RED/GREEN hashes that exist in git with RED a strict ancestor of every GREEN. Placeholders (empty, TODO, TBD, <...>, ..., N/A without a reason) are refused. The validator checks presence and form, not truth: the author is responsible for the RED run being real. -->

## Domain-model check
<!-- Does the task touch a glossary term, invariant or context boundary? Answer for this task. -->
<answer>

## RED record
<!-- Recorded BEFORE implementation. The output block is the real failing run. -->
Command: <command>
```
<paste the failing run's output>
```
Reason-match verdict: <MATCH or MISMATCH, then why the failure matches the brief's independently stated reason>

## GREEN record
GREEN command: <command>
Full-suite command: <command>
Full-suite result: <result>
```
<paste the passing output>
```

## Commits
RED commit: <hash>
GREEN commits: <hash>, <hash>
- <hash> <subject>

## Not verified
- <what was not verified, honestly>
