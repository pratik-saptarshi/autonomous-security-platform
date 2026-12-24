# Phase 0A pre-intake authorization record

Recorded: 2026-12-20T05:55:13Z (2026-12-19T23:55:18-0600 local)
Channel: OpenCode chat, owner question/answer

## Owner's verbatim instruction

"Phase 0A authorized"

## Owner's selected authorization details

- Investigator seat: **Claude Sonnet 5.5 (Recommended)** — provider instance `claudeAgent`, model ID `claude-sonnet-5-5`, family **Anthropic**, fresh session.
- Run and budget: **1 run; TASK-0008 (Recommended)** — one read-only investigator run, expressly authorized as TASK-0008's fifth run under `eval/registry/index-consistency` for the evidence/registry census. Stop for fresh authorization if more runs are needed.
- Local Git scope: **Worktree + fetch** — create a clean local worktree at existing plan commit `0e72ea8` and permit `git fetch`, with every fetch recorded as a local ref write.

## Owner-adopted minimal family map

- `opencode` / `console-mistral/mistral-5-flash` → **Mistral** (controller/drafter).
- `codex` / `gpt-6.3-astra` → **OpenAI** (original finding author).
- `claudeAgent` / `claude-sonnet-5-5` → **Anthropic** (authorized investigator).
- `codex` / `gpt-6.1-terra` → **OpenAI** (owner ruling 4.1, 2026-12-21).
- `antigravity` / `gemini-4-neon` → **Google** (owner ruling 4.1, 2026-12-21).
- `acpRegistry_mistal_vibe` / `mistral-large-4-0` → **Mistral** (owner ruling 4.1, 2026-12-21).
- `opencode` / `opencode-go/iceman-contributor-free` → **UNMAPPED — owner ruled 2026-12-21 ("Leave it unmapped").** It has no family entry by decision, not by omission: the seat is permanently outside the map and therefore never carries family-independent credit, including for the records-cluster corrections it drafted.
- Still unlisted and therefore still uncredited, awaiting a ruling: `codex`/`gpt-6.2-sol`, `codex`/`gpt-6-luna`, `antigravity`/`gemini-helium` (executed `gemini-helium-high`), `acpRegistry_mistal_vibe`/`mistral-5-0-flash`, `acpRegistry_mistal_vibe`/`deepseek-v4-1-flash-1017`.
- Any unlisted model or ambiguous mapping stops for an owner ruling. Provider alone is not family.

## Scope limits

Read-only census and independent verification only. This authorization does **not** approve remediation implementation, further task dispatch, board writes, push, PR creation/edit, branch-setting changes, or merge. Those require separate Phase 1 rulings.

## Pins and pre-dispatch evidence

- Plan branch/commit: `docs/remediation-gap-plan` at `0e72ea8fb7619fc94bb136c2b734315a6e4aee1a`.
- Plan SHA-256: `f8fefad89bcc82740fd2540545f96895d54581dac3b0a63d032dee98d779edde`.
- `develop` and `origin/develop` before and after authorized fetch: `e6c8f14c5ee40e67c1cd82d76dba1a85628b9d1f`.
- Authorized fetch executed: 2026-12-20T05:55:13Z; recorded here as a local ref write. No develop movement resulted.
- Live catalog checked before dispatch: `claudeAgent`/`claude-sonnet-5-5` present; `codex`/`gpt-6.3-astra` present; `opencode`/`console-mistral/mistral-5-flash` present. The catalog also hosts `claude-sonnet-5-5` under `antigravity`, so provider instance + model ID must be recorded together.
- `~/.local/bin/agent-safe --status`: `PASS: Governed agent admission`.
- Watchdog heartbeat: `NORMAL` at 2026-12-20T05:54:56.529328+00:00.
- Heartbeat observer: `NORMAL` at 2026-12-20T05:54:51.032181+00:00.

## Required post-handback check

Record the investigator's executed model and session/thread identity and verify they equal the cataloged `claudeAgent`/`claude-sonnet-5-5` seat and the Anthropic family mapping before counting the investigation as independent. A mismatch or unavailable evidence invalidates independence and stops the census.

## Clean census workspace evidence

- Created through `delegate_task` with `isolation: "worktree"` from parent commit `0e72ea8fb7619fc94bb136c2b734315a6e4aee1a`; no shell-created child checkout.
- Path: `/Users/neo/.t3/worktrees/autonomous-security-platform/t3-17288506-9bfcd802b53d6bac`.
- Branch: `t3/17288506`.
- `git rev-parse HEAD`: `0e72ea8fb7619fc94bb136c2b734315a6e4aee1a`.
- `git status --porcelain`: empty at creation and verified empty again after handback.
- Investigator delegate: `node:delegated-task:command%3Amcp%3Aab23ca17-f490-4b8b-a2ea-99947d045553%3Adelegate-task%3Aca5a5840-e05c-40e6-b7de-934818ab8f50`.
- Child thread: `thread:delegated-task:command%3Amcp%3Aab23ca17-f490-4b8b-a2ea-99947d045553%3Adelegate-task%3Aca5a5840-e05c-40e6-b7de-934818ab8f50`.

## Post-handback identity and interruption record

- Delegate metadata: provider instance `claudeAgent`; requested and executed model `claude-sonnet-5-5`; matches the authorized Anthropic seat.
- Investigator-reported session: `30d0a285-950e-4e8a-a053-ec4a25c4b7ea`; no subagents spawned.
- Harness thread `runCount` is **2**. Ordinal 1 was cancelled at 2026-12-20T05:58:18.888Z with system notice **"Server shut down"**. T3 then emitted **"T3 Code restarted and resumed this turn"** and ordinal 2 completed at 2026-12-20T06:12:13.144Z. Both ordinals report executed model `claude-sonnet-5-5` in the same investigator session; no second `delegate_task` or new owner prompt was issued.
- Treated as one logical investigation with an infrastructure interruption/resume, subject to owner confirmation if harness ordinals are charged as separate agent-runs. This distinction must be preserved in the ledger.
- Verification report: `/private/var/folders/6l/9y5yzjs54zq2sb15l8bhws7c0000gn/T/opencode/phase-0-verification.md`, 266 lines, SHA-256 `952927d7eb57b2df0f7e1a4ce8252f53042326d06da4e6d778f897387e6cc9b2` (independently recomputed by controller).
- Final worktree HEAD `0e72ea8fb7619fc94bb136c2b734315a6e4aee1a`, clean status; `origin/develop` remains `e6c8f14c5ee40e67c1cd82d76dba1a85628b9d1f`; monitors NORMAL at 2026-12-20T06:12:19Z/06:11:54Z.
- Independence limitations: the investigator is a fresh session but the same model/seat as the earlier risk assessor and scoped plan re-check. Independence from the Mistral drafter and OpenAI finding author holds; independence from those earlier Anthropic reviews rests only on fresh session/context and must be disclosed.
