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
| Non-Conventional subject rejected | `ciguard subjects` via `scripts/ci/commit-subjects.sh`, CI job `commit-subjects` (pull requests) | Defined in `.github/workflows/ci.yml`; not yet executed on GitHub |
| `main` only from `develop` | `ciguard promotion BASE HEAD BASE_REPO HEAD_REPO`, CI job `promotion-guard` (pull requests); also requires head repository == base repository, so a fork branch named `develop` is rejected | Defined; not yet executed on GitHub |
| Both checks block merging | GitHub branch protection / required status checks | **Repository settings, not verifiable from the repo.** The owner must configure `develop` as default and mark the CI jobs required on `develop` and `main`. |

Nothing here claims branch protection is configured. CI workflow actions are pinned by tag, not by commit SHA (open hardening item).
