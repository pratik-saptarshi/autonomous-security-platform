# Implementer brief — TASK-0112 (`skillindex` tool; run 1 of ≤4)

TASK-0112 skillindex tool: build and verify, deterministic, stdlib only

Process: follow `docs/sdd/TEMPLATE-implementer.md` exactly, with ONE override: work in the git worktree named in your prompt (not the main tree), on the branch already checked out there; do not push or open a PR. Anchor: CAP-9 → FEAT-9.9 → TASK-0112 (INTERNAL, F4; the task fixtures stand in for story criteria; registration pending owner confirmation, see `docs/plans/2026-12-12-skills-amendment-a3.md` §6, which is your spec: read it fully first). Report: `docs/sdd/TASK-0112/report.md`.

## Language and dependency rules (hard)
Go, standard library only. No new `require` lines in `go.mod`. No Python, no shell logic. Packages: `internal/skillindex` (library) and `cmd/skillindex` (thin `main`). Root module `github.com/pratik-saptarshi/autonomous-security-platform`. Do not edit TASK-0001/0002 code except the one wiring line in `scripts/eval/bootstrap.sh` and one new job in `.github/workflows/ci.yml` described below.

## What to build
`skillindex build -src DIR -pin SHA -routing FILE -out DIR [-upstream OWNER/REPO -branch NAME]`
`skillindex verify [-root DIR]` (default root `.`; offline; no network; exit 0 pass, 1 fail with every failure listed; deterministic output).

**Inputs.** `-src` is an untrusted checkout of the AEP repo's `skills/` directory. `-routing` is `skills/aep/routing.tsv`: tab-separated `id tier phases roles flags`, `#` comments, `-` = empty, comma lists. Tiers `C M S R W`. Treat `-src` as data: never execute anything in it; read files only; refuse symlinks that leave `-src`; reject path traversal.

**Build output** under `-out` (default layout `skills/aep`):
- `lib/<id>/…` copy of each non-`W` skill directory, **content only**. Vendor a file only if its extension is `.md` or `.txt`, or its base name is exactly `LICENSE`, `NOTICE` or `COPYING`. Everything else is NOT copied and is recorded in that skill's `withheld_files` with a reason class: `script` (`.js .mjs .cjs .ts .sh .py`), `markup` (`.html .htm .svg`), `data` (`.json .yaml .yml .toml`), `other`. Preserve relative paths. Also copy the two attribution-only directories `paperthin` and `paperthin-attribution` (they have no `SKILL.md`; same content filter) to `lib/_attribution/<name>/` and list them under a top-level `attribution` key.
- `MANIFEST.json`: deterministic (sorted keys and entries, 2-space indent, trailing newline, **no timestamps, no absolute paths, no host info**). Top level: `schema: 1`, `source: {repo, branch, commit}` (from flags; commit must be 40 hex), `skills: [...]`, `attribution: [...]`, `totals`. Per skill: `id`, `path` (`lib/<id>/SKILL.md`), `sha256` (of that file), `bytes`, `lines`, `est_tokens` (= bytes/4, integer division), `heavy` (est_tokens > 6000), `tier`, `phases`, `roles`, `flags`, `license`, `license_source`, `desc` (≤200 runes, whitespace collapsed, `…` if cut), `files` (vendored companions: path+sha256), `withheld_files` (path+reason).
- `index/<phase>.md` for each phase in `intake spec plan build review integrate release supply ops writing`: a short header, then a table of that phase's tier `C`, `M`, `S` skills only (never `R`/`W`), ordered C, M, S then by id: `id | tier | roles | est_tokens | flags | desc (≤110 runes)`. `heavy` is shown as a flag. Each file must be ≤ 10,000 bytes (≤2,500 est tokens); if a phase would exceed it, **fail the build with a clear error** (do not truncate silently).
- `SOURCES.md`: table id, upstream source, licence, as parsed from the source's `README.md` skill table (columns Skill | Source | License | Notes) plus the pin.

**Frontmatter parsing** (minimal YAML subset, no dependency): `---` fenced block at file start; `key: value` scalars (quotes stripped), folded/literal `>` `|` multi-line values, comments ignored. No frontmatter → `desc` = first non-empty line with leading `#` and spaces stripped, and flag `no_frontmatter` is added automatically. Unknown keys ignored. Malformed fence → treat as no frontmatter, never panic.

**Licence rule.** Licence comes from the source README table, else frontmatter `license`. Allowed for any vendored skill: `MIT`, `Apache-2.0`. A non-`W` skill with any other or missing licence fails the build. A `W` skill is simply not vendored (record it under top-level `withheld` with its routing flag, e.g. `copyleft`, `python`).

**Verify** (offline, run against the committed repo) must fail, listing each failure, when any of these holds:
1. a `lib/<id>` skill has no manifest entry, or a manifest entry has no files; any vendored file's sha256 differs from the manifest (hash drift); a file exists under `lib/` that is not in the manifest;
2. a vendored file has a disallowed extension (the content rule above) or is a symlink;
3. a `W`-tier id is present under `lib/`;
4. a manifest skill's licence is not in the allowlist;
5. an index file is missing, or > 10,000 bytes, or lists an `R`/`W` skill, or differs from what the manifest would regenerate (regenerate in memory and compare);
6. `MANIFEST.json` is not in canonical form (re-marshal and compare bytes);
7. `.claude/skills/` contains anything other than exactly one directory `autonomous-secure-SDLC` (only the master may be auto-listed);
8. the master `SKILL.md` (`.claude/skills/autonomous-secure-SDLC/SKILL.md`): is missing; has > 500 lines; est_tokens > 5000; frontmatter `name` ≠ `autonomous-secure-SDLC`; `description` empty or > 1,024 runes; does not contain the string `AGENTS.md`; does not contain `skills/aep/index/`; or does not mention, by id, **every** skill whose manifest flags include `owner_gated` (so the never-to-agent-surface list cannot silently go stale);
9. a routing id has no manifest entry (non-`W`) or the reverse.
Verify must not read the AEP source or the network.

## Tests (RED first; use `t.TempDir()` fixture trees, not the real library)
Build a tiny fake source with: a normal skill with frontmatter and a `references/a.md`; a skill with no frontmatter; a skill with folded description; a skill with a `scripts/x.mjs` and `data.json`; a `W` skill; a skill with licence `GPL-3.0`; a symlink escaping `-src`; `paperthin`-style attribution dir. Cover: every verify failure above (one test each, asserting the specific message), deterministic double-build byte equality, hash-drift detection after mutating one byte, over-budget index error, the license rejection, traversal rejection, malformed frontmatter without panic. Use table tests. **RED means the new tests fail on assertions** (provide compiling stubs returning a not-implemented error so they fail for the stated reason, not for a compile error); record the red run verbatim in report.md.

## Wiring (small, last)
- Append one `check_in` line for `go vet ./internal/skillindex ./cmd/skillindex && go test -count=1 ./internal/skillindex` to `scripts/eval/bootstrap.sh`, matching the existing style, and keep the script's pass/fail accounting correct.
- Add a CI job `skills-verify` to `.github/workflows/ci.yml` (copy the existing job's checkout/setup-go pins and style) that runs `go run ./cmd/skillindex verify`. Until the library and master are committed by the controller, the job may fail on the real repo; note this in the report rather than weakening verify.

## Independent failure reasons the reviewer will check
Silent truncation of an index; non-deterministic output (map iteration order, timestamps); executing or following anything from `-src`; accepting a script file by extension case (`X.MJS`); path traversal through `..` or absolute symlinks; verify depending on network or on `-src`.

## Report must include
RED record, GREEN output, full-suite result (`bash scripts/eval/bootstrap.sh`), commits, and an honest not-verified list (note: the real library has not been built yet; you will not have it).
