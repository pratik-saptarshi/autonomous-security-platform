# Review 1 of TASK-0096

Controller note: condensed from the reviewer's hand-back by the controller; the reviewer's numbered evidence and commands are summarised, not reproduced. Reviewed at HEAD 4b08626 against base ad45b24 (brief commit).

## Identity
Reviewer: independent reviewer subagent, review 1, run 2 of at most 4
Reviewer model family: Claude Sonnet 5.5 (the same family as the implementer; this is the recorded open owner question on same-family reviewers)
Implementer: TASK-0096 implementer subagent, run 1

## Verdicts
Spec-compliance verdict: APPROVE WITH CORRECTIONS
Code-quality verdict: APPROVE WITH CORRECTIONS

## Domain-model check
Result: confirmed. The lint only reads. It bans synonyms for four canonical terms (Finding, Exception, Snapshot, Signature), each taken from that term's Not-this cell. No invariant P1 to P10 and no locked number is touched. The glossary catalogue is derived on every run and fails closed when GLOSSARY-MAP.md is missing.

## Findings
- Important: the exclusion of all of control-plane/cmd would hide future platform code; the three helper directories should be excluded by name, and the exclusion prefix boundary is untested (mutant survived).
- Important: the grounding check proved only that the quote occurs in the glossary cell, not that it grounds the banned word; rows for zap and foo loaded and were enforced.
- Minor: an ancestor symlink above a configured root was followed (only the last element was checked).
- Minor: a missing table or config is SKIP, so deleting them silently disables the lint (acceptable while reported-only).
- Minor: test gaps from surviving mutants (range value variable, exclusion boundary); the CI shim has no behavioural test (it holds no logic).
- Minor: the signing rule is narrow (SigningOf not covered; SigningDigest flagged while SignDigest is clean).
- Minor: the bootgate wording for a green reported-only job ("no check behind it yet") becomes inaccurate once the lint scans real code.
- Info: lexical matching only (homoglyphs evade); any directory named exactly acl counts as an ACL package; a scan of the whole repository with an empty allowlist printed PASS for 11874 identifiers, so PASS is reachable.
- Part A: RED 936b599 showed seven failures, each for the stated defect; nine fix-hunk mutants killed. Part C: no existing ciworkflow assertion was removed or loosened; bootgate results for success, skipped, failure, cancelled and absent were run against the real binary.
- Mutation: 44 single-edit mutants, three survivors (exclusion boundary, range value, an equivalent dead-code mutant).

## Not verified
- bootstrap.sh (the controller ran it: 75 passed, 1 failed, the known root-only skillindex check) and anything on GitHub; the job has never run there.
- The read-length cap test depends on /proc/kallsyms; Part A mutants for M10, F3 and the BOM pin were not individually rerun; Windows, shellcheck, homoglyph evasion.
