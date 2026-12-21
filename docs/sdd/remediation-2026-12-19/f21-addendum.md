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
- Add a tree-presence helper using `git ls-tree -z --full-tree <commit> -- eval/index.json`.
- Change `indexAt` to `(idx *Index, present bool, err error)`.
- Let `auditRevisions` substitute `&Index{SchemaVersion: IndexSchemaVersion}` only for a genuinely absent merge-base registry and report `initialRegistration bool` to `Run`.
- Keep `CheckPromotion` API and nil-index fail-closed contract unchanged.
- `Run` prints an initial-registration stdout note before the final `evalpromote: ok`; wording must be pinned by test.

Presence rules:
- `git ls-tree` exit 0 with empty output means the path is genuinely absent.
- A single `100644 blob <oid>\teval/index.json` record means present; then `git show` and strict `ParseIndex` apply.
- Any other mode/type (symlink `120000`, tree `040000`, gitlink `160000`), multiple records, wrong path, or git error returns exit 2. Never treat an error as absence.
- `--full-tree` is mandatory so `-root` from a repository subdirectory still resolves the full path.

Initial-registration scope and tip condition:
- Accept an absent merge-base registry only if the **BASE tip also lacks** `eval/index.json`; if the merge-base lacks it but the BASE tip has it (possible after squash/rebase-merged main), exit 2. This prevents every later promotion from silently degrading into an "everything is new" audit.
- Head registry absence always exits 2 (base absent or present). Malformed/0-byte/wrong-schema/unknown-status head or base exits 2. Empty head `entries` is valid and exits 0.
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
- N3–N6: merge-base registry malformed JSON, 0 bytes, wrong schema/unknown status, symlink/directory → exit 2.
- N7: head registry absent, base absent or present → exit 2.
- N8: head malformed/symlink/directory → exit 2.
- N9: merge-base absent but base tip present → exit 2 (if tip condition is approved).
- N10: unknown revision, non-git root, or helper-level ls-tree error → exit 2.

Mutation proofs for independent reviewer:
- Treat any error as absent → N3–N6, N10 must fail.
- Drop `--full-tree` → P6 must fail.
- Drop tip check → N9 must fail.
- Drop mode check → N6 must fail.

No workflow or `internal/ciworkflow` text change is planned; the CI job line stays identical.

## Review, budget, and sequencing

- Required-check executable code: no docs-only exemption. Plan 6A default is three panelists + judge (~7–9 runs). Sonnet recommends proportional scope **B**: implementer + two independent reviewers (spec/correctness; first-hand mutation/gate re-run), re-review after any fix round, no judge (~5 runs), subject to explicit owner relaxation.
- Family pairing: exclude Anthropic from F21 review (already heavily used and anchored by predicting F21). Suggested pairs: implementer Mistral → OpenAI spec + Google test/mutation; implementer OpenAI → Google + Mistral. Controller must verify the live catalog, extend the owner-adopted family map (currently does not include `codex/gpt-6.1-terra`), and re-pin base before dispatch.
- Charging bucket recommendation: named **F21 / SUB-0008.3 Option A directly-blocking reserve**, separate from TASK-0008 (which is already at 5 reported runs; runs 6+ need named rulings). Minimum allowance recommendation: 5 runs for proportional B; full 6A 7–9. Reported spend is currently 56 provisional; F21 would bring it to about 61–65 pending ledger update.
- No fresh investigator run is recommended: CI log + Codex P1 + local git semantics + RED test + re-probe suffice; the RED test must be preserved.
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
4. Choose review scope B or full 6A; provide seat families/implementer; extend owner-adopted family map to list all selected models (including `codex/gpt-6.1-terra` if used/referenced).
5. Rule that real `main` promotions require a true merge commit, not squash or rebase, if tip condition is adopted.
6. Give fresh authorization for the green probe at that time (draft or ready) and decide whether to reply/resolve Codex thread.
7. Complete the still-pending Option A scope matrix, calendar, expiry, metric/waivers, publication/adoption route for records, F14 template patch, and future allowance procedure before TASK-0097 is dispatched.

## Acceptance criteria for F21

- RED test evidence exists for P1/P2 exact missing-base failure before implementation.
- All P1–P7 and N1–N10 tests pass; existing evalcorpus/ciworkflow suites remain green; mutation proofs fail as listed.
- `go vet`/tests, doclint, governed bootstrap, and full combined gate pass at the reviewed head; no workflow text change unless separately approved.
- Independent reviewers (and judge if 6A) sign off all findings CLOSED; no push/merge without separate owner authorization.
- Fresh green promotion probe completes with recorded checks and is closed unmerged; F17 evidence updated; no production promotion.
