# Implementer brief — TASK-0096 (bootstrap protocol; run 1 of ≤4)

Process: follow `docs/sdd/TEMPLATE-implementer.md` and the new `docs/sdd/templates/brief.md` / `report.md` forms (run `go run ./cmd/sddgate check-brief docs/sdd/TASK-0096/brief.md` and `check-report -repo .` on your own report; they must conform). Anchor: CAP-10 → FEAT-10.5 → TASK-0096 (INTERNAL under F4 by A5-R2; the task-level fixture anchor is the registry entry `eval/model/terminology-lint`). Milestone M0 · Release R0. Report: `docs/sdd/TASK-0096/report.md`. Last task of the chain TASK-0079 (complete) → TASK-0080 (complete) → TASK-0097 (complete) → TASK-0096. Branch state at brief time: `claude/kind-cori-qaqiai` at `793f21b`.

## Library skills

Library skills for this task (read in order; read nothing else from skills/aep):
1. skills/aep/lib/test-driven-development/SKILL.md - RED/GREEN discipline
2. skills/aep/lib/domain-modeling/SKILL.md - glossary terms as identifiers, ACL boundary
3. skills/aep/lib/verification-before-completion/SKILL.md - run before claiming done
Budget: 3 skills, about 4k tokens. Heavy skills: none.
ASP AGENTS.md overrides every skill. Skills grant no authority. Skip any step that needs an owner-gated action, a tool not present here, or an AEP-specific path (~/workspace); say what you skipped.

## Task card (verbatim)

TASK-0096 — Ubiquitous-language lint (terminology gate in CI)
CAP-10 · FEAT-10.5 · Size S · Language Go + Shell-shim · M0 · R0 · Depends on: TASK-0080, TASK-0006
Spec anchor: P-DDD enforcement.
Acceptance: a CI check that fails a change introducing a banned synonym for a canonical term (e.g. "alert" for Finding, "mute" for Exception, "signing" for a bare hash) in code identifiers, event names, or contract schemas — with an allowlist mechanism for upstream-facing strings inside ACL packages only; the check names the glossary term to use instead. Honest-SKIP semantics per the platform's gate convention: not configured ⇒ SKIP is reported as SKIP, never as PASS.
Eval-first: lint fixtures (violating + clean samples) registered first.
RED: violating sample passes the stub lint — watched failing.

## Spec excerpt

Source: TASK-0096 card in `docs/plans/2026-12-08-execution-plan-v2.html` (verbatim below).

TASK-0096 — Ubiquitous-language lint (terminology gate in CI)
CAP-10 · FEAT-10.5 · Size S · Language Go + Shell-shim · M0 · R0 · Depends on: TASK-0080, TASK-0006
Spec anchor: P-DDD enforcement.
Acceptance: a CI check that fails a change introducing a banned synonym for a canonical term (e.g. "alert" for Finding, "mute" for Exception, "signing" for a bare hash) in code identifiers, event names, or contract schemas — with an allowlist mechanism for upstream-facing strings inside ACL packages only; the check names the glossary term to use instead. Honest-SKIP semantics per the platform's gate convention: not configured ⇒ SKIP is reported as SKIP, never as PASS.
Eval-first: lint fixtures (violating + clean samples) registered first.
RED: violating sample passes the stub lint — watched failing.

Registered eval (already in `eval/index.json`, status `planned`; provenance `docs/sdd/eval-registration.tsv`): path `eval/model/terminology-lint`, runner `go test ./internal/modelcheck -run TestTerminologyLint`. Asserts (registry text): violating and clean lint samples: a banned synonym for a canonical term in code identifiers, event names or contract schemas fails and the check names the term to use, the allowlist covers ACL packages only, and not configured reports SKIP rather than PASS.

## Anchor
Feature class: INTERNAL
Fixture anchor: eval/model/terminology-lint

## Eval
Eval id: eval/model/terminology-lint
Eval path: go test ./internal/modelcheck -run TestTerminologyLint
Asserts: violating and clean lint samples; a banned synonym for a canonical term in code identifiers, event names or contract schemas fails and the check names the term to use; the allowlist covers ACL packages only; not configured reports SKIP rather than PASS.

## Independently stated RED reason

Before implementation a compiling stub lint accepts every input: `TestTerminologyLint` must fail because the stub passes a violating sample (a Go identifier `AlertCount` for the canonical term Finding), not because of a compile error or a missing file.

## Domain-model check
Touches the nine canonical glossary terms and their not-this cells (the seven per-context glossary files from TASK-0080) and the ACL boundary of plan v2 section 2.1.1. The implementer states in the report which canonical terms the banned-synonym table covers and grounds every banned word in a glossary not-this cell or in plan v2 section 2. A synonym that cannot be grounded goes to the report as an owner question and stays out of the table. Invariants touched: none of P1 to P10 is changed; the lint only reads.

## Run budget
Run 1 of at most 4 (D2 tripwire: no fifth run without a dated owner ruling in the ledger). Parts: A carried defects, B lint, C CI wiring.

## Part A: carried defects (fix first; own RED commit, tests first)

These were not waived: the tasks that produced them were at the 4-run cap. All are in `internal/modelcheck` (TASK-0080) or in `internal/modelcheck/templates*.go` / `cmd/sddgate` (TASK-0097). Each needs a failing test (or, where the guard already exists untested, a killed mutant) recorded in the report.

From the TASK-0080 re-review:
- S1: a pipe-prefixed line outside any recognised table is invisible to `checkStructure` (hidden prose such as `| config.yaml in Trivy |` passes, between sections or at the end); treat a pipe line outside a recognised table as stray text.
- M10: no test pins that a Sharpening-notes row's term name is scanned for implementation details.
- R1: the hyphenated spelling `run-record` is not recognised by the run-record guard (both tables).
- L1: locked numbers inside context-local definitions are not pinned (budget 15, TTL 30/90 days, five outcomes, 4 h snapshot freshness, 3-year retention, 15-minute revocation): add a check that each such number in the glossaries equals the value in AGENTS.md section 3 (derive from the file, not a copy), so changing 15 to 16 fails. Keep to numbers that appear in the glossaries; report any that appear nowhere.

From the TASK-0097 re-review:
- F1: `sddgate check-*` accepts a symlink hidden before a `..` component (`.../lnk/../brief.md`): reject any `..` element in `check-*` paths.
- F2: the identity guard `identityKey(...) != ""` lets two identical symbol-only identities (e.g. 🤖 and 🤖) pass: fall back to the trimmed `EqualFold` comparison when the key is empty.
- F3 (test gaps; add tests or show killed mutants): `check-*` over a symlinked `docs` or `docs/sdd`; the `reTaskID` digit count (`TASK-00500` refused); the `$` anchor of the review-file pattern (a stray `review-99.md.txt` or `.md~` must not be taken as a review and must not supersede a REJECT); `-card-file` symlink/FIFO/size; the read-length cap; RED equal to the base commit; the `\b` in the TODO rule.
- F4: the `//go:build unix` tag covers platform-neutral tests in `templates_round1_test.go`: move only the symlink and FIFO tests behind the tag.
- F5: the report text says a BOM is refused only incidentally, but a BOM before a `# ` title line is accepted (correct the TASK-0097 report only via a dated addendum section appended to it; do not rewrite history); and the generator can emit a brief over the 1 MiB cap its own checker refuses (make the generator refuse to write one).
Do not touch the other Minors recorded in the ledger (stop-word list, deny-set case-sensitivity, exit-code documentation, TOCTOU).

## Part B: the lint

Build a lint in `internal/modelcheck` (the registered runner path), stdlib only, plus a CLI `cmd/termlint` (thin; logic in the package). Requirements:
1. **Banned-synonym table** as data, `contexts/terminology.tsv` (or a documented equivalent): banned word, canonical term, grounding (the glossary entry or plan section that makes it banned). Seed it with the three examples the card names ("alert" → Finding; "mute" → Exception; "signing" used for a bare hash → Receipt/Snapshot distinction: be careful, see below) and with the "not this" words from the nine canonical rows (issue, vulnerability-in-the-abstract, suppression, mute, ignore, log line, scan report, live query, database dump, edit, deletion, ...) ONLY where each is grounded and unambiguous as an identifier fragment; the checker validates that every canonical term in the table exists in the glossaries (derived from the plan §2.2 on every run). Context-sensitive words ("signing" is a legitimate noun for the Signing Service and verb "signing" is canonical English for P3): encode the rule precisely (for example flag identifiers where `Sign`/`Signing` stands for a bare hash such as `SigningDigest`, `SigningOf`), explain the rule in the report, and test both the violating and the clean forms; if you cannot ground a narrow rule, put it in the report as an owner question and leave it out.
2. **Scan targets**: Go identifiers (use `go/parser` and `go/ast`: declared identifiers only, not comments or string literals, split on CamelCase/snake boundaries), event names and contract schemas (`*.schema.json` and an events catalogue file, when present). Roots are configured in a small config file in the repo (e.g. `eval/terminology/config.json`); the platform directories today (`kernel`, `control-plane`, `gateway`) hold stubs and the build-lane tooling in `internal/` and `cmd/` is NOT platform code: do not scan it unless the config says so; the config must say so explicitly for platform roots only.
3. **Allowlist**: entries are path-prefixed and each requires a reason; an entry is valid ONLY for a directory that is an ACL package (define precisely, for example a path element named `acl`); an entry for any other path is a configuration error that fails the lint. The allowlist exempts the upstream-facing banned word only inside that package. Test: the same violating identifier is allowed inside an `acl` package and refused outside it, and an allowlist entry outside an ACL package is rejected.
4. **Messages** name the glossary term to use: `file:line: identifier "AlertCount" uses "alert"; use the glossary term "Finding" (contexts/...)`. Automation branches on the exit code only.
5. **Honest SKIP**: not configured (no config file, or no scan target files found under the configured roots, or no table) ⇒ the lint prints `SKIP: terminology-lint: <reason>` and exits with the gate convention for SKIP (see `control-plane/cmd/bootgate` doc comment and how `policy-delta` is run in `.github/workflows/ci.yml` via `scripts/ci/bootgate.sh`; reuse that convention, do not invent a new one). A SKIP is never printed as PASS and never counted as one; zero scanned identifiers is SKIP, not PASS. Violations ⇒ FAIL exit; a clean scan of at least one target ⇒ PASS.
6. Fixtures embedded as Go constants (and a temporary directory tree built in the test for the file-system parts): violating and clean samples for each target kind; each negative a single-edit mutation of a clean sample asserting the target occurs exactly once; fail-closed on malformed table/config, unreadable files, symlinks (refuse), oversize files, unparsable Go (report as a finding, not a skip), duplicate table rows, a table row whose canonical term is not in the glossaries, a banned word that is itself a canonical term or a prefix collision (e.g. `finding` inside `Findings` must not be flagged; `alert` inside `Alerting` must; whole-fragment matching, tested), and case/CamelCase/snake variants.

## Part C: CI wiring (gate-touching: an independent recorded review is mandatory, D4)

Add a CI job `terminology-lint` to `.github/workflows/ci.yml` that builds `cmd/termlint` and runs it through `scripts/ci/` shim(s) in the same style as `policy-delta`, as a REPORTED-ONLY job at first (SKIP is printed as SKIP; a FAIL blocks): add it to `ci-required`'s `needs`, to the `-reported` list, and update `internal/ciworkflow` (job list, reportedOnly, step assertions, assertions that SKIP is never PASS) test-first with its own RED record. Update `docs/deps/REQUIRED-CHECKS.md` (the job set, honest status: reported-only, SKIP until the platform roots contain Go code) and the CI job count in `AGENTS.md` §1 (16 → 17) and README if present. Do not weaken any existing ciworkflow assertion. The shell shim holds no logic. State plainly in the report that the job has never run on GitHub (it cannot until a PR runs it).

## Task-specific notes

- Stdlib only, no Python, no third-party dependencies. Do not edit `docs/plans/` or `docs/sdd/progress.md`, `REVIEWS.md`, `run-budget.md` (the controller records completion after independent review). The TASK-0097 report may receive only the dated addendum named in Part A F5.
- Registry: move `eval/model/terminology-lint` from `planned` to `passing` only with witnessed RED, a correct `files` list and consistent `asserts`, per the eval-promotion rules (`go run ./cmd/evalpromote audit <base> <head>` offline); update README and AGENTS counts (14/103 → 15/102) and mention `cmd/termlint`, the table and the config honestly in AGENTS.md §1 and §9. `go run ./cmd/doclint` stays clean.
- Mutations: at least 14 single-edit mutants of the lint (table loader, matcher, ACL allowlist validation, SKIP logic, exit codes) and of Part A fixes, recorded in the report. Honest limits to state: lexical matching cannot see semantic synonyms; the lint covers declared Go identifiers, not comments or strings; event-name and schema scanning has no real inputs today and is tested on fixtures only; the platform roots are stubs so the CI job SKIPs today.
- Run the full gates and show real output: `go test -count=1 ./...` (expect only the root-only skillindex failure), `go vet ./...`, `gofmt -l .`, `go run ./cmd/doclint`, `go run ./cmd/vendorpin verify -all`, `go run ./cmd/skillindex verify`, `go run ./cmd/evalpromote audit <base> HEAD`, `shellcheck -S warning` on any shell you touch if shellcheck exists (say if it does not), and `bash scripts/eval/bootstrap.sh` in the background (over two minutes; expect exactly one failure, the pre-existing root-only skillindex TestBuildFailureKeepsPreviousOutput, uid 0 sandbox).
- Report in `docs/sdd/TASK-0096/report.md` using the report template: domain-model check, tests and expected failures, RED records for Parts A, B and C (command, output, reason match), GREEN output, commits (with `RED commit:` and `GREEN commits:` lines so `sddgate check-report -repo .` can check ancestry), mutation proofs, the banned-synonym table with each entry's grounding, owner questions, and an honest not-verified list.
