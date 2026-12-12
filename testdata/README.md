# Fixture corpus (`testdata/`)

Hand-written seed documents used as deterministic inputs for parser, policy and receipt evals.
Integrity is enforced by `go test ./internal/evalcorpus -run TestManifestIntegrity` (also run by `scripts/eval/bootstrap.sh`).
Seeds are test data only; none is output of a real scanner, and the "pinned normalized outputs" are **placeholders** until the parsers exist (TASK-0011+).

## Layout

| Dir | Contents |
|---|---|
| `sarif/` `cyclonedx/` `vex/` `in-toto/` `snapshots/` `policies/` `receipts/` | fixtures, one dir per format (a fixture's `format` must equal its dir) |
| `normalized/` | pinned normalized outputs for `accept` fixtures (each referenced by exactly one entry) |
| `manifest.json` | the manifest (below) |
| `commit-subjects/` | **not corpus**: plain-text inputs for the ciguard eval (TASK-0001). Excluded by name via `excluded_dirs` in the manifest, with a reason. Any other unlisted top-level dir fails the check. |

## Manifest schema (version 1, JSON)

```
{ "schema_version": 1,
  "excluded_dirs": [ {"dir": "<name>", "reason": "<non-empty>"} ],
  "fixtures": [ {
    "id": "<unique>", "format": "<one of the 7 dirs>",
    "path": "<slash path relative to testdata/, under <format>/>",
    "sha256": "<64 lowercase hex of the file bytes>",
    "expected": { "outcome": "accept" | "reject",
                  "normalized": "normalized/<file>",      // accept only, required
                  "normalized_sha256": "<64 hex>" },        // accept only, required
    "provenance": "<non-empty note: who/what produced it, caveats>" } ] }
```

Rules (a Rust reader, TASK-0004, must agree): unknown fields are rejected; trailing data is rejected; ids and paths are unique; paths are clean, relative, without `..` or backslashes; `reject` entries carry no normalized output; every regular file on disk (except `manifest.json`, `README.md`, excluded dirs) has exactly one entry and vice versa; non-regular files (symlinks) fail; hashes must match.

## Add a fixture (5 steps)

1. Put the file in the right format dir (hand-written or with documented provenance; never real secrets or receipts/keys).
2. For an `accept` fixture, add its normalized output under `normalized/`.
3. Compute hashes: `sha256sum <fixture> [normalized file]`.
4. Add an entry to `manifest.json` (unique `id`, outcome, hashes, honest `provenance`).
5. Run `go test ./internal/evalcorpus` and `bash scripts/eval/bootstrap.sh`; both must pass.

## Known limits

The check proves file/manifest agreement and hash integrity. It cannot yet verify that the pinned outcome is what a parser produces (no parsers yet); that comparison arrives with TASK-0011+.

Everything inside an `excluded_dirs` directory is **unchecked by design**: no hashing, no listing, no tamper detection. Never put corpus fixtures there; use it only for inputs owned by another eval (like `commit-subjects/`). To stop an exclusion from disabling the check, the loader rejects excluding any format dir, `normalized`, `manifest.json` or `README.md` (case-insensitively). Excluded dirs are a reviewed manifest change: review any edit to `excluded_dirs` as a weakening of the gate.

The loader also rejects duplicate JSON keys, ids/paths that collide case-insensitively, a symlinked `manifest.json`, and manifests over 1 MiB. Not covered: Unicode-normalization collisions of paths.
