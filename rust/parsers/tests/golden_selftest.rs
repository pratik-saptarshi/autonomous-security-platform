//! eval/harness/rust-golden-selftest (TASK-0004): recorded-bytes replay of the
//! Rust golden harness over the shared `testdata/` corpus and manifest.
//!
//! No parser exists at this task. These tests exercise the manifest reader and
//! the byte-exact comparator against the corpus's recorded normalized-output
//! bytes, compared with the same pinned goldens the Go harness uses. The live
//! parse-to-golden asserts are downstream (TASK-0011, SUB-0011.2), not here.
//!
//! No corpus copy lives in the Rust tree: every fixture is read from the
//! repository's single `testdata/` directory through `CARGO_MANIFEST_DIR`.

use std::collections::BTreeMap;
use std::fs;
use std::path::{Path, PathBuf};

use parsers::golden::compare_exact;
use parsers::manifest::{load_manifest, parse_manifest, Fixture, Manifest, Outcome};

fn repo_root() -> PathBuf {
    Path::new(env!("CARGO_MANIFEST_DIR")).join("../..")
}

fn corpus_root() -> PathBuf {
    repo_root().join("testdata")
}

fn seed_manifest() -> Manifest {
    load_manifest(&corpus_root().join("manifest.json")).expect("shared seed manifest must load")
}

fn fixture<'a>(m: &'a Manifest, id: &str) -> &'a Fixture {
    m.fixtures
        .iter()
        .find(|f| f.id == id)
        .unwrap_or_else(|| panic!("manifest has no fixture {id:?}"))
}

// The recorded normalized-output bytes of a fixture: the bytes on disk at the
// path its manifest entry pins. At this task they are also the pinned golden,
// because no parser has produced a different serialization yet.
fn recorded_normalized(f: &Fixture) -> Vec<u8> {
    let p = f
        .expected
        .normalized
        .as_deref()
        .expect("an accept fixture must pin a normalized output");
    fs::read(corpus_root().join(p)).expect("recorded normalized output must be readable")
}

#[test]
fn golden_selftest_manifest_reads_shared_corpus() {
    let m = seed_manifest();
    assert_eq!(m.schema_version, 1);
    assert_eq!(m.fixtures.len(), 14, "the seed corpus has 14 fixtures");
    let mut per_format: BTreeMap<&str, Vec<Outcome>> = BTreeMap::new();
    for f in &m.fixtures {
        per_format
            .entry(f.format.as_str())
            .or_default()
            .push(f.expected.outcome);
    }
    assert_eq!(per_format.len(), 7, "all seven format dirs are represented");
    for (format, outcomes) in per_format {
        assert!(
            outcomes.contains(&Outcome::Accept),
            "{format} has no accept seed"
        );
        assert!(
            outcomes.contains(&Outcome::Reject),
            "{format} has no reject seed"
        );
    }
    assert!(
        m.excluded_dirs
            .iter()
            .any(|x| x.dir == "commit-subjects" && !x.reason.is_empty()),
        "commit-subjects must be an explicit exclusion with a reason"
    );
}

#[test]
fn golden_selftest_recorded_output_matches_pinned_golden() {
    let m = seed_manifest();
    let f = fixture(&m, "sarif-valid");
    let recorded = recorded_normalized(f);
    assert!(
        !recorded.is_empty(),
        "the recorded output must not be empty"
    );
    let golden_path = corpus_root().join(
        f.expected
            .normalized
            .as_deref()
            .expect("accept fixture pins a normalized output"),
    );
    let golden = fs::read(&golden_path).expect("pinned golden must be readable");
    // Byte-exact: no reserialization and no canonicalization at comparison time.
    compare_exact(&golden, &recorded)
        .expect("recorded seed SARIF normalized output must equal the pinned golden byte-for-byte");
}

#[test]
fn golden_selftest_tampered_copy_fails() {
    let m = seed_manifest();
    let recorded = recorded_normalized(fixture(&m, "sarif-valid"));

    let mut tampered = recorded.clone();
    let last = tampered.len() - 1;
    tampered[last] ^= 0x01;
    let diff = compare_exact(&recorded, &tampered)
        .expect_err("a one-byte edit must fail byte-exact comparison");
    assert_eq!(diff.offset, last);
    assert_eq!(diff.golden_len, recorded.len());
    assert_eq!(diff.got_len, tampered.len());

    let truncated = &recorded[..recorded.len() - 1];
    let diff = compare_exact(&recorded, truncated)
        .expect_err("a truncated copy must fail byte-exact comparison");
    assert_eq!(diff.offset, truncated.len());
    assert_eq!(diff.got_len, truncated.len());
}

// SUB-0004.3: the Go harness (internal/evalcorpus) and this Rust harness derive
// the seed corpus's outcome set from the same manifest, independently, and both
// must reproduce the shared ledger exactly. Both tests run in CI (go-checks and
// rust-checks, plus bootstrap.sh in the clone eval).
#[test]
fn golden_selftest_cross_harness_outcomes_agree() {
    let m = seed_manifest();
    let derived: BTreeMap<String, (String, String)> = m
        .fixtures
        .iter()
        .map(|f| {
            (
                f.id.clone(),
                (f.format.clone(), f.expected.outcome.as_str().to_string()),
            )
        })
        .collect();

    let ledger_path = repo_root().join("eval/harness/rust-golden-selftest/seed-outcomes.tsv");
    let ledger = fs::read_to_string(&ledger_path).expect("shared outcome ledger must be readable");
    let mut reported: BTreeMap<String, (String, String)> = BTreeMap::new();
    for (n, line) in ledger.lines().enumerate() {
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        let cols: Vec<&str> = line.split('\t').collect();
        assert_eq!(
            cols.len(),
            3,
            "{}:{}: want 3 tab-separated columns",
            ledger_path.display(),
            n + 1
        );
        let (id, format, outcome) = (cols[0], cols[1], cols[2]);
        assert!(
            !id.is_empty() && !format.is_empty() && !outcome.is_empty(),
            "{}:{}: empty column",
            ledger_path.display(),
            n + 1
        );
        assert!(
            reported
                .insert(id.to_string(), (format.to_string(), outcome.to_string()))
                .is_none(),
            "{}:{}: duplicate id {id:?}",
            ledger_path.display(),
            n + 1
        );
    }
    assert_eq!(
        reported, derived,
        "the Rust harness's outcome set differs from the shared ledger"
    );
}

// SUB-0004.1: an unknown format tag is rejected.
#[test]
fn golden_selftest_manifest_rejects_unknown_format_tag() {
    let h = "0".repeat(64);
    let doc = format!(
        r#"{{"schema_version":1,"fixtures":[{{"id":"a","format":"pdf","path":"pdf/a","sha256":"{h}","expected":{{"outcome":"reject"}},"provenance":"x"}}]}}"#
    );
    let err = parse_manifest(doc.as_bytes()).expect_err("an unknown format tag must be rejected");
    assert!(
        err.to_string().contains("unknown format"),
        "error does not name the unknown format: {err}"
    );
}

// Keys are matched case-sensitively, unlike Go's encoding/json.
#[test]
fn golden_selftest_manifest_rejects_case_variant_keys() {
    for doc in [
        r#"{"Schema_Version":1,"fixtures":[]}"#,
        r#"{"schema_version":1,"Fixtures":[]}"#,
        // a case variant next to the real key is an unknown field, not a second value
        r#"{"schema_version":1,"fixtures":[],"Fixtures":[]}"#,
    ] {
        let err = parse_manifest(doc.as_bytes()).expect_err("keys are case-sensitive");
        assert!(
            err.to_string().contains("unknown field"),
            "error does not report the unknown field: {err}"
        );
    }
}

#[test]
fn golden_selftest_manifest_rejects_duplicate_keys() {
    for doc in [
        r#"{"schema_version":1,"schema_version":1,"fixtures":[]}"#,
        r#"{"schema_version":1,"fixtures":[{"id":"a","id":"b"}]}"#,
        r#"{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"0000000000000000000000000000000000000000000000000000000000000000","expected":{"outcome":"accept","outcome":"reject"},"provenance":"x"}]}"#,
    ] {
        let err = parse_manifest(doc.as_bytes()).expect_err("a duplicate key must be rejected");
        assert!(
            err.to_string().contains("duplicate"),
            "error does not report the duplicate: {err}"
        );
    }
}

#[test]
fn golden_selftest_manifest_rejects_oversize() {
    use parsers::manifest::MAX_MANIFEST_BYTES;
    let mut doc = br#"{"schema_version":1,"fixtures":[]}"#.to_vec();
    doc.resize(MAX_MANIFEST_BYTES + 1, b' ');
    let err = parse_manifest(&doc).expect_err("a manifest over 1 MiB must be rejected");
    assert!(
        err.to_string().contains("too large"),
        "error does not report the size: {err}"
    );
    // Exactly at the cap, with trailing whitespace only, is accepted: the cap is
    // on bytes, not on the JSON document's trimmed length.
    doc.truncate(MAX_MANIFEST_BYTES);
    assert!(parse_manifest(&doc).is_ok());
}

#[test]
fn golden_selftest_manifest_rejects_unknown_field_and_trailing_data() {
    let err = parse_manifest(br#"{"schema_version":1,"fixtures":[],"bogus":1}"#)
        .expect_err("an unknown field must be rejected");
    assert!(
        err.to_string().contains("unknown field"),
        "error does not report the unknown field: {err}"
    );
    let err = parse_manifest(br#"{"schema_version":1,"fixtures":[]} {}"#)
        .expect_err("trailing data must be rejected");
    assert!(
        err.to_string().contains("trailing"),
        "error does not report trailing data: {err}"
    );
}

// The same schema rejections the Go loader pins (internal/evalcorpus).
#[test]
fn golden_selftest_manifest_rejects_like_the_go_loader() {
    let h = "0".repeat(64);
    let one = |body: &str| format!(r#"{{"schema_version":1,"fixtures":[{body}]}}"#);
    let entry = |id: &str, format: &str, path: &str, sha: &str, expected: &str, prov: &str| {
        format!(
            r#"{{"id":"{id}","format":"{format}","path":"{path}","sha256":"{sha}","expected":{expected},"provenance":"{prov}"}}"#
        )
    };
    let cases: Vec<(&str, String)> = vec![
        (
            "wrong schema version",
            r#"{"schema_version":2,"fixtures":[]}"#.to_string(),
        ),
        ("missing fixtures", r#"{"schema_version":1}"#.to_string()),
        (
            "fixtures not an array",
            r#"{"schema_version":1,"fixtures":1}"#.to_string(),
        ),
        (
            "bad outcome",
            one(&entry(
                "a",
                "sarif",
                "sarif/a",
                &h,
                r#"{"outcome":"maybe"}"#,
                "x",
            )),
        ),
        (
            "accept without pinned output",
            one(&entry(
                "a",
                "sarif",
                "sarif/a",
                &h,
                r#"{"outcome":"accept"}"#,
                "x",
            )),
        ),
        (
            "reject with pinned output",
            one(&entry(
                "a",
                "sarif",
                "sarif/a",
                &h,
                &format!(
                    r#"{{"outcome":"reject","normalized":"normalized/a.json","normalized_sha256":"{h}"}}"#
                ),
                "x",
            )),
        ),
        (
            "path escape",
            one(&entry(
                "a",
                "sarif",
                "../x",
                &h,
                r#"{"outcome":"reject"}"#,
                "x",
            )),
        ),
        (
            "path outside its format dir",
            one(&entry(
                "a",
                "sarif",
                "vex/a",
                &h,
                r#"{"outcome":"reject"}"#,
                "x",
            )),
        ),
        (
            "unclean path",
            one(&entry(
                "a",
                "sarif",
                "sarif/./a",
                &h,
                r#"{"outcome":"reject"}"#,
                "x",
            )),
        ),
        (
            "bad sha256",
            one(&entry(
                "a",
                "sarif",
                "sarif/a",
                "abc",
                r#"{"outcome":"reject"}"#,
                "x",
            )),
        ),
        (
            "uppercase sha256",
            one(&entry(
                "a",
                "sarif",
                "sarif/a",
                &"A".repeat(64),
                r#"{"outcome":"reject"}"#,
                "x",
            )),
        ),
        (
            "empty provenance",
            one(&entry(
                "a",
                "sarif",
                "sarif/a",
                &h,
                r#"{"outcome":"reject"}"#,
                "",
            )),
        ),
        (
            "duplicate id",
            format!(
                r#"{{"schema_version":1,"fixtures":[{},{}]}}"#,
                entry("a", "sarif", "sarif/a", &h, r#"{"outcome":"reject"}"#, "x"),
                entry("a", "vex", "vex/a", &h, r#"{"outcome":"reject"}"#, "x")
            ),
        ),
        (
            "excluded dir shadows a format dir",
            r#"{"schema_version":1,"excluded_dirs":[{"dir":"SARIF","reason":"x"}],"fixtures":[]}"#
                .to_string(),
        ),
    ];
    for (name, doc) in cases {
        assert!(
            parse_manifest(doc.as_bytes()).is_err(),
            "{name}: accepted, want rejection"
        );
    }
}
