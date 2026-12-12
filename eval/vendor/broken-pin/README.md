# eval/vendor/broken-pin (TASK-0007)

Fixture for `scripts/eval/vendor_test.sh`.

- `tree/` is a small pinned tree (it carries its own `PROVENANCE.md`).
- `tree.sha256` is its manifest, in `sha256sum` format, sorted by path. It lives outside the tree.

The script copies the clean tree and manifest into a temporary directory and
applies one deliberate defect at a time (one-byte edit, added file, removed
file, symlink, symlinked parent, missing manifest). Each defect must fail with
its specific reason; the clean copy must pass. Nothing in this directory is
modified in place.
