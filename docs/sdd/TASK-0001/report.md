# TASK-0001 implementation report

Task: Repository skeleton: Go + Rust workspaces, branch model, commit discipline (CAP-0 / FEAT-0.1; internal capability, fixtures stand in for story criteria per amendment F4).

## Domain-model check

TASK-0079/0080 (glossary) do not exist yet. This task introduces no domain terms beyond the directory names given in the brief (`kernel`, `control-plane`, `gateway`, `worker-runner`, `parsers`) plus tooling names (`ciguard`).

## Tests and expected failure (RED)

Eval: `eval/repo/bootstrap-clean-clone`, harness `scripts/eval/bootstrap.sh`. It clones the committed tree to a temp dir and asserts, with `GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local CARGO_NET_OFFLINE=true`:

| Assertion group | Expected failure before implementation |
|---|---|
| structure (go.work, 3 go.mod, Cargo workspace + lock, CI, BRANCHING.md) | files missing: no workspace skeleton |
| go build / vet / test with documented command | no main module / go.work |
| cargo build / test with documented command | `rust/Cargo.toml` does not exist |
| zero third-party deps, no Python | go.mod/Cargo.lock absent (Python check passes: guard, not a driver) |
| README has the two build commands verbatim | README has no build section |
| commit-subject rejection fixtures + promotion guard | `ciguard` does not exist (no Go module) |
| reproducible kernel build, two dirs, -trimpath, identical sha256 | no kernel module |
| CI wiring and BRANCHING.md | files missing |

## RED record

Command: `scripts/eval/bootstrap.sh` at HEAD 750f24d (eval files uncommitted at the time of the run; the eval clones HEAD, which has no skeleton, so the clone is identical to the post-RED-commit state for these purposes). Exit code: 1.

Failure reason matches the stated one ("no workspaces exist yet"): `go.work`, `kernel/go.mod`, `rust/Cargo.toml` etc. missing; `go: cannot find main module`; `manifest path rust/Cargo.toml does not exist`. Not a typo or harness bug: the harness itself ran every stage and the only PASS is the "no Python files" guard.

```
== TASK-0001 bootstrap-clean-clone eval ==
repo HEAD: 750f24d (committed files only)
-- structure
FAIL: missing: go.work (no workspace skeleton exists yet)
FAIL: missing: kernel/go.mod (no workspace skeleton exists yet)
FAIL: missing: control-plane/go.mod (no workspace skeleton exists yet)
FAIL: missing: gateway/go.mod (no workspace skeleton exists yet)
FAIL: missing: rust/Cargo.toml (no workspace skeleton exists yet)
FAIL: missing: rust/Cargo.lock (no workspace skeleton exists yet)
FAIL: missing: rust/worker-runner/Cargo.toml (no workspace skeleton exists yet)
FAIL: missing: rust/parsers/Cargo.toml (no workspace skeleton exists yet)
FAIL: missing: .github/workflows/ci.yml (no workspace skeleton exists yet)
FAIL: missing: docs/BRANCHING.md (no workspace skeleton exists yet)
-- Go workspace
FAIL: go build (documented)
    | pattern ./kernel/...: directory prefix kernel does not contain main module or its selected dependencies
    | pattern ./control-plane/...: directory prefix control-plane does not contain main module or its selected dependencies
    | pattern ./gateway/...: directory prefix gateway does not contain main module or its selected dependencies
FAIL: go vet
    | pattern ./kernel/...: directory prefix kernel does not contain main module or its selected dependencies
    | pattern ./control-plane/...: directory prefix control-plane does not contain main module or its selected dependencies
    | pattern ./gateway/...: directory prefix gateway does not contain main module or its selected dependencies
FAIL: go test
    | # ./kernel/...
    | pattern ./kernel/...: directory prefix kernel does not contain main module or its selected dependencies
    | FAIL	./kernel/... [setup failed]
    | # ./control-plane/...
    | pattern ./control-plane/...: directory prefix control-plane does not contain main module or its selected dependencies
    | FAIL	./control-plane/... [setup failed]
    | # ./gateway/...
    | pattern ./gateway/...: directory prefix gateway does not contain main module or its selected dependencies
    | FAIL	./gateway/... [setup failed]
    | FAIL
-- Rust workspace (independent of Go)
FAIL: cargo build (documented)
    | error: manifest path `rust/Cargo.toml` does not exist
FAIL: cargo test
    | error: manifest path `rust/Cargo.toml` does not exist
-- zero third-party deps, no Python
FAIL: go.mod files declare no require
    | 
FAIL: Cargo.lock lists only the 2 workspace crates
    | 
PASS: no Python files tracked
-- documented commands appear verbatim in README
FAIL: README missing: go build ./kernel/... ./control-plane/... ./gateway/...
FAIL: README missing: cargo build --locked --offline --manifest-path rust/Cargo.toml
-- commit-subject check (Conventional Commits)
FAIL: ciguard builds (no Go workspace / control-plane/cmd/ciguard yet)
    | go: cannot find main module, but found .git/config in /tmp/tmp.kOxXFCmexD/a
    | 	to create a module there, run:
    | 	go mod init
-- reproducible build (two clean clones, different directories, -trimpath)
FAIL: kernel binary build for reproducibility check (no kernel/cmd/kernel yet)
    | go: cannot find main module, but found .git/config in /tmp/tmp.kOxXFCmexD/dir-one-xxxxxxxx
    | 	to create a module there, run:
    | 	go mod init
-- CI workflow wiring
FAIL: ci.yml runs the bootstrap eval
    | grep: .github/workflows/ci.yml: No such file or directory
FAIL: ci.yml runs the commit-subject check
    | grep: .github/workflows/ci.yml: No such file or directory
FAIL: ci.yml runs the promotion guard
    | grep: .github/workflows/ci.yml: No such file or directory
FAIL: BRANCHING.md states develop default and main promotion-only
    | grep: docs/BRANCHING.md: No such file or directory
== result: 1 passed, 25 failed ==
```
