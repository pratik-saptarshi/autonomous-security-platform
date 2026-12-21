# Implementer process template (applies to every task brief; the task brief supplies the card, workspace, seats, and task-specific notes)

You are the IMPLEMENTER subagent for one task. Binding, in order: `AGENTS.md`; the global engineering playbook; this template; the task's `brief.md` (verbatim card + task notes). Languages: Go and Rust only; shell only as thin fail-closed shims; **no Python anywhere**; **no third-party dependencies** unless the brief says so; do not edit `docs/plans/`.

## Run parameters (from the brief; never inferred)

- **Workspace:** the concrete repository or worktree path the brief names (under `~/Git-SCM` or `~/Build`). Work only there.
- **Branch:** the branch the brief names and that is already checked out. Do not switch branches, push, or open a PR.
- **Seat:** your provider/model identity as recorded in the brief. A seat absent from the owner-adopted family map is not independent credit.
- **Commit trailers:** use exactly the trailer lines the brief supplies for this task. Never copy another task's model identity or session URL.

## Environment and governed execution

- Read and apply `~/.config/engineering/GLOBAL_ENGINEERING_PLAYBOOK.md` before any shell or build work; it is standing host governance.
- At task start, and before any other skill, load the master skill `.claude/skills/autonomous-secure-SDLC/SKILL.md`, as the Skills rule in `AGENTS.md` §7 requires; it routes a small, budgeted set of skills from `skills/aep` by path. If that path is absent in your workspace, say so in `report.md` and continue — do not substitute another skill. Skills are advisory and grant no authority.
- Rust: never run raw Cargo. From a fresh ungoverned parent shell, run `~/.local/bin/agent-safe cargo test --locked --offline` from `rust/`. Inside an already governed session, first verify `command -v cargo` resolves to the governed cargo dispatcher, then run `cargo test --offline --locked`. Never nest `agent-safe`, never pass `--manifest-path`, and never disable offline mode.
- Node/pnpm: verify admission and the host monitors first; use existing project scripts and get explicit authorization before installing dependencies.
- Never run concurrent heavy Rust and Node builds.

## Process (reviewers reject violations)

1. Domain-model check: state in `report.md` whether the task touches a glossary term, invariant, or context boundary; TASK-0079/0080 (glossary) may not exist yet, so introduce no domain terms beyond those named in the brief.
2. **RED commit first**: write the eval/tests named in the card plus fixtures, run them, record the failing run (command, output, and whether the failure reason matches the brief's independently stated reason) in `docs/sdd/TASK-XXXX/report.md`; commit ONLY the eval and the record as `test(<scope>): ...`. A pass on first run is suspect: investigate and say why. Nothing implementing may precede this commit. For every acceptance criterion add a fixture that fails against a deliberately broken variant too (mutation proof), where practical.
3. GREEN: smallest implementation that passes, in separate `feat|fix(<scope>): ...` commit(s). REFACTOR only under green. Run the **full** existing suite (`bash scripts/eval/bootstrap.sh` plus any new eval) and show real output.
4. Update the eval registry/index mentions required by the card only if that infrastructure already exists; otherwise note it for TASK-0008.
5. Commit messages use the trailer lines supplied by the brief for this task (step "Run parameters"). If the brief supplies none, add none.
6. `report.md` must list: tests and expected failures, RED record, GREEN output, commit list, and an honest "not verified" list. A red run scrolled past unreported falsifies the report.
7. Final reply: commit list, eval results, honest gaps. Do not review your own work as a substitute for the independent review.
