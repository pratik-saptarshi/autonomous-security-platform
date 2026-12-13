# M0 close-out execution plan (decisions 1a–10a)

> Owner approved all recommended options on 2026-12-12. Decision 1a is already applied
> (local host configuration only). Merge stays the owner's explicit word.

**Goal:** close M0 honestly and unblock `TASK-0079`.
**Method:** one implementer per task, a reviewer from a different model family, eval/test-first
for any code (RED commit before GREEN), fix loop of at most 5 rounds.

## Global constraints

- `AGENTS.md` wins over any library skill. Go/Rust only, shell as thin shims, no Python.
- Do not edit existing documents under `docs/plans/`; rulings go in Amendment A4 and `docs/sdd/progress.md`.
- Free-tier models see public repository content only, never Project #6 content.
- At most 3 writing worktrees at once. No bare `cargo`; Rust checks use `~/.local/bin/agent-safe cargo ... --locked`.
- Agents do not call NeuroStrata `bootstrap`, `task_setup` or `get_snapshot`.
- Agents do not push, open PRs or merge. The orchestrator integrates and opens PRs.

## Tasks

| ID | Decision | Task | Implementer | Reviewer | Wave | Depends on |
|---|---|---|---|---|---|---|
| T1 | 6a, 7a, 9a | Amendment A4 + ledger rulings | SubQ Savant 1.4 | DeepSeek V4.1 Flash (Mistral) | 1 | – |
| T2 | 2a, 6a, 1a | `CODEOWNERS`, `SECURITY.md`, `.gitignore`, stale "CI never ran" docs | DeepSeek V4.1 Flash (free) | SubQ Savant 1.4 | 1 | – |
| T3 | 3a | macOS `bootgate` test `TMPDIR` fix, `shellcheck` SC2337 | DeepSeek V4.1 Flash (Mistral) | SubQ Savant 1.4 | 1 | – |
| T4 | 8a | Licence sweep of unverified `skills/aep` rows (report only) | SubQ Savant 1.4 Free | orchestrator spot-check | 1 | – |
| T5 | 10a | Project #6: private backup, then Batch A | SubQ Savant 1.4 | orchestrator count check | 1 | – |
| T6 | 8a | Withhold unverifiable skills; record A3 adoption | DeepSeek (Mistral) | SubQ | 2 | T4, T1 |
| T7 | 4a | Pin Go 1.27.5 and Rust 1.100.1; record fuzz-only nightly rule | DeepSeek (Mistral) | SubQ | 2 (CI lane 1) | T3 |
| T8 | 3a | Move CI `security` shell into a Go subcommand | SubQ | DeepSeek (Mistral) | 2 (CI lane 2) | T7 |
| T9 | 5a | Register eval IDs for v2/A1/A2/A3 tasks | DeepSeek (free) | SubQ | 2 | T1 |
| T10 | 5a | `bootgate boot` wiring, `planned→passing` guard, cron stub, ubuntu+macos matrix; fix `scripts/eval/bootgate_test.sh`, which on macOS prints FAIL lines and exits 0; make `scripts/eval/bootstrap.sh` run Cargo from `rust/` (host policy rejects `--manifest-path`) | SubQ | DeepSeek (Mistral) | 2 (CI lane 3) | T8, T9 |
| T11 | 10a | `cmd/projectsync` (stdlib Go, one-way plan/diff/apply/verify/export) | SubQ | DeepSeek (Mistral) | 2 | T5 |
| T12 | 5a, 7a | `TASK-0106` NeuroStrata pin (second pinned tree) | SubQ | DeepSeek (Mistral) | 3 | T1 merged |
| T13 | 5a | `TASK-0079 → 0080 → 0096 → 0097`, one at a time | SubQ | DeepSeek (Mistral) | 3 | T1 merged, T9 |
| T14 | 10a | Project #6 Batch B (missing A2/A3/ADR/ledger items) | SubQ | orchestrator count check | 3 | T11 merged |

## Pull requests

- **PR A** (docs and governance): this plan, T1, T2, T6.
- **PR B** (CI and toolchains): T3, T7, T8, T9, T10.
- **PR C** (`cmd/projectsync`): T11.

A whole-branch review runs before each PR is marked ready.

## Owner-only actions

- Protect `develop`, requiring `ci-required`.
- Enable GitHub private vulnerability reporting (referenced by `SECURITY.md`).
- Create the three Project #6 saved views if the API cannot (`Now`, `Findings by Priority`, `Gates & Decisions`).
- Merge each PR.

## Defaults taken (owner did not specify)

- The 59 pre-implementation findings stay in Project #6 and a private local backup, not in this public repository.
- `SECURITY.md` points to GitHub private vulnerability reporting.

## Review focus

- A4 text that restates private finding bodies, or claims a planned capability exists.
- A `CODEOWNERS` path that leaves the gate binary or workflow uncovered.
- A test fix that weakens production symlink rejection.
- A Go subcommand that passes when the download or checksum step fails.
- A Project #6 item marked `Done` without verification evidence.
