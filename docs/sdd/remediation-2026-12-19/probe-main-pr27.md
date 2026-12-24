# Main-promotion probe PR #27 — observed result

- URL: https://github.com/pratik-saptarshi/autonomous-security-platform/pull/27
- Head: develop @ e6c8f14c5ee40e67c1cd82d76dba1a85628b9d1f
- Base: main @ c94b7dce977497bb7855940814b2d32eb916cf7d
- Created: 2026-12-20T06:33Z (approx) under owner instruction "Authorize probe PR".
- Purpose: exercise protected develop→main path; close unmerged after checks and any reviews.

## Observed eval-promotion failure (commit e6c8f14)

Workflow job log (run 50591772477, job 156107059867):

```
evalpromote: base c94b7dce977497bb7855940814b2d32eb916cf7d: git show c94b7dce977497bb7855940814b2d32eb916cf7d:eval/index.json: exit status 128: fatal: path 'eval/index.json' exists on disk, but not in 'c94b7dce977497bb7855940814b2d32eb916cf7d'
Process completed with exit code 2.
```

This confirms the candidate finding predicted by Sonnet 5.5 from source inspection: the eval-promotion audit assumes the base revision has eval/index.json. At the first promotion from main's initial commit (no eval/index.json), the audit exits 2 and blocks ci-required before a real promotion can pass. Actual proof: log-verified from GitHub Actions job log. No production promotion occurred.

## Check/review state at first inspection

- Checks: 13 passed, 4 pending (bootstrap-eval, skills-verify, go-checks, cross-runner-compare), 1 failed (eval-promotion), ci-required skipped at snapshot.
- Sourcery review: skipped/COMMENTED "too large to review" (499 files).
- Codex code review: running at e6c8f14; no findings/threads yet.
- Auto-merge disabled; PR open.
- Body matched independently approved draft exactly (outgoing-text-gate Step 7 verified via diff).

## Final result

- All checks finished on e6c8f14: 16 passed, 2 failed (eval-promotion and ci-required), 0 pending.
- Codex code review completed at e6c8f14 with has_any_findings=true, has_unresolved_findings=true; P1 finding recorded above.
- Sourcery review skipped (too large).
- PR #27 closed unmerged by controller as authorized; verification readback state=closed at head e6c8f14. Auto-merge remained disabled; no production promotion occurred.
- The probe demonstrated both protections: promotion-guard passed the develop→main source check, and ci-required blocked on the eval-promotion failure. It also exposed the initial-base-registry defect as a log-verified finding corroborated by Codex P1.
- Watch removed after closure.

## Codex review finding (P1)

- Review comment: https://github.com/pratik-saptarshi/autonomous-security-platform/pull/27#pullrequestreview-6428765513
- Thread: https://github.com/pratik-saptarshi/autonomous-security-platform/pull/27#discussion_r4991747713
- File: internal/evalcorpus/promote_run.go:89
- Codex P1: "Handle initial registry creation in the promotion audit". Merge base c94b7dc has no eval/index.json; requiring a base registry errors before auditing entries even though this change introduces both registry and implementation files. Recommend treating a genuinely absent base registry as initial registration while still rejecting malformed registries/read failures.
- This independently corroborates the log-verified eval-promotion failure and elevates the missing-base-registry defect to an external reviewer finding. It is parked for owner triage; not fixed on probe PR.
