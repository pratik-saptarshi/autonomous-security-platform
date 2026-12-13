# cmd/projectsync design (one page)

Status: implemented on this branch. `cmd/projectsync` is a thin `main` over `internal/projectsync`.
Purpose: project plan and task state from this repository **one way** into the private GitHub
Project #6 ("Autonomous Security Platform — Planning"). The repository is the only writer of the
data this tool owns; the board is a read model, never a source. Nothing is read back into the
repository (P1). The tool is build-lane tooling: it is not gate evidence, and no gate consumes it.

## Source of each projected field

| Item | Identity | Written by this tool | Repository source |
|---|---|---|---|
| Task | `TASK-0001` | `Status` on an existing item; creates a missing task titled `ID — title` | `docs/sdd/progress.md` (the `## Tasks` table) plus `docs/sdd/TASK-*` directories; the title comes from the brief's card line |
| Subtask | `SUB-0001.1` | never (no repository status source states one; see R2) | none |
| Eval | exact title `EVAL TASK-0001 <path>` | never (ruling R1) | `eval/index.json` entries (still parsed and validated) |
| Plan document | exact title `PLAN <file stem>` | never (ruling R1) | every regular `docs/plans/*.md` and `*.html` file |

Ruling R1: no PLAN or EVAL item is ever created or updated. The only create is a TASK item that
the repository plans define (a ledger row or a `docs/sdd/TASK-*` directory) and the board lacks.
`Apply` enforces this itself: a create whose ID is not a `TASK-####` is refused before any
mutation is sent, whatever the plan says, and so are two creates for the same ID.
A missing TASK that the repository gives no title (its brief has no card line, or there is no
brief) is not created and does not stop the plan: it is listed as
`UNTITLED TASK-0112: missing on the board, not created`, everything else is still planned, and
it counts as drift, so `verify` exits 1 while it exists. `apply` repeats the line in its report.
No title is ever invented. The line depends on the board: a card under the bare ID matches by identity, is updated like any
other, and is not listed, so `0 untitled` does not mean every task has a title.
Ruling R2: the ledger's status vocabulary is closed. `Status` is `Done` for `complete`, `In Progress`
for `in progress` or `blocked`, and `Todo` for an explicit not-started word (`open`, `todo`,
`not started`, case-insensitive, bold markers ignored). Every other cell — `fix round 1`, an empty
cell — states no status at all, so the item carries no `Status` and the live value is left alone. A
task with no ledger row is treated the same way. A `Done -> Todo` change is printed as `DOWNGRADE`,
distinctly from `UPDATE`; a `Done -> In Progress` change is an ordinary `UPDATE`. A live value
outside the tool's vocabulary is never overwritten. The option strings are the board's exact
spellings (`Todo`, `In Progress`, `Done`).

## Identity, and what counts as an item

A live item is identified by the **leading plan ID** of its title: `TASK-0001` or
`TASK-0001 — Repository skeleton: ...` both mean `TASK-0001`, and `SUB-0001.1`, `FN-0.1.1`,
`FEAT-0.1`, `CAP-0`, `GATE-*`, `ABUSE-*` are IDs too. The ID must be exact and followed by
`" — "` or the end of the title. Titles are the tracker's text: this tool never changes one.
Classification of the live board:

- **planned**: one live item has the projected identity;
- **foreign**: no plan ID at all (arbitrary titles) or a `TASK-####` that has
  no ledger row and no `docs/sdd/TASK-*` directory, so this tool manages only the tasks that have one, not the whole board; titles starting
  with `[` (`[P1] ...`, `[BLOCKING] ...`) are always foreign. Reported and left untouched;
- **unmanaged**: a plan ID of a kind the tool never writes (SUB, FN, FEAT, US, CAP, GATE, ABUSE)
  or a live PLAN/EVAL item matching the projection. Reported and left untouched;
- **near-miss**: a live title that starts with a projected TASK ID but is not that ID followed by
  `" — "` or the end (for example `TASK-0001: text`). Fails the whole plan, so a duplicate is
  never created next to it;
- **ambiguous**: two live items share a leading ID or an exact title, or two project fields share
  one name (case-folded) -> fail;
- **unknown item**: a live node with no id, no title or no content -> fail.

## Owner

The board may belong to a user or an organization. The project is read through
`repositoryOwner(login:) { ... on ProjectV2Owner { projectV2(number:) } }`, so both owner types
work; the tool never needs to know which one it has.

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
usable `endCursor`, or an empty page that claims more), truncated `fieldValues`, a near-miss
title, the call ceiling, or a missing token. An untitled task missing on the board is not a
failure: it is reported and verify treats it as drift. Exit codes: 0 ok, 1 failure or drift,
2 usage.

## Bounded calls, token, endpoint, export

- Every GraphQL request counts; `-max-calls` (default 150) is a hard ceiling for the run.
  `apply` computes the calls its mutations need and refuses before the first mutation when the
  remaining ceiling cannot finish them.
- Token from `ASP_PROJECTSYNC_TOKEN`, else `GITHUB_TOKEN`, else `gh auth token`. It is never
  printed, and error text is scrubbed of it. HTTP requests and the `gh` fallback are bounded by
  timeouts.
- A non-loopback endpoint must use HTTPS (an explicit scheme check, not only "refuse http");
  plain HTTP is accepted only for a loopback test server, because the token travels in the
  Authorization header.
- `apply` prints the plan first, then applies only with `-apply` (default dry run). The apply
  report lists every applied change (kind, ID, field, old and new value; never an item body),
  names any item that was created without all its fields set (`INCOMPLETE`), names any create
  that failed (`NOT CREATED`, so an earlier, fully created item is never blamed for it), and
  repeats the `UNTITLED` lines. A failure mid-apply stops; already-applied changes stay applied
  and are in that report. Re-running is safe by identity: an item the earlier run created is now
  live, so the next plan does not create it again.
- `-out` belongs to `export`; `plan`, `diff`, `verify` and `apply` reject it (exit 2).
- `export` is offline and writes `plan.json` only outside the repository, directories it creates 0700 (existing ones keep their mode), file
  0600 (atomic write; the output directory and `plan.json` may not be symlinks). An existing
  `plan.json` is replaced only if it has an export's envelope (schema 1, an items list, no unknown
  keys, at most 16 MiB; item values are not checked), so a larger export of its own is also refused. Limits: symlinked parent directories are followed
  (the outside-the-repository check runs on the resolved path); the checks are by path, so another process changing the
  directory during an export is not guarded against; the process umask can only narrow the modes. When no token variable
  is set, `gh` is found through `PATH`.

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
