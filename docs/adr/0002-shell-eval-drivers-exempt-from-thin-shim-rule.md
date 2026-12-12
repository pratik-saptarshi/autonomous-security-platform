# ADR-0002 — Test-only shell eval drivers under `scripts/eval/` are exempt from the thin-shim rule

Status: **Accepted by the owner, 2026-12-12** (the owner agreed to the recommended option on ruling I5 in `docs/sdd/progress.md`, raised by the M0 milestone validation and by Codex review of PR #9). Narrows AGENTS.md §4 for one defined class of file; supersedes nothing else.

## Context
AGENTS.md §4 says shell is "thin fail-closed shims only; no logic". Three eval drivers under `scripts/eval/` hold logic: `bootstrap.sh` (153 lines: builds, a reproducibility check, CI wiring checks), `bootgate_test.sh` (201) and `vendor_test.sh` (116) (result classification, assertions, counters, mutation orchestration). They only build, run and assert; they are black-box checks of the compiled gate tools, and the eval-first pillar requires them to exist before the code they test. Porting them to Go would be several tasks of rework and would remove checks that run the real binaries and shell entry points. The conflict was found in the M0 validation (ruling I5) and again in Codex's P1 on PR #9; neither the controller nor an agent may grant the exception.

## Decision
1. Shell files under `scripts/eval/` that are **test drivers** may contain test logic (assertions, counters, mutation harnesses, black-box invocation of built binaries).
2. The exemption holds only while every one of these is true. A file that breaks any of them is not exempt and must move to Go:
   - It is **test-only**: no gate, policy, signing, receipt, evidence or release path invokes it, and it is never shipped, deployed or installed.
   - It decides nothing the platform relies on. Gate and decision logic (exit codes, aggregation, classification of CI results, integrity checks) stays in Go, in `control-plane/cmd/bootgate`, `internal/...` and the kernel. The shell only asserts on those tools' behaviour.
   - It **fails closed**: `set -u`, any unexpected condition or missing tool exits non-zero, and a missing binary, empty output or empty value is a failure, never a pass.
   - It needs no network and no secrets, and reads nothing it should not (it works in a scratch copy where it mutates).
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
- The inline `security` job shell (see item 3).
- A line-count or complexity cap for the drivers is not set. Revisit at the M1 milestone if the drivers keep growing.
