# eval/repo/bootstrap-clean-clone

Eval for TASK-0001 (CAP-0 / FEAT-0.1; internal capability, no user story).
Run: `scripts/eval/bootstrap.sh` from anywhere inside the repository.

It clones the committed tree into a temp directory and asserts, offline
(`GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local CARGO_NET_OFFLINE=true`):

1. Go workspace (kernel, control-plane, gateway) builds, vets and tests with the documented command.
2. Separate Rust workspace (worker-runner, parsers) builds and tests with the documented command.
3. Zero third-party dependencies; no Python files.
4. Non-Conventional commit subjects (fixtures in `testdata/commit-subjects/`) are rejected.
5. PRs into `main` are accepted only from `develop` (promotion guard).
6. Two clean builds of the kernel binary in different directories give identical sha256
   (same machine only; cross-runner reproducibility is NOT proven by this eval).
7. The cross-runner artifact record: `reproducible_build.sh compare` accepts exactly one
   ubuntu-latest and one macos-latest record at the expected commit and target with equal
   hashes, and rejects a duplicate or missing runner, a wrong commit or target, a different
   hash, and an empty or malformed record.
8. CI workflow, `docs/BRANCHING.md` and the README build commands exist.
