#!/usr/bin/env bash
# TASK-0007 eval: eval/vendor/broken-pin
# Thin shell harness: locate the verifier, copy the clean fixture, apply ONE
# deliberate defect at a time, assert the exit code and the specific reason.
# All integrity logic lives in Go (internal/vendorpin, cmd/vendorpin).
set -u

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; exit 1; }
cd "$ROOT" || exit 1
export GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local

FIX=eval/vendor/broken-pin
TMP=$(mktemp -d) || exit 1
trap 'rm -rf "$TMP"' EXIT
PASSES=0
FAILS=0
pass() { PASSES=$((PASSES + 1)); echo "PASS: $1"; }
fail() { FAILS=$((FAILS + 1)); echo "FAIL: $1"; }

echo "== TASK-0007 vendor-pin eval (eval/vendor/broken-pin) =="
BIN="$TMP/vendorpin"
if ! go build -trimpath -o "$BIN" ./cmd/vendorpin >"$TMP/build.log" 2>&1; then
  fail "vendor verifier builds (cmd/vendorpin)"
  sed 's/^/    | /' "$TMP/build.log" | tail -n 8
  echo "== result: $PASSES passed, $FAILS failed =="
  exit 1
fi
pass "vendor verifier builds"

# fresh WORK dir holding a clean copy of the fixture: WORK/tree, WORK/tree.sha256
fresh() {
  WORK=$(mktemp -d "$TMP/w.XXXXXX")
  cp -R "$ROOT/$FIX/tree" "$WORK/tree"
  cp "$ROOT/$FIX/tree.sha256" "$WORK/tree.sha256"
}
verify() { "$BIN" verify -root "$WORK" -tree "${1:-tree}" -manifest "${2:-tree.sha256}"; }

# expect_ok NAME
expect_ok() {
  local out
  if out=$(verify 2>&1); then pass "$1"; else fail "$1"; printf '%s\n' "$out" | sed 's/^/    | /'; fi
}
# expect_fail NAME REASON [TREE MANIFEST]: exit 1 and stderr names REASON
expect_fail() {
  local name=$1 reason=$2 out rc
  out=$(verify "${3:-tree}" "${4:-tree.sha256}" 2>&1); rc=$?
  if [ "$rc" -ne 1 ]; then fail "$name (exit $rc, want 1)"; printf '%s\n' "$out" | sed 's/^/    | /'
  elif ! printf '%s\n' "$out" | grep -q "^FAIL:.*$reason"; then fail "$name (failed, but not for '$reason')"; printf '%s\n' "$out" | sed 's/^/    | /'
  else pass "$name"; fi
}

echo "-- clean tree"
fresh; expect_ok "clean fixture tree verifies"

echo "-- one deliberate defect at a time"
fresh; printf 'X' | dd of="$WORK/tree/sub/b.txt" bs=1 seek=0 count=1 conv=notrunc 2>/dev/null
expect_fail "one-byte edit inside the pinned tree is caught" "sub/b.txt: content mismatch"
fresh; printf 'x' > "$WORK/tree/extra.txt"
expect_fail "added file is caught" "extra.txt: added: not in manifest"
fresh; rm "$WORK/tree/a.txt"
expect_fail "removed file is caught" "a.txt: missing: in manifest but absent from tree"
fresh; mv "$WORK/tree/a.txt" "$WORK/tree/renamed.txt"
expect_fail "renamed file is caught (added side)" "renamed.txt: added"
expect_fail "renamed file is caught (missing side)" "a.txt: missing"
fresh; cp "$WORK/tree/a.txt" "$WORK/outside.txt"; rm "$WORK/tree/a.txt"; ln -s ../outside.txt "$WORK/tree/a.txt"
expect_fail "symlink with identical bytes is caught" "a.txt: symlink not allowed"
fresh; mv "$WORK/tree" "$WORK/real"; ln -s real "$WORK/tree"
expect_fail "symlinked tree root is caught" "symlink"
fresh; mkdir -p "$WORK/vend"; mv "$WORK/tree" "$WORK/vend/real"; ln -s vend "$WORK/p"
expect_fail "symlinked parent component is caught" "p: path component is a symlink" "p/real" "tree.sha256"
fresh; rm "$WORK/tree.sha256"
expect_fail "missing manifest fails as a manifest error, not a mismatch" "cannot read manifest"
fresh; printf 'junk\n' >> "$WORK/tree.sha256"
expect_fail "manifest with trailing junk is rejected" "malformed"
fresh; rm "$WORK/tree/PROVENANCE.md"; (cd "$WORK/tree" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | xargs sha256sum | sed 's/ \*/  /') > "$WORK/tree.sha256"
expect_fail "tree without PROVENANCE.md fails even with a consistent manifest" "PROVENANCE.md"

echo "-- read-only verifier"
fresh
BEFORE=$(cd "$WORK" && find . -type f -exec sha256sum {} + | sort)
printf 'X' | dd of="$WORK/tree/sub/b.txt" bs=1 seek=0 count=1 conv=notrunc 2>/dev/null
SNAP=$(cd "$WORK" && find . -type f -exec sha256sum {} + | sort)
verify >/dev/null 2>&1
AFTER=$(cd "$WORK" && find . -type f -exec sha256sum {} + | sort)
if [ "$SNAP" = "$AFTER" ] && [ "$BEFORE" != "$AFTER" ]; then pass "verify leaves a failing tree and manifest untouched"; else fail "verify modified files"; fi

echo "-- generate is deliberate, never from CI"
fresh; rm "$WORK/tree.sha256"
if CI=true "$BIN" generate -root "$WORK" -tree tree -manifest tree.sha256 >/dev/null 2>&1 || [ -e "$WORK/tree.sha256" ]; then fail "generate must refuse under CI=true and write nothing"; else pass "generate refused under CI=true"; fi
if GITHUB_ACTIONS=true env -u CI "$BIN" generate -root "$WORK" -tree tree -manifest tree.sha256 >/dev/null 2>&1 || [ -e "$WORK/tree.sha256" ]; then fail "generate must refuse under GITHUB_ACTIONS=true and write nothing"; else pass "generate refused under GITHUB_ACTIONS=true"; fi
if CI='' "$BIN" generate -root "$WORK" -tree tree -manifest tree.sha256 >/dev/null 2>&1 || [ -e "$WORK/tree.sha256" ]; then fail "generate must refuse when CI is set but empty and write nothing"; else pass "generate refused under CI= (set but empty)"; fi
if env -u CI -u GITHUB_ACTIONS "$BIN" generate -root "$WORK" -tree tree -manifest tree.sha256 >/dev/null 2>&1 && cmp -s "$WORK/tree.sha256" "$ROOT/$FIX/tree.sha256"; then pass "generate reproduces the committed fixture manifest byte-for-byte"; else fail "generate output differs from sha256sum-built fixture manifest"; fi

echo "-- real vendored tree(s)"
if out=$("$BIN" verify -root "$ROOT" -all 2>&1); then pass "all registered manifests under .github/vendor verify (skills/aep)"; else fail "vendorpin verify -all"; printf '%s\n' "$out" | sed 's/^/    | /'; fi
if out=$(go run ./cmd/skillindex verify 2>&1); then pass "skillindex verify still passes with skills/aep/PROVENANCE.md present"; else fail "skillindex verify"; printf '%s\n' "$out" | sed 's/^/    | /'; fi
test -f skills/aep/PROVENANCE.md && pass "skills/aep/PROVENANCE.md exists" || fail "skills/aep/PROVENANCE.md missing"

echo "-- byte-exact checkout (no EOL translation) for pinned trees"
for p in skills/aep/SOURCES.md eval/vendor/broken-pin/tree/a.txt .github/vendor/skills__aep.sha256; do
  if [ "$(git check-attr text -- "$p")" = "$p: text: unset" ]; then pass ".gitattributes -text applies to $p"; else fail ".gitattributes does not unset text for $p"; fi
done

echo "-- .gitignore: /vendor/ is anchored (TASK-0007 Minor b)"
# --no-index: ask about the pattern only, whether or not the path is tracked.
if git check-ignore -q --no-index -- vendor/x.go; then pass "root vendor/ is ignored"; else fail "root vendor/x.go is not ignored (pattern matches nothing)"; fi
for p in .github/vendor/skills__aep.sha256 eval/vendor/broken-pin/tree.sha256 skills/aep/vendor/x; do
  if git check-ignore -q --no-index -- "$p"; then fail "$p is wrongly ignored"; else pass "$p is not ignored"; fi
done
if grep -n '^vendor/' .gitignore | grep -q '#'; then fail ".gitignore vendor line has a trailing comment (literal pattern)"; else pass ".gitignore vendor line has no trailing comment"; fi

echo "-- Dependabot scoping (vacuous while no config exists)"
if [ -e .github/dependabot.yml ] || [ -e .github/dependabot.yaml ]; then fail "a Dependabot config now exists: re-check that vendored trees are out of scope"; else pass "no Dependabot config (vendored trees out of scope by omission)"; fi

echo "== result: $PASSES passed, $FAILS failed =="
[ "$FAILS" -eq 0 ] && [ "$PASSES" -gt 0 ]
