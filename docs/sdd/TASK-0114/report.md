# TASK-0114 report: master skill `autonomous-secure-SDLC` and AGENTS.md invocation rule (controller-authored, independently reviewed)

Anchor: CAP-9 -> FEAT-9.9 -> TASK-0114 (INTERNAL; registration pending owner confirmation).

Deliverable: `.claude/skills/autonomous-secure-SDLC/SKILL.md` (78 lines, ~2.4k estimated tokens, description under 1,024 chars) and one rule in AGENTS.md section 7. Design facts it relies on come from the official Claude Code docs (A3 section 3): 1% listing budget, 1,536-char entry cap, 500-line body guidance, 5k-token per-skill re-attachment after compaction (25k shared), no auto-discovery outside `.claude/skills`, subagent preload injects full bodies.

Eval gate (enforced by `skillindex verify`): exactly one directory under `.claude/skills`; master <= 500 lines and <= 5,000 est. tokens; name matches; description <= 1,024 runes; contains `AGENTS.md` and `skills/aep/index/`; names every `owner_gated` skill by id; later hardening adds required phrases in the first 40 lines and a single-file directory rule.

Independent review findings addressed: `feature-pr-pipeline` (core) gated owner_gated + defer_asp because it authorises push/PR/auto-merge; `opencode-runner` gated (external egress); `remediation-cycle`, `pr-fleet-review`, `post-merge-spot-check` marked defer_asp; 'agent-surface role' defined; quick-map token total corrected.

Not verified: a live Claude Code session auto-listing and following the master (needs a fresh session); the master has not yet guided a real ASP task.
