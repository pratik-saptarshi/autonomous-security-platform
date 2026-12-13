# cmd/projectsync design (one page)

Status: implemented on this branch. `cmd/projectsync` is a thin `main` over `internal/projectsync`.
Purpose: project plan and task state from this repository **one way** into the private GitHub
Project #6 ("Autonomous Security Platform — Planning"). The repository is the only writer of the
data this tool owns; the board is a read model, never a source. Nothing is read back into the
repository (P1). The tool is build-lane tooling: it is not gate evidence, and no gate consumes it.

## Source of each projected field

| Item | Identity (title) | Projected fields | Repository source |
|---|---|---|---|
| Plan document | `PLAN <file stem>` | none | every regular `docs/plans/*.md` and `*.html` file |
| Task | `TASK-0001` | `Status` | `docs/sdd/progress.md` (the `## Tasks` table) plus `docs/sdd/TASK-*` directories |
| Eval | `EVAL TASK-0001 eval/repo/bootstrap-clean-clone` | `Release`, `Status` | `eval/index.json` entries |

Field values: task `Status` = `Done` when the ledger row says complete, else `Todo`
(a task with no ledger row is `Todo`, never a pass). Eval `Status` = `Done` for `passing`,
`Todo` for `planned`; `Release` is the entry's `release`. Anything else is an error.
The tool writes exactly `Status` in {`Todo`,`Done`} and `Release` in {R0..R5}; a live value
outside those sets (for example a human's `In progress`) is never overwritten.

## Identity, and what counts as an item

An item is identified by its **exact title**. The tool claims nothing else: it never reads an
item body, never renames an item, never inspects an item to decide ownership.
Classification of the live board:

- **planned**: exactly one live item has the planned title;
- **foreign**: any other live item (for example the pre-implementation findings). Reported with
  its title and count, left completely untouched; it is not an error, because the board
  legitimately holds items this tool does not own;
- **ambiguous**: two live items share one title, or two project fields share one name -> fail;
- **unknown item**: a live node with no id, no title or no content -> fail (nothing can be
  classified safely).

Residual risk, accepted and documented: a foreign item titled exactly like a planned item would
receive field updates (never a body or title edit). Field values the tool would never write are
refused instead of overwritten, which limits the damage to values in the tool's own vocabulary.

## Never written or read

- Item bodies: never queried, never written. The tracker owns them.
- Titles of existing items: no rename, no delete, no archive.
- No code path performs a delete, archive, convert-to-issue, field-schema creation, or project
  visibility change. The only mutations are `addProjectV2DraftIssue` (title only) and
  `updateProjectV2ItemFieldValue` (single-select values), and a test pins that set.

## Fail closed

Non-zero exit on: a malformed or unreadable source file, an unrecognised status or release, a
duplicate task row or eval entry, a missing project or field, an unknown single-select option, a
GraphQL error, an HTTP error, malformed JSON, a null node, a partial page (`hasNextPage` without a
usable `endCursor`, or an empty page that claims more), the call ceiling, or a missing token.
Exit codes: 0 ok, 1 failure or drift, 2 usage.

## Bounded calls, token, export

- Every GraphQL request counts; `-max-calls` (default 150) is a hard ceiling for the run.
- Token from `ASP_PROJECTSYNC_TOKEN`, else `GITHUB_TOKEN`, else `gh auth token`. It is never
  printed, and error text is scrubbed of it.
- `apply` prints the plan, then the diff, then applies only with `-apply` (default dry run).
  A failure mid-apply stops; already-applied changes stay applied and are reported.
- `export` is offline and writes `plan.json` only outside the repository, directory 0700, file
  0600 (atomic write, no symlinks).

## Subcommands

```
projectsync plan   [-root DIR] [-json]                          offline, prints the projection
projectsync export [-root DIR] -out DIR                         offline, JSON outside the repo
projectsync diff   [-root DIR] -owner OWNER -project N ...      read-only comparison
projectsync verify [-root DIR] -owner OWNER -project N ...      exit 1 on drift
projectsync apply  [-root DIR] -owner OWNER -project N [-apply] dry run unless -apply
```

## Verification

`go vet ./...`, `go test -count=1 ./...` (fake GraphQL server via `httptest`; no network, no real
project, no token in any fixture) and `go run ./cmd/doclint`.
