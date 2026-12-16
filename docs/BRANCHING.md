# Branching and commit discipline

## Branch model

- `develop` is the default branch. All work lands here through pull requests.
- `main` accepts **promotion merges only**: a pull request into `main` must come from `develop`.
- Feature branches are named `docs/...`, `feat/...`, `fix/...` and target `develop`.
- Merge is the owner's explicit word; auto-merge is not armed.

## Commit discipline

Commit subjects, PR titles and branch prefixes follow Conventional Commits:
`type(scope)!: description` with type one of `feat fix docs style refactor perf test build ci chore revert`.
Fixtures live in `testdata/commit-subjects/`. Merge commits are excluded from the check. The check covers only commit subjects, not PR titles or branch names.

## What enforces this

| Rule | Enforcement in this repository | Status |
|---|---|---|
| Non-Conventional subject rejected | `ciguard subjects` via `scripts/ci/commit-subjects.sh`, CI job `commit-subjects` (pull requests) | In `ci-required`; CI has passed on GitHub (PR #24, 2026-12-16) |
| `main` only from `develop` | `ciguard promotion BASE HEAD BASE_REPO HEAD_REPO`, CI job `promotion-guard` (pull requests); also requires head repository == base repository, so a fork branch named `develop` is rejected | In `ci-required`; CI has passed on GitHub |
| Both checks block merging | GitHub branch protection: `develop` and `main` each require `ci-required` (GitHub Actions app, admin enforcement, no required review; applied 2026-12-16 under D4) | Applied and read back on 2026-12-16; live evidence in `docs/sdd/progress.md` |

Branch protection is repository settings, not verifiable from the repository alone; the readback evidence is recorded in the SDD ledger. `main` protection requires `ci-required` and blocks force pushes and deletions; no required code-owner review is configured because GitHub cannot accept an author's approval on a sole maintainer's own PRs (D4 bound recorded in `docs/deps/REQUIRED-CHECKS.md`).
