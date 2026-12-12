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
