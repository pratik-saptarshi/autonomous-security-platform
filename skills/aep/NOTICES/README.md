# Upstream licence notices

Copies of the licence texts of upstream projects whose skills are vendored under `skills/aep/lib` (MIT requires the copyright and permission notice to accompany copies). Each file was read from the upstream repository's default branch at the commit noted in the table below.

| File | Upstream | Copyright line |
|---|---|---|
| `obra-superpowers.LICENSE` | obra/superpowers | Jesse Vincent, 2025 |
| `mattpocock-skills.LICENSE` | mattpocock/skills | Matt Pocock, 2026 |
| `storytold-craft-anything.LICENSE-MIT` | storytold/craft-anything (MIT option of MIT OR Apache-2.0) | ArtCraft Team and the Craft Anything contributors, 2026 |
| `apache-2.0.LICENSE` | Standard Apache-2.0 text as shipped in `pratik-saptarshi/elephant-goldfish-model` (read at 239a763); matches the standard wording, plus the appendix | Not stated in the licence text (unmodified appendix); no upstream `NOTICE` file exists in either repository |
| `open-code-review.LICENSE` | `pratik-saptarshi/open-code-review` LICENSE exactly as shipped (read at 6bb0753) | The appendix reads "Copyright 2026 alibaba/open-code-review Contributors"; byte-identical to the alibaba upstream licence, see the note below |

Skills carrying their own `LICENSE`/`NOTICE` files (for example `humanizer`, `untangle-codebase`, `neurogenesis`, and the paperthin attribution directories) keep them inside `skills/aep/lib`. Rows in `licenses.tsv` marked "unverified upstream" rest on the owner's confirmation; verify them before any redistribution outside the owner's repositories.

## Apache-2.0 skills

Ten vendored skills are licensed Apache-2.0 (Apache section 4(a) requires a copy of the licence to accompany redistributions): the eight `egm-*` skills (source `pratik-saptarshi/elephant-goldfish-model`, whose LICENSE matches the standard text, copied as `apache-2.0.LICENSE`), and `delegate_code_review` and `open-code-review-delegate` (source `pratik-saptarshi/open-code-review`, copied unchanged as `open-code-review.LICENSE`).

**Wording differences traced to upstream (2026-12-12):** the `open-code-review` LICENSE labelled Apache-2.0 differs from the canonical Apache-2.0 wording in about a dozen places (for example "of this definition" instead of "of this License", "complaint" instead of "lawsuit", "the Licensor"). The file is byte-identical (sha256 `1945665fdb6968a66ea29438ddee0aee23035365c862e5c4a75b62b303340acf`) to `alibaba/open-code-review`'s `LICENSE` on `main` at commit `d924178d` and to `pratik-saptarshi/open-code-review`'s copy at `6bb0753`. The differences are therefore the copyright holder's own text, not an edit made in either copy, and both repositories are declared Apache-2.0 (GitHub licence detection reports Apache-2.0 for each). The two skills that depend on it are vendored on the strength of the AEP README table and their own frontmatter, which both say Apache-2.0; the text has now been reconciled with the alibaba upstream. Both repositories are forks; apart from the open-code-review appendix line above, no named copyright holder appears in either licence text. The check is recorded in `docs/sdd/TASK-A3-licence-sweep.md`.
