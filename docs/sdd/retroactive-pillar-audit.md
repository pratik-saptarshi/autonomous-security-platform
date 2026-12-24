# Retroactive pillar audit of the bootstrap set (TASK-0097, Part C)

Execution plan v2 §6 requires the pillar templates to be applied retroactively, at TASK-0097's completion, to the bootstrap tasks' briefs, reports and ledger lines, and any gap to be filed as a defect against the affected task, never waived. This file is that pass. **It is a finding, not a failure of TASK-0097.** Nothing in the audited tasks' briefs, reports or in `docs/sdd/progress.md` was edited to make them pass, and no gap is waived.

Run by TASK-0097 at the commit that adds this file, with `sddgate` built from `cmd/sddgate`:

```
go build -o sddgate ./cmd/sddgate
./sddgate check-brief  docs/sdd/TASK-NNNN/brief.md
./sddgate check-report -repo . docs/sdd/TASK-NNNN/report.md
ls docs/sdd/TASK-NNNN/review-*.md
```

Set audited: TASK-0001–0008, TASK-0079, TASK-0080 (v2 §6; A5-R1). Bootstrap set is closed. Not audited: TASK-0097 itself (its brief passes `check-brief`; its report and reviews are checked at completion), TASK-0106–0114 (build-lane tasks outside the set).

## How to read the result

- **Result is against today's template form.** The templates were written after these artifacts. A "missing section" often means the content sits under a different heading (for example `## GREEN` instead of `## GREEN record`, or `## Tests and expected failures (RED)` instead of `## RED record`) or in prose with no keyed lines, not that the content is absent. The validator checks presence and form, not truth, and cannot tell the two apart. Each gap is therefore filed as a defect either way; the controller (or the task's next fix round) decides whether a defect is closed by moving existing text under the template's headings or by supplying content that does not exist.
- **Every one of the 20 brief and report artifacts is refused; 0 pass.** All ten tasks lack a conforming review artifact (see below). No file failed to parse.
- The report check also verifies RED/GREEN hashes against git. Because no audited report has a `RED commit:` / `GREEN commits:` line in the template form, the git ancestry check did not run for any of them (it needs those lines); whether each task's RED precedes its GREEN is therefore **not** established by this audit.

## Per-task, per-artifact results (real validator output)

| Task | Artifact | Result | Exact gaps reported by the validator |
|---|---|---|---|
| TASK-0001 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Independently stated RED reason"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0001 | report | **refused** (exit 1) | section "RED record": missing field "Reason-match verdict:"; section "GREEN record": missing field "GREEN command:"; section "GREEN record": missing field "Full-suite command:"; section "GREEN record": missing field "Full-suite result:"; section "Commits": missing field "RED commit:"; section "Commits": missing field "GREEN commits:";  |
| TASK-0001 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0002 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0002 | report | **refused** (exit 1) | section "RED record": missing field "Reason-match verdict:"; missing section "GREEN record"; section "Commits": missing field "RED commit:"; section "Commits": missing field "GREEN commits:";  |
| TASK-0002 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0003 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0003 | report | **refused** (exit 1) | missing section "RED record"; missing section "GREEN record"; missing section "Commits"; missing section "Not verified";  |
| TASK-0003 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0004 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0004 | report | **refused** (exit 1) | missing section "RED record"; missing section "GREEN record"; missing section "Commits";  |
| TASK-0004 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0005 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0005 | report | **refused** (exit 1) | missing section "RED record"; missing section "GREEN record"; missing section "Commits";  |
| TASK-0005 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0006 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0006 | report | **refused** (exit 1) | section "RED record": missing field "Command:"; section "RED record": missing field "Reason-match verdict:"; section "GREEN record": missing field "GREEN command:"; section "GREEN record": missing field "Full-suite command:"; section "GREEN record": missing field "Full-suite result:"; missing section "Commits";  |
| TASK-0006 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0007 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0007 | report | **refused** (exit 1) | missing section "Domain-model check"; missing section "RED record"; missing section "GREEN record"; missing section "Commits"; missing section "Not verified";  |
| TASK-0007 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0008 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0008 | report | **refused** (exit 1) | section "RED record": missing field "Command:"; section "RED record": missing field "Reason-match verdict:"; missing section "GREEN record"; missing section "Commits";  |
| TASK-0008 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0079 | brief | **refused** (exit 1) | section "Spec excerpt": missing field "Source:"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0079 | report | **refused** (exit 1) | section "RED record": missing field "Reason-match verdict:"; missing section "GREEN record"; missing section "Commits";  |
| TASK-0079 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |
| TASK-0080 | brief | **refused** (exit 1) | missing section "Spec excerpt"; missing section "Anchor"; missing section "Eval"; missing section "Domain-model check"; missing section "Library skills"; missing section "Run budget";  |
| TASK-0080 | report | **refused** (exit 1) | missing section "RED record"; missing section "GREEN record"; missing section "Commits";  |
| TASK-0080 | review | **absent** | no review-<n>.md; the review is condensed in docs/sdd/REVIEWS.md and the ledger row |

## Reviews

No bootstrap task has a `docs/sdd/TASK-XXXX/review-<n>.md`. Their independent reviews were condensed into `docs/sdd/REVIEWS.md` and the `docs/sdd/progress.md` rows before the review template existed. Reviewer identity and seat are, for several tasks, recorded in the ledger as "not preserved (reconstructed, not authenticated)" (TASK-0001, TASK-0006) or as a same-family note (TASK-0079, TASK-0080). A review file cannot be fabricated retroactively without inventing a verdict record, so the gap stays open as a defect on each task; the owner decides whether `REVIEWS.md` entries are accepted as the review record for the bootstrap set (owner question 2 in the TASK-0097 report).

## Ledger lines

Required form (`docs/sdd/templates/ledger-line.md`): `Task <N>: complete (commits <base7>..<head7>, review clean)`. Checked by grep against the `docs/sdd/progress.md` row of each task:

| Task | Ledger completion line | Form |
|---|---|---|
| TASK-0001 | closed under the D6 ruling; no `Task 0001: complete (...)` line (history commits 750f24d..36a05b1 in prose) | not in form |
| TASK-0002 | `Task 0002: complete (commits 840acf6..641aa71, review clean)` | conforms |
| TASK-0003 | `Task 0003: complete (commits efc9ecb..d68d7d4, review APPROVE)` | not in form (review wording) |
| TASK-0004 | `Task 0004: complete (commits a58f319..4c5b1a6, final review APPROVE WITH NOTES)` | not in form (review wording) |
| TASK-0005 | `Task 0005: complete (pre-restack commits aaf62da..59a05b5, rewritten by D1 restack to 7782a7c..7bcda7b; merged as bde310e; final review APPROVE WITH NOTES)` | not in form (two ranges, restack) |
| TASK-0006 | `Task 0006: complete (commits cd600c2..86b7cd3, review APPROVE)` | not in form (review wording) |
| TASK-0007 | status "in progress" (reopened 2026-12-13); history line `Task 0007: complete (commits e18e9d4..fa57b6b, review PASS/PASS, no Critical)` | not in form, and not complete |
| TASK-0008 | status "in progress" (reopened 2026-12-13); history line `Task 0008: complete (commits f015b9a..3fd1e14, review APPROVE)` | not in form, and not complete |
| TASK-0079 | "Complete 2026-12-20 (commits 7085aa7..3963aac; ...)" | not in form (no `Task N: complete (...)` line) |
| TASK-0080 | "Complete 2026-12-20 (commits 105eeb6..bab9698; ...)" | not in form (no `Task N: complete (...)` line) |

Only TASK-0002 conforms. The ledger helper would also refuse every one of these tasks today, because none has a conforming brief, report and review.

## Defects to file against each task (one line each; for the controller)

| Task | Defect |
|---|---|
| TASK-0001 | brief lacks Spec excerpt, Anchor, Eval, RED reason, Domain-model check, Library skills, Run budget sections; report has no Reason-match verdict, GREEN command/suite lines or RED/GREEN commit lines in template form; no review-<n>.md; ledger line not in form |
| TASK-0002 | brief lacks Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks Reason-match verdict, a `GREEN record` section and RED/GREEN commit lines; no review-<n>.md |
| TASK-0003 | brief lacks Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks RED record, GREEN record, Commits and Not verified sections under the template headings; no review-<n>.md; ledger line wording |
| TASK-0004 | brief lacks Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks RED record, GREEN record and Commits sections; no review-<n>.md (six review rounds exist only in REVIEWS.md); ledger line wording |
| TASK-0005 | brief lacks Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks RED record, GREEN record and Commits sections; no review-<n>.md; ledger line has two ranges |
| TASK-0006 | brief lacks Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks RED command and reason-match verdict, GREEN lines and a Commits section; no review-<n>.md; ledger line wording; `fix-round-3.md` is a non-template artifact |
| TASK-0007 | brief lacks Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks Domain-model check, RED record, GREEN record, Commits and Not verified sections; no review-<n>.md; task is reopened (SUB-0007.1, SUB-0007.3 open) |
| TASK-0008 | brief lacks Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks RED command and reason-match verdict, GREEN record and Commits sections; no review-<n>.md; task is reopened (SUB-0008.2, SUB-0008.3 open); `evals-extract.tsv` is a non-template artifact |
| TASK-0079 | brief lacks Source line in the Spec excerpt, and Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks Reason-match verdict, GREEN record and Commits sections; no review-<n>.md; ledger line not in form |
| TASK-0080 | brief lacks Spec excerpt, Anchor, Eval, Domain-model check, Library skills, Run budget; report lacks RED record, GREEN record and Commits sections (content exists under other headings, e.g. Part B RED record); no review-<n>.md; ledger line not in form |

## Parsing and coverage notes

- No bootstrap task directory failed to parse; every `brief.md` and `report.md` exists.
- Non-template files found in the set: `docs/sdd/TASK-0006/fix-round-3.md`, `docs/sdd/TASK-0008/evals-extract.tsv`. The templates do not cover them; they are listed, not audited.
- The audit cannot check that a RED run "failed for the stated reason" or that a recorded run is real; it checks form only.
