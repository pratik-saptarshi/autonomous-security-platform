# TASK-0080 report — glossary publication (implementer run 1)

Library skills read (pack from the brief): test-driven-development, domain-modeling, verification-before-completion. Nothing owner-gated skipped; no AEP-specific paths used.

## Part A — carried defects C1–C4: RED record

Tests: `internal/modelcheck/carried_test.go` (names start `TestContextCoverage`). Command: `go test -count=1 ./internal/modelcheck` before any fix:

```
--- FAIL: TestContextCoverageRelationshipLeadDefects (0.00s)
    --- FAIL: TestContextCoverageRelationshipLeadDefects/unbolded_lead (0.00s)
        carried_test.go:42: LoadSpec accepted a relationship row it could not read
    --- FAIL: TestContextCoverageRelationshipLeadDefects/nested_tag_in_lead (0.00s)
        carried_test.go:42: LoadSpec accepted a relationship row it could not read
    --- FAIL: TestContextCoverageRelationshipLeadDefects/empty_lead (0.00s)
        carried_test.go:42: LoadSpec accepted a relationship row it could not read
--- FAIL: TestContextCoverageSeparatorWidth (0.00s)
    --- FAIL: TestContextCoverageSeparatorWidth/narrow_separator (0.00s)
        carried_test.go:70: want a separator-width error, got []
    --- FAIL: TestContextCoverageSeparatorWidth/wide_separator (0.00s)
        carried_test.go:70: want a separator-width error, got []
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.014s
FAIL
```

- C2 (three variants) and C4 (two variants) fail for their stated reasons: LoadSpec accepts a row it cannot read; a narrow/wide separator is accepted.
- C1 and C3 passed on first run (the guards exist; they were untested). Suspect, so mutation-proved: with the guard disabled the new test fails.

C1 mutant (relationships `checkWidths` call removed):
```
--- FAIL: TestContextCoverageRelationshipRowWidths (0.00s)
    --- FAIL: TestContextCoverageRelationshipRowWidths/relationship_row_with_fewer_cells (0.00s)
        carried_test.go:23: want an error containing "Relationships table row 3 has 2 cells, want 3", got []
    --- FAIL: TestContextCoverageRelationshipRowWidths/relationship_row_with_an_extra_cell (0.00s)
        carried_test.go:23: want an error containing "Relationships table row 3 has 4 cells, want 3", got []
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.003s
FAIL
```
C3 mutant (`requiredTerms` loop made empty):
```
--- FAIL: TestContextCoverageRequiredTermsDropped (0.00s)
    carried_test.go:55: dropping the second-instance requirement went undetected: []
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.002s
FAIL
```
Both mutants were reverted (check.go restored byte-identically).

## Part A — GREEN

Fix: `md.go` records the separator-row cell count (`Table.SepCells`); `checkWidths` rejects a separator whose width differs from the header ("<label> table separator has N cells, want M"); `LoadSpec` counts the §2.1.1 `<tr><td` rows, errors when the count differs from the rows with a plain bold lead ("N table rows but only M have a plain bold pattern lead") and rejects an empty lead ("empty pattern lead"). `go test -count=1 ./internal/modelcheck` is green (all TASK-0079 tests plus the new ones).

## Part B — RED record

Files in the RED commit: `internal/modelcheck/glossary.go` (compiling stub: types plus functions that return zero values and check nothing), `glossary_test.go`, `glossary_fixtures_test.go`. No glossary file and no checker logic exist. Every test name starts `TestGlossaryCompleteness` so the registered runner executes all of them.

| Test | Expected failure against the stub |
|---|---|
| `TestGlossaryCompleteness` (real glossaries vs real plan, breakdown, map) | the stated RED reason: "undefined canonical terms [the nine] : 7 glossary files missing: [paths]". The nine names come from a test-side regexp over plan §2.2, independent of the checker. It then also fails "spec has 0 canonical terms …" because the stub derives nothing. |
| `…SpecDerivation`, `…SpecAndSourceMutations`, `…ExtractionRule`, `…ImplementationDetailCheck` | the stub derives and detects nothing |
| `…NegativeFixtures` (31 cases) | fail with "no fixture file …" (the stub spec has no contexts, so the clean fixture set is empty) or "defective glossary set accepted". This is a stub artefact, not each case's own reason; each case's own reason is proved at GREEN. |
| `…CleanFixturePasses` | passes vacuously against the stub (as TASK-0079's did); meaningful at GREEN because the negatives and the real set go through the same checker. |

Command: `go test -count=1 ./internal/modelcheck -run TestGlossaryCompleteness` (Go 1.27.5). 54 `--- FAIL` lines in all; the top-level summary and the eval-of-record lines:

```
--- FAIL: TestGlossaryCompleteness (0.00s)
--- FAIL: TestGlossaryCompletenessSpecDerivation (0.00s)
--- FAIL: TestGlossaryCompletenessNegativeFixtures (0.00s)
--- FAIL: TestGlossaryCompletenessSpecAndSourceMutations (0.00s)
--- FAIL: TestGlossaryCompletenessExtractionRule (0.00s)
--- FAIL: TestGlossaryCompletenessImplementationDetailCheck (0.00s)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.005s
FAIL

--- FAIL: TestGlossaryCompleteness (0.00s)
    glossary_test.go:66: undefined canonical terms [Finding Disposition Exception VEX statement Receipt Snapshot Revocation Coverage Attestation Hard Floor]: 7 glossary files missing: [contexts/component-domain/GLOSSARY.md contexts/application-domain/GLOSSARY.md contexts/exception-domain/GLOSSARY.md contexts/evidence-domain/GLOSSARY.md contexts/policy-domain/GLOSSARY.md contexts/identity-domain/GLOSSARY.md contexts/governance-reporting/GLOSSARY.md]
    glossary_test.go:73: spec has 0 canonical terms, 0 contexts, 0 cards; want 9, 7, 78
```

Reason match: the eval of record fails with the undefined-canonical-terms listing the brief states, from missing files, with a compiling package (not a compile error).

## Domain-model check

Touches the ubiquitous language (plan v2 §2.2), glossary location (GLOSSARY-MAP, TASK-0079) and every context boundary only as a documentation target. No code type, aggregate or event is introduced. Context-local terms are grounded in plan v2 §2.1.1, §2.3, §2.4 and amendment A4-R5; terms I could not ground are not defined (owner questions below).

## Part B — GREEN

Commits: `afb92df feat(modelcheck)` (checker, lexicon, deny set), `b6096d3 docs(glossary)` (seven files), `05988a4 docs(eval)` (registry `planned`→`passing` with files list; README/AGENTS 13 of 117 passing; AGENTS §1/§8, README and GLOSSARY-MAP status). Between the first two the package suite is red only for `TestGlossaryCompleteness` (files absent); at `b6096d3` and after it is green.

`go test -count=1 ./internal/modelcheck -v -run TestGlossaryCompleteness`: all 7 top-level tests PASS (31 negative fixtures, source mutations, extraction subtests, deny-set table). The eval of record reads the real plan, the real breakdown (78 cards), `GLOSSARY-MAP.md` and the seven real files.

Not a tautology: canonical text, contexts and cards are derived from the three source documents on every run; an independent test-side regexp cross-checks the nine names and their order.

Checks on the committed HEAD `05988a4`: `go vet ./...` ok; `gofmt -l .` empty; `doclint`, `vendorpin verify -all`, `skillindex verify` ok; `go run ./cmd/evalpromote audit 105eeb6 HEAD` → `evalpromote: ok`.

`bash scripts/eval/bootstrap.sh` (committed HEAD): `== result: 75 passed, 1 failed ==`. The one failure is the pre-existing root-only `skillindex` `TestBuildFailureKeepsPreviousOutput` (`go vet + go test ./internal/skillindex`), which fails because this sandbox runs as uid 0 (read-only directories are writable to root). It also fails on pre-task commits; it is not caused by this task. The eval therefore does not end "0 failed" here.

## Mutation proofs

Real glossary files, single edit each, `go test -count=1 ./internal/modelcheck -run '^TestGlossaryCompleteness$'` fails (files restored afterwards):

| Edit | Failure |
|---|---|
| policy-domain Snapshot definition: "are monotonic"→"are not monotonic" | `canonical term "Snapshot": definition differs from plan §2.2` |
| evidence-domain: Hard Floor row deleted | `canonical term "Hard Floor" is undefined` |
| identity-domain: local row named Receipt added | `context term "Receipt" redefines a canonical term` |
| application-domain: Producer definition names `producers.yaml` | `implementation detail … file name "producers.yaml"` |
| exception-domain: TTL row deleted | `term "TTL" used in the v1 task cards has no glossary entry` |
| evidence-domain: context statement names the Policy Domain | `must state that it belongs to the Evidence Domain context` |
| governance-reporting file deleted | `undefined canonical terms [the nine]: 1 glossary files missing` |

Checker mutations (full package suite run with the mutant; each caught by the named tests):

| Mutant | Caught by |
|---|---|
| canonical-definition comparison disabled | `NegativeFixtures/canonical_definition_altered`, `SpecAndSourceMutations/plan_changes_a_canonical_definition` |
| redefinition check disabled | three `NegativeFixtures/local_*_redefines_a_canonical_term` cases |
| discovery net disabled | three `ExtractionRule/discovery:*` cases |
| implementation-detail check disabled | the `implementation_detail:*` cases |
| resolution check disabled | `candidate_term_unresolved`, `sharpening_note_removed_leaves_a_term_unresolved` |

(A first attempt at the redefinition mutant did not compile — an unused variable — so it was not a valid mutant; the one above replaces the condition instead and was run.)

## Implementation-detail deny set (documented, deterministic)

`ImplementationDetails` in `glossary.go`. Patterns: backtick code span; URL (`http(s)://`, `www.`, `github.com`); file name (word + extension from a fixed list: md go rs json yaml/yml toml sh html txt tsv csv sql proto rego py js ts mod sum lock cfg conf ini xml log); path (leading `./`, `~/`, `/x`, two or more slashes inside a token, or a repo-directory prefix such as `docs/`, `internal/`, `contexts/`); flag (` -x`, ` --x`); and a case-sensitive word list of languages and tools (Python, Rust, Go, Cargo, Dependency-Track, SecObserve, DefectDojo, Faraday, RiskRancher, OPA, Rego, cosign, Sigstore, in-toto, CycloneDX, SPDX, SARIF, GitHub, NeuroStrata, GUAC, Mermaid, gitleaks, OpenCode, PostgreSQL, SQLite, Docker, Kubernetes, JSON, YAML, TOML, SQL, HTTP(S), REST, gRPC, SDK, CLI, MCP). It is applied to the Definition and "not this" cells of canonical, context and sharpening rows. Spec conflict: none. No canonical definition trips it, so the per-term allowance map (`canonicalAllowance`) is empty and no owner-visible conflict arises. Known limit: the list is a fixed denylist, so a tool name not on it passes.

## The term-extraction rule (TASK-0080 defines "term"; the card does not)

1. Text: the plain text of each of the 78 `<article class="task">` cards (title, acceptance criteria, eval asserts, TDD posture, subtasks, definition of done), tags stripped, entities decoded.
2. Lexicon (`DefaultLexicon`, glossary_lexicon.go): 34 candidate terms, each with case-insensitive whole-word patterns (plural and short forms): the nine canonical terms (`VEX` alone counts as VEX statement) plus 25 other domain words the cards use that plan v2 §2 or an amendment grounds. A lexicon term is "used" when a pattern matches at least one card. A lexicon term that no card uses fails (stale).
3. Resolution: a canonical term resolves when all seven files define it verbatim; any other term resolves when some glossary has a Context terms row or a Sharpening notes row with that name. Unresolved terms fail, listed by name.
4. Discovery net (so the fixed lexicon cannot hide a new word): after removing task/sub/feature/capability ids, every ALL-CAPS token (3+ chars) used in 3 or more distinct cards, and every CamelCase token other than `Test*` function names, must match a lexicon pattern or carry a reasoned entry in `DefaultExcluded` (build-loop words RED/GREEN/REFACTOR/TDD; product/tool/format names API, CLI, MCP, OPA, SARIF, SBOM, GitHub, DefectDojo, OpenCode, RiskRancher, SecObserve; CVE; KPI, RTO). An exclusion with no reason, or one matching no token in the cards, fails.
5. Local entries may never redefine a canonical term (name equal to the term, its plural or short form); `Run record` may not be defined as a receipt (A4-R5).

Superseded by "Fix round 1 — what the rule does not catch" below, which matches the code exactly.

### Candidate terms and resolution (from the real run)

| Term | Cards using it | Resolved in |
|---|---|---|
| Finding | 17 | canonical |
| Disposition | 17 | canonical |
| Exception | 15 | canonical |
| VEX statement | 3 | canonical |
| Receipt | 30 | canonical |
| Snapshot | 21 | canonical |
| Revocation | 6 | canonical |
| Coverage Attestation | 3 | canonical |
| Hard Floor | 3 | canonical |
| Producer | 6 | contexts/application-domain/GLOSSARY.md |
| Provenance | 11 | contexts/application-domain/GLOSSARY.md |
| Deduplication | 1 | contexts/application-domain/GLOSSARY.md |
| Exception budget | 1 | contexts/exception-domain/GLOSSARY.md |
| TTL | 3 | contexts/exception-domain/GLOSSARY.md |
| Emergency exception | 1 | contexts/exception-domain/GLOSSARY.md |
| Suppression | 5 | contexts/exception-domain/GLOSSARY.md |
| Evidence object | 31 | contexts/evidence-domain/GLOSSARY.md |
| Canonical Event Ledger | 18 | contexts/evidence-domain/GLOSSARY.md |
| Retention | 3 | contexts/evidence-domain/GLOSSARY.md |
| Attestation | 9 | contexts/evidence-domain/GLOSSARY.md |
| Run record | 4 | contexts/evidence-domain/GLOSSARY.md |
| Policy bundle | 11 | contexts/policy-domain/GLOSSARY.md |
| Evaluation | 12 | contexts/policy-domain/GLOSSARY.md |
| Outcome | 28 | contexts/policy-domain/GLOSSARY.md |
| Gate | 78 | contexts/policy-domain/GLOSSARY.md |
| Freshness | 10 | contexts/policy-domain/GLOSSARY.md |
| KEV listing | 6 | contexts/policy-domain/GLOSSARY.md |
| Canonical entity key | 2 | contexts/identity-domain/GLOSSARY.md |
| Alias | 3 | contexts/identity-domain/GLOSSARY.md |
| Quarantine | 2 | contexts/identity-domain/GLOSSARY.md |
| High-water mark | 3 | contexts/identity-domain/GLOSSARY.md |
| Drift | 8 | contexts/governance-reporting/GLOSSARY.md |
| Projection | 1 | contexts/governance-reporting/GLOSSARY.md |

## Owner questions

1. Glossary location scheme `contexts/<slug>/GLOSSARY.md` (from TASK-0079) is still a proposal; files created there. Move = change the map and the files together.
2. **Bare "attestation"** (9 cards) is wider than the canonical Coverage Attestation. Recorded as a sharpening note in the Evidence glossary, not defined: the other senses (signed provenance or statement formats) are not grounded in plan §2.2. Rule on whether a second term is wanted.
3. **"Run record"** (4 cards; A4-R5 working name for the A1 run-level record). Recorded as a sharpening note, not defined; the owner's corrective re-issue fixes the final term.
4. **"Provenance"** is used in two senses in the cards: finding provenance (defined in Application per plan §2.3) and pinned-source notes for vendored upstream material (not a domain term). Confirm the split.
5. **KPI, RTO** (and the other excluded tokens) are excluded as operational vocabulary; rule if any is a domain term.
6. **KEV listing** is expanded as "known-exploited-vulnerabilities list" from the user stories; plan v2 §2 does not expand it.
7. The Governance glossary does not define "Review outcome" or "gate availability" (plan §2.4 events); no card used them, so they were not invented.

## Not verified

- Independent review not done (not my role); the glossary definitions of context-local terms were written by me from plan §2.1.1/§2.3/§2.4/A4-R5 and are unreviewed prose.
- `bash scripts/eval/bootstrap.sh`: 75 passed, 1 failed (pre-existing root-only skillindex test; see above); not shown to end "0 failed" here.
- `eval-promotion` CI job (PR-only) not run; `evalpromote audit 105eeb6 HEAD` run offline: ok.
- Deny set is a fixed denylist; the Mermaid and Markdown were not rendered; no check that glossary prose is accurate beyond the verbatim canonical rows and the rules above.
- Part A C1 and C3 passed on first run (guards existed untested); proven by mutation, not by a RED failure.

## Fix round 1 (review findings F1, F2, F3, F4, F6, F9) — RED record

Tests: `internal/modelcheck/glossary_round1_test.go` (all names start `TestGlossaryCompleteness`). The RED commit also adds two declaration-only fields to `GlossarySpec` (`LowerMinCards`, `StopWords`) so the tests compile; no checking logic changed.

| Finding | Tests | Expected failure before the fix |
|---|---|---|
| F1 | `StructureAndProse` (11 cases), `RealFileProbes` (the reviewer's probes on the real evidence glossary) | prose, extra section, free text, fences, wrong title/heading order are accepted; term-name detail not scanned |
| F2 | `SharpeningAndRunRecord` (7 rejections + 1 accepted note) | sharpening rows named Receipt / Hard Floor / `findings` / `VEX` accepted; run-record check applied to the Context terms table only, and only for the word "receipt" |
| F3 | `LowercaseNet` | an unlisted lowercase word used in 4 cards is accepted; real exclusions and defaults absent |
| F4 | `DenySetWidened` | 26 new bad shapes not caught |
| F6 | `CanonicalWithoutLexiconEntry` | passes on first run: the guard exists untested; proven by mutation (below) |
| F9 | `ExceptionBudgetWording` | real file still says "tunable for one repository" |

Command: `go test -count=1 ./internal/modelcheck` before any fix. Failing lines (from the real run):

```
--- FAIL: TestGlossaryCompletenessStructureAndProse (0.03s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/prose_with_a_file_name,_code_span_and_tool_name_appended_to_the_context_sentence (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/extra_section_with_prose (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/free_prose_under_a_section_heading (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/code_fence_outside_the_tables (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/second_prose_line_before_the_first_heading (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/title_line_wrong (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/no_title_line (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/headings_out_of_order (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/duplicate_heading (0.00s)
    --- FAIL: TestGlossaryCompletenessStructureAndProse/implementation_detail_in_a_term_name (0.00s)
--- FAIL: TestGlossaryCompletenessRealFileProbes (0.59s)
    --- FAIL: TestGlossaryCompletenessRealFileProbes/context_sentence_extended (0.15s)
    --- FAIL: TestGlossaryCompletenessRealFileProbes/implementation_notes_section (0.14s)
    --- FAIL: TestGlossaryCompletenessRealFileProbes/real_Run_record_note_edited_to_say_receipt (0.15s)
--- FAIL: TestGlossaryCompletenessSharpeningAndRunRecord (0.02s)
    --- FAIL: TestGlossaryCompletenessSharpeningAndRunRecord/sharpening_row_named_Receipt (0.00s)
    --- FAIL: TestGlossaryCompletenessSharpeningAndRunRecord/sharpening_row_named_Hard_Floor (0.00s)
    --- FAIL: TestGlossaryCompletenessSharpeningAndRunRecord/sharpening_row_named_with_a_plural (0.00s)
    --- FAIL: TestGlossaryCompletenessSharpeningAndRunRecord/sharpening_row_named_with_the_short_form_VEX (0.00s)
    --- FAIL: TestGlossaryCompletenessSharpeningAndRunRecord/sharpening_Run_record_says_receipt (0.00s)
    --- FAIL: TestGlossaryCompletenessSharpeningAndRunRecord/sharpening_Run_record_describes_a_signed_gate_evaluation (0.00s)
    --- FAIL: TestGlossaryCompletenessSharpeningAndRunRecord/context_term_Run_record_describes_a_signed_gate_evaluation (0.00s)
--- FAIL: TestGlossaryCompletenessLowercaseNet (0.03s)
    --- FAIL: TestGlossaryCompletenessLowercaseNet/an_unlisted_lowercase_word_used_in_enough_cards_fails (0.00s)
    --- FAIL: TestGlossaryCompletenessLowercaseNet/the_real_interim_exclusions_say_pending_owner (0.00s)
    --- FAIL: TestGlossaryCompletenessLowercaseNet/the_real_defaults_are_wired_into_the_spec (0.01s)
--- FAIL: TestGlossaryCompletenessDenySetWidened (0.00s)
--- FAIL: TestGlossaryCompletenessExceptionBudgetWording (0.00s)
FAIL
FAIL	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.987s
FAIL

        glossary_round1_test.go:70: defective glossary accepted
        glossary_round1_test.go:74: want an error containing "headings must be exactly", got [contexts/evidence-domain/GLOSSARY.md: "Sharpening notes" table appears 2 times term "Attestation" used in 
        glossary_round1_test.go:74: want an error containing "implementation detail", got [term "Canonical Event Ledger" used in the v1 task cards has no glossary entry (add a context term or a sharpe
        glossary_round1_test.go:124: want an error containing "context statement must be exactly", got []
        glossary_round1_test.go:124: want an error containing "unexpected heading \"Implementation notes\"", got []
        glossary_round1_test.go:124: want an error containing "\"Run record\" must not be defined as a receipt", got []
        glossary_round1_test.go:164: want an error containing "sharpening note \"Receipt\" carries a canonical term's name", got []
        glossary_round1_test.go:164: want an error containing "sharpening note \"Hard Floor\" carries a canonical term's name", got []
        glossary_round1_test.go:164: want an error containing "sharpening note \"findings\" carries a canonical term's name", got []
        glossary_round1_test.go:164: want an error containing "sharpening note \"VEX\" carries a canonical term's name", got []
        glossary_round1_test.go:164: want an error containing "\"Run record\" must not be defined as a receipt", got []
        glossary_round1_test.go:190: want an uncovered-word error, got []
        glossary_round1_test.go:239: exclusion "agents" must say 'pending owner', got ""
        glossary_round1_test.go:239: exclusion "artifact" must say 'pending owner', got ""
        glossary_round1_test.go:239: exclusion "digest" must say 'pending owner', got ""
        glossary_round1_test.go:239: exclusion "contract" must say 'pending owner', got ""
        glossary_round1_test.go:239: exclusion "decision" must say 'pending owner', got ""
        glossary_round1_test.go:239: exclusion "store" must say 'pending owner', got ""
        glossary_round1_test.go:249: want LowerMinCards 10 and a stop-word list, got 0 / 0 words
    glossary_round1_test.go:281: implementation detail not caught: "parsed by parseFinding"
    glossary_round1_test.go:281: implementation detail not caught: "the fooBar value"
    glossary_round1_test.go:281: implementation detail not caught: "calls run() first"
    glossary_round1_test.go:281: implementation detail not caught: "set EVIDENCE_DIR first"
    glossary_round1_test.go:281: implementation detail not caught: "a value in ANOTHER_VAR_NAME"
    glossary_round1_test.go:281: implementation detail not caught: "hosted at example.com"
    glossary_round1_test.go:281: implementation detail not caught: "see example.org/page"
    glossary_round1_test.go:281: implementation detail not caught: "wrapped in <code>x</code>"
    glossary_round1_test.go:281: implementation detail not caught: "a ~~~ fence"
    glossary_round1_test.go:281: implementation detail not caught: "built by the Makefile"
    glossary_round1_test.go:281: implementation detail not caught: "a Dockerfile step"
    glossary_round1_test.go:281: implementation detail not caught: "stored under data/receipts"
    glossary_round1_test.go:281: implementation detail not caught: "kept in var/log"
    glossary_round1_test.go:281: implementation detail not caught: "listed in config/policy"
    glossary_round1_test.go:281: implementation detail not caught: "via Hugging Face"
    glossary_round1_test.go:281: implementation detail not caught: "using fastembed"
    glossary_round1_test.go:281: implementation detail not caught: "an ONNX model"
    glossary_round1_test.go:281: implementation detail not caught: "scanned by Trivy"
    glossary_round1_test.go:281: implementation detail not caught: "scanned by Semgrep"
    glossary_round1_test.go:281: implementation detail not caught: "cached in Redis"
    glossary_round1_test.go:281: implementation detail not caught: "published to Kafka"
```

Two cases of `StructureAndProse` passed already ("belongs-to sentence differs in a letter": the substring check existed). F6 passes at RED as noted.

## Fix round 1 — GREEN

Commit `26bc205 fix(modelcheck)` (after RED `81629e3`). Changes:

- **F1.** `checkStructure` pins each glossary file: the title line `# Glossary — <Context>`, exactly one context-statement line (exact sentence), the three headings `Canonical terms`, `Context terms`, `Sharpening notes` in that order and no others, tables under them, and no other text (prose, fences, extra sections are rejected, and scanned so the message names the implementation detail). Term names, definitions, "not this" cells and sharpening notes are all scanned. Verbatim canonical rows are exempt (only a canonical row that differs from the plan, or an unknown row, is scanned).
- **F2.** A sharpening row may not carry a canonical term's name (name, plural, short form like `VEX`, case-insensitive). The run-record check now runs on Context terms definitions and Sharpening notes, and rejects the word "receipt" and also "signed" together with "gate evaluation". The real Run record note was reworded accordingly ("It records a run of the platform, not a gate evaluation.").
- **F3.** Lowercase frequency net (below) with stop words, new lexicon entries and reasoned exclusions.
- **F4.** Deny set widened (below).
- **F6.** Guard now tested (`CanonicalWithoutLexiconEntry`, plan gains a tenth term); it passed at RED, so it is proven by mutation M5.
- **F9.** Exception budget "not this" now reads "Not a reporting threshold, and no repository-wide Critical exception can be constructed." (plan §2.3 wording).

### Results (committed `26bc205`)

```
$ go test -count=1 ./internal/modelcheck
ok  	github.com/pratik-saptarshi/autonomous-security-platform/internal/modelcheck	0.951s
$ go vet ./...            -> vet ok
$ gofmt -l .              -> (empty)
$ go run ./cmd/doclint    -> doclint: ok
$ go run ./cmd/vendorpin verify -all -> vendorpin verify: ok
$ go run ./cmd/skillindex verify     -> skillindex verify: ok
$ go run ./cmd/evalpromote audit 105eeb6 HEAD -> evalpromote: ok
$ bash scripts/eval/bootstrap.sh  -> == result: 75 passed, 1 failed ==
```

The one bootstrap failure is again the pre-existing root-only `skillindex` `TestBuildFailureKeepsPreviousOutput` (this sandbox runs as uid 0). `eval/index.json` `files` for the eval gained `internal/modelcheck/glossary_round1_test.go`.

### Mutation proofs (round 1; full package suite with the mutant, each restored)

| Mutant | Caught by |
|---|---|
| M1 structure check disabled | `StructureAndProse` cases (appended prose, extra section, …) |
| M2 sharpening canonical-name check disabled | `SharpeningAndRunRecord` Receipt / Hard Floor / `findings` / `VEX` rows |
| M3 run-record check on sharpening disabled | `RealFileProbes/real_Run_record_note_edited_to_say_receipt`, `SharpeningAndRunRecord` |
| M4 lowercase net disabled | `LowercaseNet/an_unlisted_lowercase_word_used_in_enough_cards_fails` |
| M5 "canonical term has no lexicon entry" guard disabled (F6) | `CanonicalWithoutLexiconEntry` |
| M6 "signed + gate evaluation" clause removed | two `SharpeningAndRunRecord` cases |

### Widened deny set (F4)

Added to the earlier set: CamelCase identifiers, `()` call shapes, ALL_CAPS_WITH_UNDERSCORE shapes (the named outcome `EXECUTION_ERROR` is allowed), bare domain names (word.tld), `<code>` and `~~~`, build-file words (Makefile, Dockerfile, Jenkinsfile, Procfile, Gemfile, Vagrantfile, Rakefile, CODEOWNERS), single-slash paths under a fixed directory list (data/, var/, config/, receipts/, snapshots/, …), and tool names from the dependency register (Hugging Face, fastembed, ONNX, NeuroStrata, Trivy, Semgrep, Redis, Kafka, Terraform, npm, git, curl). Tests pin that `Governance / Reporting`, `D4`, `P9`, `e.g.`, `KEV-listed`, `true/false`, `and/or`, `upstream/downstream` do not trip it. **A fixed deny set can never prove absence of implementation detail**: it catches the shapes and names listed and nothing else.

### Lowercase-word net (F3) and its resolution

Rule: after removing task ids, every lowercase word of 5+ letters (`\b[a-z]{5,}\b`, case-sensitive so ALL-CAPS and Capitalised words are not seen) used in 10 or more distinct cards must match a lexicon pattern, be in `DefaultStopWords` (ordinary English, card boilerplate, build-loop and test vocabulary), or have a reasoned entry in `DefaultExcluded`. A flagged word fails by name; an exclusion with no reason, or matching no token in the cards, fails.

Words the net flagged on the real cards (before resolution) and how each resolved:

| Word(s) | Cards | Resolution |
|---|---|---|
| verification, verified, verify | 25 / 14 / 11 (entry total 36) | new lexicon entry **Verification** (Evidence Context term, grounded in plan §2.3: "parsed" and "verified" are different states; hash + signature pairing) |
| signature, signed, signing | 11 / 24 / 17 (entry total 34) | new lexicon entry **Signature** (Evidence Context term; P3 hashing ≠ signing, plan §2.3) |
| event(s) | 13 | new lexicon entry **Domain event** (Evidence Context term, grounded in plan §2.4) |
| scope | 13 (entry total 17) | new lexicon entry **Scope** as a Sharpening note in the Exception glossary: the plan §2.3 sense (exception scope) is the only one defined; agent scopes and task scope are not (owner question 8) |
| component, domain, governance, identity, policy | 12 / 15 / 12 / 13 / 19 | reasoned exclusion: bounded-context names, defined in `GLOSSARY-MAP.md` |
| kernel, service, controlplane | 23 / 12 / 10 | reasoned exclusion: architecture component names |
| pilot, pinned, upstream, canonical, reason | 24 / 15 / 13 / 14 / 13 | reasoned exclusions (programme, supply-chain, relationship-pattern, qualifier, ordinary word) |
| agents, artifact, digest, contract, decision, store, closed | 10 / 21 / 21 / 18 / 23 / 25 / 11 | **interim reasoned exclusions, each saying "pending owner"** — not grounded in plan v2 §2 or A1–A5, so not defined (owner questions 9–14) |
| ~85 other words (above, because, fixture, golden, release, …) | various | stop words (`DefaultStopWords`) |

Words already covered by existing lexicon entries (finding, disposition, exception, receipt, snapshot, ledger, bundle, evaluation, evidence, provenance, freshness, outcome, …) are not listed. Tightening not done: **"Gate" still matches 78 of 78 cards** (boilerplate "per-task review gate") and **"Evidence object" matches the generic word "evidence" (31 cards)**; both card counts are inflated and say nothing about use of the defined sense.

### Fix round 1 — what the rule does not catch (matches the code)

- Lowercase words of 5+ letters used in fewer than 10 distinct cards, and lowercase words shorter than 5 letters, at any frequency.
- Capitalised words mid-sentence and Title Case phrases (the net sees only lowercase-initial words).
- ALL-CAPS tokens used in fewer than 3 distinct cards.
- Compound or synonym semantic redefinitions (review finding F5): e.g. a local entry that restates a canonical definition under another name ("sign-off record" for Receipt) is not detected; only the name, plural and short form of a canonical term are guarded.
- Implementation details outside the fixed deny set (F4 limit above), and wrong or misleading prose in a context-local definition.
- The fixed lexicon proves only that the listed candidates resolve; a stop word could hide a domain word (stop words are a reviewed list, not derived).

Review finding F7 is not addressed (as instructed); its limit is the one stated in the previous bullet.

## Owner questions added in fix round 1

(continuing the list above)
8. "Scope": agent permission scopes and task scope are used in the cards; only the exception-scope sense (plan §2.3) is defined. Rule on the others.
9. "Agents" (CAP-9 agent surface): plan v2 maps no context; define or leave.
10. "Artifact": synonym of Evidence object, or a separate term?
11. "Digest": hash vocabulary; part of Evidence object or a term of its own?
12. "Contract" (canonical contract, versioned contracts): which context owns it?
13. "Decision": gate decision (Outcome) vs owner decisions and decision records.
14. "Store" (sole-writer store, evidence store) and "closed" ("fail closed", P4/P5): which context owns the vocabulary, and does "fail closed" get an entry?

## Not verified (round 1)

- Re-review is run 4 and not done by me. New definitions (Verification, Signature, Domain event, Scope note, rewording of Run record) are my prose from plan §2.3/§2.4, P3 and A4-R5, unreviewed.
- `eval-promotion` CI job (PR-only) not run; offline `evalpromote audit` ok.
- Bootstrap ran on the `26bc205` tree; this report commit changes only a Markdown file.
