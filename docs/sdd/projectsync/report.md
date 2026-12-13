# T11 / projectsync report

Status: implemented on this branch, unpushed, unreviewed.

## Domain-model check

Build-lane tooling (SDLC planning store: Project #6 is a read model the repository writes into). It introduces no glossary term, bounded context or gate invariant. Invariants honoured by design: P1 (the repository is the only writer of its own state; the board is never read back), P6 (no approval, signing or policy path; it cannot delete, archive or widen anything), P4/P5 (every ambiguity, unknown item, API error or partial page fails closed with a non-zero exit), P10 (one stdlib-only binary, no service, token from the environment or `gh auth token`).

## Files

- Design (one page): `docs/sdd/projectsync/design.md`
- Library: `internal/projectsync/{types,projection,client,plan,apply,export,token,run}.go`
- CLI: `cmd/projectsync/main.go`
- Tests: `internal/projectsync/{helpers,projection,plan,client,fetch,apply,export,token,cli}_test.go`

## RED record (commit 07089db)

`go vet ./internal/projectsync ./cmd/projectsync` was clean; the stub compiled with
the final signatures and returned "not implemented" (CLI: exit 99).

Command: `go test -count=1 ./internal/projectsync`

Result: `FAIL ... 0.299s`, 44 of 49 top-level tests failed on assertions
(`not implemented`, `exit = 99, want 2/1`, `error = not implemented, want it to
mention ...`), not on compile errors or panics. The independent failure reasons
the reviewer should check are in the task brief; each maps to at least one
failing test (silent truncation -> over-budget/pagination tests; non-determinism
-> `TestMarshalProjectionDeterministic`; executing `-src` -> no such input exists
here, the repository root is the only input; accepting a script by extension ->
n/a, the plan-doc allowlist is by exact name pattern; path traversal -> symlink
tests; verify depending on network -> every board test uses a fake `httptest`
server and the offline tests need no token).

Five tests passed against the stub by coincidence: all are negative-only cases
that expect a refusal the stub happens to give for the wrong reason
(`TestApplyMutationSetIsClosed`, `TestClientRejectsBadOptions`,
`TestExportRefusesInsideRepository`, `TestExportRefusesSymlinkedTarget`,
`TestResolveTokenFailsClosed` + `TestResolveTokenErrorNeverEchoesToken`).
Each was re-verified against the real implementation.

## GREEN (commit 83bc576)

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
(8 plan documents, 9 tasks, 80 evals), no network, no writes.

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
  PullRequest item and other content types are not covered.
- The owner is passed to both `organization` and `user`; real GitHub returns one
  null. A live reply shape that differs (for example a 404-style GraphQL error
  instead of nulls) is unverified, though any error fails closed.
- No CI job or bootstrap eval step was added (the brief's verification is vet,
  test and doclint only); the tool is not wired anywhere.
- The residual risk that a foreign item titled exactly like a planned item would
  receive field updates is documented in the design, not eliminated.

## Commits

- `07089db` test(projectsync): RED for the repository-to-Project projection tool (T11)
- `83bc576` feat(projectsync): implement the one-way repository-to-Project projection (T11)
