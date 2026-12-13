#!/usr/bin/env bash
# Eval cases for scripts/eval/reproducible_build.sh (TASK-0001, SUB-0001.4).
#
# The artifact one runner uploads must say which runner produced it, for which
# commit and target, next to the kernel hash. compare must accept exactly one
# artifact each from ubuntu-latest and macos-latest - no duplicate, no missing
# runner - all at the expected commit and the fixed target, with equal hashes.
# Every defect below must fail closed, naming its reason.
set -u

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; exit 1; }
cd "$ROOT" || exit 1
SCRIPT=$ROOT/scripts/eval/reproducible_build.sh
TMP=$(mktemp -d) || exit 1
# macOS mktemp returns a path under /var, a symlink to /private/var; resolve it.
TMP=$(cd "$TMP" && pwd -P) || exit 1
trap 'rm -rf "$TMP"' EXIT

PASSES=0
FAILS=0
pass() { PASSES=$((PASSES + 1)); echo "PASS: $1"; }
fail() { FAILS=$((FAILS + 1)); echo "FAIL: $1"; }

SHA=0123456789abcdef0123456789abcdef01234567
HASH=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
OTHER=bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
TARGET=linux/amd64

echo "== reproducible build compare eval (SUB-0001.4) =="
if [ ! -f "$SCRIPT" ]; then
  echo "FAIL: $SCRIPT is missing"
  echo "== result: 0 passed, 1 failed =="
  exit 1
fi

# record DIR SUBDIR RUNNER COMMIT TARGET HASH: one runner artifact.
record() {
  mkdir -p "$1/$2" || return 1
  printf 'runner=%s\ncommit=%s\ntarget=%s\nsha256=%s\n' "$3" "$4" "$5" "$6" > "$1/$2/kernel.sha256"
}

# clean DIR: the accepted pair, one artifact per runner.
clean() {
  rm -rf "$1"
  record "$1" ubuntu ubuntu-latest "$SHA" "$TARGET" "$HASH" || return 1
  record "$1" macos macos-latest "$SHA" "$TARGET" "$HASH" || return 1
}

# expect_pass NAME DIR
expect_pass() {
  local name=$1 dir=$2 out
  if out=$(GITHUB_SHA=$SHA "$SCRIPT" compare "$dir" 2>&1); then
    pass "$name"
  else
    fail "$name (rejected)"
    printf '%s\n' "$out" | sed 's/^/    | /'
  fi
}

# expect_fail NAME DIR PATTERN: non-zero exit and output naming PATTERN.
expect_fail() {
  local name=$1 dir=$2 want=$3 out rc
  out=$(GITHUB_SHA=$SHA "$SCRIPT" compare "$dir" 2>&1); rc=$?
  if [ "$rc" -eq 0 ]; then
    fail "$name (accepted)"
    printf '%s\n' "$out" | sed 's/^/    | /'
  elif ! printf '%s\n' "$out" | grep -Eq -- "$want"; then
    fail "$name (failed, but not for /$want/)"
    printf '%s\n' "$out" | sed 's/^/    | /'
  else
    pass "$name"
  fi
}

echo "-- the accepted pair"
clean "$TMP/ok"; expect_pass "ubuntu + macos, same commit, target and hash" "$TMP/ok"

echo "-- defects fail closed"
clean "$TMP/dup"; record "$TMP/dup" macos ubuntu-latest "$SHA" "$TARGET" "$HASH"
expect_fail "duplicate runner" "$TMP/dup" 'FAIL: compare:.*duplicate runner'

clean "$TMP/missing"; rm -rf "$TMP/missing/macos"
expect_fail "missing runner" "$TMP/missing" 'FAIL: compare:.*macos-latest'

clean "$TMP/commit"; record "$TMP/commit" macos macos-latest deadbeef "$TARGET" "$HASH"
expect_fail "wrong commit" "$TMP/commit" 'FAIL: compare:.*commit'

clean "$TMP/hash"; record "$TMP/hash" macos macos-latest "$SHA" "$TARGET" "$OTHER"
expect_fail "different hash" "$TMP/hash" 'FAIL: compare:.*hashes differ'

clean "$TMP/target"; record "$TMP/target" macos macos-latest "$SHA" darwin/arm64 "$HASH"
expect_fail "wrong target" "$TMP/target" 'FAIL: compare:.*target'

clean "$TMP/runner"; record "$TMP/runner" macos windows-latest "$SHA" "$TARGET" "$HASH"
expect_fail "unexpected runner" "$TMP/runner" 'FAIL: compare:.*unexpected runner'

clean "$TMP/empty"; : > "$TMP/empty/macos/kernel.sha256"
expect_fail "empty file" "$TMP/empty" 'FAIL: compare:.*empty'

clean "$TMP/junk"; printf 'this is not a record\n' > "$TMP/junk/macos/kernel.sha256"
expect_fail "malformed file" "$TMP/junk" 'FAIL: compare:.*malformed'

clean "$TMP/nokey"
printf 'runner=macos-latest\ncommit=%s\ntarget=%s\n' "$SHA" "$TARGET" > "$TMP/nokey/macos/kernel.sha256"
expect_fail "record missing a key" "$TMP/nokey" 'FAIL: compare:.*missing sha256'

clean "$TMP/dupkey"
printf 'runner=macos-latest\ncommit=%s\ntarget=%s\nsha256=%s\nsha256=%s\n' "$SHA" "$TARGET" "$HASH" "$HASH" > "$TMP/dupkey/macos/kernel.sha256"
expect_fail "record with a duplicate key" "$TMP/dupkey" 'FAIL: compare:.*duplicate key'

clean "$TMP/badhash"; record "$TMP/badhash" macos macos-latest "$SHA" "$TARGET" nothex
expect_fail "malformed hash" "$TMP/badhash" 'FAIL: compare:.*sha256'

echo "== result: $PASSES passed, $FAILS failed =="
if [ "$FAILS" -ne 0 ] || [ "$PASSES" -eq 0 ]; then exit 1; fi
exit 0
