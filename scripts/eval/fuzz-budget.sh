#!/usr/bin/env bash
# TASK-0005 eval: eval/fuzz/budget-run
# Test-only fuzz budget driver (ADR-0002). The budget, target inventory,
# campaign-evidence, deadline and crasher logic live in Go (cmd/fuzzbudget);
# this shim sets the repository's pinned offline Go environment, builds the
# runner once, runs the campaign in a disposable clone (so a genuine failure
# cannot write testdata/fuzz into the invoking worktree) and asserts the
# crasher-promotion rejection exactly.
#
# Trusted execution assumptions: the repository source and the pinned Go
# 1.27.5 toolchain are trusted; fuzz-generated inputs are not. No network and
# no secrets are used (the clone is local, modules are read-only and offline).
# Fails closed: a missing inventory, runner, target, budget, unexpected status
# or missing diagnostic is a failure, never a pass.
set -u

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; exit 1; }
cd "$ROOT" || { echo "FAIL: cannot enter repository root $ROOT"; exit 1; }

# The same pinned, offline, read-only module settings as bootstrap.sh: no
# network, no toolchain download, no module edits.
export GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local

INVENTORY=eval/fuzz/budget-run/targets.tsv
if [ ! -f "$INVENTORY" ]; then
  echo "FAIL: no targets: inventory $INVENTORY is missing"
  exit 1
fi

TMP=$(mktemp -d) || { echo "FAIL: cannot create a private temporary directory"; exit 1; }
KEEP=0
cleanup() {
  if [ "$KEEP" -eq 0 ]; then
    rm -rf "$TMP"
  else
    echo "FAIL: campaign artifacts retained in $TMP (crashers under $TMP/retained)"
  fi
}
trap cleanup EXIT

BIN="$TMP/fuzzbudget"
go build -trimpath -o "$BIN" ./cmd/fuzzbudget || { echo "FAIL: cannot build the fuzz budget runner"; exit 1; }

# The campaign runs on a disposable clone of the committed source: Go writes a
# discovered crasher to the package's testdata/fuzz, which must never appear in
# the invoking worktree.
SRC="$TMP/src"
git clone -q --no-hardlinks "$ROOT" "$SRC" || { echo "FAIL: cannot clone the repository for the isolated campaign"; exit 1; }

"$BIN" run -root "$SRC" -retain "$TMP/retained" "$@" > "$TMP/run.out" 2>&1
STATUS=$?
cat "$TMP/run.out"
if [ "$STATUS" -ne 0 ]; then
  # Keep the disposable tree only when crashers were actually retained.
  if grep -q '^fuzzbudget: retained ' "$TMP/run.out"; then
    KEEP=1
  fi
  exit "$STATUS"
fi

# The source intended for the gate must be clean too (read-only check).
"$BIN" check-crashers -root "$ROOT" || { echo "FAIL: crasher-promotion check failed on the gate source"; exit 1; }

# SUB-0005.3 negative control: a crasher with no shared corpus manifest entry
# is refused with the missing-entry diagnostic and exit 1 -- not any nonzero
# (a usage or build error is not a rejection).
PROBE="$TMP/probe"
mkdir -p "$PROBE/testdata/fuzz/FuzzProbe" || { echo "FAIL: cannot create the crasher probe"; exit 1; }
printf 'go test fuzz v1\n[]byte("probe")\n' > "$PROBE/testdata/fuzz/FuzzProbe/deadbeef" || { echo "FAIL: cannot write the crasher probe"; exit 1; }
printf '{"schema_version":1,"fixtures":[]}\n' > "$PROBE/testdata/manifest.json" || { echo "FAIL: cannot write the probe manifest"; exit 1; }
"$BIN" check-crashers -root "$PROBE" > "$TMP/probe.out" 2>&1
PROBE_STATUS=$?
if [ "$PROBE_STATUS" -eq 0 ]; then
  echo "FAIL: crasher-promotion check accepted a crasher with no manifest entry"
  exit 1
fi
if [ "$PROBE_STATUS" -ne 1 ]; then
  echo "FAIL: crasher-promotion probe exited $PROBE_STATUS, want 1 (a usage or build error is not a rejection)"
  sed 's/^/    | /' "$TMP/probe.out"
  exit 1
fi
if ! grep -q 'no manifest entry' "$TMP/probe.out"; then
  echo "FAIL: crasher-promotion probe lacks the missing-entry diagnostic"
  sed 's/^/    | /' "$TMP/probe.out"
  exit 1
fi
echo "PASS: crasher-promotion check refused an unpromoted crasher"
