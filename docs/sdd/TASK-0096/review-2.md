# Review 2 of TASK-0096

Controller note: condensed from the reviewer's hand-back by the controller. Scoped re-review of the fix round, range 4b08626..9b4c252 (RED 694619e, GREEN 2f27f0f, report 9b4c252). This is run 4, the last run allowed under the 4-run cap.

## Identity
Reviewer: independent re-reviewer subagent, review 2, run 4 of at most 4 (a new session, not the first reviewer)
Reviewer model family: Claude Sonnet 5.5 (the same family as the implementer and the first reviewer; recorded open owner question)
Implementer: TASK-0096 implementer subagent (fix round 1 by the same implementer)

## Verdicts
Spec-compliance verdict: APPROVE
Code-quality verdict: APPROVE

## Domain-model check
Result: confirmed. The fix touches only the lint's table, config and checker. The Signature glossary cell still reads "Not a hash, and not a checksum" and the rows signing hash and signing checksum are grounded in it. P4/P5 preserved: not configured gives SKIP, never PASS.

## Findings
- Closed: round-1 finding 1. The config has three exact exclusions, each with a reason; a sibling directory, a prefix-sharing name and a file sharing the prefix are scanned; nested directories under the excluded three stay excluded; reverting the config is killed by the real-repo test.
- Closed: round-1 finding 2. The six remaining rows load; zap, foo, a phrase sharing no word with its quote, signing alone, signing zap and verifying hash are refused. Probes of the rule found no loophole that grounds an ungrounded word.
- Closed: round-1 finding 3. link/pkg, a symlink in the middle, a symlinked root, a symlink inside the tree and dangling links all fail with a symlink refusal and the tree behind the link is not read; the range-value mutant is killed.
- Deviation accepted: the row signing digest was dropped because digest occurs in no Not-this cell. The card's example (signing for a bare hash) is still met by signing hash and signing checksum. SigningDigest going unflagged is a real coverage regression from the first run; the report and the table header comment state it. The reviewer notes it is recorded as a limit and not worded as an owner question, so the owner may want to rule on it.
- Minor: the config parser does not require an exclusion to be an existing helper directory (parses control-plane/cmd or a nonexistent path cleanly); the exact three are pinned only by the real-repo test, which runs in go-checks, not in the termlint job.
- Minor: signing signing loads, because the qualifier exemption covers every word of a doubled phrase (harmless, a hole in the rule as stated).
- Minor: single generic words that occur in the quote ground themselves (hash, not); table review stays human.
- Minor: the qualifier exemption is thinly tested; mutants M4 (exempt any word with the prefix sign) and M15 (qualifier first only) survived.
- Info: platform code placed beneath one of the three excluded directories is unscanned.
- Test diff 4b08626..HEAD: nothing deleted or weakened; the exclusion check became stricter; SigningDigest assertions were replaced by SigningHash equivalents.
- Process: RED before GREEN; GREEN changed eval/index.json files only; registry holds 15 passing and 102 planned; no edits to docs/plans, progress.md, REVIEWS.md or run-budget.md; stdlib only; no Python.
- Mutation: 14 own mutants killed, 3 survivors (M4, M15, and M5 which is equivalent for directory entries); M16 equivalent.

## Not verified
- bootstrap.sh (not run by the reviewer; the controller ran it on the fix round: 75 passed, 1 failed, the known root-only check) and CI on GitHub; Windows and macOS runtime behaviour (only a Windows vet); homoglyph and case-insensitive filesystem evasion beyond the comparison logic.
