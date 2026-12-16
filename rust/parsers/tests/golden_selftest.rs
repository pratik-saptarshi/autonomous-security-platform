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
    assert_eq!(
        f.expected.normalized.as_deref(),
        Some("normalized/sarif-valid.json"),
        "the seed SARIF golden must stay at its pinned corpus path"
    );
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
    let reported =
        parse_ledger(&ledger).unwrap_or_else(|e| panic!("{}: {e}", ledger_path.display()));
    assert_eq!(
        reported, derived,
        "the Rust harness's outcome set differs from the shared ledger"
    );
}

// parse_ledger reads the cross-harness outcome ledger: comment and blank lines
// skipped, three tab-separated columns, unique ids, a known outcome. Lines are
// split on LF (a CRLF file is accepted by stripping the CR), but a bare CR
// inside a column is not a line ending and is preserved, so it fails the
// outcome check rather than being silently normalized away.
fn parse_ledger(text: &str) -> Result<BTreeMap<String, (String, String)>, String> {
    let mut out = BTreeMap::new();
    for (n, line) in text.lines().enumerate() {
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        let cols: Vec<&str> = line.split('\t').collect();
        if cols.len() != 3 {
            return Err(format!("line {}: {} columns, want 3", n + 1, cols.len()));
        }
        let (id, format, outcome) = (cols[0], cols[1], cols[2]);
        if id.is_empty() || format.is_empty() {
            return Err(format!("line {}: empty column", n + 1));
        }
        if outcome != "accept" && outcome != "reject" {
            return Err(format!("line {}: unknown outcome {outcome:?}", n + 1));
        }
        if out
            .insert(id.to_string(), (format.to_string(), outcome.to_string()))
            .is_some()
        {
            return Err(format!("line {}: duplicate id {id:?}", n + 1));
        }
    }
    Ok(out)
}

// Minor 3: LF and CRLF inputs are read identically, and the checked-in ledger
// is pinned to LF (see .gitattributes).
#[test]
fn golden_selftest_ledger_line_endings() {
    let lf = "# comment\nb\tvex\treject\na\tsarif\taccept\n";
    let crlf = lf.replace('\n', "\r\n");
    assert_eq!(
        parse_ledger(lf).expect("LF ledger"),
        parse_ledger(&crlf).expect("CRLF ledger")
    );
    assert!(
        parse_ledger("a\tsarif\taccept\rx\n").is_err(),
        "a bare CR inside a column must not be normalized away"
    );
    let ledger_path = repo_root().join("eval/harness/rust-golden-selftest/seed-outcomes.tsv");
    let bytes = fs::read(&ledger_path).expect("ledger readable");
    assert!(
        !bytes.contains(&b'\r'),
        "{} must stay LF-only",
        ledger_path.display()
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

// A valid manifest entry body, for tests about the scanner rather than the schema.
fn fixture_entry(id: &str, format: &str, path: &str, provenance: &str) -> String {
    let h = "0".repeat(64);
    format!(
        r#"{{"id":"{id}","format":"{format}","path":"{path}","sha256":"{h}","expected":{{"outcome":"reject"}},"provenance":"{provenance}"}}"#
    )
}

// Minor 2: escapes, surrogate pairs, escape-equivalent keys and malformed UTF-8.
#[test]
fn golden_selftest_scanner_handles_escapes_and_surrogates() {
    // A valid surrogate pair decodes to one scalar (U+1F600).
    let ok = format!(
        r#"{{"schema_version":1,"fixtures":[{}]}}"#,
        fixture_entry("a", "sarif", "sarif/a", r"x\ud83d\ude00")
    );
    let m = parse_manifest(ok.as_bytes()).expect("a valid surrogate pair must be accepted");
    assert_eq!(m.fixtures[0].provenance, "x\u{1F600}");

    // Escape-equivalent keys are the same key after decoding.
    for doc in [
        r#"{"schema_version":1,"fixtures":[],"\u0066ixtures":[]}"#,
        r#"{"schema_version":1,"fixtures":[{"id":"a","\u0069d":"b"}]}"#,
    ] {
        let err = parse_manifest(doc.as_bytes())
            .expect_err("an escape-equivalent duplicate key must be rejected");
        assert!(err.to_string().contains("duplicate"), "{err}");
    }

    // Lone or misordered surrogates are rejected, never repaired to U+FFFD.
    for doc in [
        r#"{"schema_version":1,"fixtures":[],"x":"\ud800"}"#,
        r#"{"schema_version":1,"fixtures":[],"x":"\udc00"}"#,
        r#"{"schema_version":1,"fixtures":[],"x":"\ud800\u0041"}"#,
        r#"{"schema_version":1,"fixtures":[],"x":"\ud800\ud800"}"#,
    ] {
        let err = parse_manifest(doc.as_bytes()).expect_err("a lone surrogate must be rejected");
        assert!(err.to_string().contains("surrogate"), "{err}");
    }

    // Invalid UTF-8 is refused before scanning.
    let mut doc = br#"{"schema_version":1,"fixtures":[]}"#.to_vec();
    doc.push(0xff);
    let err = parse_manifest(&doc).expect_err("invalid UTF-8 must be rejected");
    assert!(err.to_string().contains("UTF-8"), "{err}");
    let overlong = b"{\"schema_version\":1,\"fixtures\":[],\"x\":\"\xc0\xaf\"}";
    assert!(
        parse_manifest(overlong).is_err(),
        "an overlong encoding must be rejected"
    );
}

// Minor 2: the scanner's nesting bound is exact at both sides.
#[test]
fn golden_selftest_scanner_depth_boundary() {
    let doc = |n: usize| {
        format!(
            r#"{{"schema_version":1,"fixtures":[],"x":{}0{}}}"#,
            "[".repeat(n),
            "]".repeat(n)
        )
    };
    // 126 nested arrays parse (then the unknown field is rejected) ...
    let err = parse_manifest(doc(126).as_bytes()).expect_err("unknown field");
    assert!(err.to_string().contains("unknown field"), "{err}");
    // ... one more array exceeds the bound.
    let err = parse_manifest(doc(127).as_bytes()).expect_err("too deep");
    assert!(err.to_string().contains("nesting too deep"), "{err}");
}

// Minor 2: case variants are rejected at every level, not only the top.
#[test]
fn golden_selftest_manifest_rejects_nested_case_variant_keys() {
    let h = "0".repeat(64);
    let doc = format!(
        r#"{{"schema_version":1,"fixtures":[{{"id":"a","format":"sarif","path":"sarif/a","sha256":"{h}","Expected":{{"outcome":"reject"}},"provenance":"x"}}]}}"#
    );
    let err = parse_manifest(doc.as_bytes()).expect_err("nested keys are case-sensitive");
    assert!(err.to_string().contains("unknown field"), "{err}");
}

// Minor 2: numbers stay literal text, so only a plain integer version passes.
#[test]
fn golden_selftest_manifest_rejects_non_integer_version() {
    for v in ["1.0", "1e0", "1E0", "1.5", "-1", "\"1\"", "true", "null"] {
        let doc = format!(r#"{{"schema_version":{v},"fixtures":[]}}"#);
        assert!(
            parse_manifest(doc.as_bytes()).is_err(),
            "schema_version {v} was accepted"
        );
    }
}

// Important 5: a wide object is rejected (and, with keyed duplicate detection,
// without quadratic work inside the 1 MiB cap).
#[test]
fn golden_selftest_manifest_rejects_wide_object() {
    let mut wide = String::from("{");
    for i in 0..10_000 {
        if i > 0 {
            wide.push(',');
        }
        wide.push_str(&format!("\"k{i}\":0"));
    }
    wide.push('}');
    assert!(wide.len() < 200_000);
    let doc = format!(r#"{{"schema_version":1,"fixtures":[],"wide":{wide}}}"#);
    let err = parse_manifest(doc.as_bytes()).expect_err("a wide unknown object is rejected");
    assert!(err.to_string().contains("unknown field"), "{err}");
}

// Minor 1: the schema differences from the Go loader are deliberate and pinned
// here; the Go side's matching behavior is pinned in
// internal/evalcorpus/crossharness_test.go.
#[test]
fn golden_selftest_manifest_contract_divergences_from_go() {
    // Go's typed decoder accepts an absent or null fixtures list and a null
    // excluded_dirs as zero values; the schema says they are arrays, so Rust
    // rejects them.
    for doc in [
        r#"{"schema_version":1}"#,
        r#"{"schema_version":1,"fixtures":null}"#,
        r#"{"schema_version":1,"excluded_dirs":null,"fixtures":[]}"#,
    ] {
        assert!(
            parse_manifest(doc.as_bytes()).is_err(),
            "Rust must reject the null/absent form {doc}"
        );
    }
    // Go treats a present-but-empty reject pin as absent; Rust rejects the
    // presence of the field.
    let h = "0".repeat(64);
    let reject_empty_pin = format!(
        r#"{{"schema_version":1,"fixtures":[{{"id":"a","format":"sarif","path":"sarif/a","sha256":"{h}","expected":{{"outcome":"reject","normalized":""}},"provenance":"x"}}]}}"#
    );
    assert!(parse_manifest(reject_empty_pin.as_bytes()).is_err());

    // Unicode case rules differ: Go's EqualFold (simple Unicode case folding)
    // folds ſ to s, so it refuses a "ſarif" exclusion, while Rust's ASCII
    // reserved-name check accepts it; Go's simple lowercase maps İ to i, so it
    // collides those ids, while Rust's full lowercase does not. Rust's stdlib
    // has no case folding, so this divergence is documented rather than hidden.
    let excluded =
        r#"{"schema_version":1,"excluded_dirs":[{"dir":"ſarif","reason":"x"}],"fixtures":[]}"#;
    assert!(parse_manifest(excluded.as_bytes()).is_ok());
    let ids = format!(
        r#"{{"schema_version":1,"fixtures":[{},{}]}}"#,
        fixture_entry("İ", "sarif", "sarif/a", "x"),
        fixture_entry("i", "sarif", "sarif/b", "x")
    );
    assert!(parse_manifest(ids.as_bytes()).is_ok());
}

// Important 5: loading is bounded to the cap + 1 bytes, so an oversize file
// cannot be read into memory in full.
#[test]
fn golden_selftest_loader_bounds_file_reads() {
    use std::cell::Cell;
    use std::io::Read;
    use std::rc::Rc;

    use parsers::manifest::{read_capped, MAX_MANIFEST_BYTES};

    struct Counting {
        remaining: usize,
        read: Rc<Cell<usize>>,
    }
    impl Read for Counting {
        fn read(&mut self, buf: &mut [u8]) -> std::io::Result<usize> {
            let n = buf.len().min(self.remaining).min(4096);
            for b in &mut buf[..n] {
                *b = b' ';
            }
            self.remaining -= n;
            self.read.set(self.read.get() + n);
            Ok(n)
        }
    }

    let read = Rc::new(Cell::new(0));
    let err = read_capped(
        Counting {
            remaining: MAX_MANIFEST_BYTES + 1000,
            read: read.clone(),
        },
        MAX_MANIFEST_BYTES,
    )
    .expect_err("an over-cap reader must be refused");
    assert!(err.to_string().contains("too large"), "{err}");
    assert_eq!(
        read.get(),
        MAX_MANIFEST_BYTES + 1,
        "the reader must stop at limit + 1 bytes"
    );

    let read = Rc::new(Cell::new(0));
    let data = read_capped(
        Counting {
            remaining: 42,
            read: read.clone(),
        },
        MAX_MANIFEST_BYTES,
    )
    .expect("a short reader is accepted");
    assert_eq!(data.len(), 42);
    assert_eq!(read.get(), 42);

    // The file-loading path enforces the same cap.
    let dir = test_temp_dir();
    let big = dir.join("big.json");
    fs::write(&big, vec![b' '; MAX_MANIFEST_BYTES + 1]).unwrap();
    let err = load_manifest(&big).expect_err("an oversize manifest file must be refused");
    assert!(err.to_string().contains("too large"), "{err}");

    let near = dir.join("near.json");
    let mut doc = br#"{"schema_version":1,"fixtures":[]}"#.to_vec();
    doc.resize(MAX_MANIFEST_BYTES, b' ');
    fs::write(&near, &doc).unwrap();
    assert_eq!(
        load_manifest(&near)
            .expect("a manifest exactly at the cap loads")
            .fixtures
            .len(),
        0
    );

    #[cfg(unix)]
    {
        let link = dir.join("link.json");
        std::os::unix::fs::symlink(&near, &link).unwrap();
        assert!(
            load_manifest(&link).is_err(),
            "a symlinked manifest must be refused"
        );
    }
    fs::remove_dir_all(&dir).unwrap();
}

// test_temp_dir returns a fresh directory under the system temp dir (zero
// dependencies, so no tempfile crate), exclusively created for this call.
fn test_temp_dir() -> PathBuf {
    let base = std::env::temp_dir().join(format!("asp-parsers-selftest-{}", std::process::id()));
    create_exclusive_dir(&base)
}

// create_exclusive_dir creates the first free name at base (base, base-1,
// base-2, ...) with an exclusive create, so a pre-existing directory and its
// contents are never adopted: the returned directory is always created by this
// call and is the only one its caller may remove.
fn create_exclusive_dir(base: &Path) -> PathBuf {
    for n in 0.. {
        let candidate = if n == 0 {
            base.to_path_buf()
        } else {
            base.with_file_name(format!(
                "{}-{n}",
                base.file_name().unwrap().to_string_lossy()
            ))
        };
        match fs::create_dir(&candidate) {
            Ok(()) => return candidate,
            Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => continue,
            Err(e) => panic!("create temp dir {}: {e}", candidate.display()),
        }
    }
    unreachable!("an unbounded suffix loop always finds a free name")
}

// A pre-existing directory is never adopted, overwritten or removed: the helper
// only ever creates a new directory exclusively. The collision is staged inside
// a directory this test exclusively owns, and only owned directories are
// removed.
#[test]
fn golden_selftest_temp_dir_is_exclusive() {
    let parent = test_temp_dir();
    let base = parent.join("collision");
    fs::create_dir(&base).unwrap();
    fs::write(base.join("sentinel"), b"keep").unwrap();

    let d = create_exclusive_dir(&base);
    assert_ne!(d, base, "an existing directory must never be reused");
    assert!(d.is_dir());
    fs::write(d.join("mine"), b"x").unwrap();
    fs::remove_dir_all(&d).unwrap();

    assert_eq!(
        fs::read(base.join("sentinel")).unwrap(),
        b"keep",
        "the pre-existing directory and its contents must survive"
    );
    fs::remove_dir_all(&parent).unwrap();
}
