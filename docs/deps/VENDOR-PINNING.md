# Vendor pinning (TASK-0007)

Status: the apparatus is implemented and run by `scripts/eval/bootstrap.sh`. The CI job that runs it on every PR
(`vendor-integrity`) is defined in `.github/workflows/ci.yml` (TASK-0006) and passed on GitHub in PR #9; it also runs
locally in the bootstrap eval. Only one real vendored tree exists today,
`skills/aep`; toolchain, OPA bundle, grammar and upstream-artifact trees arrive with later tasks.

## Rules

- Every vendored tree carries a `PROVENANCE.md` at its root and has exactly one sha256 manifest at
  `.github/vendor/<tree with "/" replaced by "__">.sha256` (outside the tree). The set of manifests in that
  directory is the registry of pinned trees; `vendorpin verify -all` checks all of them and fails if there are none.
- A tree changes only by wholesale re-vendoring from the pinned upstream, followed by a deliberate, reviewed
  `go run ./cmd/vendorpin generate -tree <tree>`. In-place edits fail verification. `generate` refuses to run when
  `CI` is set. `verify` never writes.
- The manifest is `sha256sum`-compatible: `<64 lowercase hex>␣␣<path relative to the tree>`, one per line, paths sorted
  bytewise, final newline, no CR, at most 1 MiB. It must cover every file including `PROVENANCE.md`.
- Verification fails on: an edited, added, removed or renamed file; an empty directory; any symlink or non-regular
  file in the tree; a symlink in any path component of the tree or manifest; a non-UTF-8 or control-character
  file name; a missing, malformed, duplicate-bearing, unsorted or oversized manifest; a manifest inside its tree; a
  missing or incomplete `PROVENANCE.md`.
- `.gitattributes` marks pinned trees and manifests `-text` so a checkout with `core.autocrlf=true` cannot change bytes.
- Hashes give identity, not authenticity (P3). A manifest proves the tree is what was reviewed, not that upstream
  is trustworthy.
- Dependabot must not be configured for vendored trees (leave them out by omission). No Dependabot config exists
  today; `scripts/eval/vendor_test.sh` fails if one appears, so that whoever adds it re-checks this rule.

## PROVENANCE.md template

Four fields, each once, at the start of a line as `Key: value`, non-empty, not an unfilled `<placeholder>`.
The verifier checks presence only; it does not interpret the values.

    # Provenance: <tree path>

    Upstream: <repository URL or identifier>
    Pinned: <commit SHA or release version>
    License: <SPDX id, and where the license text lives>
    Exclusions: <files or directories not vendored, or "none">

## Freshness lane (record-only in R0)

`vendorpin freshness -at <RFC 3339> -out <file inside the repo>` re-verifies every registered tree and writes one
JSON run record (`lane`, `mode: "record-only"`, `upstream_checked: false`, `auto_update: false`, per-tree pinned
value and integrity result). `-register <file inside the repo>` appends the same record as one line to the cron
register (`docs/deps/cron-register.jsonl`, append-only JSONL) instead of writing a single file; existing lines are
never rewritten and a register with an incomplete last line is refused. It uses no network, compares nothing with
upstream and updates nothing. **Nothing is scheduled**: no workflow runs the lane on a schedule, so the register
holds only records a manual run appended (one at 2026-12-13T06:13:58Z). Scheduling and any auto-update are future
work.
