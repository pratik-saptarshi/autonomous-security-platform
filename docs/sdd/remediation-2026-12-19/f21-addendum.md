# F21 addendum — initial-registration handling in the promotion audit

Status: **planning record only; not implemented.** Owner ruling 2026-12-21:
"Fix F21 as its own reviewed small change after TASK-0097, then run one fresh green promotion probe. Proceed with adequate planning."

- Anchor: TASK-0008 / SUB-0008.3 eval-promotion rule.
- Eval anchor: `eval/registry/index-consistency` (`go test ./internal/evalcorpus -run TestEvalIndex`) — new tests must be named `TestEvalIndexPromotion...` so this registered runner selects them without editing the historical registry.
- Class: Phase 3 gate-code item **3E**, after TASK-0097; not a bootstrap exception.
- Severity: **Important** — fail-closed, but blocks the first protected `develop→main` promotion.
- Proof ladder: GitHub CI job log (log-verified), Codex P1 (independent static finding), local git semantics (controller/Sonnet read-only checks). RED test during implementation must upgrade the proof to unit-reproduced; the fresh green probe provides E2E evidence.

## Finding and evidence

At `develop` `e6c8f14`, PR #27 (`develop→main`) failed `eval-promotion` and required `ci-required`. The merge base is `main` `c94b7dc` (initial commit), which lacks `eval/index.json`. Job run `50591772477`, job `156107059867`:

```
evalpromote: base c94b7dce977497bb7855940814b2d32eb916cf7d: git show c94b7dce977497bb7855940814b2d32eb916cf7d:eval/index.json: exit status 128: fatal: path 'eval/index.json' exists on disk, but not in 'c94b7dce977497bb7855940814b2d32eb916cf7d'
Process completed with exit code 2.
```

Codex P1 thread `PRRT_kwDOWLH9f87GobCc` on `internal/evalcorpus/promote_run.go:89` independently requests handling a genuinely absent base registry as initial registration while preserving rejection of malformed registries and read failures. PR #27 was closed unmerged; no production promotion occurred. See `probe-main-pr27.md`.

## Recommended design (pending owner confirmation of remaining choices)

Files:
- Modify: `internal/evalcorpus/promote_run.go` — header comment, absence detection, initial-registration branch, stdout note.
- Modify: `internal/evalcorpus/promote_run_test.go` — RED-first positive/negative matrix and narrow checks.
- Modify only after fix: `docs/deps/REQUIRED-CHECKS.md`, `docs/BRANCHING.md` one-line notes; `docs/sdd/panel-followups.md` appended dated note. No edits to adopted plans, historical TASK-0008 report, or PR #27 history.

Interfaces:
- Add a tree-presence helper using `git ls-tree -z --full-tree <commit> -- eval/index.json` (and a parent-path check as needed).
- Change `indexAt` to return presence: `(idx *Index, present bool, err error)`. `auditRevisions` currently computes `mb` internally and returns `([]error, error)`; it must also return the resolved merge-base SHA and the initial-registration signal, e.g. `(problems []error, initialBase string, initialRegistration bool, err error)` (or a small struct). `Run` does not have `mergeBase` today, so do not claim it already does. The implementation PR must pin this shape in tests; do not lose `problems` or the merge-base SHA.
- Let `auditRevisions` substitute `&Index{SchemaVersion: IndexSchemaVersion}` only for a genuinely absent merge-base registry and report `initialRegistration bool` to `Run`.
- Keep `CheckPromotion` API and nil-index fail-closed contract unchanged.
- `Run` prints an initial-registration stdout note before the final `evalpromote: ok`; wording must be pinned by test and must include the resolved merge-base SHA.

Presence rules:
- `git ls-tree -z --full-tree <commit> -- eval/index.json` exit 0 with a single `100644 blob <oid>\teval/index.json` record means present; then `git show` and strict `ParseIndex` apply.
- Exit 0 with empty output means the target path is absent **only after** invalid-parent discrimination: if `eval` exists as a non-tree (blob/symlink/gitlink) or `eval/index.json` cannot exist because a parent path component is not a tree, treat as invalid tree state → exit 2 (not "absent"). The implementation must check parent component(s) (`git ls-tree -z --full-tree <commit> -- eval`) or equivalent explicit rule; add tests proving a non-directory parent does not trigger initial-registration.
- Any other target mode/type (symlink `120000`, tree `040000`, gitlink `160000`, executable `100755`), multiple records, wrong path, malformed output, or git error returns exit 2. Never treat an error or ambiguous output as absence.
- `--full-tree` is mandatory so `-root` from a repository subdirectory still resolves the full path.

Initial-registration scope and tip condition (recommended; owner confirmation required before implementation):
- Accept an absent merge-base registry only if the **BASE tip also lacks** `eval/index.json`; if the merge-base lacks it but the BASE tip has it (possible after squash/rebase-merged main), exit 2. This prevents every later promotion from silently degrading into an "everything is new" audit. If owner rejects this condition, the plan/tests must be revised before coding.
- Head registry absence always exits 2 (base absent or present). Malformed/0-byte/wrong-schema/unknown-status head or base exits 2. Empty head `entries` is valid and exits 0 (pinned).
- For initial registration, all head entries are new. `CheckPromotion`'s existing checks still require registry and a listed implementation file for new implemented/passing entries; new planned entries are allowed.
- Honest limit: initial registration proves co-addition of registry and implementation files, not per-PR historical promotion attribution. A green re-probe proves the mechanical initial path only once; later merge-base-present promotions are not live-tested by this probe.

Recommended stdout note: `evalpromote: base <merge-base> has no eval/index.json; auditing as initial registration` before `evalpromote: ok`.

### RED-first test matrix

Existing tests that must remain green: `TestRunAudit` (4 subtests), `TestRunAuditUsageAndErrors`, `TestCheckPromotion`, `TestCheckPromotionMessages` including `CheckPromotion(nil,…)`, `TestEvalIndex*`, `internal/ciworkflow` tests.

Positive cases (exit 0, stderr empty):
- P1: base has no `eval/`; head adds registry with planned and passing entries plus listed files (exact CI message reproduced in RED).
- P2: P1 with the file checked out on disk and off disk (both `git show` failure wordings).
- P3: base branch advanced independently without a registry (merge-base and tip both absent).
- P4: planned-only entries.
- P5: zero head entries (pinned exit 0).
- P6: `-root` is a repository subdirectory and base registry is present (proves `--full-tree`).
- P7: stdout has initial-registration note and `evalpromote: ok`.

Negative controls:
- N1/N2: initial registration adds passing/implemented entry whose listed file exists at base and is not in the diff → exit 1.
- N3–N6: merge-base registry malformed JSON, 0 bytes, wrong schema/unknown status, symlink (`120000`), directory (`040000`), executable blob (`100755`), or gitlink (`160000`) → exit 2.
- N6b: `eval/index.json` path is absent but parent `eval` exists as a non-tree (or another non-directory parent condition) → exit 2, not initial-registration.
- N7: head registry absent, base absent or present → exit 2.
- N8: head malformed/symlink/directory/executable/gitlink → exit 2.
- N9: merge-base absent but base tip present → exit 2 (recommended tip condition; owner decision required before implementation — if rejected, remove N9 and revise P3/initial-registration scope explicitly).
- N10: unknown revision, non-git root, or helper-level ls-tree error → exit 2; the helper-level case requires a direct unit test of the presence helper because `Run`-level unknown revision/non-git root fails at `git merge-base` before `indexAt`.
- N11: parseable wrong-mode fixture (e.g. valid JSON content reachable only through wrong mode/path shape where applicable) must still fail for mode/shape reason, not parse success.

Mutation proofs for independent reviewer (each must fail for the stated reason):
- Treat any `git ls-tree`/helper error as absent → N6, N6b, and the direct helper-level N10 unit test must fail (N3–N5 fail in ParseIndex, not in ls-tree; Run-level N10 fails at merge-base).
- Drop `--full-tree` → P6 must fail.
- Drop tip check → N9 must fail (if tip condition approved).
- Drop mode/type check → N6/N8/N11 tests must fail; N6/N8 must assert mode-rejection diagnostics so JSON-parse failures cannot mask a dropped mode check, and N11 executable valid JSON would otherwise exit 0.
- Treat empty ls-tree as absent without parent validation → N6b must fail.

No workflow or `internal/ciworkflow` text change is planned; the CI job line stays identical.

## Review, budget, and sequencing

- Required-check executable code: no docs-only exemption. **Operative default is full 6A** (three fresh different-family panelists + fresh independent judge, ~7–9 runs). The F21 investigation basis (PR #27 CI log, Codex P1, local git semantics, preserved RED proof, reviewer first-hand reproduction) is documented, but Phase 0 verified only F01–F20; whether it satisfies the Phase 0 investigation requirement for F21 needs an explicit owner ruling. No fresh investigator is dispatched by this addendum without that ruling. Sonnet's proportional scope **B** (implementer + two independent reviewers, no judge, ~5 runs) is a recommendation only; it is **not authorized**. Any relaxation requires a dated owner ruling that names exactly which controls are replaced (panel/judge count, investigation requirement, push conditions), preserves separate spec/quality verdicts, mutation verification, and re-review after fixes.
- Family pairing: exclude Anthropic from F21 review (already heavily used and anchored by predicting F21). Suggested pairs (subject to owner seat authorization and family-map verification): implementer Mistral → OpenAI spec + Google test/mutation; implementer OpenAI → Google + Mistral. Controller must verify the live catalog, extend the owner-adopted family map (currently does not include `codex/gpt-6.1-terra`), and re-pin base before dispatch. No seat counts as independent until planned/executed model+session+family are recorded and match.
- Charging bucket recommendation: named **F21 / SUB-0008.3 Option A directly-blocking reserve**, separate from TASK-0008 (which is already at 5 reported runs; runs 6+ need named rulings). Allowance is owner-pending: 7–9 runs under operative 6A default; 5 runs only if B is later owner-authorized. Reported spend is provisional 58 pending ledger reconciliation (itemized: 53 baseline + 1 batch-1 consultation + 2 extra consultations + 1 plan review + 1 correction re-review); the operative figure after later 2026-12-21 runs is **64 provisional**, itemized in `docs/sdd/run-budget.md` §2026-12-21 reconciliation. F21 is an incremental estimate against the ledger-confirmed balance at dispatch, not a fixed total.
- Investigation: no fresh investigator dispatch is required by this addendum beyond existing evidence, but the implementation/review must preserve RED failure output and first-hand mutation/gate evidence; any owner ruling that relaxes investigation must be explicit.
- Sequence: TASK-0079 → TASK-0080 → TASK-0097 (template/method fix first) → F21 gate-repair cluster and F18 before any bundle path as applicable → fresh green probe. F21 is not a precondition for ordinary `develop` PRs; it blocks the F17 re-probe and the first real promotion.
- Do not implement F21 before TASK-0097; the stale implementer template (F14) must be corrected first, and no bootstrap exception was authorized.

## Fresh green promotion probe plan

1. After F21 fix merges to `develop` on owner word, re-pin `develop` and `main`.
2. Local preflight: `evalpromote audit origin/main origin/develop` must print the initial-registration note and `ok` before opening a PR.
3. Obtain fresh owner authorization for the new probe (the earlier "Authorize probe PR" was consumed by closing #27). Do not reopen #27: its body/SHA/204-commit claim and Codex thread are stale.
4. Open a fresh `develop→main` PR, recommended as draft because a green probe is mergeable; run its body through outgoing-text-gate. Body requires pinned base/head SHAs, commit count from `git rev-list --count`, link to #27 and fix commit, Conventional Commit title, no production/verified over-claim.
5. Observe `promotion-guard`, `eval-promotion`, `ci-required` and reviews; record run IDs, initial-registration log line, check outcomes, protection API snapshot; close unmerged.
6. Record F17 evidence: prior failed probe #27 + fix commit + fresh green probe. F17 manifest row stays `NOT VERIFIABLE` until this completes. Note initial-registration branch is exercised only once; later promotions remain untested live.
7. Optional after fix: reply on Codex thread citing fix through outgoing-text-gate and record disposition; resolving thread is a separate mutation.

## Owner decisions still required before F21 implementation

1. Confirm F21 finding/severity/addendum and its placement under F17 in the Option A matrix (owner already ruled sequence after TASK-0097 and fresh probe).
2. Approve tip condition, mode/type check, `--full-tree`, stdout note wording, and empty-head exit 0.
3. Approve eval anchor naming (`TestEvalIndexPromotion...` selected by `eval/registry/index-consistency`) and charging bucket with exact run count (5 proportional B vs 7–9 full 6A).
4. Review scope: **6A is operative default**. Choose B only by dated owner ruling naming replaced controls; provide seat families/implementer; extend owner-adopted family map to list all selected models (including `codex/gpt-6.1-terra` and `opencode-go/iceman-contributor-free` if referenced/used).
5. Rule that real `main` promotions require a true merge commit, not squash or rebase, if tip condition is adopted.
6. Give fresh authorization for the green probe at that time (draft or ready) and decide whether to reply/resolve Codex thread.
7. Complete the still-pending Option A scope matrix, calendar, expiry, metric/waivers, publication/adoption route for records, F14 template patch, and future allowance procedure before TASK-0097 is dispatched.
8. Rule whether the F21 investigation basis (PR #27 log + Codex P1 + preserved RED) satisfies Phase 0, and approve the N6b invalid-parent and head mode checks.
9. Reconcile TASK-0082/0092 "Include design work" with the 12-task M0-only slice, and resolve the `asp-*` rename-vs-add fork before registry edits.
10. Extend the family map to every referenced seat (`codex/gpt-6.1-terra`, `codex/gpt-6.3-astra`, `antigravity/gemini-4-neon`, `opencode-go/iceman-contributor-free` if retained) and ratify the extra consultation/review runs.

## Acceptance criteria for F21

### Candidate acceptance (before push/merge of the fix)
- RED test evidence exists for P1/P2 exact missing-base failure before implementation.
- All P1–P7 and N1–N11 (including N6b) tests pass; existing evalcorpus/ciworkflow suites remain green; mutation proofs fail as listed for the intended reason.
- `go vet`/tests, doclint, governed bootstrap, and full combined gate pass at the reviewed head; no workflow text change unless separately approved.
- Independent reviewers (and judge under 6A) sign off all candidate-scope findings CLOSED; no push/merge without separate owner authorization.

### Operational closure (after fix merge, separately authorized)
- Fresh green promotion probe completes with recorded checks and is closed unmerged; F17 evidence updated; no production promotion. Candidate acceptance does not claim this.
