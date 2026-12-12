// Package goldentest is the only sanctioned way to compare test output against
// golden files. Comparing goldens with raw string equality in tests is a review
// defect; byte-exact comparison goes through CompareByteExact, never ad hoc.
//
// Pick the mode by artifact class:
//
//   - CompareByteExact: canonical-serialization and signed-payload fixtures.
//     Raw bytes, no canonicalization, no volatile-field stripping. Timestamps
//     in such fixtures are fixture-supplied values compared byte for byte.
//   - CompareCanonical: every other golden (reports, findings, decisions).
//     JSON is parsed, volatile fields (VolatileFields) are removed at any
//     depth, keys are sorted, and output is indented; both sides are
//     canonicalized, so key order and volatile values do not matter.
//
// Canonical-mode details (pinned by tests): volatile keys are stripped from BOTH
// the golden and the output, so a golden that contains one still matches any
// value (or absence) there; numbers compare as literal text (1.0, 1e2, -0 and 1
// are all distinct) and values of different JSON types never match; invalid
// UTF-8 and lone surrogate escapes are rejected rather than repaired; nesting
// is limited to 256 levels. Byte-exact mode performs none of these checks.
//
// Path contract: a golden path is relative to the test package directory (the
// working directory of "go test"), already in Clean form (no "..", no "./",
// no "//"), and no component of it may be a symlink; absolute paths and any
// violation fail the test, for reads and updates alike. Reads and temp-file
// creation go through os.Root; the final rename is path-based, so a racing
// local process that swaps a directory for a symlink between check and rename
// is the residual (accepted) TOCTOU window.
//
// Golden paths must be relative to the test package directory, must not escape
// it via "..", and no existing component may be a symlink (reads and updates
// both fail closed). Update writes a temp file beside the golden and renames
// it into place, keeps an existing golden's permission bits (0644 for a new
// one), never creates missing directories, and logs every golden it rewrites. Goldens must be checked
// out byte-for-byte: keep a .gitattributes with "* -text" beside them.
//
// A mismatch fails the test with the differing JSON field paths (canonical
// mode) and a unified diff. A missing golden, invalid JSON, duplicate keys or
// trailing data fail; nothing unknown is a pass.
//
// Update mode rewrites the golden instead of comparing. It requires BOTH the
// -update-golden test flag AND ASP_GOLDEN_UPDATE=1, and is refused (the test
// fails) whenever CI or GITHUB_ACTIONS is set to any value:
//
//	ASP_GOLDEN_UPDATE=1 go test ./pkg -run TestX -update-golden
//
// Golden files are plain files with no tool-specific wrapper so other
// languages (the TASK-0004 Rust harness) can compare against the same bytes.
package goldentest
