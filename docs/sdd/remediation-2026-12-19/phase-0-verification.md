# Phase 0 verification report — roadmap drift remediation plan (F01–F20)

```evidence
level: inspected
sources_inspected: 40
```

Read-only investigation. One run. No repository file, ref, PR, issue, board item, branch setting or CI state was changed by this run.

## 0. Identity, pins, authorization

| Item | Value |
|---|---|
| Plan under verification | `docs/plans/2026-12-19-roadmap-drift-remediation-plan.md` @ `0e72ea8fb7619fc94bb136c2b734315a6e4aee1a` |
| Plan SHA-256 (start and end) | `f8fefad89bcc82740fd2540545f96895d54581dac3b0a63d032dee98d779edde` (matches authorization record) |
| Worktree (`pwd -P`, start = end) | `/Users/neo/.t3/worktrees/autonomous-security-platform/t3-17288506-9bfcd802b53d6bac` |
| Branch / HEAD (start = end) | `t3/17288506` @ `0e72ea8fb7619fc94bb136c2b734315a6e4aee1a` |
| `git status --porcelain` (start, end) | empty, empty |
| `develop` pin | expected `e6c8f14c5ee40e67c1cd82d76dba1a85628b9d1f`; local `develop`, `origin/develop` and `git ls-remote origin refs/heads/develop` all equal it at 2026-12-20T05:55:56Z and 06:09:01Z. **Did not move.** |
| `main` pin (ls-remote) | `c94b7dce977497bb7855940814b2d32eb916cf7d` (initial commit; unchanged) |
| Remote heads | 24; `docs/remediation-gap-plan` is **not** on the remote (plan is local-only) |
| Authorization | `/private/var/folders/6l/9y5yzjs54zq2sb15l8bhws7c0000gn/T/opencode/phase-0a-authorization.md` read first: owner "Phase 0A authorized", 1 run, charged as TASK-0008's fifth run under `eval/registry/index-consistency`, seat `claudeAgent`/`claude-sonnet-5-5` (Anthropic) |
| Host monitors (read-only `cat`, 2026-12-20T06:08Z) | watchdog `NORMAL` (06:08:37Z); observer `NORMAL`, "Heartbeat current" (06:08:53Z) |

## 1. Governance applied, skips, limitations

Read: `GLOBAL_ENGINEERING_PLAYBOOK.md`; repo `AGENTS.md` (in context); master skill `.claude/skills/autonomous-secure-SDLC/SKILL.md`; and exactly the four allowed library skills (`different-family-reviewer`, `fix-validation-protocol`, `dual-verification`, `factchk`). ASP `AGENTS.md` overrides all skills; skills grant no authority and are not gate evidence.

**Skipped / adapted (stated, not silent):**

- `fix-validation-protocol` Step 2 (mutation proof) and Step 2b: skipped. Mutation testing is forbidden by this run's scope and nothing here is a landed fix. Step 3/4 (thread census): there is no open PR; PR #24 (the only PR the plan names) has 0 reviews and 0 inline comments. Step 5 (clean tree): done.
- `dual-verification` legs 1–3 (reproduce base reds, head-green, main-tree gate): skipped. No `go test`, bootstrap, Cargo, Rust or mutation run was executed. Leg 4 (detective checks): done: remote `develop` unchanged, worktree clean, no push.
- `factchk`: external verification used GitHub API GET responses and repository files as primary sources. No web search. Plan claims about models/seats (Review Record) were **not** independently verifiable and are not asserted here.
- `different-family-reviewer`: it requires dispatcher enforcement in code; this repo has none (the plan says so). I record my own seat only (Section 11). I could not verify the plan's historical seat list.
- The plan's reference to `remediation-cycle` Step 0 was not in my four-skill allowance; I applied the five census labels from the task statement directly.
- No `agent-safe` invocation. All work ran in the ungoverned T3 tool shell. No Cargo/Rust was run. The only compilation was Go (`go run ./cmd/projectsync`, `go run ./cmd/doclint`, and one `go build` of `bootgate` into the scratchpad), which wrote only the external Go cache and the scratchpad. I relied on the parent's pre-dispatch admission record and re-read both monitor files (NORMAL) at the end; I did not re-run `agent-safe --status`.
- A removal safety check denied one scratch command (it contained `rm -rf ./*`; nothing in it ran). I did not retry it in any other form; I redesigned the experiment to need no deletion.
- One command was interrupted by a session cut (a local `jq` extraction into the scratchpad). It had no repository or remote effect; I re-ran it after confirming the worktree was clean.
- `python3 -I` was used once for ad-hoc text extraction from a repo file into stdout (read-only; not platform code). Its output was not relied on.

**Proof-level convention used (not inflated):** `unit-reproduced` = I executed the real code at binary/test-entry level and observed the failure; `log-verified` = I executed a command against live state or records in this run and quote its output; `trace-only` = static reading or inference with no confirming run; `E2E-reproduced` = none claimed (nothing was reproduced through GitHub CI).

## 2. Verdict table

Census labels are at `develop` `e6c8f14` (unchanged since 2026-12-17T04:02Z). No item is ABSORBED or MOOT: no commit on any branch touches these defects. Severity shows plan → independent.

| ID | Census | Verdict | Severity (plan → mine) | Proof | Decisive evidence |
|---|---|---|---|---|---|
| F01 | STILL LIVE | CONFIRMED | Important → Minor | log-verified | `docs/plans/2026-12-16-m0-r0-r1-execution-plan.md:3,9–12,47–51,83` |
| F02 | STILL LIVE | CONFIRMED (wording refined) | Important → Important | log-verified | `internal/projectsync/plan.go:79–87,177–182`; live `diff` and board census |
| F03 | STILL LIVE | PARTIALLY CONFIRMED | Important → Minor | log-verified | `progress.md:4,19,119`; `run-budget.md:28,91–93`; `TASK-0006/report.md:490` |
| F04 | STILL LIVE | CONFIRMED | Minor → Minor | trace-only (render); log-verified (parser) | `progress.md:23`; `projection.go:159` |
| F05 | STILL LIVE | CONFIRMED | Important → Minor | log-verified | `criterion-ledger.md:34,68`; 0 `D4`–`D8` hits |
| F06 | STILL LIVE | CONFIRMED | Minor → Minor | log-verified | PR #24 check-runs; 46-run census; `README.md:234`; `REQUIRED-CHECKS.md:57` |
| F07 | STILL LIVE | CONFIRMED | Important → Important (latent) | log-verified | no `docs/sdd/TASK-0082`; v2:327 vs D9; OD-1 open |
| F08 | STILL LIVE | CONFIRMED | Critical → **Important** | log-verified | `REVIEWS.md:3`; `TASK-0001/report.md:279–280`; `progress.md:12,16,19` |
| F09 | STILL LIVE | CONFIRMED | Important → Minor | log-verified | live board bodies; A4-R1/R3/R7/R8, A5-R1 |
| F10 | STILL LIVE | PARTIALLY CONFIRMED | Important → Important (latent) | trace-only | `evalindex_test.go:530–538`; `eval/index.json` TASK-0022/0035 |
| F11 | STILL LIVE | CONFIRMED | Important → Minor (TASK-0106 sub-item: Important, latent) | log-verified | census output §3-F11; `runnertie.go:1431` |
| F12 | STILL LIVE | PARTIALLY CONFIRMED | Important → Minor (latent) | trace-only | breakdown:281,301; `REQUIRED-CHECKS.md:66–76`; F18 repro |
| F13 | STILL LIVE | CONFIRMED | Important → Important (latent) | trace-only | v2:246,315–317; `progress.md:176` |
| F14 | STILL LIVE | CONFIRMED | Important → Important | log-verified | `TEMPLATE-implementer.md:3,11,12`; 0 playbook/skill/agent-safe hits |
| F15 | STILL LIVE | CONFIRMED | Minor → Minor | log-verified | `REQUIRED-CHECKS.md:57`; `DEPENDENCIES.md:12` vs A4-R4 |
| F16 | STILL LIVE | CONFIRMED | Critical → **Important** (time-critical) | log-verified | `progress.md:171`; develop-tree grep; ledger status counts |
| F17 | STILL LIVE | CONFIRMED | Important → Minor | log-verified | `gh api` protection + 0 PRs with base `main` |
| F18 | STILL LIVE | CONFIRMED | Important → Important (latent) | **unit-reproduced** | `bootgate/main.go:586–606`; `ci.yml:299`; scratch runs §3-F18 |
| F19 | STILL LIVE | CONFIRMED | Important → Minor | log-verified | `jq` over `eval/index.json` |
| F20 | STILL LIVE | PARTIALLY CONFIRMED | Minor → Minor | log-verified (existing counts); forward claim not checkable | `AGENTS.md:12,15,113` |

**Severity disagreements, with the discriminator.** I used: *Critical* = an undisclosed false assurance or an actual unsafe/ungated state; *Important* = a real defect or blocker that would mislead or block work if left; *Minor* = disclosed, non-authoritative, or cosmetic.

- **F08 (Critical → Important):** the gaps are real and cannot be repaired by a fresh review, but they are disclosed in the repo (`REVIEWS.md:3` "Treat this as a controller record, not independent evidence"; `TASK-0001/report.md:279`; `TASK-0006/report.md:490`) and `evidence-and-gates.md:33–36` already prevents crediting reconstructed records as MET. TASK-0001/0006 closure rests on fresh current-tree evidence, not on the lost handbacks. Consequence is bounded to M0 gate credit (`NOT VERIFIABLE`). The owner may weigh this differently.
- **F16 (Critical → Important, time-critical):** the existing controls hold (no ruling = no dispatch). It becomes Critical only if work continues without the A/B/C record. The deadline is day 6 = 2026-12-21.

## 3. Per-finding evidence

### F01 — proposed execution plan keeps stale text
`docs/plans/2026-12-16-m0-r0-r1-execution-plan.md` still reads: status "PROPOSED for owner ratification" (:3); baseline `origin/develop` at `5ba95f4` and "PR #22 … is OPEN and CONFLICTING" (:9–12); "board currently has 108/114 tasks" (:47–48); "51 including pending PR #22" (:50–51); "Wave M0-1: PR #22 restack/merge" (:83). Live: PR #22 merged as `bde310e`; board has 114 task cards; D1–D11 decided 2026-12-16 (`owner-decisions-2026-12-16.md:3`). `git grep -i "ratif\|supersed"` in the file finds no ratification or supersession banner. The file is self-labeled PROPOSED and `AGENTS.md` §6 calls it "proposed", so this is a missing-banner defect, not a false claim. Minor.

### F02 — Project #6 zero drift covers 17 projected cards only
`go run ./cmd/projectsync diff -owner pratik-saptarshi -project 6` (read-only; code path `run.go:141–162` only calls `FetchProject`/`FetchItems`): **0 to create, 0 to update, 0 untitled, 188 foreign, 328 unmanaged**. `verify` is the same plan plus an exit code (`run.go:156–162`). Offline `plan` yields 17 TASK items, 13 PLAN, 117 EVAL.

Populations (533 items = 17 + 188 + 328, matched to REST item count):

| Class | Count | Detail |
|---|---|---|
| **Owned** (written by tool) | 17 | TASK-0001–0008 (8) + TASK-0106–0114 (9) |
| **Foreign** | 188 | 97 TASK cards (TASK-0009…0105) + 7 ABUSE + 6 GATE + 78 finding items (`[BLOCKING]` 7, `[NON-BLOCKING]` 12, `[P0]` 3, `[P1]` 23, `[P2]` 23, `[P3]` 10) |
| **Unmanaged** | 328 | 11 CAP, 38 FEAT, 76 FN, 167 SUB, 36 US |

Wording refinement: the plan says "97 other task cards are foreign/unmanaged"; precisely, the 97 are **foreign** (task-shaped, not in the ledger); `unmanaged` is the CAP/FEAT/FN/SUB/US set. 114 task cards = 17 + 97 ✓; 167 SUB ✓.

Structural blind spot (the reason I keep this Important): `plan.go:79–87` (`writable`) limits the tool to `Status` and `Release`; the comparison loop at `plan.go:209–225` covers only the projected fields. `Arch Milestone`, `Size`, `Language`, `Item Type` are printed `UNCHANGED` but never compared (`plan.go:226–237`). So zero drift cannot surface the contradictions below. Live metadata vs adopted rulings:

- TASK-0004 and TASK-0005 are `M1`; A4-R3 (`plan-amendment-a4.md:69–83`) rules `M0 · R0`. TASK-0067 is `M6`; A4-R3 rules `M7`.
- TASK-0004/0005 are `Done`; SUB-0004.1–.3 and SUB-0005.1–.3 are all `Todo` (13 Subtasks Done, 6 In Progress, 148 Todo, in total; `SUB-*` status has no repository source per A4-R11, `plan-amendment-a4.md:241–247`).
- TASK-0001 `Done` but SUB-0001.4 `In Progress`; TASK-0006 `Done` but SUB-0006.2 `In Progress` (D7 closed it, `progress.md:174`).
- The 9 build-lane cards (TASK-0106–0114) have null Release/Milestone/Language/Size/Item Type (105 typed `Task` + 9 untyped = 114).

Also verified: the Review Record's claim that a new PLAN file does not create a board item is correct and code-backed: `plan.go:177–182` "PLAN and EVAL items are never created or updated"; live `diff` with the remediation plan present reports 0 creates.

Read-only census route that worked: `gh api -X GET /users/pratik-saptarshi/projectsV2/6/items?per_page=100&fields=<ids> --paginate` (strict GET; no GraphQL needed). Field IDs: Status 457488545, Release 457488722, Arch Milestone 457488725, Language 457488760, Size 457488761, Item Type 457488790, Priority 459852073.

### F03 — run budget / D2 / TASK-0003 / TASK-0006
- Reported arithmetic reconciles: 4+4+6+7+2+4 = 27; +12+12 = **51 of 164** (`run-budget.md:67–72`).
- **TASK-0006 7-vs-8 remains unresolved; I did not prove otherwise.** Primary records enumerate four implementer RED→GREEN sequences (initial `cd600c2`…`86b7cd3`; fix 1 `057caf7`; fix 2 `6174a43`; fix 3 `0ce1475`; `progress.md:19,106–110`; `panel-followups.md` J14) and four reviews (`REVIEWS.md:18–22`). Whether the initial implementer and fix round 1 were one run ("same implementer", `progress.md:19`) is not recorded. `TASK-0006/report.md:490` itself says the count "is unresolved". A bare count of sequences would give 8; I do not assert 8 or 52.
- TASK-0003 (6 runs): the only disposition is the controller's "accepted retrospectively … Owner may overrule" (`progress.md:119`). D2 (`progress.md:171`) covers TASK-0004/0005 only. No owner ruling exists for TASK-0003 or TASK-0006 overruns. CONFIRMED.
- "Contradicts D2" is only partly true: `run-budget.md` already cites D2 and the 51 baseline. Residual stale text: `run-budget.md:91–93` still says the owner "reconciles … confirms or replaces the midpoint calendar" (future tense, though D2 adopted it), and `progress.md:4` still reads "midpoint kill check at day ~7" and "15 working days from 2026-12-12".
- Arithmetic is immaterial to either trigger (51 or 52 vs 124), hence Minor.

### F04 — blank line breaks the Tasks table
`progress.md:22` is the TASK-0114 row, **`:23` is empty**, `:24` begins TASK-0106. `git blame`: the blank line dates from 2026-12-12 (`27daa932`). Parser tolerance verified in code: `projection.go:159` skips any non-`|` line and keeps `inTasks` true until the next `## ` heading, so all 17 rows parse (live `plan` shows 17). The Markdown break is trace-only (GFM ends a table at an empty line, so rows :24–:29 render as loose text); I did not render it.

### F05 — criterion ledger
`criterion-ledger.md` has zero matches for `D4`…`D8`. It is dated 2026-12-13 (`d8b734c`) and has one appended A5-R6 section (the file was already edited in place once, in `d3666ae`, so it is not a pure snapshot). Stale rows contradicted by later evidence: `:34` "each a required check on develop PRs … NOT MET" (live `develop` protection requires `ci-required`, §3-F17); `:68` promotion rule "NOT MET" (the `eval-promotion` job and `cmd/evalpromote` exist; `panel-followups.md` J06). Preserve byte-identical as the plan says. Minor.

### F06 — honesty docs
- **PR #24 (`3d526ad`, merged as `fcfd66d`): 18 check-runs = 17 `github-actions` success + 1 `Sourcery review` skipped (`sourcery-ai`)**; combined status is empty (0 statuses). The plan's "17 successful Actions checks plus one skipped Sourcery review" is correct; `progress.md:12,181` "PR #24 18/18 checks" over-counts by treating the skipped external review as a check. Precision note: 17 check-runs = 16 workflow jobs (the `reproducible-build` matrix has two legs) and one of the "successes" is `policy-delta`, a SKIP stub.
- **Cross-runner:** `README.md:234` "observed only once" and `AGENTS.md:16` "verified on one machine only" understate. From 66 `ci` runs (`gh api actions/runs`, then per-run jobs): `cross-runner-compare` **success in 46 runs / 46 distinct head SHAs** (33 `pull_request`, 13 `push`; 2026-12-13T06:55Z → 2026-12-17T04:02Z); the macOS leg was **cancelled in 2 runs** (push on `develop` `f62e79e` run 49841628610, and `bde310e` run 49849899516, both 2026-12-16), each skipping the compare; 8 `ci` runs concluded `failure` (runs 12, 17, 34, 35, 36, 49, 58, 60). All comparisons are of the empty kernel stub on `linux/amd64`.
- Tooling omissions: `cmd/evalpromote` appears in neither `README.md` nor `AGENTS.md`; `cmd/fuzzbudget` is absent from `README.md`. `AGENTS.md:113` quotes "73 passed"; the ledger later records 76 (`progress.md:161`).
- Rust tests: `REQUIRED-CHECKS.md:57` "no Rust tests exist yet" vs `README.md:256` "golden-harness tests only" and the passing `eval/harness/rust-golden-selftest`.

### F07 — TASK-0082 brief / OD-1
No `docs/sdd/TASK-0082/` or `TASK-0092/` directory and no ledger row (`ls`, `grep` exit 1 on Tasks table; `progress.md:176,183` record only the D9 ruling). Registry has `planned` entries `eval/model/application-domain-scenarios` (R2) and `eval/domain/finding-disposition-invariants` (R1). v2:327 mandates "time-boxed, code-adjacent modeling … type sketches and scenario fixtures", which D9's "design-only" scheduling does not reconcile. OD-1 pilot repo unnamed (`owner-decisions-2026-12-16.md:65–66`; `evidence-and-gates.md:82`). AGENTS §6: a task with no anchor/brief is not executable. Latent: nothing depends on it before R1.

### F08 — closed-task gate evidence
Each sub-claim checked in primary records, not by absence:
- **TASK-0001/0002 lost handbacks:** `REVIEWS.md:3` ("hand-backs … not preserved verbatim"; "TASK-0001 and TASK-0002 … summarised from ledger notes only … compacted away"); `TASK-0001/report.md:279–280` ("reviewer identity/seat was not preserved … reconstructed"); `progress.md:12`.
- **TASK-0003 heads/family:** `docs/sdd/TASK-0003/report.md` has no reviewer head, seat or family (grep: zero hits for review head/sha/seat/family); `REVIEWS.md` has exactly one head SHA in total (`6957e46`, the D1 restack review). The `panel-followups.md` J14 table omits TASK-0003 entirely.
- **TASK-0006:** "Four heads: not recorded" (`panel-followups.md` J14); `TASK-0006/report.md:490` "reviewer identity/seat not preserved, reconstructed and not authenticated"; run disposition unresolved (F03).
- **TASK-0004/0005:** late seat records `TASK-0004/report.md:256` and `TASK-0005/report.md:17,33` ("not backdated"); five TASK-0005 commits lack template trailers (`progress.md:16`).
- TASK-0007/0008 also have no reviewed head (`panel-followups.md` J14); not in the plan's list, same class.
Severity reasoning in §2.

### F09 — stale board titles/bodies (live readback)
Live bodies end "Plan of record governs." Each affected item vs its superseding ruling:

| Item | Live text | Superseded by |
|---|---|---|
| SUB-0042.3 | "Worker receipt emission + kernel-side signing …; receipt verifies after kernel signing" | A4-R1 (`a4:25–39`) |
| SUB-0012.1 | "PURL normalization + digest capture" (M1) | A4-R7 (`a4:170–191`) |
| SUB-0016.1 | "subprocess/library seam" | A4-R7 (library option deleted) |
| SUB-0039.1 | "a build with any third module present fails the module-boundary fixture" | A4-R8 (`a4:193–205`) |
| SUB-0005.1 / .2 | "Go fuzz targets for decoders" / "cargo-fuzz targets for the three Rust parsers", Todo, M1 | A5-R1 (moved to decoder introduction) |
| TASK-0099 | title "…pointers-not-content receipts" | A4-R5 C-21 (`a4:105–126`); rename expressly deferred to a "corrective re-issue" |

Plus the F02 status/milestone contradictions. Census of other items was not exhaustive (167 SUB bodies were not each compared); TASK-0099 beyond its title is unchecked.

### F10 — registry semantics
- Mechanism: `evalindex_test.go:530–538` requires `e.Runner == a5r1Runner(...)` and `e.Asserts == asserts` (literal HTML text); the only overlay is the A5-R1 runner map (`:30–44`). So registry text cannot change without either editing the adopted HTML or adding an overlay. CONFIRMED (trace-only).
- **TASK-0022:** asserts "identical inputs → identical receipt bytes across two runs/machines … receipt goldens are compared byte-exactly"; A5-R4 (`a5:178–200`) narrows byte identity to the canonical decision payload and says signed envelopes are not compared whole. **Contradicted.**
- **TASK-0035:** "equals the parser's canonical set"; A4-R7 says the key is produced by the Go Identity context, not the parser. **Contradicted.**
- **TASK-0060:** "replays to a byte-identical snapshot; tampered event fails; out-of-order rejected"; A5-R3 (`a5:148`) adds signed cutoff, gaps, no live reads/writes/new signatures. **Incomplete, not contradictory.**
- **TASK-0099/0101/0105:** "receipt" terminology for the run record; A4-R5 C-21 deferred the rename, so this is a known open item. TASK-0102 is consistent. Beyond the seven named, I did not census the other 110 entries' assertions semantically.

### F11 — runners (all 117 entries)
Real packages: Rust `parsers`, `worker-runner` (`rust/Cargo.toml:3`); Go modules `…/autonomous-security-platform`, `/kernel`, `/control-plane`, `/gateway` (`go.mod`s; `go.work` uses `.`, `./control-plane`, `./gateway`, `./kernel`).
- Nonexistent Rust packages in runners: `asp-parsers` (TASK-0011, TASK-0012, TASK-0013) and `asp-worker` (TASK-0042, TASK-0109); all `planned`.
- `cargo fuzz run <x> (CI budget)`: TASK-0011, TASK-0012. Argument-bearing or annotated script/doc runners: TASK-0044 (`… (against a fixture fork PR)`), TASK-0045 (`restore_drill.sh dt`), TASK-0055 (`… all`), and doc runners TASK-0031, 0046, 0064, 0077.
- Go runners, counted as distinct (task, package) pairs: 7 point at existing packages (6 passing, 1 planned) and **80 planned pairs point at packages that do not exist yet**; all 6 passing Go runners resolve to existing directories. Script runners (`scripts/…`): 15 in total; the 4 passing ones exist, the 11 planned ones do not exist yet.
- TASK-0106: runner `go run ./cmd/vendorpin verify -all`, which covers only `skills/aep`; promoting it with that runner would be vacuous. `CheckRunnerTies` (`runnertie.go:128–177`) examines only `passing` entries and cannot detect vacuity.
- Plan's claim that existing negative tests already cover nonexistent packages and zero-test selectors is **correct**: `runnertie.go:1431` "is not a member of the Rust workspace", `:1467` "matches no runnable #[test]"; `runnertie_test.go:280–283`.
So no non-tieable entry can reach `passing` without failing the tie check, except the vacuous TASK-0106 case. Minor, with that sub-item latent Important.

### F12 — D5 trigger/sequence
Dependency edges (breakdown): TASK-0020 → 0015; TASK-0021 → 0017, 0019, 0020 (:281); TASK-0023 → 0006, **0021** (:301). So 0023 cannot precede 0020/0021, and moving it wholesale ahead creates a cycle (confirmed by graph). Whether 0020/0021 need a root `policy/` is unstated: the cards name no `policy/` path (checked :269–298). `REQUIRED-CHECKS.md:66–76` makes `policy-delta` fail "if `policy/` appears" with activation at TASK-0023, so a bundle placed at `policy/` by 0020/0021 would turn CI red before 0023 exists. That is the deadlock risk; it is hypothetical until their layout is chosen. The root-only blind spot is real and reproduced under F18. Needs the owner's trigger ruling. Minor (fails closed; no bundle exists).

### F13 — TASK-0092 timing
v2:246 TASK-0092 depends on TASK-0081 and **TASK-0082**; v2:315–317 puts TASK-0092 "before TASK-0036 / TASK-0051" ("the D4 floor-clearing rule is proven as a fixture before it is relied on"). D9 (`owner-decisions-2026-12-16.md:61–62`; `progress.md:176`) schedules only TASK-0082; it is silent on TASK-0092 placement. TASK-0036 is R1. Unresolved; invariant-adjacent (hard floor), so Important if left. No brief/ledger row exists (F07).

### F14 — implementer template
`TEMPLATE-implementer.md`: `:3` `/home/user/autonomous-security-platform` and `claude/kind-cori-qaqiai`; `:11` `Co-Authored-By: Claude Sonnet 5.5`; `:12` fixed `Claude-Session: https://claude.ai/code/session_01XA1rNLDbmXfxfY78RtDHfb`. Residue-grep result: each of the four patterns has 1 hit. Required content: 0 hits for `GLOBAL_ENGINEERING_PLAYBOOK`, `autonomous-secure-SDLC`, `agent-safe`, `dispatcher`, `family`. It also instructs ungoverned `bash scripts/eval/bootstrap.sh` (`:8`). Effect: every dispatch following it would stamp one fixed model and session on commits (provenance falsification) and skip governed-Cargo rules. Important.

### F15 — required-checks / dependency docs
`REQUIRED-CHECKS.md:57` "no Rust tests exist yet" (stale; golden-harness tests exist, F06). `DEPENDENCIES.md:12` says the CLI/gate exclusion "is the author's reading, pending owner confirmation (A2 §3.2)", but A4-R4 (`a4:85–`) confirms it. Also `REQUIRED-CHECKS.md:8–9,113–114` quote "12 jobs"/"15 jobs" (dated history; the workflow now has 16 jobs).

### F16 — midpoint / budget
No A/B/C choice is recorded on `develop` (`git grep -i midpoint` finds only the pre-recording obligation: `owner-decisions-2026-12-16.md:8,39`; `progress.md:171`). No remote branch carries a choice either. Calendar verified: 2026-12-14 is a Monday; day 6 = 12-21, day 7 = 12-22, day 8 = 12-23, day 15 = **2027-01-01** (Mon–Fri, no holidays). Ledger status counts: 6 `complete` (TASK-0001–0006), 2 `in progress` (0007, 0008); 33 core tasks have no ledger row. See §6 for triggers.

### F17 — `main` promotion path
`gh api repos/…/branches/main/protection`: `ci-required` (app 15368), `strict:false`, `enforce_admins:true`, no required reviews, force-push/deletion false: matches D4. `develop` identical. `main` = `c94b7dc` (initial commit, ancestor of `develop`); **zero PRs have ever had base `main`** (`gh api pulls?base=main&state=all` returned none). So the protected promotion path has never run. `TASK-0001/report.md:280` discloses this. Disclosure does not close the criterion, as the plan says.

### F18 — `notrun` alternate paths (**reproduced**)
Code: `bootgate/main.go:586–606` does one `os.Lstat(path)`; `ci.yml:299` passes the literal `policy`. I built `bootgate` from this tree into the scratchpad and ran `bootgate notrun policy-delta policy` in fresh scratch dirs (nothing in the repo touched):

| Scratch layout | Output | Exit |
|---|---|---|
| empty | `SKIP … target absent` | 0 |
| `policies/gate.rego` | `SKIP … target absent` | **0** |
| `opa/bundle/gate.rego` | `SKIP … target absent` | **0** |
| `bundle.tar.gz` | `SKIP … target absent` | **0** |
| `Policy/gate.rego` | `FAIL … target now exists` | 1 (**macOS APFS is case-insensitive; a Linux runner would SKIP**) |
| `policy/gate.rego` | `FAIL … target now exists` | 1 |

Proof level `unit-reproduced`: real binary, CI's exact arguments; the shim `scripts/ci/bootgate.sh` and a GitHub job were not run. Fail-open for any bundle outside the literal root `policy/` name.

### F19 — passing evals on in-progress tasks
`eval/index.json`: 117 entries, 11 `passing`, 106 `planned` (matches `AGENTS.md:12`). Passing entries whose ledger status is `in progress`: **exactly four**: TASK-0007 `eval/vendor/broken-pin`, TASK-0008 `eval/registry/index-consistency`, TASK-0113 `eval/skills/vendor-rebuild-deterministic`, TASK-0114 `eval/skills/master-skill-budget`. All are explained by owner rulings (D8 reopen for non-eval subtasks; A5-R6 keeps the passing synthetic evals pending review: `progress.md:21–22`). Documentation reconciliation only, hence Minor.

### F20 — volatile counts
Existing hard-coded counts: `AGENTS.md:12` (117/11/106), `:15` (16 jobs), `:113` ("73 passed", dated 2026-12-13, later 76), `:115` ("19 checks failed"). The forward claim ("new layers reintroduce stale counts") is a process prediction, not mechanically checkable; no lint exists for volatile counts.

## 4. Additional drift and gaps found

1. **Fifth-run record is outside the ledger.** `progress.md:171` and `evidence-and-gates.md:62–63` require a dated owner ruling "recorded … in the ledger" before a fifth run. This run (TASK-0008, reported 4 → 5) is authorized only by the scratch file `…/opencode/phase-0a-authorization.md`, not by any `docs/sdd` entry. The plan defers intake commits (Phase 0), so this is consistent with the plan but not with the literal D2 wording; ledger it at intake.
2. **`policy-delta` "success" is not evidence.** It reports `success` on every PR including #24 (a SKIP stub). Counting it among "successful checks" overstates (F06).
3. **`ci-required` and three PR-only jobs are `skipped` on `develop` pushes** (`e6c8f14`: 17 check-runs, 13 success, 4 skipped: `ci-required`, `commit-subjects`, `eval-promotion`, `promotion-guard`). Expected by design but means push runs never exercise the required aggregate.
4. **The same Anthropic model has already reviewed this plan twice** (Plan Review Record: "risk" assessor and "scoped re-check" are both `claudeAgent`/`claude-sonnet-5-5`; the plan discloses it). I am the same seat. Independence from the plan drafter (Mistral) and finding author (OpenAI) holds; independence from that earlier review pair is by fresh session only. The parent should weigh this.
5. **`progress.md:3–4` header is stale** (branch `claude/kind-cori-qaqiai`; "day ~7"; "from 2026-12-12").
6. **Board/ledger status vocabulary gap:** `SUB-*` statuses (13 Done, 6 In Progress) have no repository source and cannot be corrected by `projectsync` (A4-R11), so F09/F02 residuals cannot be closed through the tool.
7. **Unverified, not in F01–F20:** the Phase 4 claim that eval-registration release tags conflict with A2 milestones; I did not compare them.

## 5. CI: Actions checks vs skipped external reviews

- Workflow `ci` (id 450732158): 66 runs (plus 2 `dynamic` Dependency Graph runs): 58 success, 8 failure (listed in F06). Latest run: push on `develop` `e6c8f14`, `completed success`, 2026-12-17T04:02:02Z.
- **PR #24:** 17 Actions check-runs success + 1 external `Sourcery review` **skipped**; 0 PR reviews, 0 inline comments. PR #11: 2 inline comments (not itemized here).
- Sourcery is an external reviewer; a skipped review is neither a pass nor a block, and the `ci-required` aggregate does not consume it.
- No open PRs, no open issues; all 26 PRs closed (25 merged; #18 `test/protection-probe` closed unmerged).

## 6. M0 / R0 / R1 status counts and blockers

| Scope | Complete | In progress | Not started / no ledger row |
|---|---|---|---|
| **M0 core inventory** (A5-R1: TASK-0001–0008, 0079, 0080, 0096, 0097 = 12) | 6 (0001–0006) | 2 (0007, 0008) | 4 (0079, 0080, 0096, 0097) |
| **R0 core denominator** (41 tasks) | 6 | 2 | 33 |
| **R1** (TASK-0031+) | 0 | 0 | none started |
| Build-lane (0106–0114, tracked separately) | 1 (0112) | 2 (0113, 0114) | 6 (0106–0111) |

Complete counts are **ledger status words**, not evidenced completions. Under `evidence-and-gates.md` §2 item 4 (reviewer identity/seat, review scope/head) none of TASK-0001, 0002, 0003, 0006 qualify; 0004/0005 have seat records but late. Upper bound 6, lower bound 0–2 depending on strictness.

**Midpoint/budget blockers**
- **A/B/C ruling due 2026-12-21 (day 6): not recorded.** Day 7 = 12-22.
- Trigger 1, "fewer than 21 of 41 evidenced": **tripped on any reading** (≤6).
- Trigger 2, "124+ core runs with CAP-0 incomplete": **not tripped** (51 reported; ≤113 conditional remaining; unknown spend does not clear anything).
- Fifth-run tripwire: TASK-0008 is at 4 reported; this run is the owner-authorized fifth (gap 1 in §4). TASK-0006 has no beyond-4 ruling; TASK-0003 has only a controller disposition.
- Plan Phase 1A needs: allowances per seat (TASK-0008 needs ≥ implementer + reviewer), TASK-0006 7-vs-8, TASK-0003 disposition.

## 7. Remote branches, PRs, worktrees

- 24 remote heads; all non-`develop`/`main` branches are pre-squash history of merged PRs (large ahead counts are squash artifacts). `claude/kind-cori-qaqiai` was updated 2026-12-20T00:03:34Z by a merge of `develop`; its tree is **identical** to `develop` (empty `git diff --stat`), so no content change.
- 31 worktrees (including this one and the main checkout, which is on `docs/remediation-gap-plan` @ `0e72ea8`): all report `status --porcelain` empty (`--no-optional-locks`). No uncommitted work by other agents.
- Nothing has landed on `develop` since `e6c8f14`.

## 8. Claims that are not mechanically checkable

- Matrix rows marked "Reviewer judgment" (F01, F07, F12 partly, F13, F14 family-check record, F20); "minimal document set"; "residual inspection/write race" disclosure.
- Family independence: "controller-procedural; no dispatcher enforcement code" (the plan says so); the model-ID→family map is owner-adopted prose.
- "Zero drift" proves only Status/Release equality on 17 cards (F02).
- F04's Markdown rendering break and F10's overlay design are trace-only.
- The Review Record's historical seat list cannot be re-verified from the repo.
- `passing` ≠ passes: `CheckRunnerTies` is static and never executes tests (the plan states this).

## 9. Recommended Phase 1 inputs (no action taken)

Owner-only before any dispatch: A/B/C by 2026-12-21; ledger the fifth-run authorization; TASK-0003/0006 dispositions. Highest-value fixes by independent severity: F14 (template), F18 (alternate-path RED), F02/F09 residual-disclosure design, F13/F07 (R1 entry), F10 (overlay before TASK-0022/0035 dispatch). A strict-GET board census (F02 route above) is available and avoids ad hoc GraphQL.

## 10. Scratch artifacts (outside the repo)

Session scratchpad `/private/tmp/claude-501/-Users-neo--t3-worktrees-autonomous-security-platform-t3-17288506-9bfcd802b53d6bac/30d0a285-950e-4e8a-a053-ec4a25c4b7ea/scratchpad/`: `ps-plan.txt`, `ps-diff.txt`, `board-fields.json`, `board-items-raw.json`, `board.tsv`, `runs.tsv`, `xrunner.tsv`, `f18-bin/bootgate`, `f18-run/*`. None is in the repository.

## 11. Executed identity and final state

- Model: `claude-sonnet-5-5` (as declared in my system prompt; I cannot introspect the provider instance label). Harness: Claude Code Agent SDK running inside T3 Code.
- Session: `30d0a285-950e-4e8a-a053-ec4a25c4b7ea` (from my scratchpad path). Worktree `t3-17288506-9bfcd802b53d6bac`, branch `t3/17288506`. Delegating thread: `dd66780a-4647-4f9d-a5c9-f6eb4bbcb2d8`. I was not given my own T3 thread id and did not look it up.
- The session was resumed once after an interruption, in the same session. No sub-agents were spawned.
- Final: `pwd -P` and HEAD `0e72ea8…` unchanged; `git status --porcelain` empty; `develop` still `e6c8f14…`; no fetch, commit, push, PR/issue/board write or setting change.
