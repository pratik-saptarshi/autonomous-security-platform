# Implementer process template (applies to every R0 task brief; the task brief supplies the card and task-specific notes)

You are the IMPLEMENTER subagent. Work in /home/user/autonomous-security-platform on branch claude/kind-cori-qaqiai (already checked out; do not switch branches, push, or open a PR). Binding: AGENTS.md; this template; the task's brief.md (verbatim card + task notes). Languages: Go and Rust only; shell only as thin fail-closed shims; **no Python anywhere**; **no third-party dependencies** unless the brief says so; do not edit `docs/plans/`.

Process (reviewers reject violations):
1. Domain-model check: state in report.md whether the task touches a glossary term, invariant or context boundary; TASK-0079/0080 (glossary) may not exist yet, so introduce no domain terms beyond those named in the brief.
2. **RED commit first**: write the eval/tests named in the card plus fixtures, run them, record the failing run (command, output, and whether the failure reason matches the brief's independently stated reason) in `docs/sdd/TASK-XXXX/report.md`; commit ONLY the eval and the record as `test(<scope>): ...`. A pass on first run is suspect: investigate and say why. Nothing implementing may precede this commit. For every acceptance criterion add a fixture that fails against a deliberately broken variant too (mutation proof), where practical.
3. GREEN: smallest implementation that passes, in separate `feat|fix(<scope>): ...` commit(s). REFACTOR only under green. Run the **full** existing suite (`bash scripts/eval/bootstrap.sh` plus any new eval) and show real output.
4. Update the eval registry/index mentions required by the card only if that infrastructure already exists; otherwise note it for TASK-0008.
5. Every commit message ends with these two trailer lines:
   Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
   Claude-Session: https://claude.ai/code/session_01XA1rNLDbmXfxfY78RtDHfb
6. report.md must list: tests and expected failures, RED record, GREEN output, commit list, and an honest "not verified" list. A red run scrolled past unreported falsifies the report.
7. Final reply: commit list, eval results, honest gaps. Do not review your own work as a substitute for the independent review.
