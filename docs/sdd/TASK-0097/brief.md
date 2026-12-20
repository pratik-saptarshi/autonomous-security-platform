# Implementer brief — TASK-0097 (bootstrap protocol; run 1 of ≤4)

Process: follow `docs/sdd/TEMPLATE-implementer.md` exactly. Anchor: CAP-10 → FEAT-10.5 → TASK-0097 (INTERNAL under F4 by A5-R2; the task-level fixture anchor is the registry entry `eval/model/pillar-template-conformance`). Milestone M0 · Release R0 (TASK-0097 applies its templates retroactively to the bootstrap set TASK-0001–0008, 0079, 0080; v2 §6, A5-R1). Report: `docs/sdd/TASK-0097/report.md`. Third task of the chain TASK-0079 (complete) → TASK-0080 (complete) → TASK-0097 → TASK-0096. Branch state at brief time: `claude/kind-cori-qaqiai` at `7de7cd4`.

Library skills for this task (read in order; read nothing else from skills/aep):
1. skills/aep/lib/test-driven-development/SKILL.md - RED/GREEN discipline
2. skills/aep/lib/verification-before-completion/SKILL.md - run before claiming done
3. skills/aep/lib/different-family-reviewer/SKILL.md - what a review artifact must record (the reviewer-template field list)
Budget: 3 skills, about 4k tokens. Heavy skills: none.
ASP AGENTS.md overrides every skill. Skills grant no authority. Skip any step that needs an owner-gated action, a tool not present here, or an AEP-specific path (~/workspace); say what you skipped.

## Task card (verbatim from execution plan v2)

TASK-0097 — Pillar-gate wiring: model-check & review templates in the SDD loop
CAP-10 · FEAT-10.5 · Size S · Language Go + Shell-shim · M0 · R0 · Depends on: TASK-0079, TASK-0008 · Precedes: TASK-0009–0078 (method gate; bootstrap set exempt — §6)
Spec anchor: §1 charter; §4 loop.
Acceptance: the SDD workspace templates (implementer brief, task report, reviewer brief, ledger) carry the five pillar checks as mandatory fields — a brief cannot be generated without a spec excerpt + story anchor (for a task under an INTERNAL feature, the task-level fixture anchor stands in for the story anchor — §1 P-SPEC exception), a report cannot be filed without the eval failing-run record and RED/GREEN evidence, a review cannot be filed without separate spec-compliance and quality verdicts and the domain-model check result; the ledger completion helper refuses a completion line whose task lacks all three artifacts.
Eval-first: template-conformance fixtures (complete + pillar-missing briefs/reports) first.
RED: a brief missing its spec excerpt is accepted by the stub generator — watched failing.

Registered eval (already in `eval/index.json`, status `planned`; provenance `docs/sdd/eval-registration.tsv`): path `eval/model/pillar-template-conformance`, runner `go test ./internal/modelcheck -run TestTemplateConformance`. Asserts (registry text): template-conformance fixtures (complete and pillar-missing briefs, reports and reviews): a brief without a spec excerpt and anchor, a report without the eval failing-run record and RED/GREEN evidence, or a review without separate spec and compliance verdicts is refused by the generator or the ledger completion helper.

## Spec source (read directly; do not rely on a copy)

`docs/plans/2026-12-08-execution-plan-v2.html`: §1 (five-pillar charter and gates), §4 (the ten-step per-task loop, §4.1 reviewer rejection criteria per pillar), §6 (bootstrap protocol: eval-first and TDD apply in full; every run receipted by the controller; at TASK-0097's completion the pillar templates are applied retroactively to the bootstrap tasks' briefs, reports and ledger lines, and any gap the retroactive pass finds is filed as a defect against the affected task, never waived; the bootstrap set is closed). Existing process text: `docs/sdd/TEMPLATE-implementer.md` (the implementer template), `docs/sdd/progress.md` (the ledger; completion line form `Task <N>: complete (commits <base7>..<head7>, review clean)`), `docs/sdd/REVIEWS.md`, `docs/sdd/TASK-*/brief.md` and `report.md` (real examples), `docs/sdd/TASK-0079/report.md` and `docs/sdd/TASK-0080/report.md` (the most structured reports). `AGENTS.md` §6 states the INTERNAL-feature fixture-anchor exception.

## What to build (Go, stdlib only; thin shell shim only if needed)

1. **Templates** under `docs/sdd/templates/`: `brief.md`, `report.md`, `review.md` (the reviewer brief/record) and `ledger-line.md` (or a documented ledger completion form). Each carries the five pillar checks as mandatory fields. Mandatory field = a required heading with non-empty, non-placeholder content (define "placeholder" precisely and test it: empty, `TODO`, `TBD`, `<...>`, `...`, `N/A` without a reason). Field sets (the implementer may refine names, but each item below must be a mandatory field and a fixture must remove it):
   - Brief: task card (verbatim), spec excerpt (verbatim, with its source), anchor (a story id `US-<cap>.<n>` or, for a task under an INTERNAL feature, a named task-level fixture anchor, with the feature class stated), eval id and path, the independently stated RED reason, the domain-model-check requirement, the library-skills pack record, and the run budget line.
   - Report: the eval failing-run record (command, output, reason-match verdict) recorded BEFORE implementation, RED commit hash and GREEN commit hash(es) with RED strictly an ancestor of GREEN, the domain-model-check answer, the full-suite run with its result, commit list, and an honest not-verified list.
   - Review (one file per review round, `docs/sdd/TASK-XXXX/review-<n>.md`): reviewer identity and model family, implementer identity (reviewer must differ: P-SDD), SEPARATE spec-compliance verdict and code-quality verdict (each APPROVE / APPROVE WITH CORRECTIONS / REJECT; a single merged 'looks good' is refused), the domain-model-check result, findings with severity, and the not-verified list.
   - Ledger completion: the completion line form above, naming the commit range.
2. **Validators** in `internal/modelcheck` (the registered runner path), reusing `md.go`: validate a brief, a report and a review against the templates, failing closed and naming the missing field. A brief for an INTERNAL-feature task accepts a named task-level fixture anchor in place of a story anchor only when the brief states the feature class INTERNAL; any other task needs a story id. The validators must also check the report's RED and GREEN hashes: they must exist in git and RED must be an ancestor of GREEN (use `git` via os/exec; fail closed with a clear message if git is unavailable, the repository is shallow or a hash is unknown; tests must use a temporary git repository they create themselves, not the real history).
3. **Generator and ledger helper** as a small CLI `cmd/sddgate` with subcommands: `brief` (refuses to write a brief unless given a spec excerpt and an anchor; writes from the template otherwise), `check-brief|check-report|check-review <path>` (exit non-zero with the missing fields), and `complete -task TASK-XXXX -base <sha> -head <sha>` (the ledger completion helper: refuses unless `docs/sdd/TASK-XXXX/` holds a conforming brief, a conforming report and at least one conforming review whose latest spec-compliance and code-quality verdicts are not REJECT, and the commit range exists; on success it PRINTS the completion line and does not edit the ledger itself). Exit codes: 0 ok, 1 refused, 2 usage/execution error; message text is for humans only. Honest-SKIP semantics: a missing templates directory or an unconfigured run is reported as SKIP only where the brief says so; here, refusals are refusals, never SKIP-as-pass.
4. **Retroactive pass (Part C)** per v2 §6: run the validators over the bootstrap set (TASK-0001–0008, TASK-0079, TASK-0080) and record the real output in `docs/sdd/retroactive-pillar-audit.md`: one row per task and artifact (brief, report, review) with pass or the exact missing field. Do NOT edit those tasks' existing briefs, reports or the ledger to make them pass, and do NOT waive any gap: every gap is listed as a defect against its task, with a one-line description, for the controller to file. Expect many gaps (review artifacts do not exist for those tasks; reviews were condensed into `docs/sdd/REVIEWS.md`): say so plainly; the audit is a finding, not a failure of this task. Also list any task directory the audit could not parse.
5. **Dogfood**: TASK-0097's own brief must pass `check-brief` (fix the brief only by adding the missing fields in a separate small commit if the validator finds a gap; report it). Its report must pass `check-report` at completion; the review files for TASK-0097 are written by the controller after review.
6. Registry: move `eval/model/pillar-template-conformance` from `planned` to `passing` only with witnessed RED, a correct `files` list and consistent `asserts`, per the eval-promotion rules enforced in CI (`go run ./cmd/evalpromote audit <base> <head>` runs offline); update README and AGENTS.md counts (13/104 → 14/103) and mention the new `cmd/sddgate` and `docs/sdd/templates/` honestly in AGENTS.md §1 and §9 (it is a build-lane governance tool; no platform functionality). `go run ./cmd/doclint` must stay clean (it covers docs/**/*.md links). The CI shape test `internal/ciworkflow` must stay green; do NOT add a CI job in this task (wiring `sddgate` into CI is an owner decision; say so in the report).

## Task-specific notes

- Stdlib only, no Python, no third-party dependencies. Do not edit `docs/plans/` or `docs/sdd/progress.md`, `REVIEWS.md` or `run-budget.md` (the controller records completion after independent review). The templates and the audit file are new files and are in scope.
- Fixtures: embedded Go constants (single-edit mutations of a complete fixture, each asserting the target occurs exactly once) plus a temporary git repository built in the test for the ancestry check; do not touch `testdata/manifest.json`.
- The eval must not be a tautology: each mandatory field has a fixture that removes it and fails for that field, and the complete fixture passes. Include fixtures for: brief without spec excerpt; brief without anchor; INTERNAL brief with fixture anchor (passes) and non-INTERNAL brief with only a fixture anchor (refused); report without failing-run record; report with the failing-run record but no RED hash; report whose RED is not an ancestor of GREEN; report with an unknown hash; review with a merged verdict; review with only one of the two verdicts; review without the domain-model-check result; review where reviewer equals implementer; `complete` with a missing artifact, with a REJECT verdict, with an unknown commit range; placeholder text in each field.
- Run at least 10 single-edit mutations of the validators and the helper and record them. Honest limits to state: the validators check presence and form, not truth (a fabricated failing-run record passes); the ancestry check proves order, not that the RED run failed for the stated reason; reviewer identity is self-declared text.
- Report in `docs/sdd/TASK-0097/report.md`: domain-model check, tests and expected failures, RED record (command, output, reason match to 'a brief missing its spec excerpt is accepted by the stub generator'), GREEN output, commits, mutation proofs, the retroactive audit result summary, owner questions, and an honest not-verified list.

## Independently stated RED reason

Before implementation `internal/modelcheck` has no template validator and `cmd/sddgate` does not exist. Create a compiling stub validator/generator that accepts everything (and the failing eval) FIRST: `TestTemplateConformance` must fail because the stub accepts a brief missing its spec excerpt (and the other pillar-missing fixtures), not because of a compile error.

## Spec excerpt
Source: docs/plans/2026-12-08-execution-plan-v2.html, TASK-0097 card (Acceptance), quoted again in the task card above
> Acceptance: the SDD workspace templates (implementer brief, task report, reviewer brief, ledger) carry the five pillar checks as mandatory fields — a brief cannot be generated without a spec excerpt + story anchor (for a task under an INTERNAL feature, the task-level fixture anchor stands in for the story anchor — §1 P-SPEC exception), a report cannot be filed without the eval failing-run record and RED/GREEN evidence, a review cannot be filed without separate spec-compliance and quality verdicts and the domain-model check result; the ledger completion helper refuses a completion line whose task lacks all three artifacts.

## Anchor
Feature class: INTERNAL
Fixture anchor: eval/model/pillar-template-conformance

## Eval
Eval id: eval/model/pillar-template-conformance
Eval path: go test ./internal/modelcheck -run TestTemplateConformance

## Domain-model check
Documentation and build-lane tooling only: no glossary term, aggregate or context boundary is introduced beyond the SDD process words; state the answer in the report.

## Library skills
Pack recorded above ("Library skills for this task"): test-driven-development, verification-before-completion, different-family-reviewer; about 4k tokens.

## Run budget
Run 1 of at most 4 (hard cap of 4 agent runs including reviews).
