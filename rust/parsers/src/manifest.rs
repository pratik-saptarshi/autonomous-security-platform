//! Strict reader for the shared fixture-corpus manifest (`testdata/manifest.json`,
//! schema version 1), mirroring the contract of the Go loader
//! `internal/evalcorpus`. `testdata/README.md` documents the schema; the Go
//! loader is the reference implementation of the contract.
//!
//! This reader is deliberately stricter where Go's `encoding/json` is lenient:
//! object keys are matched case-sensitively, duplicate keys are rejected, input
//! over 1 MiB is refused, and invalid UTF-8, lone surrogates and trailing data
//! are errors. Stdlib only: the JSON scanner is part of this module.

use std::collections::HashSet;
use std::fmt;
use std::fs;
use std::io::Read;
use std::path::Path;

/// The only manifest schema version accepted.
pub const SCHEMA_VERSION: u64 = 1;
/// Cap on the manifest document, matching `internal/evalcorpus.MaxManifestBytes`.
pub const MAX_MANIFEST_BYTES: usize = 1 << 20;
/// Directory holding the pinned normalized outputs.
pub const NORMALIZED_DIR: &str = "normalized";
/// The per-format corpus directories (and valid `format` values).
pub const FORMATS: [&str; 7] = [
    "sarif",
    "cyclonedx",
    "vex",
    "in-toto",
    "snapshots",
    "policies",
    "receipts",
];

/// A validated corpus manifest.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Manifest {
    pub schema_version: u64,
    pub excluded_dirs: Vec<ExcludedDir>,
    pub fixtures: Vec<Fixture>,
}

/// A top-level `testdata/` directory deliberately outside the corpus.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ExcludedDir {
    pub dir: String,
    pub reason: String,
}

/// One fixture file and its expected outcome.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Fixture {
    pub id: String,
    pub format: String,
    pub path: String,
    pub sha256: String,
    pub expected: Expected,
    pub provenance: String,
}

/// The pinned expected outcome. `normalized`/`normalized_sha256` are required
/// for `accept` and forbidden for `reject`.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Expected {
    pub outcome: Outcome,
    pub normalized: Option<String>,
    pub normalized_sha256: Option<String>,
}

/// A fixture's expected outcome.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Outcome {
    Accept,
    Reject,
}

impl Outcome {
    /// The manifest spelling.
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Accept => "accept",
            Self::Reject => "reject",
        }
    }
}

/// A manifest read or validation error.
#[derive(Debug)]
pub struct ManifestError(String);

impl fmt::Display for ManifestError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "manifest: {}", self.0)
    }
}

impl std::error::Error for ManifestError {}

fn invalid(msg: impl Into<String>) -> ManifestError {
    ManifestError(msg.into())
}

/// Reads and validates the manifest at `path` (a regular file, not a symlink).
/// The file is read through [`read_capped`], so an oversize manifest is never
/// read into memory in full.
pub fn load_manifest(path: &Path) -> Result<Manifest, ManifestError> {
    let meta =
        fs::symlink_metadata(path).map_err(|e| invalid(format!("{}: {e}", path.display())))?;
    if !meta.file_type().is_file() {
        return Err(invalid(format!("{} is not a regular file", path.display())));
    }
    let file = fs::File::open(path).map_err(|e| invalid(format!("{}: {e}", path.display())))?;
    parse_manifest(&read_capped(file, MAX_MANIFEST_BYTES)?)
}

/// Reads at most `limit` bytes from `reader`, failing if it would yield more.
/// Reads `limit + 1` at most, so the caller can tell "exactly at the cap" from
/// "over it" without buffering the whole input.
pub fn read_capped<R: Read>(mut reader: R, limit: usize) -> Result<Vec<u8>, ManifestError> {
    let mut data = Vec::new();
    reader
        .by_ref()
        .take(limit as u64 + 1)
        .read_to_end(&mut data)
        .map_err(|e| invalid(format!("read failed: {e}")))?;
    if data.len() > limit {
        return Err(invalid(format!("too large (more than {limit} bytes)")));
    }
    Ok(data)
}

/// Strictly decodes and validates a manifest document.
pub fn parse_manifest(data: &[u8]) -> Result<Manifest, ManifestError> {
    if data.len() > MAX_MANIFEST_BYTES {
        return Err(invalid(format!(
            "too large ({} bytes, max {MAX_MANIFEST_BYTES})",
            data.len()
        )));
    }
    let text = std::str::from_utf8(data).map_err(|_| invalid("document is not valid UTF-8"))?;
    let mut p = JsonParser::new(text);
    let value = p.value(0)?;
    p.ws();
    if p.i != text.len() {
        return Err(invalid("trailing data after JSON document"));
    }
    Manifest::from_json(&value)?.validate()
}

// ---- JSON scanner ----

/// Bound on nesting, so a hostile document cannot exhaust the stack.
const MAX_DEPTH: usize = 128;

#[derive(Debug)]
enum Json {
    Null,
    Bool,
    Number(String),
    String(String),
    Array(Vec<Json>),
    Object(Vec<(String, Json)>),
}

struct JsonParser<'a> {
    s: &'a str,
    i: usize,
}

impl<'a> JsonParser<'a> {
    fn new(s: &'a str) -> Self {
        Self { s, i: 0 }
    }

    fn bytes(&self) -> &'a [u8] {
        self.s.as_bytes()
    }

    fn peek(&self) -> Option<u8> {
        self.bytes().get(self.i).copied()
    }

    fn ws(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\n' | b'\r')) {
            self.i += 1;
        }
    }

    fn eat(&mut self, b: u8) -> Result<(), ManifestError> {
        if self.peek() == Some(b) {
            self.i += 1;
            Ok(())
        } else {
            Err(invalid(format!(
                "expected {:?} at byte {}",
                b as char, self.i
            )))
        }
    }

    fn value(&mut self, depth: usize) -> Result<Json, ManifestError> {
        if depth >= MAX_DEPTH {
            return Err(invalid("JSON nesting too deep"));
        }
        self.ws();
        match self.peek() {
            Some(b'{') => self.object(depth),
            Some(b'[') => self.array(depth),
            Some(b'"') => Ok(Json::String(self.string()?)),
            Some(b't') => {
                self.literal("true")?;
                Ok(Json::Bool)
            }
            Some(b'f') => {
                self.literal("false")?;
                Ok(Json::Bool)
            }
            Some(b'n') => {
                self.literal("null")?;
                Ok(Json::Null)
            }
            Some(b'-' | b'0'..=b'9') => self.number(),
            Some(c) => Err(invalid(format!(
                "unexpected byte {:?} at {}",
                c as char, self.i
            ))),
            None => Err(invalid("unexpected end of input")),
        }
    }

    fn literal(&mut self, lit: &str) -> Result<(), ManifestError> {
        if self.s[self.i..].starts_with(lit) {
            self.i += lit.len();
            Ok(())
        } else {
            Err(invalid(format!("invalid literal at byte {}", self.i)))
        }
    }

    fn object(&mut self, depth: usize) -> Result<Json, ManifestError> {
        self.eat(b'{')?;
        let mut fields: Vec<(String, Json)> = Vec::new();
        // Keyed duplicate detection: linear in the object's width, so a wide
        // object inside the 1 MiB cap cannot cost quadratic time.
        let mut seen: HashSet<String> = HashSet::new();
        self.ws();
        if self.peek() == Some(b'}') {
            self.i += 1;
            return Ok(Json::Object(fields));
        }
        loop {
            self.ws();
            let key = self.string()?;
            if !seen.insert(key.clone()) {
                return Err(invalid(format!("duplicate JSON key {key:?}")));
            }
            self.ws();
            self.eat(b':')?;
            let v = self.value(depth + 1)?;
            fields.push((key, v));
            self.ws();
            match self.peek() {
                Some(b',') => self.i += 1,
                Some(b'}') => {
                    self.i += 1;
                    return Ok(Json::Object(fields));
                }
                _ => return Err(invalid(format!("expected ',' or '}}' at byte {}", self.i))),
            }
        }
    }

    fn array(&mut self, depth: usize) -> Result<Json, ManifestError> {
        self.eat(b'[')?;
        let mut items = Vec::new();
        self.ws();
        if self.peek() == Some(b']') {
            self.i += 1;
            return Ok(Json::Array(items));
        }
        loop {
            items.push(self.value(depth + 1)?);
            self.ws();
            match self.peek() {
                Some(b',') => self.i += 1,
                Some(b']') => {
                    self.i += 1;
                    return Ok(Json::Array(items));
                }
                _ => return Err(invalid(format!("expected ',' or ']' at byte {}", self.i))),
            }
        }
    }

    fn string(&mut self) -> Result<String, ManifestError> {
        self.eat(b'"')?;
        let mut out = String::new();
        loop {
            let c = self.s[self.i..]
                .chars()
                .next()
                .ok_or_else(|| invalid("unterminated string"))?;
            match c {
                '"' => {
                    self.i += 1;
                    return Ok(out);
                }
                '\\' => {
                    self.i += 1;
                    let e = self.s[self.i..]
                        .chars()
                        .next()
                        .ok_or_else(|| invalid("unterminated escape"))?;
                    self.i += e.len_utf8();
                    match e {
                        '"' => out.push('"'),
                        '\\' => out.push('\\'),
                        '/' => out.push('/'),
                        'b' => out.push('\u{8}'),
                        'f' => out.push('\u{c}'),
                        'n' => out.push('\n'),
                        'r' => out.push('\r'),
                        't' => out.push('\t'),
                        'u' => {
                            let hi = self.hex4()?;
                            let scalar = if (0xD800..=0xDBFF).contains(&hi) {
                                if !self.s[self.i..].starts_with("\\u") {
                                    return Err(invalid("lone surrogate escape"));
                                }
                                self.i += 2;
                                let lo = self.hex4()?;
                                if !(0xDC00..=0xDFFF).contains(&lo) {
                                    return Err(invalid("lone surrogate escape"));
                                }
                                0x10000 + ((hi - 0xD800) as u32) * 0x400 + (lo - 0xDC00) as u32
                            } else if (0xDC00..=0xDFFF).contains(&hi) {
                                return Err(invalid("lone surrogate escape"));
                            } else {
                                hi as u32
                            };
                            out.push(
                                char::from_u32(scalar)
                                    .ok_or_else(|| invalid("invalid unicode escape"))?,
                            );
                        }
                        other => return Err(invalid(format!("invalid escape \\{other}"))),
                    }
                }
                c if (c as u32) < 0x20 => {
                    return Err(invalid(format!("control character {c:?} in string")))
                }
                c => {
                    out.push(c);
                    self.i += c.len_utf8();
                }
            }
        }
    }

    fn hex4(&mut self) -> Result<u16, ManifestError> {
        let end = self.i + 4;
        if end > self.s.len() {
            return Err(invalid("short unicode escape"));
        }
        let mut v: u16 = 0;
        for b in self.bytes()[self.i..end].iter().copied() {
            let d = (b as char)
                .to_digit(16)
                .ok_or_else(|| invalid("invalid unicode escape"))?;
            v = v * 16 + d as u16;
        }
        self.i = end;
        Ok(v)
    }

    fn number(&mut self) -> Result<Json, ManifestError> {
        let start = self.i;
        if self.peek() == Some(b'-') {
            self.i += 1;
        }
        match self.peek() {
            Some(b'0') => self.i += 1,
            Some(b'1'..=b'9') => {
                while matches!(self.peek(), Some(b'0'..=b'9')) {
                    self.i += 1;
                }
            }
            _ => return Err(invalid(format!("invalid number at byte {start}"))),
        }
        if self.peek() == Some(b'.') {
            self.i += 1;
            if !matches!(self.peek(), Some(b'0'..=b'9')) {
                return Err(invalid("invalid number fraction"));
            }
            while matches!(self.peek(), Some(b'0'..=b'9')) {
                self.i += 1;
            }
        }
        if matches!(self.peek(), Some(b'e' | b'E')) {
            self.i += 1;
            if matches!(self.peek(), Some(b'+' | b'-')) {
                self.i += 1;
            }
            if !matches!(self.peek(), Some(b'0'..=b'9')) {
                return Err(invalid("invalid number exponent"));
            }
            while matches!(self.peek(), Some(b'0'..=b'9')) {
                self.i += 1;
            }
        }
        Ok(Json::Number(self.s[start..self.i].to_string()))
    }
}

// ---- schema mapping ----

fn field<'a>(fields: &'a [(String, Json)], name: &str) -> Option<&'a Json> {
    fields.iter().find(|(k, _)| k == name).map(|(_, v)| v)
}

fn need<'a>(
    fields: &'a [(String, Json)],
    name: &str,
    what: &str,
) -> Result<&'a Json, ManifestError> {
    field(fields, name).ok_or_else(|| invalid(format!("{what}: missing required field {name:?}")))
}

fn only(fields: &[(String, Json)], allowed: &[&str], what: &str) -> Result<(), ManifestError> {
    for (k, _) in fields {
        if !allowed.contains(&k.as_str()) {
            return Err(invalid(format!(
                "{what}: unknown field {k:?} (keys are case-sensitive)"
            )));
        }
    }
    Ok(())
}

fn object<'a>(v: &'a Json, what: &str) -> Result<&'a [(String, Json)], ManifestError> {
    match v {
        Json::Object(f) => Ok(f),
        _ => Err(invalid(format!("{what}: expected an object"))),
    }
}

fn array<'a>(v: &'a Json, what: &str) -> Result<&'a [Json], ManifestError> {
    match v {
        Json::Array(a) => Ok(a),
        _ => Err(invalid(format!("{what}: expected an array"))),
    }
}

fn string<'a>(v: &'a Json, what: &str) -> Result<&'a str, ManifestError> {
    match v {
        Json::String(s) => Ok(s),
        _ => Err(invalid(format!("{what}: expected a string"))),
    }
}

fn integer(v: &Json, what: &str) -> Result<u64, ManifestError> {
    match v {
        // Numbers are kept as literal text: 1.0 and 1e0 are not integers here.
        Json::Number(n) if n.bytes().all(|b| b.is_ascii_digit()) => n
            .parse()
            .map_err(|_| invalid(format!("{what}: not an integer"))),
        Json::Number(n) => Err(invalid(format!("{what}: {n} is not an integer"))),
        _ => Err(invalid(format!("{what}: expected an integer"))),
    }
}

impl Manifest {
    fn from_json(v: &Json) -> Result<Self, ManifestError> {
        let fields = object(v, "manifest")?;
        only(
            fields,
            &["schema_version", "excluded_dirs", "fixtures"],
            "manifest",
        )?;
        let schema_version = integer(
            need(fields, "schema_version", "manifest")?,
            "schema_version",
        )?;
        let excluded_dirs = match field(fields, "excluded_dirs") {
            Some(v) => array(v, "excluded_dirs")?
                .iter()
                .map(ExcludedDir::from_json)
                .collect::<Result<Vec<_>, _>>()?,
            None => Vec::new(),
        };
        let fixtures = array(need(fields, "fixtures", "manifest")?, "fixtures")?
            .iter()
            .map(Fixture::from_json)
            .collect::<Result<Vec<_>, _>>()?;
        Ok(Self {
            schema_version,
            excluded_dirs,
            fixtures,
        })
    }

    fn validate(self) -> Result<Self, ManifestError> {
        if self.schema_version != SCHEMA_VERSION {
            return Err(invalid(format!(
                "unsupported schema_version {} (want {SCHEMA_VERSION})",
                self.schema_version
            )));
        }
        for x in &self.excluded_dirs {
            if x.dir.is_empty()
                || x.dir.contains(['/', '\\'])
                || x.dir == "."
                || x.dir == ".."
                || x.reason.is_empty()
            {
                return Err(invalid(format!("invalid excluded_dirs entry {x:?}")));
            }
            let reserved = std::iter::once(NORMALIZED_DIR)
                .chain(std::iter::once("manifest.json"))
                .chain(std::iter::once("README.md"))
                .chain(FORMATS.iter().copied());
            for r in reserved {
                if x.dir.eq_ignore_ascii_case(r) {
                    return Err(invalid(format!(
                        "excluded_dirs may not name corpus path {:?} (would disable its integrity check)",
                        x.dir
                    )));
                }
            }
        }

        let mut ids: HashSet<String> = HashSet::new();
        let mut paths: HashSet<String> = HashSet::new();
        for e in &self.fixtures {
            if e.id.is_empty() {
                return Err(invalid("fixture with empty id"));
            }
            if e.id.trim() != e.id {
                return Err(invalid(format!(
                    "fixture id {:?} has leading/trailing whitespace",
                    e.id
                )));
            }
            if !ids.insert(e.id.to_lowercase()) {
                return Err(invalid(format!("duplicate fixture id {:?}", e.id)));
            }
            if !FORMATS.contains(&e.format.as_str()) {
                return Err(invalid(format!(
                    "fixture {:?} has unknown format {:?}",
                    e.id, e.format
                )));
            }
            if !valid_rel(&e.path, &e.format) {
                return Err(invalid(format!(
                    "fixture {:?} has invalid path {:?} (must be clean, relative, under {:?}/)",
                    e.id, e.path, e.format
                )));
            }
            if !paths.insert(e.path.to_lowercase()) {
                return Err(invalid(format!("duplicate path {:?}", e.path)));
            }
            if !is_sha256(&e.sha256) {
                return Err(invalid(format!("fixture {:?} has invalid sha256", e.id)));
            }
            if e.provenance.trim().is_empty() {
                return Err(invalid(format!("fixture {:?} has empty provenance", e.id)));
            }
            match e.expected.outcome {
                Outcome::Accept => {
                    let normalized = e.expected.normalized.as_deref().unwrap_or("");
                    let hash = e.expected.normalized_sha256.as_deref().unwrap_or("");
                    if !valid_rel(normalized, NORMALIZED_DIR) || !is_sha256(hash) {
                        return Err(invalid(format!(
                            "accept fixture {:?} needs a pinned normalized path under {NORMALIZED_DIR:?}/ and a valid normalized_sha256",
                            e.id
                        )));
                    }
                    if !paths.insert(normalized.to_lowercase()) {
                        return Err(invalid(format!("duplicate path {normalized:?}")));
                    }
                }
                Outcome::Reject => {
                    if e.expected.normalized.is_some() || e.expected.normalized_sha256.is_some() {
                        return Err(invalid(format!(
                            "reject fixture {:?} must not pin normalized output",
                            e.id
                        )));
                    }
                }
            }
        }
        Ok(self)
    }
}

impl ExcludedDir {
    fn from_json(v: &Json) -> Result<Self, ManifestError> {
        let fields = object(v, "excluded_dirs entry")?;
        only(fields, &["dir", "reason"], "excluded_dirs entry")?;
        Ok(Self {
            dir: string(
                need(fields, "dir", "excluded_dirs entry")?,
                "excluded_dirs dir",
            )?
            .to_string(),
            reason: string(
                need(fields, "reason", "excluded_dirs entry")?,
                "excluded_dirs reason",
            )?
            .to_string(),
        })
    }
}

impl Fixture {
    fn from_json(v: &Json) -> Result<Self, ManifestError> {
        let fields = object(v, "fixture")?;
        only(
            fields,
            &["id", "format", "path", "sha256", "expected", "provenance"],
            "fixture",
        )?;
        Ok(Self {
            id: string(need(fields, "id", "fixture")?, "fixture id")?.to_string(),
            format: string(need(fields, "format", "fixture")?, "fixture format")?.to_string(),
            path: string(need(fields, "path", "fixture")?, "fixture path")?.to_string(),
            sha256: string(need(fields, "sha256", "fixture")?, "fixture sha256")?.to_string(),
            expected: Expected::from_json(need(fields, "expected", "fixture")?)?,
            provenance: string(need(fields, "provenance", "fixture")?, "fixture provenance")?
                .to_string(),
        })
    }
}

impl Expected {
    fn from_json(v: &Json) -> Result<Self, ManifestError> {
        let fields = object(v, "expected")?;
        only(
            fields,
            &["outcome", "normalized", "normalized_sha256"],
            "expected",
        )?;
        let outcome = match string(need(fields, "outcome", "expected")?, "expected.outcome")? {
            "accept" => Outcome::Accept,
            "reject" => Outcome::Reject,
            other => {
                return Err(invalid(format!(
                    "expected.outcome: invalid outcome {other:?}"
                )))
            }
        };
        let normalized = match field(fields, "normalized") {
            Some(v) => Some(string(v, "expected.normalized")?.to_string()),
            None => None,
        };
        let normalized_sha256 = match field(fields, "normalized_sha256") {
            Some(v) => Some(string(v, "expected.normalized_sha256")?.to_string()),
            None => None,
        };
        Ok(Self {
            outcome,
            normalized,
            normalized_sha256,
        })
    }
}

fn is_sha256(s: &str) -> bool {
    s.len() == 64
        && s.bytes()
            .all(|b| b.is_ascii_hexdigit() && !b.is_ascii_uppercase())
}

/// A clean, relative path (no empty, `.` or `..` component, no leading slash).
fn is_clean_rel(p: &str) -> bool {
    !p.is_empty()
        && !p.starts_with('/')
        && p.split('/').all(|c| !c.is_empty() && c != "." && c != "..")
}

/// `p` is a clean relative path strictly below `dir/`.
fn valid_rel(p: &str, dir: &str) -> bool {
    is_clean_rel(p)
        && !p.contains('\\')
        && p.strip_prefix(dir)
            .is_some_and(|rest| rest.starts_with('/') && rest.len() > 1)
}
