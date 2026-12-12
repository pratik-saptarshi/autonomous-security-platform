# TASK-0113 report: vendor the AEP skill library (controller-executed, tool-generated)

Anchor: CAP-9 -> FEAT-9.9 -> TASK-0113 (INTERNAL, F4; registration pending owner confirmation; executed on the owner's explicit instruction 2026-12-12). Spec: `docs/plans/2026-12-12-skills-amendment-a3.md`.

Method: no hand-copying. `go run ./cmd/skillindex build -src <AEP checkout>/skills -pin d7ee79f2b696fb1880ecf71e8887e7c3479734ff -routing skills/aep/routing.tsv -out skills/aep` generated `lib/`, `MANIFEST.json`, `index/`, `SOURCES.md` from the untrusted checkout (read only, nothing executed). Eval gate: `skillindex verify` (offline) plus the tool's own tests (TASK-0112).

Result: 140 skills vendored (21 C, 30 M, 71 S, 18 R), 242 files (237 skill files, 5 attribution), ~1.7 MB; 301 files withheld (108 script, 168 data, 17 markup, 8 other); 2 skills not vendored (`agent_operations` CC BY-SA 4.0, `ste80-humanizer` Python). 38 licence overrides recorded with bases in `skills/aep/licenses.tsv`.

Independent review (fresh reviewer, report in the ledger): fidelity PASS (every vendored file byte-identical to the source; source file set equals vendored plus withheld for every skill; rebuild reproduces the committed tree exactly); licences PASS WITH CHANGES; adversarial PASS WITH CHANGES. Findings and fixes: see the ledger entry 'Skills library review'.

Real-data defects found by running the tool on the real library (not visible in fixtures): README licence table covers only 102 of 142 skills (tool failed closed, fixed by the override mechanism); two core skills (`executing-plans`, `subagent-driven-development`) depend on extensionless helper scripts that are not vendored (flagged `scripts_withheld`).

Not verified: upstream licences for the 14 'unverified upstream' skills; the `open-code-review` LICENSE wording; behaviour of any library skill inside an ASP task; Claude Code auto-listing of the master.

## Re-review 2 (HEAD 6da95c3): APPROVE WITH CHANGES, all applied
- Corrected the unverified-licence count from 15 to 14 in progress.md, this report and S11 (SOURCES.md has 14 marked rows plus one footnote line).
- NOTICES/README.md: open-code-review copyright line now quotes the appendix; the commit claim now points at the table in that file.
- `receiving-code-review` gained `defer_asp` (it posts review replies via `gh api`); master rule 5 names it.
- Not done (ledgered, non-blocking): `verify` does not yet require or byte-compare the three MIT notices and open-code-review.LICENSE; the build does not scan vendored LICENSE files or nested frontmatter for disallowed licences (none exist in the real tree, all 12 are MIT).
