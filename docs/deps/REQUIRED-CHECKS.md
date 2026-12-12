# Required CI checks for `develop` (TASK-0006)

Status: **owner action pending.** Marking a job as a required status check is a
repository setting (branch protection or a ruleset on `develop`). Agents cannot and must
not apply it. Until the owner does, none of these jobs blocks a merge; they only report.

## Job names to mark required

The status-check names are the job ids in `.github/workflows/ci.yml` (workflow `ci`):

| Job (check name) | Family | Notes |
|---|---|---|
| `bootstrap-eval` | all-family clean-clone eval (TASK-0001) | overlaps go-checks and rust-checks by design |
| `go-checks` | Go: gofmt, vet, test over all workspaces | |
| `rust-checks` | Rust: fmt, clippy, test over `rust/` | |
| `security` | gitleaks (working tree and full history) | checksum-verified install, see below |
| `vendor-integrity` | `vendorpin verify -all` | also fails a PROVENANCE.md outside a registered tree |
| `docs-lint` | relative links and anchors in README, AGENTS, docs | |
| `shell-lint` | shellcheck (warning and above) on tracked `*.sh` | |
| `skills-verify` | skill library index | |
| `commit-subjects` | Conventional Commit subjects | pull_request only, by design |
| `promotion-guard` | `main` accepts only same-repo `develop` | pull_request only, by design |

`commit-subjects` and `promotion-guard` have a job-level `if: github.event_name == 'pull_request'`
because they need the PR's base and head. On a `push` event they are skipped, and GitHub counts a
skipped job as success for a required check. That is acceptable only because the same refs
are checked on the PR before the merge.

## `policy-delta` is deliberately not in the list

There is no policy bundle yet, so there is nothing to compare. The job runs
`scripts/ci/bootgate.sh notrun policy-delta policy`, which prints
`SKIP: policy-delta: this check did not run ...` and exits 0, and exits 1 if a `policy/`
directory appears before a real check exists. A green `policy-delta` therefore means
"nothing to check", not "policy unchanged". If it were marked required today, GitHub would treat it as
passed. Mark it required only once a real policy-delta check replaces this placeholder. The `aggregate`
subcommand of `bootgate` already refuses to count SKIP, or a missing result, as satisfying a required check;
a wrapper job using it could replace this exclusion later.

## Known limits

- One family per job is true of the seven family jobs. `bootstrap-eval` runs every toolchain, so a Go vet failure
  fails both `go-checks` and `bootstrap-eval`.
- `security` installs gitleaks v8.28.0 from the project's release page and verifies the
  pinned sha256 of the archive before extracting it. The pinned checksum was taken from the same release channel, so
  this gives integrity (the bytes did not change after pinning) but not authenticity (it does not prove
  the maintainers produced them). This is the same limitation filed upstream for NeuroStrata issue #750.
- `shell-lint` uses the shellcheck preinstalled on `ubuntu-latest`; its version is not pinned.
- Nothing here has run on GitHub yet. The first real run is the first pull request.
