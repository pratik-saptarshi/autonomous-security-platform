# ADR-0002 — Test-only shell eval drivers under `scripts/eval/` are exempt from the thin-shim rule

Status: **Accepted by the owner, 2026-12-12.** The owner agreed to the recommended option on ruling I5 in `docs/sdd/progress.md` (raised by the M0 milestone validation and by Codex review of PR #9): exempt test-only eval drivers under `scripts/eval/`, written as a new document, never covering gate or platform logic. The owner's approval is that one-line agreement. The exact conditions in the Decision, the carve-out in item 3 and items 4 and 5 are the controller's wording of that recommendation and were reviewed by an independent reviewer, not separately by the owner; the owner may amend them. Narrows AGENTS.md §4 for one defined class of file; supersedes nothing else.

## Context
AGENTS.md §4 says shell is "thin fail-closed shims only; no logic". Three eval drivers under `scripts/eval/` hold logic: `bootstrap.sh` (153 lines: builds, a reproducibility check, CI wiring checks), `bootgate_test.sh` (201) and `vendor_test.sh` (116) (result classification, assertions, counters, mutation orchestration). They only build, run and assert; they are black-box checks of the compiled gate tools, and the eval-first pillar requires them to exist before the code they test. Porting them to Go would be several tasks of rework and would remove checks that run the real binaries and shell entry points. The conflict was found in the M0 validation (ruling I5) and again in Codex's P1 on PR #9; neither the controller nor an agent may grant the exception.

## Decision
1. Shell files under `scripts/eval/` that are **test drivers** may contain test logic (assertions, counters, mutation harnesses, black-box invocation of built binaries).
2. The exemption holds only while every one of these is true. A file that breaks any of them is not exempt and must move to Go:
   - It is **test-only**: no *platform* gate, policy, signing, receipt, evidence or release path invokes it, and it is never shipped, deployed or installed. It may be run by this repository's own CI (`bootstrap.sh` is the `bootstrap-eval` job, which feeds `ci-required`); that is repository hygiene, not platform runtime, and it is why condition 5 and the independent review of these files matter.
   - It decides nothing the *platform* relies on. Platform gate and decision logic (exit codes, result aggregation and classification, evidence and integrity checks) stays in Go, in `control-plane/cmd/bootgate`, `internal/...` and the kernel. The shell only asserts on those tools' behaviour. Test verdicts about this repository itself are accepted shell logic: `bootstrap.sh`'s reproducibility hash comparison and its CI-wiring and README `grep` checks, and the assertion counters in the other two drivers.
   - It **fails closed**: it sets `set -u` and counts failures (the current drivers do not use `set -e`), exits non-zero when any check fails or a tool is missing, and treats a missing binary, empty output or empty value as a failure, never a pass.
   - It uses no network and no secrets (the M0 validator ran the bootstrap eval under `unshare -rn`), and it works in a temporary directory (`mktemp -d`, removed on exit; `bootstrap.sh` builds in clones) and does not modify the working tree.
   - It passes `shellcheck -S warning` in CI (the `shell-lint` job, which covers every tracked `*.sh`).
3. **Not covered:** shell in `scripts/ci/` (the shims `bootgate.sh` and `commit-subjects.sh` stay thin), any shell outside `scripts/eval/`, and the inline `run:` steps in `.github/workflows/ci.yml`. The inline shell of the `security` job (download, checksum verification, gate invocation) holds logic and is **not** exempted by this ADR; it stays on the open-items list for a ruling or a move into Go.
4. **Direction of travel:** where the code under test is Go, new checks go in Go (`go test`). Shell drivers are for black-box checks of built binaries and shell entry points. TASK-0004 and later tasks follow that default.
5. AGENTS.md §4 gets a one-line pointer to this ADR. Nothing else in §4 changes. Python stays prohibited, and this ADR does not touch it.

## Consequences
- PR #9's P1 is answered by this ADR; the three drivers stay shell.
- Reviewers check the five conditions in item 2 whenever a file under `scripts/eval/` changes.
- If any condition cannot be kept, the file moves to Go. That is not a policy change, only the exemption ending.
- Risk accepted: shell assertions are harder to unit-test than Go. Mitigation: the drivers are themselves mutation-tested by independent reviewers, and the Go tools they exercise have their own `go test` suites.

## Not covered / open
- The inline `security` job shell (see item 3). **Resolved:** it now lives in `control-plane/cmd/securityscan` (Go), and the workflow step is a thin call.
- A line-count or complexity cap for the drivers is not set. Revisit at the M1 milestone if the drivers keep growing.

## Addendum (2026-12-16): `reproducible_build.sh` named, and a label corrected
Owner instruction of 2026-12-16 ("fix these") on a Minor finding from the validation of PR #11. This addendum adds to the Decision above; it removes nothing from it.
- `scripts/eval/reproducible_build.sh` (179 lines) is an eval driver under `scripts/eval/` and is covered by this ADR. Its two subcommands are named here because CI runs them directly: `build` (two clean local clones, one fixed target, one build each, equal hashes or no record; the `reproducible-build` job on each runner) and `compare` (reads every per-runner record and requires exactly one from each expected runner, for the expected commit and target, with equal hashes; the `cross-runner-compare` job). Their verdicts feed `ci-required`, as the hash comparison and `grep` checks in `bootstrap.sh` already do. They are accepted test logic of the same class: a verdict about this repository's own build, not a decision the platform relies on.
- The five conditions are met by the script as read on 2026-12-16: it fails closed (`set -u`, and an explicit non-zero return at every failure point: a missing tool, failed build, empty hash, malformed record or mismatch); it uses no network (it clones this repository locally and builds with `GOPROXY=off` and `GOTOOLCHAIN=local`); it holds no secrets; and `shell-lint` covers it. The `compare` logic is the part most worth reviewing when it changes.
- The header of that script and of `bootgate_test.sh` called themselves a "Thin harness". That was inaccurate for a 179-line driver with comparison logic, and is replaced by a pointer to this ADR. The shell remains logic; the label no longer says otherwise.
- Not decided here: whether `compare` should move to Go. It is a legitimate option if the script keeps growing (the existing "revisit at M1" note in Not covered / open still stands).
