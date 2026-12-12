# SDD ledger — Autonomous Security Platform (R0)

Governing files: `docs/plans/2026-12-08-execution-plan-v2.html` (governing), breakdown (PR #1, head `01ecba0`-lineage; registry), amendments F1–F5/N1–N4 (PR #3). Branch: `claude/kind-cori-qaqiai`. Posture: pilot-only, production not authorized.
Run budget: ≤4 agent-runs/task. R0 time-box 15 working days from 2026-12-12; midpoint kill check at day ~7.

Ruling: R0 entry — owner instructed execution to begin on 2026-12-12; recorded as plan approval (see plan-evaluation.md E3).
Defect D1: TASK-0001 RED-reason text is garbled in the card; read as "no workspaces exist yet".

## Tasks
| Task | Status | Runs used | Notes |
|---|---|---|---|
| TASK-0001 | **complete** | 4 (implementer, reviewer, fix round 1, scoped re-review) | Task 0001: complete (commits 750f24d..36a05b1, review clean). Eval 49/0. Both verdicts ✅ twice (initial + scoped). |
| TASK-0002 | **complete** | 4 (implementer, reviewer, fix round 1, scoped re-review) | Task 0002: complete (commits 840acf6..641aa71, review clean). Eval 51/0; 13+ evalcorpus tests. Both verdicts ✅ on the scoped re-review. |
| TASK-0003 | **complete** | 3 implementer runs (initial, fix round 1, fix round 2) + 3 independent reviews | Task 0003: complete (commits efc9ecb..d68d7d4, review APPROVE). Eval 55/0. Round 1 review: array-length untested, non-atomic and unconfined update writes. Round 2 review: `symlink/..` confinement bypass (real out-of-tree write, reproduced pre-fix for read and update) fixed with clean-path rule + `os.Root` reads; no Critical/Important left. |
| TASK-0008 | **complete** | 2 implementer runs (initial, fix round 1) + 2 independent reviews | Task 0008: complete (commits f015b9a..3fd1e14, review APPROVE). Eval 57/0. `eval/index.json` registers 80 evals (R0 32, R1 15, R2 10, R3 8, R4 8, R5 7; 76 planned, 4 passing: TASK-0001/0002/0003/0008). Round 1 review found 34 truncated `asserts` (controller extract cut fields at 110/160 chars; implementer report overstated completeness), symlinked-parent bypass, untested unknown-status check; all fixed RED-first; re-review APPROVE, 24 mutations (survivors equivalent). |

## Plan defects found by independent validation of the plan evaluation (2026-12-12)
- D2 (High): the R0 budget (30 tasks, ≤120 agent-runs, 15 days) predates v2, which adds about ten R0 tasks (0079, 0080, 0084, 0085, 0086, 0091, 0093, 0094, 0096, 0097). The midpoint kill criterion ("fewer than half GREEN") uses a stale denominator. **Owner ruling needed**: 30 vs ~40 tasks; until then the ledger tracks against ~40/160 and reports both.
- D3 (Medium): SUB-0008.2 pre-registers evals "named in §§2–3 of this plan" (breakdown); v2's TASK-0079–0097 evals are not in the breakdown. Decide whether SUB-0008.2 also registers v2 evals; otherwise the meta-check flags them.
- D4 (Medium): the garbled RED template is systemic (TASK-0002 "fail because manifest check passes", TASK-0007 "passes vacuously before manifests exist"), not only D1. Reviewers require an independently stated failure reason per task.
- D5 (Low): `develop` still carries the literal "Precedes: every implementation task" on TASK-0097; the F5 scoping exists only in PR #3.

## Findings register
Spike/research findings are stored in `docs/spikes/FINDINGS-REGISTER.md`, keyed to consuming tasks (entry-gate notes). The controller copies the relevant rows into each task brief.

## Owner instruction: NeuroStrata runtime dependency (2026-12-12)
Ruling: not implemented as given. It conflicts with adopted A1 (NeuroStrata memory-only, no authority; ledger = runtime task record) and with offline-CLI/gate and zero-extra-deployment rules. A2 (adopted 2026-12-12; validator corrections applied) filed: `docs/plans/2026-12-12-runtime-amendment-a2.md`, awaiting owner decisions O1–O4. Upstream pinned by digest in the draft; nothing vendored (TASK-0007 not yet executed; eval-first).

### TASK-0001 closure notes (controller)
Evidence: RED 853aa97 (1 pass / 25 fail, reason 'no workspaces exist yet') → GREEN 6110c78 → report 3d14821; fix round 1 RED 908a0a0 → GREEN 84ca48a → record 36a05b1. Controller re-run: `bash scripts/eval/bootstrap.sh` exit 0, 49 passed / 0 failed; no tracked Python. Bootstrap protocol: pillar templates retrofitted at TASK-0097.
Not verified (carried, not claimed): CI has never run on GitHub; branch protection is a repo setting (owner must mark CI jobs required); cross-runner reproducibility (SUB-0001.4 'different runners') unmet; ci.yml `head.repo.full_name` expression unexercised; actions tag-pinned not SHA-pinned; toolchains not pinned.
Minor findings ledgered for the R0 whole-branch review: fork-reject/empty-repo eval assertions accept any non-zero exit (unit tests pin 1 vs 2); ci.yml wiring check is a grep; PR titles/branch names not checked (documented); valid.txt lacks a `type(scope)!:` fixture; merge-commit-only PR exits 2; eval does not sandbox network; bootstrap.sh is 119+ lines of shell (card-mandated path); ciguard unit tests co-written with code in GREEN (eval fixtures were the RED driver).
Entry-gate notes for later tasks: TASK-0006 — reuse `control-plane/cmd/ciguard` and the shim pattern, SHA-pin actions, make branch rules a required-check list; TASK-0007 — pin Go/Rust toolchains (rust-toolchain.toml, go.mod toolchain line) and record in PROVENANCE; TASK-0002 — eval corpus lives under `testdata/`, `testdata/commit-subjects/` already exists (do not collide with the manifest layout).

### Owner decisions O1–O4 received 2026-12-12 — Amendment A2 ADOPTED
O1 NeuroStrata for the cloud build lane and the control-plane agent surface; O2 ledger authoritative; O3 independent supervised secondary process; O4 pinned upstream binary = non-platform code but a declared, always-installed platform dependency (ADR-0001). Registered TASK-0106–0111 (FEAT-9.8). Open: O5 — persistence of build-lane memory across ephemeral cloud containers; R0 budget ruling (30 vs ~40 tasks) still pending. Independent validation of the A2/ADR adoption requested (milestone).

Validator ruling (A2 adoption): APPROVE WITH CORRECTIONS applied in A2 §3.1/§3.2 — explicit D5/P10 amendment, build-lane supersession of A1 §4/§21.6/§21.7/TASK-0103/0105 and the R0 exit bullet (suspended until O5), role split rebuildable vs learnings, and a list of points awaiting owner confirmation.

### Rulings adopted 2026-12-12 ("proceed with your recommendations for all R-zero tasks")
- R0 budget: tracked as ~40 tasks / 160 agent-runs, 15-day box from 2026-12-12; midpoint kill check against 40. (Walkthrough item 1a.)
- O5: build-lane memory treated as a cache; secret-scanned exports committed to `docs/sdd/memory/` at milestones (item 2a).
- Merge path: no PR opened unasked; plan stays on this branch (item 3c). Branch protection: owner sets required checks after first CI run (item 4a).
- Agent-signed observations: rejected (item 5). SUB-0008.2 scope extended to v2/A1/A2 evals (item 6a). Per-brief independent failure reasons (item 7a).
- Deferred to later gates: DSSE ADR at M3 entry, no transparency log by default, Chainloop adapter demand-gated, VM-isolation evaluation and Python-agent decisions at R4 entry.
- Execution: sequential per task (shared working tree), implementer ≠ reviewer, fix loop max 5, milestone validators at TASK-0008 and R0 exit.

### Owner approval: Nomic embedding model (2026-12-12)
Owner approved `NomicEmbedTextV15` for NeuroStrata. Network: Hugging Face hosts added to the owner's Default environment allowlist (huggingface.co, cdn-lfs.huggingface.co, cas-bridge.xethub.hf.co) after a blocked-host check. Recorded in docs/deps/DEPENDENCIES.md; model licence review folded into TASK-0111; deploy-time pre-seeding folded into TASK-0106. The build-lane instance (TASK-0110) is not started, so no download has occurred.

### TASK-0002 closure notes (controller)
Evidence: RED 840acf6 (compile failure; stub run: 'fixture without manifest entry' x16) → GREEN 2ce03e6 → report 310e330; fix round 1 RED 1b30c06 → GREEN 3e3371c → record 641aa71 (excluded-dir bypass closed; case-insensitive id/path collisions, whitespace ids, regular-file manifest, duplicate JSON keys, 1 MiB cap). Controller re-run: bootstrap 51/0, no tracked Python.
Not verified: Rust reader agreement (TASK-0004); outcomes checked structurally only (no parsers until TASK-0011+); .rego seeds never run through OPA; eval not registered (TASK-0008); Unicode-normalization path collisions undetected (documented).
Minors ledgered for the R0 whole-branch review: case-variant JSON keys ({"id","ID"}) accepted (encoding/json is case-insensitive) — TASK-0004's Rust reader must be tested against this and the schema should say keys are case-sensitive; Windows aliasing of excluded names with trailing space/dot; dead duplicate lowercase-id check at evalcorpus.go ~137-144; files in an excluded dir unchecked by design (README Known limits).
Entry-gate notes: TASK-0003 — do not add top-level testdata dirs without a manifest entry or explicit exclusion (the integrity check fails on unknown dirs); TASK-0004 — read testdata/manifest.json schema_version 1, treat keys case-sensitively, reject duplicates, same 1 MiB cap; TASK-0008 — register eval/corpus/manifest-integrity (go test ./internal/evalcorpus -run TestManifestIntegrity).

### Skills library (Amendment A3 draft; TASK-0112-0114, executed on the owner's instruction 2026-12-12)
- Source inspected, not executed: AEP `develop` @ d7ee79f2 (142 skills). Owner confirmed the licences and asked to unlock the withheld skills; 38 overrides recorded with honest bases (11 verified upstream skill+licence pairs, 1 verified licence/different name, 9 owner repos or authorship, 2 per-skill LICENSE files, 14 'unverified upstream' resting on the owner's word alone, 1 inferred successor for `overseer`).
- Skills library review (fresh reviewer; Part A PASS WITH CHANGES, Part B PASS WITH CHANGES, no Critical): Important 1 no Apache-2.0 text for 10 skills -> `NOTICES/apache-2.0.LICENSE` + `open-code-review.LICENSE`, and the `open-code-review` LICENSE deviates from the standard wording (recorded, unresolved); Important 2 `verify` did not compare routing flags with manifest flags -> tool fix with RED first; Important 3 `feature-pr-pipeline` core skill authorises autonomous push/PR/auto-merge -> gated owner_gated + defer_asp, plus `opencode-runner` gated, `remediation-cycle`/`pr-fleet-review`/`post-merge-spot-check` defer_asp. Minors folded into a tool hardening round (override cannot mask a disallowed licence, UTF-8 and size caps, manifest cross-checks, master directory contents and required phrases, SOURCES.md marker for unverified rows, Apache notice check).
- Stored findings: S11 in `docs/spikes/FINDINGS-REGISTER.md`.

### TASK-0003 closure notes (controller)
Evidence: RED efc9ecb (compile failure; always-equal stub run: 23 failing tests) -> GREEN 7b1c27e -> wiring 7a8e728 -> docs ea839a5; fix round 1 RED 8dc52d7 -> GREEN 331ea2a -> 30e82d7; fix round 2 RED 0c2eeb0 -> fixture fix 64b25c7 -> GREEN 805a413 -> d68d7d4. Controller re-ran the eval after each round (53/0, 55/0, 55/0). Reviewer mutation runs: 31 and 33; survivors are equivalent mutants or defence-in-depth.
Not verified: Rust harness agreement (TASK-0004); Windows (separators, os.Root, symlinks); eval not registered (TASK-0008); hard links to a golden are not detected (rename replaces the link, no write-through).
Residual: update mode has a local-attacker TOCTOU (os.Root has no Rename in Go 1.24, so the final rename is path-based; a swapped parent fails the rename, a swapped temp becomes a symlink golden that the next read refuses). CI refuses update mode entirely.
Minors ledgered for the R0 whole-branch review (no controller-side fix, per process): add `\udc00\udc00` and a lone `\udfff` to the surrogate bad list (two boundary mutants survive); pin `os.Root` use for temp creation with a test; merge the duplicated path-contract paragraphs in doc.go; re-run checkPath after rename; restore a literal supplementary-plane accepted case in fix1_test.go:216; the TestUpdateProbe skips are subprocess entry points, not hidden failures.
Entry-gate notes: TASK-0004 — golden files are plain files with `* -text` attributes in testdata/bytes and testdata/canonical; the Rust harness must compare the same files byte-exactly and treat numbers as literal text (1.0 != 1). TASK-0008 — register `go test ./internal/goldentest -run TestSelf` as the golden-selftest eval. Callers must pass clean package-relative golden paths (no `./`, no `..`, no symlinks).

### TASK-0008 closure notes (controller)
Evidence: RED f015b9a (compile failure; accept-all stub: 41 failures, 4 vacuous passes disclosed) -> GREEN 166acfb/fb53363 -> report 5708eb2; fix round 1 RED 7331a5b -> GREEN 30e4a5d -> record 3fd1e14. Controller re-run: `bash scripts/eval/bootstrap.sh` 57 passed, 0 failed; vet, gofmt, `-race` clean; no Python tracked; reviewer's independent cmp.py shows 80/80 entries match the breakdown with zero differences.
First real use of the `autonomous-secure-SDLC` master skill (controller pack: subagent-driven-development first 150 lines, authorization-currency-check first 40 lines; dispatching-parallel-agents skipped). One data point only; ASP's own process text prevailed where they differed.
Ruling (D3): SUB-0008.2 registers the breakdown's 78 evals plus eval/fuzz/sarif-target and eval/fuzz/cyclonedx-target (named in the TASK-0011/0012 cards). v2 TASK-0079-0097 evals have no explicit ids in the v2 plan (prose only), so none were registered and none invented. OPEN GAP: register them once the owner rules on names; A1/A2 evals for TASK-0098-0105 and the A3 tasks are likewise unregistered.
Not verified (carried): `passing` is the author's claim (the check verifies listed files exist, never runs the runner); the promotion rule is review-only; symlink checks tested on Linux only; the tests depend on docs/plans/2026-12-08-execution-breakdown.html and docs/sdd/TASK-0008/evals-extract.tsv.
Minor, ledgered: the non-directory-component branch is not pinned by a test (Lstat ENOTDIR still fails closed); control characters incl. tab/newline are rejected in runner/asserts (stricter than needed); the symlinked-index fix landed without its own RED commit; TASK-0001's `passing` entry repeats the breakdown's "no network beyond pinned toolchains" although nothing is pinned yet.
