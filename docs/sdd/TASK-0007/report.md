# TASK-0007 implementer report (run 1)

Status: GREEN complete; independent review pending.

## 1. Domain-model check

The task touches no glossary term, bounded context or domain invariant beyond the brief's. It is build-lane
infrastructure (CAP-0). It relates to P3 only in spirit: sha256 manifests give identity (hashing), they are not
signatures and give no authenticity; nothing here claims otherwise. No new domain terms were introduced.
Library skills used, per the brief: test-driven-development, verification-before-completion (2 skills).

## 2. Tests authored in the RED commit and the failure each is expected to show

Go (internal/vendorpin/vendorpin_test.go, fifo_unix_test.go): clean tree passes; one-byte edit (reason
"content mismatch" on the exact path, exactly one failure); added, removed, renamed file; empty directory;
symlink standing in for a file even with identical bytes; symlinked directory inside the tree; symlinked tree root;
symlinked parent component; symlinked manifest file; symlinked manifest parent; FIFO; missing manifest (must NOT
be reported as a mismatch); manifest inside the tree; missing tree; tree that is a file; newline and non-UTF-8
file names; invalid tree arguments; Verify is read-only (full filesystem snapshot unchanged on a failing tree);
PROVENANCE.md required and each of the four fields enforced (missing, empty, placeholder, duplicate, wrong case,
indented, oversize, non-UTF-8, control byte); strict manifest parser table (empty, no final newline, blank trailing
line, trailing junk, CRLF, duplicate, unsorted, uppercase hex, short hash, one space, binary marker, traversal,
absolute, backslash, ./, //, control char, tab, non-UTF-8, NUL, oversize); manifest on disk malformed, oversized,
or a directory; Generate equals an independently built (test-local) manifest and is deterministic; Generate refuses
a tree with a symlink or without PROVENANCE.md; ManifestPathFor/TreeForManifest; VerifyAll (no manifests, stray
entry, symlinked registry directory, manifest for an absent tree); the real tree skills/aep verifies; freshness
record shape, refusal to overwrite, RFC 3339 check, failing tree recorded as fail, symlinked output parent refused,
no manifests fails closed; CLI exit codes (0/1/2), FAIL lines on stderr, generate refused under CI, generate refuses to
write through a symlinked manifest path.

Shell eval (scripts/eval/vendor_test.sh, registered in scripts/eval/bootstrap.sh): builds the verifier, copies the
clean fixture (eval/vendor/broken-pin/tree + tree.sha256, manifest built with `sha256sum`, not with the code under
test) and applies one defect per case, asserting exit code 1 and the specific `FAIL:` reason: one-byte edit, added,
removed, renamed (both sides), symlink with identical bytes, symlinked tree root, symlinked parent, missing manifest,
manifest trailing junk, tree without PROVENANCE.md; read-only check; generate refused under CI=true and reproducing
the committed manifest byte-for-byte; `verify -all` on the real trees; skillindex verify; skills/aep/PROVENANCE.md
present; `.gitattributes` -text on pinned paths; no Dependabot config.

## 3. RED record

Independently stated RED reason (brief, D4): the verifier does not exist; and, with an accept-everything stub, a
one-byte edit in a pinned tree is not detected.

Stage 1, nothing implemented (matches the brief's reason 1: the verifier does not exist):

    $ go test -count=1 ./internal/vendorpin
    internal/vendorpin/vendorpin_test.go:78:41: undefined: Verify
    internal/vendorpin/vendorpin_test.go:328:48: undefined: MaxProvenanceBytes
    internal/vendorpin/vendorpin_test.go:333:11: undefined: CheckProvenance
    ... (too many errors)
    FAIL	.../internal/vendorpin [build failed]        exit=1

    $ bash scripts/eval/vendor_test.sh
    == TASK-0007 vendor-pin eval (eval/vendor/broken-pin) ==
    FAIL: vendor verifier builds (cmd/vendorpin)
        | stat .../cmd/vendorpin: directory not found
    == result: 0 passed, 1 failed ==                  exit=1

Stage 2, a temporary accept-everything stub (`func main() {}`, created only to run this check and deleted before
the RED commit; it is in no commit). Matches the brief's reason 2: edits are not detected.

    PASS: vendor verifier builds
    PASS: clean fixture tree verifies
    FAIL: one-byte edit inside the pinned tree is caught (exit 0, want 1)
    FAIL: added file is caught (exit 0, want 1)
    FAIL: removed file is caught (exit 0, want 1)
    FAIL: renamed file is caught (added side) (exit 0, want 1)
    FAIL: renamed file is caught (missing side) (exit 0, want 1)
    FAIL: symlink with identical bytes is caught (exit 0, want 1)
    FAIL: symlinked tree root is caught (exit 0, want 1)
    FAIL: symlinked parent component is caught (exit 0, want 1)
    FAIL: missing manifest fails as a manifest error, not a mismatch (exit 0, want 1)
    FAIL: manifest with trailing junk is rejected (exit 0, want 1)
    FAIL: tree without PROVENANCE.md fails even with a consistent manifest (exit 0, want 1)
    PASS: verify leaves a failing tree and manifest untouched
    FAIL: generate must refuse under CI=true and write nothing
    FAIL: generate output differs from sha256sum-built fixture manifest
    PASS: all registered manifests under .github/vendor verify (skills/aep)
    PASS: skillindex verify still passes with skills/aep/PROVENANCE.md present
    FAIL: skills/aep/PROVENANCE.md missing
    FAIL: .gitattributes does not unset text for skills/aep/SOURCES.md  (and the two other pinned paths)
    PASS: no Dependabot config (vendored trees out of scope by omission)
    == result: 6 passed, 17 failed ==                 exit=1

Passes under the stub, each investigated: "clean tree verifies", "read-only", "verify -all" are vacuous with an
accept-everything stub (they cannot fail), which is exactly why the defect cases carry the proof. "skillindex
verify passes" is real, not vacuous: skillindex already tolerates an extra skills/aep/PROVENANCE.md (verified by
creating one in a scratch edit before this commit and running `go run ./cmd/skillindex verify`: ok). No change
to skillindex is therefore needed. The "no Dependabot config" pass is true today (no config exists).

The failure reason in both stages matches the brief's independently stated reason. Note the clean tree and the
edited tree fail/pass for the stated reason, not for a missing-manifest reason: the fixture manifest exists and is
correct (built with sha256sum), and the missing-manifest case is a separate assertion with its own message.

## 4. GREEN

Implementation (smallest that passes; stdlib only, no new go.mod requires, no Python):
- `internal/vendorpin/vendorpin.go`: strict manifest parser, PROVENANCE field check, per-component Lstat chain,
  tree scan (symlink, non-regular, empty directory, unrepresentable names, SameFile check between Lstat and open),
  `Verify` (read-only), `Generate`.
- `internal/vendorpin/registry.go`: manifest naming convention and registry (`.github/vendor/*.sha256`),
  `VerifyAll`, `WriteManifest` (temp file + rename, refuses symlinked target/parents), `WriteFreshness`.
- `internal/vendorpin/run.go`, `cmd/vendorpin/main.go`: CLI `verify | generate | freshness`; exit 0 ok, 1 failure, 2 usage.
- Data: `skills/aep/PROVENANCE.md`, `.github/vendor/skills__aep.sha256` (263 entries, every file including
  PROVENANCE.md; byte-identical to an independent `sha256sum` listing, checked with `cmp`), `.gitattributes`
  (`-text` on `skills/aep/**`, `eval/vendor/**`, `.github/vendor/**`), `docs/deps/VENDOR-PINNING.md` (rules, the
  PROVENANCE template, freshness stub), `eval/index.json` (TASK-0007 planned -> passing, with files).
- skillindex was NOT changed: `skillindex verify` already tolerates `skills/aep/PROVENANCE.md` (proved in the RED
  stage and by the eval), so no check was weakened.

Mutation proof of the library tests (implementation temporarily broken, tests re-run, original restored, final run
green): disabling the hash comparison failed 5 tests; disabling the symlink-entry check failed
TestSymlinkInsteadOfFileFailsEvenWithSameBytes, TestSymlinkedDirectoryInsideTree, TestGenerateRefusesBadTrees;
disabling the parent-component symlink check failed TestSymlinkedParentComponent and
TestSymlinkedManifestParent. Real-tree mutation: a one-byte edit of `skills/aep/SOURCES.md` made
`vendorpin verify -all` print `FAIL: skills/aep: SOURCES.md: content mismatch ...` and exit 1; restored, it printed ok.

### GREEN output

`bash scripts/eval/vendor_test.sh` (working tree):

    == result: 23 passed, 0 failed ==      exit=0

Full suite, `bash scripts/eval/bootstrap.sh` (runs on a clone of committed HEAD a8b8924), exit 0:

    -- TASK-0007 vendor pinning (library tests + eval/vendor/broken-pin)
    PASS: vendorpin library (go vet + go test ./internal/vendorpin ./cmd/vendorpin)
    PASS: vendor-pin eval (scripts/eval/vendor_test.sh)
    ...
    == result: 59 passed, 0 failed ==

(57 before; +2 new checks; 0 failures.) `go test ./internal/...` also passes, including `internal/evalcorpus`
(index vs filesystem) after adding `eval/vendor/` content, and `go run ./cmd/skillindex verify` prints ok.

## 5. Decisions on the brief's open items

- SUB-0007.1: only ONE real vendored tree exists (`skills/aep`). The second tree is the fixture under
  `eval/vendor/broken-pin/tree`. Toolchain, OPA bundle and grammar trees arrive in later tasks; none were invented.
- SUB-0007.2: verifier is read-only; regeneration is the explicit `generate` command, refused when `CI` is set.
- SUB-0007.3: implemented as a `freshness` subcommand that writes a record-only JSON run record to a path inside
  the repo root (never overwrites; no network; timestamp supplied by the caller). There is no cron register in the repo,
  so "writes to the cron register" is NOT done; the record path restriction (inside `-root`) is a deliberate
  simplification to keep every path component checkable.
- CI wiring: a `vendor-integrity` job is TASK-0006 (SUB-0006.1). `.github/workflows/ci.yml` was not edited; the
  verifier runs via `bootstrap.sh`, which CI already runs.
- Dependabot: no config exists, so the DoD item is vacuously satisfied. `vendor_test.sh` fails if a config appears,
  to force a re-check (note: that will make the first PR adding Dependabot touch this eval).
- Domain terms: none added.

## 6. Commit list

    e18e9d4 test(vendorpin): RED eval and tests for vendor-pinning integrity (TASK-0007)
    a8b8924 feat(vendorpin): sha256 manifests, PROVENANCE check, verifier and freshness stub (TASK-0007)
    (plus this report update as a docs(sdd) commit)

## 7. Not verified / known gaps

- No independent review has happened; nothing here is self-reviewed as a substitute.
- Unregistered trees are undetected: the registry is the set of manifests, so a vendored tree that someone adds
  WITHOUT a manifest is not noticed. Discovering vendored trees (for example by looking for PROVENANCE.md files
  outside registered trees) is not implemented.
- The manifest registry directory itself is not integrity-protected beyond review: deleting a manifest AND its
  tree together passes (as does replacing both). A manifest proves "unchanged since reviewed", nothing more.
- Race conditions: the verifier checks Lstat then opens (with a SameFile check on files) but does not defend against
  a concurrent writer; fine for a single-writer CI checkout, not proven otherwise.
- Case-insensitive or Unicode-normalizing filesystems (macOS, Windows) are not specially handled: two paths differing
  only by case are distinct manifest lines. Only Linux was exercised; Windows was not run (symlink and FIFO tests
  skip or are build-tagged `unix`).
- `.gitattributes` `-text` was verified with `git check-attr`; a clone with `core.autocrlf=true` was not re-run
  for the vendor trees (the pre-existing bootstrap check only covers goldentest).
- `.gitignore` contains the line `vendor/   # only if vendoring ...`; trailing comments are not valid gitignore
  syntax so that pattern is a literal that matches nothing, which is why `.github/vendor/` and `eval/vendor/` are
  tracked (checked with `git check-ignore`). Someone "fixing" that line would silently ignore these directories.
- The PROVENANCE check is presence/non-empty/non-placeholder only. It does not verify that the Pinned value
  matches the real upstream, that the licence statement is true, or that the exclusions list is complete; and the
  `skills/aep` PROVENANCE.md licence line inherits the unresolved licence caveats in `NOTICES/README.md`.
- `skillindex build` rewrites `lib/`, `index/`, `MANIFEST.json`, `SOURCES.md` in place; after a rebuild the
  manifest must be regenerated by hand (that is intended: it is the reviewed step), but nothing automates or
  reminds beyond `verify -all` failing.
- Freshness lane: no scheduling, no upstream comparison, no cron register; records only.
- The `at` timestamp is trusted as given; it is not checked against anything.
- Tests run through `go test`, which honours `GOFLAGS=-mod=readonly` etc. only when set by bootstrap; standalone
  `vendor_test.sh` sets them itself.
