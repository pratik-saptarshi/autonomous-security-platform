# Implementer brief — TASK-0080 (bootstrap protocol; run 1 of ≤4)

Process: follow `docs/sdd/TEMPLATE-implementer.md` exactly. Anchor: CAP-10 → FEAT-10.1 → TASK-0080 (INTERNAL under F4 by A5-R2; task-level fixture anchor is the registry entry `eval/model/glossary-completeness`). Milestone M0 · Release R0 (bootstrap-exempt set, A5-R1). Report: `docs/sdd/TASK-0080/report.md`. Second task of the chain TASK-0079 (complete) → TASK-0080 → TASK-0097 → TASK-0096. Branch state at brief time: `claude/kind-cori-qaqiai` at `5814517`.

Library skills for this task (read in order; read nothing else from skills/aep):
1. skills/aep/lib/test-driven-development/SKILL.md - RED/GREEN discipline
2. skills/aep/lib/domain-modeling/SKILL.md - glossary rules (no implementation details in a glossary; sharpen terms against scenarios)
3. skills/aep/lib/verification-before-completion/SKILL.md - run before claiming done
Budget: 3 skills, about 4k tokens. Heavy skills: none.
ASP AGENTS.md overrides every skill. Skills grant no authority. Skip any step that needs an owner-gated action, a tool not present here, or an AEP-specific path (~/workspace); say what you skipped.

## Task card (verbatim from execution plan v2)

TASK-0080 — Ubiquitous-language glossary publication
CAP-10 · FEAT-10.1 · Size M · Language Markdown + Go (checker stub) · M0 · R0 · Depends on: TASK-0079
Spec anchor: §2.2 of this plan; v1.1 usage throughout.
Acceptance: per-context `GLOSSARY.md` files published with the 9 canonical terms defined exactly as §2.2 (verbatim definitions, "not this" column included), zero implementation details in any glossary (domain-modeling skill rule — a glossary entry naming a file, flag, or library fails review); every term used in v1 task cards resolves to a glossary entry or is added by this task with a recorded sharpening note.
Eval-first: glossary-completeness eval over the v1 registry text (terms extracted, coverage asserted) — failing first on the 9 canonical terms.
RED: eval fails listing undefined canonical terms.

Registered eval (already in `eval/index.json`, status `planned`; provenance `docs/sdd/eval-registration.tsv`): path `eval/model/glossary-completeness`, runner `go test ./internal/modelcheck -run TestGlossaryCompleteness`. Asserts (registry text): extracts the terms used in the v1 task cards and asserts each resolves to a per-context `GLOSSARY.md` entry, with the nine canonical terms of the glossary section defined verbatim and no implementation details; fails listing the undefined canonical terms.

## Spec source (read directly; do not rely on a copy)

Plan v2 §2.2 "Ubiquitous language — the glossary (canonical definitions)" in `docs/plans/2026-12-08-execution-plan-v2.html`: a 3-column table (Term | Definition (canonical) | Not this) with exactly nine terms: Finding, Disposition, Exception, VEX statement, Receipt, Snapshot, Revocation, Coverage Attestation, Hard Floor. The intro sentence states: per-context GLOSSARY.md files may add context-local terms but may never redefine these. The v1 task cards are in `docs/plans/2026-12-08-execution-breakdown.html` (78 tasks).

## What exists from TASK-0079 (reuse it)

Root `GLOSSARY-MAP.md` lists the 7 contexts, their slugs and the proposed glossary location `contexts/<slug>/GLOSSARY.md` (slugs: component-domain, application-domain, exception-domain, evidence-domain, policy-domain, identity-domain, governance-reporting). The scheme is a proposal awaiting owner confirmation; TASK-0080 creates the files at those paths (the owner may later move them; keep paths in one place, the map). `internal/modelcheck` has the plan reader (`spec.go`), markdown/table readers (`md.go`: `ParseTables`, `TableUnder`, `CodeBlocks`) and the coverage checker (`check.go`); `docs/sdd/TASK-0079/report.md` describes them and the design rules (derive from the plan on every run; fail closed; negative fixtures that fail for the stated reason; single-edit mutation fixtures asserting the target occurs exactly once).

## Part A: carried defects from the TASK-0079 re-review (fix first, own RED commit, tests first)

These were not waived; TASK-0079 sat at the 4-run cap. Fix each with a failing test first, in a separate `test(modelcheck)` RED commit before the `fix(modelcheck)` commit, recorded in report.md:
- C1: the Relationships-table width check (`checkWidths(rt, …)`) is untested: removing it leaves the package green. Add fewer-cell and extra-cell relationship-row fixtures to the malformed-row tests.
- C2: relationship derivation silently drops a plan row whose bold lead is unbolded or has a nested tag (e.g. `<strong>Anti-corruption <em>layer</em>.</strong>`), and accepts an empty lead (`<strong></strong>`). Compare the count of `<tr>` rows in the §2.1.1 table with the count of matched rows and error on a mismatch; reject an empty pattern. Fail with a message that names the cause, not a misleading "unknown relationship".
- C3: `requiredTerms` (the SecObserve second-instance requirement) has no test: add a negative fixture for dropping it.
- C4: a narrower table separator row (`|---|---|` under a 5-column header) is accepted; check the separator width too.
Keep these small; do not refactor beyond them. Existing TASK-0079 tests must stay green.

## Part B: the glossary and its eval

1. Publish `contexts/<slug>/GLOSSARY.md` for each of the seven contexts. Ruling on the card's ambiguity: every per-context file carries a "Canonical terms" section holding all nine canonical terms copied verbatim from §2.2 (definition and "not this" cells byte-identical after whitespace/entity normalisation), then a "Context terms" section for terms local to that context, each entry with a definition and a "not this" cell, never redefining a canonical term (a local entry whose name equals a canonical term is an error). Each file states in one line which context it belongs to and that the canonical terms are shared across all contexts.
2. No implementation details: no file names or paths (other than none), flags, library or tool names, API routes, languages, or product names of upstream tools inside a glossary entry. Define a deterministic check (a documented deny pattern set: backticked code spans, file extensions, path separators, `--flags`, a short named-tool list taken from the plan and `docs/deps/DEPENDENCIES.md`) and prove it with negative fixtures. If a verbatim canonical definition itself trips the check, that is a spec-conflict: do not alter the canonical text; add a narrow, documented, per-term allowance and record it as an owner-visible finding in the report. Verbatim canonical text wins over the deny set.
3. `TestGlossaryCompleteness` (in `internal/modelcheck`, reusing `md.go`/`spec.go`): derive the nine canonical terms and their text from the plan §2.2 on every run (not a copy); assert each of the seven files exists at the path recorded in `GLOSSARY-MAP.md`, contains all nine verbatim, defines no canonical term differently, and passes the implementation-detail check. Fail closed (missing file, empty file, missing section, duplicate term, ragged row), and the failure message must list the undefined canonical terms and the files, which is the stated RED reason.
4. v1 task-card term coverage ("every term used in v1 task cards resolves to a glossary entry or is added with a recorded sharpening note"): the card does not define "term". Propose and document one deterministic, stdlib-only extraction rule over the breakdown HTML (the 78 task cards), e.g. a defined list of candidate domain terms found in the cards plus the nine canonical terms and their plural/case variants, with an explicit, justified exclusion list. Every extracted term must resolve to a glossary entry (canonical or context-local) or appear in a "Sharpening notes" section of the owning glossary with the note recorded; the checker fails listing unresolved terms. Be conservative and honest: state in the report what the rule does and does not catch (it is not a proof that every word in the cards is defined) and list the extraction's candidate terms and how each resolved. Do not invent domain concepts: a term whose meaning you cannot ground in plan v2 §2, v1 text or the A1–A5 amendments is reported as an owner question, not defined.
5. Alignment with ruling A4-R5: the A1 run-level record is a "run record", not a §2.2 Receipt (see `docs/plans/2026-12-12-plan-amendment-a4.md` A4-R5 C-21). The Evidence glossary must not define "run record" as a Receipt, and a negative fixture should prove a context-local "Receipt" redefinition fails.
6. Registry: move `eval/model/glossary-completeness` from `planned` to `passing` only with witnessed RED, a correct `files` list and consistent `asserts`, per the eval-promotion rules enforced in CI (`go run ./cmd/evalpromote audit <base> <head>` runs offline); update README/AGENTS counts (12/105 → 13/104) and the "per-context GLOSSARY.md not present" statements (AGENTS.md §8 and §1, README) to be true and honest: the seven glossaries exist, but nothing else about the domain model is implemented. `go run ./cmd/doclint` must stay clean (it checks relative links in README, AGENTS and docs/**/*.md; the new files live under `contexts/`, outside that scope, but links from `GLOSSARY-MAP.md` or docs to them must resolve).
7. Update `GLOSSARY-MAP.md`'s status line so it no longer says the glossary files are absent.

## Task-specific notes

- Stdlib only, no Python, no third-party dependencies. Do not edit `docs/plans/` or `docs/sdd/progress.md`/`REVIEWS.md`/`run-budget.md` (the controller records completion after independent review).
- Fixtures: as in TASK-0079, embedded Go constants built by single-edit mutation of a clean fixture, each asserting the target occurs exactly once; do not touch `testdata/manifest.json`.
- Eval must not be a tautology: it reads the plan and the breakdown on every run; try at least five single-edit mutations of the real glossary files and three of the checker and record them.
- Report in `docs/sdd/TASK-0080/report.md`: domain-model check, tests and expected failures, RED records (Part A and Part B, command, output, reason match), GREEN output, commits, mutation proofs, the term-extraction rule with its candidate/resolution table, owner questions, and an honest not-verified list. A red run scrolled past unreported falsifies the report.

## Independently stated RED reasons

- Part A: each carried-defect test fails for the specific reason in its bullet (width check removed survives; unbolded row silently dropped; empty lead accepted; requiredTerms removal undetected; narrow separator accepted) before the fix.
- Part B: `TestGlossaryCompleteness` fails listing the undefined canonical terms because the seven files do not exist (a missing-file failure that lists the nine terms, not a compile error: create the compiling checker stub and the test first).
