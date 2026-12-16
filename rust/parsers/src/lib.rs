//! R0 skeleton: SBOM/SARIF/CycloneDX parsers (untrusted-input boundary).
//!
//! TASK-0004 adds the harness support the parser goldens will use: a strict
//! reader for the shared fixture-corpus manifest ([`manifest`]) and a
//! byte-exact golden comparator ([`golden`]). No parser is implemented yet.

pub mod golden;
pub mod manifest;
