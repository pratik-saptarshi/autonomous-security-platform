//! Byte-exact golden comparison: the Rust counterpart of the Go harness's
//! byte-exact mode (`internal/goldentest`, TASK-0003).
//!
//! No canonicalization is applied at comparison time: the pinned golden is the
//! canonical serialization of the normalized record, so the comparison is over
//! raw bytes. The canonicalizing mode is deliberately not mirrored here; a
//! golden that needs normalizing is a golden that should be regenerated.

use std::fmt;

/// Where two byte sequences first differ.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct ExactDiff {
    /// Index of the first differing byte (the shorter length when one input is
    /// a prefix of the other).
    pub offset: usize,
    /// Length of the pinned golden.
    pub golden_len: usize,
    /// Length of the compared output.
    pub got_len: usize,
}

impl fmt::Display for ExactDiff {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "first difference at byte {} (golden {} bytes, got {} bytes)",
            self.offset, self.golden_len, self.got_len
        )
    }
}

/// Compares `got` with the pinned golden bytes. Returns `Ok(())` only when they
/// are identical; otherwise the first differing offset and both lengths.
pub fn compare_exact(golden: &[u8], got: &[u8]) -> Result<(), ExactDiff> {
    if golden == got {
        return Ok(());
    }
    let offset = golden.iter().zip(got).take_while(|(a, b)| a == b).count();
    Err(ExactDiff {
        offset,
        golden_len: golden.len(),
        got_len: got.len(),
    })
}
