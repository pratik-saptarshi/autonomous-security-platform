# A3 licence sweep — re-verification record (task T6)

Status: **complete, nothing withheld.** The 2026-12-12 sweep reported no skill to withhold
(A4-R6). Task T6 re-checked the upstream licence of each skill A4-R6 names, recorded the
result in `skills/aep/licenses.tsv`, and regenerated the pinned-tree manifest. No skill's
vendoring status changed, and no licence value changed.

Scope: the sixteen skills listed in A4-R6 of `docs/plans/2026-12-12-plan-amendment-a4.md`.
Repository state: `6076bd7`. All fetches were read-only HTTPS requests made by hand on
2026-12-12; nothing in the repository calls the network, and `skillindex verify` remains
offline.

## Method

1. Each upstream licence was fetched from `raw.githubusercontent.com` and read in full.
   Default branches and tips were resolved through the GitHub API so the URL and the commit
   in each row are the ones actually served.
2. The AEP root licence was fetched at the vendored pin
   `d7ee79f2b696fb1880ecf71e8887e7c3479734ff`, and cross-checked against the same blob in the
   local clone's object database (`git show <pin>:LICENSE`, same sha256).
3. The vendored tree was rebuilt from a `git archive` of that pin with the repository's own
   `cmd/skillindex`, into a scratch directory, and diffed against `skills/aep`: **identical**,
   file for file, before the hand-authored files were edited. The vendored tree is reproducible
   from the pin; `lib/` and `index/` are still byte-identical to it after the edits.
4. Where a basis row claimed that an upstream repository was unreachable, that claim was
   re-tested rather than repeated.

Licences fetched (sha256 of the bytes read):

| Repository | Ref | Licence | sha256 |
|---|---|---|---|
| `pratik-saptarshi/autonomous-engineering-platform` | `d7ee79f2b696fb1880ecf71e8887e7c3479734ff` | MIT ("Copyright (c) 2026 Pratik Saptarshi") | `a789890e6629456a09de62c1227a68cc3a161ee5f9b3a94593e964eab66e892d` |
| `alibaba/open-code-review` | `main` @ `d924178d2637413fbf924d138922a59a778c2c5a` | Apache-2.0 ("Copyright 2026 alibaba/open-code-review Contributors") | `1945665fdb6968a66ea29438ddee0aee23035365c862e5c4a75b62b303340acf` |
| `pratik-saptarshi/open-code-review` | `6bb0753a002fc6277ddb93be8980cba580362eab` | Apache-2.0, byte-identical to the row above | `1945665fdb6968a66ea29438ddee0aee23035365c862e5c4a75b62b303340acf` |
| `wan-huiyan/agent-review-panel` | `main` @ `ef864c5ba54213859da2029194615bf218702044` | MIT ("Copyright (c) 2026 Huiyan Wan") | `2edb51099d6e1c391f4e34ce19a579a894555a42748b9d26097114821e408f08` |

URLs read: `https://raw.githubusercontent.com/pratik-saptarshi/autonomous-engineering-platform/d7ee79f2b696fb1880ecf71e8887e7c3479734ff/LICENSE`,
`https://raw.githubusercontent.com/alibaba/open-code-review/main/LICENSE`,
`https://raw.githubusercontent.com/pratik-saptarshi/open-code-review/6bb0753a002fc6277ddb93be8980cba580362eab/LICENSE`,
`https://raw.githubusercontent.com/wan-huiyan/agent-review-panel/HEAD/LICENSE` (HEAD resolved to
`ef864c5b`).

The per-skill tables below name these URLs by repository and ref; no other licence URL was
read, and every row's "upstream URL actually checked" is one of the four above or a
`raw.githubusercontent.com` path inside the repository already named in that row.

## Per-skill results

### Skills whose text was found only in the AEP source

For these ten the only licence that governs the vendored copy is the AEP root licence at the
pin, which is MIT and was re-fetched. Each skill directory exists at `skills/<id>/SKILL.md` at
the pin; no upstream repository is named in the vendored text. A4 records the search that
found the text only in AEP; this sweep re-read the licences, not the web for other copies of
the text, so authorship of the original remains unproven. The rows keep their
`(unverified upstream)` marker and are unchanged.

| Skill | Licence | Upstream URL actually checked | Verdict |
|---|---|---|---|
| `adopting-external-skills` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `direct_drive_execution` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `filing-upstream-prs` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `filing-validated-issues` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `merging-gated-prs` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `planning-wringer` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `product-roadmapping` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `readme-forge` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `shape_assumption_audit` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |
| `skill_ingestion_gate` | MIT | AEP root `LICENSE` at `d7ee79f2` | Permissive; no upstream project identified; marker retained |

### Skills matched to an upstream repository

| Skill | Licence | Upstream URL actually checked | Verdict |
|---|---|---|---|
| `delegate_code_review` | Apache-2.0 | `alibaba/open-code-review` `LICENSE` at `main` (`d924178d`), and the AEP skills `README.md` table row at the pin | Permissive. Text is an adaptation of Alibaba OpenCodeReview's delegation mode; the skill directory exists in neither `alibaba/open-code-review` nor `pratik-saptarshi/open-code-review`, so the AEP README attribution is the record. No `licenses.tsv` row: the licence already comes from the README table |
| `open-code-review-delegate` | Apache-2.0 | `alibaba/open-code-review` `skills/open-code-review-delegate/SKILL.md` and `LICENSE` at `main` (`d924178d`); fork copy at `6bb0753` | Permissive. Skill exists upstream and in the fork; the vendored copy differs from both (sha256 `52e060ec…` against `4e804ebe…` upstream), so it is a locally edited derivative carrying its own Apache-2.0 frontmatter. No `licenses.tsv` row: frontmatter supplies the licence |
| `plan-review-integrator` | MIT | `wan-huiyan/agent-review-panel` `LICENSE` and `skills/plan-review-integrator/SKILL.md` at `ef864c5b` | Permissive. Skill present upstream; the vendored copy is a later version (2.1.1, author line "nemesis - inspired and updated from wan-huiyan's work") against upstream 2.0.1. Basis row updated; `(unverified upstream)` marker removed |

### Skills attributed to `Musebot-Astro`

A4-R6 keeps these owner-confirmed; they were not fetched in this sweep and their rows are
unchanged.

| Skill | Licence | Upstream URL actually checked | Verdict |
|---|---|---|---|
| `api-only-flag-fallback-route` | MIT | none (owner confirmation of 2026-12-12) | Permissive by owner confirmation; not re-verified |
| `consumer-sweep-proof-boundary` | MIT | none (owner confirmation of 2026-12-12) | Permissive by owner confirmation; not re-verified |
| `opencode-runner` | MIT | none (owner confirmation of 2026-12-12) | Permissive by owner confirmation; not re-verified |

### Also re-tested: `overseer`

`overseer` is not in A4-R6's list, but its basis row named `wan-huiyan/agent-review-panel`, so
the row was re-tested with the rest. `wan-huiyan/agent-review-panel` is reachable and MIT, but
its tree holds `skills/plan-review-integrator` and no `overseer`; `wan-huiyan/overseer` is gone
(HTTP 404), though the vendored text still links to it. Licence MIT (author `wan-huiyan`), but
the repository mapping stays inferred, so the basis was corrected and keeps its
`(unverified upstream)` marker.

## Changes made

- `skills/aep/licenses.tsv`: basis updated for `plan-review-integrator` (verified upstream,
  marker removed) and `overseer` (upstream re-tested, mapping still inferred, marker kept). A
  comment block records the `delegate_code_review` and `open-code-review-delegate` checks. No
  row was added for either skill — see the contradiction below. Rows for skills this sweep did
  not re-verify are untouched.
- `skills/aep/NOTICES/README.md`: the open-code-review wording note now records the traced
  result instead of an open question.
- `skills/aep/MANIFEST.json`, `skills/aep/SOURCES.md`: regenerated by `cmd/skillindex` from the
  pinned source. `SOURCES.md` changes in one cell (`plan-review-integrator` loses its `†`).
- `.github/vendor/skills__aep.sha256`: regenerated by `cmd/vendorpin generate -tree skills/aep`.

## Contradictions found, not papered over

1. **A4-R6's `delegate_code_review` row cannot be added.** A4-R6 says `licenses.tsv` "has no
   `delegate_code_review` row" and T6 should record it. The file only carries the licences that
   the README table and frontmatter do not supply, and `skillindex build` refuses a row for a
   skill that already has one. Adding the row produced, verbatim:

   ```text
   skillindex build: licenses.tsv: redundant override for "delegate_code_review" (already Apache-2.0 from readme)
   ```

   `open-code-review-delegate` fails the same way from frontmatter. The license check is
   therefore recorded as a comment inside `licenses.tsv` and in this record, and no row was
   added. Which skills are vendored and under which licence is unchanged either way.
2. **The NOTICES "edited variant" question is answered.** `skills/aep/NOTICES/open-code-review.LICENSE`
   was previously flagged as possibly a reflowed or edited copy whose text had "not been
   reconciled with the original upstream". Its bytes are identical to `alibaba/open-code-review`'s
   `LICENSE` on `main` (`d924178d`) and to the fork's copy at `6bb0753`. The wording differences
   from the canonical Apache-2.0 text are the copyright holder's own, and both repositories are
   detected as Apache-2.0. The note now says so.
3. **`plan-review-integrator`'s upstream match holds.** Its row said no upstream licence
   evidence existed, while A4-R6 says its licence was matched against its upstream repository.
   The fetch confirms A4-R6: the skill is present at `wan-huiyan/agent-review-panel` under an MIT
   licence.

## What remains unverified

- The ten AEP-only skills: no upstream project was identified for them, and this sweep did not
  search the web for other copies of their text. Their MIT licence rests on the AEP root
  licence and the owner's confirmation, which is why the marker stays.
- `overseer`: the original repository is gone; the identity of its text with
  `wan-huiyan/agent-review-panel` is not established.
- The three `Musebot-Astro` rows: owner confirmation only.
- Authorship of the two edited derivatives (`open-code-review-delegate`,
  `plan-review-integrator`): they are redistributed under the upstream permissive licence, but
  who wrote the edits is not recorded here.
- Redistribution outside the owner's repositories was not assessed.

## Verification

Run in the worktree at `6076bd7` plus these changes:

```text
go run ./cmd/vendorpin verify -all      vendorpin verify: ok
go run ./cmd/skillindex verify          skillindex verify: ok
go test -count=1 ./...                  ok (exit 0)
go run ./cmd/doclint                    doclint: ok
```
