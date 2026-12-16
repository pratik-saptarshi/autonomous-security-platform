# Independent review record (condensed)

Why this exists: the M0 validator found that reviewer verdicts lived only in the controller's prose. This file is a condensed controller transcription of each independent review hand-back: verdict, key findings and mutation counts. The full hand-backs are not preserved verbatim. Reviews of TASK-0001 and TASK-0002 are summarised from ledger notes only (their hand-backs were compacted away). Reviewers worked in scratch clones; implementers and reviewers were separate agent runs. Git authorship cannot separate the roles (every commit is authored "Claude"). Treat this as a controller record, not independent evidence.

| Task | Review | Verdict | Key points |
|---|---|---|---|
| TASK-0001 | initial + scoped re-review | APPROVE after fix round 1 | Fork-spoof hole in the promotion guard (branch name only); README overstated "pinned toolchains". 7 of 8 mutations caught; the miss was harmless. |
| TASK-0002 | initial + scoped re-review | APPROVE after fix round 1 | Exclusion bypass in the corpus check; cheap Minors fixed. |
| TASK-0003 | review 1 | PASS WITH CHANGES | 31 mutations, 5 survived (array-length test gap, non-atomic/unconfined update writes). |
| TASK-0003 | review 2 | PASS WITH CHANGES | `symlink/..` confinement bypass reproduced as a real out-of-tree write. |
| TASK-0003 | review 3 | APPROVE | 33 mutations; survivors equivalent or defence in depth. Used 6 agent runs against a budget of 4 (see ledger I3). |
| Skills library | review 1 | fidelity PASS; 3 Important | All 242 files byte-identical to source; missing Apache text for 10 skills; `verify` did not compare routing flags; `feature-pr-pipeline` authorised push/PR/auto-merge. |
| Skills library | review 2 | APPROVE WITH CHANGES | Unverified-licence count was 14, not 15; two NOTICES statements; `receiving-code-review` gated. 20+ verify mutations caught. |
| Skills library | symlink fix (PR #8) | APPROVE | Codex P2: a symlinked `lib` made `verify` print ok. All symlink, FIFO and dangling variants now fail closed. |
| TASK-0008 | review 1 | PASS WITH FINDINGS | 34 of 80 `asserts` truncated by the controller's extract; symlinked parents of a listed file accepted; unknown-status check untested. 22 of 24 mutations caught. |
| TASK-0008 | scoped re-review | APPROVE | Independent comparison script: 80 of 80 entries match the breakdown. Survivors equivalent. |
| TASK-0007 | review | PASS / PASS | No Critical. 31 mutations (2 equivalent survivors, 2 untested defences); 29 filesystem probes all fail closed. Important carried: a tree and its manifest deleted together are not detected. |
| TASK-0006 | review 1 | PASS WITH NOTES | 49 mutations. Important: gates not consumed by CI; green `policy-delta` SKIP; static checker gaps. |
| TASK-0006 | scoped re-review | APPROVE | 18 new plus 20 earlier mutations; two benign survivors. A planted token blocked through the scan gate. gitleaks sha256 re-derived and matched. |
| M0 | milestone validator | Honesty FAIL (Important); exit readiness NOT MET | See the "M0 milestone validation" section of progress.md. |
| TASK-0006 | fix round 2 re-review | APPROVE | About 45 mutants; 400 aggregate and 36 needs differential cases, 0 regressions. Important found: trailing closer accepted by `needs`; skillindex empty root. |
| TASK-0006 | fix round 3 re-review | APPROVE | 24 mutants, one equivalent survivor (duplicate keys inside arrays). Minors: unbounded `boot` read, case-folded duplicates in outputs, unconfined `-out`. |
| TASK-0004 | reviews 1–6 | REQUEST CHANGES ×5, then APPROVE WITH NOTES | Independent reviewer OpenAI GPT-6.3 Astra. Closed over five fix rounds: registry promotion/A5-R1 selector, Cargo runner-tie Cargo-config/eligibility/source-confinement gaps, docs count, bounded manifest reader, temp-dir ownership. No Critical; two Minor report corrections ledgered. |
| TASK-0005 | reviews 1–6 | REQUEST CHANGES ×5, then APPROVE WITH NOTES | Independent reviewer OpenAI GPT-6.2 Sol. Closed over five fix rounds: owned process-group deadline/teardown, measured campaign completion, exact shell promotion probe, verified crasher bytes, isolated read-only campaign + CI artifact verdict handoff, inventory containment, monotonic deadline/precise helper-hop and CI step command pins. No Critical; process notes: late seat record and five commits missing template trailers ledgered. |
| TASK-0005 Stage 0 restack (D1) | scoped review | APPROVE WITH NOTES | Independent reviewer OpenAI GPT-6.2 Sol at `6957e46`: 47-commit range-diff matched against pre-restack `304a04a`, residual same 33 TASK-0005 paths with empty `rust/` diff, delta vs pre-restack only PR #23 docs, focused Go checks/doclint/skillindex/evalpromote ok. No Critical/Important; two Minor historical-SHA label notes fixed in follow-up docs commit. Skipped: mutation/base-RED reruns, dispatcher allowlist validation, forge thread checks; Rust/race/full bootstrap remain controller evidence. |
