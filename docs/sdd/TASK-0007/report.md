# TASK-0007 implementer report (run 1)

Status: RED recorded (this section). GREEN, commit list and the not-verified list are appended in later commits.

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
