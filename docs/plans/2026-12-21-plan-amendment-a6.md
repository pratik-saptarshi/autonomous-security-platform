# Amendment A6 — fuzz-artifact exercise requirement superseded (owner ruling 4.3)

Status: **proposed, not adopted.** Per `AGENTS.md` §8 an amendment is registered and merged by the
owner's word; this file is the proposed text, and the `AGENTS.md` amendment table is deliberately
not edited until the owner adopts it.

Amends: [`2026-12-19-roadmap-drift-remediation-plan.md`](2026-12-19-roadmap-drift-remediation-plan.md),
the two open requirements that ask the owner to name the precise authorized PR/head for the
failed-fuzz artifact-upload exercise. Those lines are **preserved verbatim** in the plan; this
amendment records their supersession rather than rewriting them in place.

## 1. Requirement being superseded

Quoted from the plan as merged in PR #28 (line 105):

> Decide whether a non-merged `develop`→`main` promotion drill is authorized and when; otherwise
> F17 remains `NOT VERIFIABLE`. Fuzz artifact: supplemental ruling selected **exercise
> failed-campaign artifact upload on the next separately authorized PR head** (not waiver). PR #27
> occurred after that ruling but its head's fuzz-artifact-upload obligation is **UNVERIFIED**
> (probe PR, closed unmerged); the owner must identify the precise authorized PR/head that
> satisfies or will satisfy this obligation, or issue a dated scoped waiver.

And (line 204):

> Exercise the failed-fuzz GitHub artifact-upload path on the actual PR head identified by owner
> ruling (supplemental ruling selected exercise on next separately authorized PR head; PR #27
> disposition is UNVERIFIED and must not be assumed compliant), or record a dated owner waiver
> with scope and re-entry condition. A local 76/0 result is not upload evidence and disclosure
> alone does not close the criterion.

Both requirements assume the exercise rides on a real PR head and that the owner must nominate one.

## 2. Owner ruling

Verbatim, ruling 4.3 (2026-12-21), recorded in
[`phase-1-supplemental-rulings.md`](../sdd/remediation-2026-12-19/phase-1-supplemental-rulings.md):

> 4.3 Check existing fuzz artifacts first; if none, exercise the failed-campaign upload on a
> throwaway probe PR closed unmerged.

## 3. Supersession

- The requirement that the owner **nominate a specific PR head** is superseded. The exercise runs
  on a throwaway probe PR, so no real head has to carry a deliberately failing campaign.
- The conditional in the ruling is the whole gate: check existing artifacts first, and exercise
  only when none exist.

## 4. Evidence that the superseding route was taken

The check ran first and found no artifact had ever been produced: 100 Actions artifacts, all
`kernel-sha-*`; `?name=fuzz-crashers` returned 0.

The exercise then ran on throwaway PR #29 (`probe/fuzz-artifact-exercise`, head `e2da983`, base
`develop`): run `51269634255` failed `bootstrap-eval` after 2m21s and published the `fuzz-crashers`
artifact (311 B, `go test fuzz v1` / `[]byte("\xff")`, sha256 `e3443030…`), byte-identical to the
reproducer the local dry run retained. PR closed unmerged; branch deleted locally and on the
remote. Full record: [`probe-fuzz-artifact.md`](../sdd/remediation-2026-12-19/probe-fuzz-artifact.md).

## 5. What this amendment does not do

- It does not mark either plan checkbox done. The plan text is untouched, so both requirements
  still read open there; the supersession and its evidence live in this amendment and the SDD
  ledger.
- It does not close F17 or F21. Those still need the fresh green `develop`→`main` promotion probe
  after the F21 fix.
- It does not retroactively satisfy PR #27's fuzz-upload obligation. That obligation stays
  `UNVERIFIED` as history; the throwaway exercise is separate evidence, not back-fill.
- It authorizes no further probe PRs. Another exercise needs a new ruling.

## 6. Adoption

Adoption requires the owner's word. On adoption, register this file in the `AGENTS.md` amendment
table as A6 alongside A1–A5; until then it is a proposal in the plans directory.

## 7. Projection effect

`go run ./cmd/projectsync plan` projects every file in `docs/plans/`, so this amendment adds one
`PLAN` item: the projection moves from 147 to 148 items. That is expected, not drift introduced by
the table repair (F04), which is byte-identical on its own. Because ruling 4.4 freezes the board,
the new projected item is carried in the **read-only drift residual** and no board mutation is
attempted.
