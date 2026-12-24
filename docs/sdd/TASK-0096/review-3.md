# Review 3 of TASK-0096

Controller note: condensed from the reviewer's hand-back by the controller. This is the independent re-review of the PR #32 fix round (range 85b2e2a..1bae9eb: RED 6418a36, GREEN f4aa6c9, reports 1bae9eb), authorized by the owner ruling of 2026-12-24 in docs/sdd/progress.md. It covers the TASK-0096 catalogue guard and the TASK-0097 fence rule, so the same review is cited for both tasks.

## Identity
Reviewer: independent re-reviewer subagent for the PR #32 fix round (a new session; not an author or earlier reviewer of TASK-0096 or TASK-0097)
Reviewer model family: Claude Sonnet 5.5 (the same family as the implementer; recorded open owner question)
Implementer: TASK-0096 implementer subagent (resumed for the fix round)

## Verdicts
Spec-compliance verdict: APPROVE WITH CORRECTIONS
Code-quality verdict: APPROVE

## Domain-model check
Result: confirmed. Nothing in a glossary term, invariant or context boundary changes. The fixes only tighten fail-closed behaviour (P4 and P5). Stdlib only, no Python.

## Findings
- Closed: Codex P2 on terminology_run.go. A catalogue behind a symlinked parent directory, a symlink in the middle of the path, a symlinked file, a dangling link, a directory, an oversize file and an unreadable file all give a FAIL finding (exit 1), are not counted as scanned and cannot yield PASS; an absent catalogue stays a non-target (SKIP unchanged); a regular catalogue is still linted with unchanged line numbers. Reverting the three source hunks makes the three new tests fail again.
- Closed: Codex P2 on templates.go. Empty, whitespace-only, TODO, TBD, N/A without reason, angle-bracket, ellipsis and mixed-placeholder backtick fences (with or without an info string, indented, CRLF, four backticks) are refused as a Spec excerpt; a fence with one real line still counts.
- Important (residual, same class, identical before and after the round, not the reported reproduction): an empty tilde fence pair (three tildes) after a Source: line is accepted as a Spec excerpt, because the fence recogniser only knows backticks; a generated brief with such a spec file passes check-brief. Carried, not waived (see the ledger section for the owner ruling of 2026-12-24).
- Info: Unicode lookalikes (a Cyrillic letter in TODO, a fullwidth angle-bracket token, a vertical ellipsis) count as real content; recorded, no fix required.
- Info: the generator writes a brief from a fenced-empty spec file, but check-brief refuses that file.
- Info: check-report on docs/sdd/templates/report.md gains two refusals (RED record and GREEN record: no recorded output) because the template's output fences hold placeholders; expected. All 21 briefs, both review files, all 15 reports and the other templates give byte-identical output before and after.
- Info: a catalogue listed twice doubles its findings (not introduced by this round).
- Minor: no test pins that a section holding only a real fenced block still conforms (mutant M8 survives); the refusal wording prefix for a catalogue is not asserted (M14 survives).
- Process: RED 6418a36 fails on assertions, not compile errors; GREEN f4aa6c9 touches only eval/index.json (two registrations) and three source files and no test file; no test weakened or deleted; no edits to docs/plans, progress.md, REVIEWS.md or run-budget.md; the TASK-0097 report changed by an appended dated addendum only.
- Mutation: 18 own mutants, 14 killed, 3 survivors (M8, M14 test gaps; M2 equivalent), 1 more equivalent.
- Census: every repo-relative reader and every fenceBodies caller in internal/modelcheck and cmd is classified correctly; the walk of Go and schema files never follows a symlinked directory or file.

## Not verified
- bootstrap.sh and CI (the controller ran bootstrap.sh: 75 passed, 1 failed, the known root-only skillindex check); other internal packages outside internal/modelcheck and cmd (goldentest, evalcorpus, projectsync and similar); Windows and macOS; the unreadable-file case ran only as uid 65534 in a scratch tree; Codex's own reproduction commands as written (the described inputs were reproduced); the two named library skills were not read by the reviewer.
