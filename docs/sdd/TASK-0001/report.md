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

## GREEN record

Implementation commit: `6110c78 feat(repo): add Go and Rust workspace skeleton, CI and branch rules`. Command: `scripts/eval/bootstrap.sh`, exit code 0. (`go test` inside the eval also runs the `ciguard` unit tests in `control-plane/cmd/ciguard/main_test.go`; these were written together with the code in the GREEN commit, the RED driver being the eval and its fixtures.) Full output:

```
== TASK-0001 bootstrap-clean-clone eval ==
repo HEAD: 6110c78 (committed files only)
-- structure
PASS: exists: go.work
PASS: exists: kernel/go.mod
PASS: exists: control-plane/go.mod
PASS: exists: gateway/go.mod
PASS: exists: rust/Cargo.toml
PASS: exists: rust/Cargo.lock
PASS: exists: rust/worker-runner/Cargo.toml
PASS: exists: rust/parsers/Cargo.toml
PASS: exists: .github/workflows/ci.yml
PASS: exists: docs/BRANCHING.md
-- Go workspace
PASS: go build (documented)
PASS: go vet
PASS: go test
-- Rust workspace (independent of Go)
PASS: cargo build (documented)
PASS: cargo test
-- zero third-party deps, no Python
PASS: go.mod files declare no require
PASS: Cargo.lock lists only the 2 workspace crates
PASS: no Python files tracked
-- documented commands appear verbatim in README
PASS: README has: go build ./kernel/... ./control-plane/... ./gateway/...
PASS: README has: cargo build --locked --offline --manifest-path rust/Cargo.toml
-- commit-subject check (Conventional Commits)
PASS: ciguard builds
PASS: valid subjects accepted
PASS: rejected: 'Update stuff'
PASS: rejected: 'fixed the bug'
PASS: rejected: 'feat add thing'
PASS: rejected: 'feat:missing space'
PASS: rejected: 'Feat: wrong case type'
PASS: rejected: 'feature: unknown type'
PASS: rejected: 'feat(): empty scope'
PASS: rejected: 'feat: '
PASS: rejected: 'WIP'
PASS: rejected: 'Merge branch 'develop' into main'
PASS: empty input rejected (fail closed)
PASS: promotion develop->main allowed
PASS: promotion feat/x->main rejected
PASS: promotion into develop unrestricted
PASS: shim fails closed without binary
-- reproducible build (two clean clones, different directories, -trimpath)
    sha256 #1: c7f086bed9e9bea33816a0621b72570d85bead0bbab7f440511c74ddaab36583
    sha256 #2: c7f086bed9e9bea33816a0621b72570d85bead0bbab7f440511c74ddaab36583
PASS: kernel binary identical across directories (same machine only)
-- CI workflow wiring
PASS: ci.yml runs the bootstrap eval
PASS: ci.yml runs the commit-subject check
PASS: ci.yml runs the promotion guard
PASS: BRANCHING.md states develop default and main promotion-only
== result: 42 passed, 0 failed ==
```

Additionally ran the real shim against this branch's own commits (`scripts/ci/commit-subjects.sh 750f24d HEAD` with a locally built `bin/ciguard`): exit 0.

## Commits

See `git log` on branch claude/kind-cori-qaqiai: RED `853aa97 test(repo): add clean-clone bootstrap eval`; GREEN `6110c78 feat(repo): add Go and Rust workspace skeleton, CI and branch rules`; this report update.

## NOT verified / honest gaps

- CI has never executed on GitHub. `.github/workflows/ci.yml` is unrun; action versions are tag-pinned (`actions/checkout@v4`, `actions/setup-go@v5`), not SHA-pinned.
- Branch protection (develop default, main promotion-only, required checks) is repository settings and not verifiable from the repo; `docs/BRANCHING.md` says so. The promotion and subject checks only block if the owner marks the CI jobs required.
- Reproducible build: only same-machine, different-directory identical hashes (`-trimpath -buildvcs=false`) are shown. Cross-runner reproducibility (SUB-0001.4 "different runners") is NOT proven.
- No network use was needed (zero third-party deps), but the eval does not sandbox the network; it only sets GOPROXY=off, GOTOOLCHAIN=local, CARGO_NET_OFFLINE=true.
- Toolchain versions are not pinned in-repo (no `rust-toolchain.toml`; `go 1.24` directive only). Tested with go1.24.7 and cargo 1.97.0.
- The commit-subject check inspects subjects only, not PR titles or branch names; merge commits are excluded by the shim.
- Rust crates are empty stubs; Go packages are empty stubs. Nothing functional is shipped; README honesty table is unchanged.
- Process note: a stray no-op `python3 -` (no script, empty stdin) was accidentally invoked once in a shell command during implementation; it produced and committed nothing, and no Python exists in the repo (eval asserts it).

## Fix loop round 1 (run 3): RED record

Reviewer findings fixed: (1) fork spoof in promotion guard, (2) README overstates "pinned toolchains", (3) Minor: BRANCHING.md scope of the subject check.

New eval assertions (scripts/eval/bootstrap.sh): promotion interface becomes `ciguard promotion BASE HEAD BASE_REPO HEAD_REPO`; same-repo develop->main allowed, fork develop->main rejected, missing/empty repo args rejected (fail closed); ci.yml must pass `github.event.pull_request.head.repo.full_name` and `github.repository`; README must not contain "pinned toolchains"; BRANCHING.md must say "only commit subjects".

Honest caveat: the fork-spoof REJECT case ("develop->main from fork rejected") and the empty-repo reject cases pass against the old code only because the old binary exits 2 on the unknown 5-argument form; they are not independently RED. The genuine failures are the ones below (same-repo allowed, 3-arg form must fail closed, CI wiring, README, BRANCHING).

Command `scripts/eval/bootstrap.sh`, exit 1:

```
== TASK-0001 bootstrap-clean-clone eval ==
FAIL: promotion develop->main same repo allowed
FAIL: promotion into develop unrestricted (same repo)
FAIL: promotion without head repo rejected (fail closed)
FAIL: README claims 'pinned toolchains' (nothing is pinned)
FAIL: ci.yml passes head repo and base repo to promotion guard
FAIL: BRANCHING.md says only commit subjects are checked
== result: 43 passed, 6 failed ==
```

## Fix loop round 1 (run 3): GREEN record

Fix commit: `fix(repo): reject fork PRs in promotion guard, drop pinned-toolchains claim` (see git log for hash). `ciguard promotion BASE HEAD BASE_REPO HEAD_REPO` requires head repo == base repo for PRs into main and fails closed (exit 2) on missing or empty arguments; ci.yml passes `github.repository` and `github.event.pull_request.head.repo.full_name` (null head repo for a deleted fork becomes empty and is rejected). README now says "installed toolchains (Go 1.24+ minimum, current stable Rust)"; BRANCHING.md states only commit subjects are checked. Unit tests in `main_test.go` updated with fork and empty-repo cases. Process note: the first version of the fix commit missed the `main.go` change (a failed edit); the eval caught it (4 failures), and the commit was amended before anything was pushed.

Full-suite run `scripts/eval/bootstrap.sh`, exit 0:

```
== TASK-0001 bootstrap-clean-clone eval ==
repo HEAD: 84ca48a (committed files only)
-- structure
PASS: exists: go.work
PASS: exists: kernel/go.mod
PASS: exists: control-plane/go.mod
PASS: exists: gateway/go.mod
PASS: exists: rust/Cargo.toml
PASS: exists: rust/Cargo.lock
PASS: exists: rust/worker-runner/Cargo.toml
PASS: exists: rust/parsers/Cargo.toml
PASS: exists: .github/workflows/ci.yml
PASS: exists: docs/BRANCHING.md
-- Go workspace
PASS: go build (documented)
PASS: go vet
PASS: go test
-- Rust workspace (independent of Go)
PASS: cargo build (documented)
PASS: cargo test
-- zero third-party deps, no Python
PASS: go.mod files declare no require
PASS: Cargo.lock lists only the 2 workspace crates
PASS: no Python files tracked
-- documented commands appear verbatim in README
PASS: README has: go build ./kernel/... ./control-plane/... ./gateway/...
PASS: README has: cargo build --locked --offline --manifest-path rust/Cargo.toml
-- commit-subject check (Conventional Commits)
PASS: ciguard builds
PASS: valid subjects accepted
PASS: rejected: 'Update stuff'
PASS: rejected: 'fixed the bug'
PASS: rejected: 'feat add thing'
PASS: rejected: 'feat:missing space'
PASS: rejected: 'Feat: wrong case type'
PASS: rejected: 'feature: unknown type'
PASS: rejected: 'feat(): empty scope'
PASS: rejected: 'feat: '
PASS: rejected: 'WIP'
PASS: rejected: 'Merge branch 'develop' into main'
PASS: empty input rejected (fail closed)
PASS: promotion develop->main same repo allowed
PASS: promotion feat/x->main same repo rejected
PASS: promotion into develop unrestricted (same repo)
PASS: fork spoof: develop->main from fork rejected
PASS: promotion without head repo rejected (fail closed)
PASS: promotion with empty head repo rejected (fail closed)
PASS: promotion with empty base repo rejected (fail closed)
PASS: shim fails closed without binary
-- reproducible build (two clean clones, different directories, -trimpath)
    sha256 #1: c7f086bed9e9bea33816a0621b72570d85bead0bbab7f440511c74ddaab36583
    sha256 #2: c7f086bed9e9bea33816a0621b72570d85bead0bbab7f440511c74ddaab36583
PASS: kernel binary identical across directories (same machine only)
-- README honesty
PASS: README does not claim pinned toolchains
-- CI workflow wiring
PASS: ci.yml runs the bootstrap eval
PASS: ci.yml runs the commit-subject check
PASS: ci.yml runs the promotion guard
PASS: ci.yml passes head repo and base repo to promotion guard
PASS: BRANCHING.md states develop default and main promotion-only
PASS: BRANCHING.md says only commit subjects are checked
== result: 49 passed, 0 failed ==
```

Still not verified: the ci.yml `head.repo.full_name` expression has never been evaluated by GitHub Actions; a real fork PR was not exercised.

## D6 closure evidence (owner ruling 2026-12-16)

- **Fresh clean-clone offline build evidence:** `agent-safe bash scripts/eval/bootstrap.sh` on committed `b16e81d` (branch `docs/owner-rulings-d2-d11`; code tree identical to `develop` `fcfd66d`) exited 0 with `== result: 76 passed, 0 failed ==`. It cloned the committed tree and covered the Go workspace build/vet/test, Rust `cargo build --locked --offline`/`cargo test --locked --offline`, corpus and eval-index checks, fuzz budget, golden harness, vendor pinning, boot/scan gates, doclint and vendor integrity. Same-machine two-clone kernel hash at that head: `355758e22d454441b1b40faa8f9b4044de9f2cee103838d743a9e2515cc3c894` (both clones).
- **Recorded runner/hash comparable run (SUB-0001.4):** GitHub Actions run `49856582124` on `develop` `fcfd66d` (push, success). Both `reproducible-build` legs (`ubuntu-latest`, `macos-latest`) and `cross-runner-compare` succeeded. Artifacts `kernel-sha-ubuntu-latest` and `kernel-sha-macos-latest` both record `commit=fcfd66d9eef9afd03941fb2770fe9f3556ff471c`, `target=linux/amd64`, `sha256=8ffc1ea642e02224a4132509edeb9fe49a322e39362daf872a808af629a4194b` (equal across runners; still the empty kernel stub, not general reproducibility).
- **Main promotion/protection evidence:** live readback on 2026-12-16 via `gh api repos/pratik-saptarshi/autonomous-security-platform/branches/main/protection`: `protected: true`; required status check `ci-required` (GitHub Actions app `15368`); `enforce_admins.enabled: true`; `allow_force_pushes.enabled: false`; `allow_deletions.enabled: false`; no required pull-request review. `develop` readback: required `ci-required`, `enforce_admins.enabled: true`. CI on PR #24 (run `49851167940`) passed all 18 checks including promotion-guard.
- **Review record and run count:** original independent reviews of the implementation were recorded as initial + scoped re-review APPROVE after fix round 1 (`docs/sdd/REVIEWS.md`); the reviewer identity/seat was not preserved and is a reconstructed historical record, not authenticated. Owner D6 ruling (2026-12-16) accepted closure by fresh evidence plus the recorded comparable run. Runs used: 4 recorded (implementer, reviewer, fix round 1, scoped re-review); no fifth run was dispatched.
- **Not verified / limits:** reviewer identity/seat for the original review; a live promotion PR from `develop` to `main` after main protection was not opened (protection readback + promotion-guard check pass only); cross-runner equality is for the empty kernel stub only; CI executes on GitHub-hosted runners, not local host reproduction.
