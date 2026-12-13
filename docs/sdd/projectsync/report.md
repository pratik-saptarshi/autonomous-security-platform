# T11 / projectsync report

Status: implemented on this branch, unpushed, unreviewed.

## Domain-model check

Build-lane tooling (SDLC planning store: Project #6 is a read model the repository writes into). It introduces no glossary term, bounded context or gate invariant. Invariants honoured by design: P1 (the repository is the only writer of its own state; the board is never read back), P6 (no approval, signing or policy path; it cannot delete, archive or widen anything), P4/P5 (every ambiguity, unknown item, API error or partial page fails closed with a non-zero exit), P10 (one stdlib-only binary, no service, token from the environment or `gh auth token`).

## Files

- Design (one page): `docs/sdd/projectsync/design.md`
- Library: `internal/projectsync/{types,projection,client,plan,apply,export,token,run}.go`
- CLI: `cmd/projectsync/main.go`
- Tests: `internal/projectsync/{helpers,projection,plan,client,fetch,apply,export,token,cli}_test.go`

## RED record (commit f474c4c)

`go vet ./internal/projectsync ./cmd/projectsync` was clean; the stub compiled with
the final signatures and returned "not implemented" (CLI: exit 99).

Command: `go test -count=1 ./internal/projectsync`

Result: `FAIL ... 0.427s`, 44 of 50 top-level tests failed on assertions
(`not implemented`, `exit = 99, want 2/1`, `error = not implemented, want it to
mention ...`), not on compile errors or panics. The independent failure reasons
the reviewer should check are in the task brief; each maps to at least one
failing test (silent truncation -> over-budget/pagination tests; non-determinism
-> `TestMarshalProjectionDeterministic`; executing `-src` -> no such input exists
here, the repository root is the only input; accepting a script by extension ->
n/a, the plan-doc allowlist is by exact name pattern; path traversal -> symlink
tests; verify depending on network -> every board test uses a fake `httptest`
server and the offline tests need no token).

Six tests passed against the stub by coincidence: all are negative-only cases
that expect a refusal the stub happens to give for the wrong reason
(`TestApplyMutationSetIsClosed`, `TestClientRejectsBadOptions`,
`TestExportRefusesInsideRepository`, `TestExportRefusesSymlinkedTarget`,
`TestResolveTokenFailsClosed`, `TestResolveTokenErrorNeverEchoesToken`).
The count was re-measured from the RED commit (`git archive f474c4c` into a
scratch directory, `go test -v`): 50 top-level tests, 44 FAIL, 6 PASS. Each was
re-verified against the real implementation.

## GREEN (commit e8235b1)

```
$ go vet ./... && go test -count=1 ./...
ok  .../internal/projectsync    0.467s
(and the six pre-existing packages, all ok)
$ go run ./cmd/doclint
doclint: ok
$ go test -race -count=1 ./internal/projectsync
ok  .../internal/projectsync    1.647s
$ go test -count=1 -v ./internal/projectsync | grep -c -- '--- PASS'
86        (0 failures)
```

Real repository, read-only: `go run ./cmd/projectsync plan` -> 97 items
(8 plan documents, 9 tasks, 80 evals), no network, no writes. The count follows the eval registry, so it differs on a later tree.

## Test edits made during GREEN (disclosed, not hidden)

The RED commit's tests were not all literally correct. In the GREEN commit:

1. `projection_test.go`: the "non-regular plan doc" case used `docs/plans/README.md`
   as a *regular* file, contradicting its own name and exercising the wrong branch;
   it is now a directory named `README.md`. Added `TestLoadProjectionEmptyPlanDir`
   (a missing `docs/plans` is an empty source, pinned).
2. `plan_test.go`: `FormatPlan` quotes values (`"Todo" -> "Done"`), so the
   expectation was corrected to the quoted form; the assertion is unchanged in
   strength.
3. `apply_test.go`: the fixture client ceiling 5 was below the calls the fixture
   plan needs (5 creates with fields); raised to 60. `TestApplyUpdatesThenCreates`
   now counts mutations (a create with N fields is 1 + N mutations, which is what
   `Apply` returns and what the CLI reports); the emission counts are still asserted
   exactly. `TestApplyMutationSetIsClosed` no longer lists the bare prefix
   `updateProjectV2` as forbidden (it prefixes the one allowed update mutation) and
   instead scans every `*ProjectV2*` name in the source against the allowlist.
4. `helpers_test.go`: foreign-item fixture titles are synthetic ("Foreign item
   alpha/beta"); no real board content is in the repository.

## What is not verified

- Nothing has touched the real Project #6: no live read, no live write, no token
  was used. The GraphQL queries are checked only against a fake server that
  mirrors the documented schema shape; field names (`fields`, `items`,
  `fieldValues`, `addProjectV2DraftIssue`, `updateProjectV2ItemFieldValue`) are
  from public GitHub documentation, not from a live response.
- Pagination across many pages, the call ceiling under real latency, and the
  `gh auth token` path (the binary is never invoked in tests) are unverified.
- DraftIssue and Issue content types are both assumed to expose `title`; a
  PullRequest item and other content types are not covered. Items with other
  content types are expected to fail closed: the query asks `title` only for
  DraftIssue, Issue and PullRequest, so a node of another type reads as having
  no title and the run stops with "unknown item" instead of planning on it.
  That expectation is by construction, not exercised by a test.
- The owner is passed to both `organization` and `user`; real GitHub returns one
  null. A live reply shape that differs (for example a 404-style GraphQL error
  instead of nulls) is unverified, though any error fails closed.
- No CI job or bootstrap eval step was added (the brief's verification is vet,
  test and doclint only); the tool is not wired anywhere.
- The residual risk that a foreign item titled exactly like a planned item would
  receive field updates is documented in the design, not eliminated.

## Fix round 1

RED first: commit `218cb50` changes/adds tests only and fails to build against
the round-0 API (`CreateTitle`, `Unmanaged`, `Change.ID`, `Change.Downgrade`,
`Remaining`). GREEN follows.

| Finding | Disposition |
|---|---|
| C1 user-owned board | Fixed: the query reads `repositoryOwner(login:) { ... on ProjectV2Owner { projectV2 } }`; tests cover a user-shaped and an organization-shaped reply and assert the owner variable. |
| C2 title identity | Fixed: identity is the leading plan ID followed by `" — "` or the end; `[` titles are foreign; duplicate leading IDs fail; titles are never written. |
| R1 no PLAN/EVAL writes | Fixed: the projection still validates plans and evals, but the plan never creates or updates them; a live match is reported `UNMANAGED`. |
| R2 no downgrade on silence | Fixed: a task with no ledger row carries no `Status`, so the live value is untouched; an explicit open row yields a marked `DOWNGRADE` line. |
| I1 call budget | Fixed: `Apply` computes the mutations it needs and refuses before the first mutation; a test asserts zero mutations were sent. |
| I2 near-miss titles | Fixed: a title starting with a projected TASK ID but not continued by `" — "` fails the plan. |
| Eval trailing data | Fixed: the decoder must end at `io.EOF`; `}` and `]` suffixes are tested. |
| Stray files in `docs/plans` | Fixed: hidden entries (`.DS_Store`) are skipped; a visible unexpected file still fails. |
| Non-HTTPS endpoint | Fixed: plain HTTP is accepted only for loopback hosts. |
| Timeouts | Fixed for HTTP requests (default 30 s, tested). The `gh auth token` fallback is bounded at 30 s but is not exercised by tests. |
| `fieldValues` truncation | Fixed: the query asks for `pageInfo` and the run fails on `hasNextPage` instead of planning on partial data. |
| `out` is a symlink | Fixed: refused before any mkdir/chmod; tested that nothing is written through it. |
| RED counts | Corrected above (50/44/6, measured from the RED commit). |
| AGENTS.md | `cmd/projectsync` and `internal/projectsync` added to section 1. |

Still unverified: every live-board assumption (the queries are exercised only
against the fake server), the user- and organization-owner shapes against real
GitHub, the `gh` timeout, and real-board pagination.

## Fix round 2

RED first: commit `8b783a7` changes/adds tests only and fails to build against
the round-1 API (`ApplyResult`, `AppliedChange`, `FormatApplyResult`). GREEN
follows.

| Finding | Disposition |
|---|---|
| 1 status vocabulary | Fixed: `ParseLedger` returns a Status per task instead of a bool. `complete` -> Done; `open`, `todo`, `not started` (case-insensitive, bold markers ignored) -> Todo; every other cell, including `in progress`, `blocked`, `fix round 1` and an empty cell, maps to "" so the item carries no Status and the live field is untouched. `TestLedgerStatusVocabulary` pins all eleven words end to end; the fixture's open row is now an explicit `open`. The real `docs/sdd/progress.md` was re-checked: its six rows all say `complete` (Done) and the three directory-only tasks carry no Status. design.md updated. **Superseded 2026-12-13 (owner ruling):** `in progress` and `blocked` now map to In Progress, the four reopened tasks carry `in progress`, and the board spells the option `In Progress`; see ruling R2 in design.md. |
| 2 apply reporting | Fixed: `Apply` returns an `ApplyResult` (mutation count, each applied change as kind/ID/field/old/new, and the created IDs left incomplete); `FormatApplyResult` prints it on success and on a partial stop, and the CLI prints it in both cases. No item body is ever printed. Tests: the exact per-change list, a mid-apply failure that names the half-set create, and a re-run that applies against the fake server, rebuilds the view from what the server received, and plans nothing to create. |
| 3 non-TASK create | Fixed: `Apply` refuses a create whose ID is not `TASK-####` before the first mutation, whatever the plan says; `TestApplyRefusesNonTaskCreate` checks an EVAL, a SUB and a PLAN create and that the server saw no request. |
| 4 https | Fixed: the scheme is checked explicitly for every non-loopback host (`!isLoopback && scheme != https` -> refuse); earlier this was "refuse http", which let any other scheme through the first check's allowlist only by accident. `TestClientRequiresHTTPSForNonLoopback` pins both directions. |
| 5 `-out` | Fixed: `-out` is accepted only by `export`; `plan`, `diff`, `verify` and `apply` exit 2 before any read or call. |
| 6 report SHAs | Fixed: the RED/GREEN/records SHAs now cite the commits reachable from this branch (`f474c4c`, `e8235b1`, `2cf024a`), and "not verified" now states that items with other content types are expected to fail closed. |

Non-vacuous RED was checked for the behavioural findings: old-API probes of the
same claims (unknown ledger word, empty cell, non-TASK create, https message,
`-out` on diff) were run against `d252ac7` in a scratch copy and every one
failed there, then passed on the fix. The near-miss rule was not changed: a live
title that starts with a projected TASK ID but is not followed by `" — "` still
blocks the whole plan.

Not verified in this round: the apply report against a real board (the fake
server only), and the exact live `Status` option names of Project #6.

## Fix round 3

RED first: commit `9f5658d` changes/adds tests only. Against the round-2 code,
`TestMakePlanReportsUntitledTaskAndKeepsPlanning`, `TestRunVerifyFailsOnUntitledTask`,
`TestRunApplyRepeatsUntitledLine`, `TestApplyReportsFailedCreate` and
`TestApplyRefusesDuplicateCreates` failed for the stated reasons (a plan that
aborts on an untitled task, no UNTITLED line, no NOT CREATED line, no
duplicate-create refusal). `TestApplyRerunDoesNotRecreate` was rewritten to call
`Apply` for real; it passes against the round-2 code because the behaviour it
pins (a re-run creates nothing) already held once the test was not vacuous.
GREEN follows in `a4d69ff`.

| Finding | Disposition |
|---|---|
| 1 untitled task aborts a live run | Fixed: a TASK missing on the board with no repository title is no longer an error. `MakePlan` appends it to `SyncPlan.Untitled`, creates nothing for it, and keeps planning every other item. `FormatPlan` prints `UNTITLED TASK-0112: missing on the board, not created` (and the count line carries the number), and `Drift()` counts it, so `verify` still exits 1 while one exists. `apply -apply` applies the other changes and repeats the line in its report (`ApplyResult.Untitled`). No title is ever invented. TASK-0112, TASK-0113 and TASK-0114 all have no brief card line (0112's brief has no `TASK-0112 <title>` line; 0113 and 0114 have no brief at all), so all three are reported the same way; the test covers two of them plus a titled one. |
| 2 failed create never named | Fixed: a create that fails (GraphQL error, or no item id returned) is recorded in `ApplyResult.NotCreated` and printed as `NOT CREATED <ID>`; `Incomplete` stays reserved for an item that exists with fields missing, so an earlier, fully created item is no longer marked INCOMPLETE. `TestApplyReportsFailedCreate`: TASK-0003 is created and reported CREATED, TASK-0004's create fails and is named NOT CREATED, and TASK-0003 is not marked incomplete. |
| 3 re-run test never called Apply | Fixed: `TestApplyRerunDoesNotRecreate` now calls `Apply`, then rebuilds the view from the fake server's received requests (each added draft issue titled as sent, each field value mapped back from field/option IDs), asserts the rebuilt item is `ID — title` with Status=Todo and Release=R0, and plans again: no create. |
| 4 duplicate creates | Fixed: `Apply` refuses a plan with two creates for the same ID before the first mutation; `TestApplyRefusesDuplicateCreates` checks the refusal, zero mutations, and that the server saw no request. |

Not verified in this round: the untitled reporting against the real board and the
real repository (the CLI tests use a temporary fixture tree and the fake server),
and the NOT CREATED line against a live GraphQL failure.

## Commits

- `f474c4c` test(projectsync): RED for the repository-to-Project projection tool (T11)
- `e8235b1` feat(projectsync): implement the one-way repository-to-Project projection (T11)
- `2cf024a` docs(projectsync): record the RED/GREEN evidence and the test edits made during GREEN (T11)
- `218cb50` test(projectsync): RED for round-1 review findings (owner union, plan-ID identity, rulings R1/R2, call budget)
- `8b783a7` test(projectsync): RED for round-2 review findings (status vocabulary, apply report, create guard, https, -out)
- `bff7b3c` fix(projectsync): address round-2 review findings
- `9f5658d` test(projectsync): RED for round-3 review findings (untitled tasks, failed-create report, rerun proof, duplicate creates)
- `a4d69ff` fix(projectsync): address round-3 review findings

The round-1 and round-2 GREEN commits are `9d9cd99` and `bff7b3c`; earlier
SHAs in this file were cited from the branches the work was done on. Rebasing changed them, so none is expected to be
reachable from this branch, including where an earlier note says so; match commits by subject.

## Round-3 review and controller ruling

Verdict: changes required, on one finding: that the `UNTITLED ... not created` line is false when the board has a card
under the bare task ID. Ruling: rejected. In that case no `UNTITLED` line is printed, and updating the card is the stated
identity rule. The review's statement that the ledger has a `TASK-0112` row is also wrong; it has none. Accepted: the
wording of the `foreign` class and a note that the untitled report depends on board content (both in `design.md`, edited
by the controller, to be checked by the whole-branch review).

Live read-only `diff` against the real board at this point: 0 to create, 0 to update, 3 untitled
(`TASK-0112`-`0114`), 190 foreign, 328 unmanaged. Nothing was written; `apply` and `verify` have not been run against it.
