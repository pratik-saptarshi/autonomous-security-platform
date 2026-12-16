#!/usr/bin/env bash
# TASK-0005 eval: eval/fuzz/budget-run
# Test-only fuzz budget driver (ADR-0002). The budget, target inventory,
# campaign-evidence, deadline and crasher logic live in Go (cmd/fuzzbudget);
# this shim sets the repository's pinned offline Go environment, accepts only
# the documented -target selector, builds the runner and runs the campaign from
# one disposable clone (so a genuine failure cannot write testdata/fuzz into
# the invoking worktree), retains bounded reproducers, and asserts the
# crasher-promotion rejection exactly.
#
# Trusted execution assumptions: the repository source and the pinned Go
# 1.27.5 toolchain are trusted; fuzz-generated inputs are not. No network and
# no secrets are used (the clone is local, modules are read-only and offline).
# Fails closed: a missing inventory, wrong Go, unsupported argument, missing
# target or budget, unexpected status or missing diagnostic is a failure.
set -u

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; exit 1; }
cd "$ROOT" || { echo "FAIL: cannot enter repository root $ROOT"; exit 1; }

# The same pinned, offline, read-only module settings as bootstrap.sh: no
# network, no toolchain download, no module edits.
export GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local
# GOTOOLCHAIN=local uses the installed Go; this asserts it is the pinned one.
go version | grep -Eq '^go version go1\.27\.5 ' || { echo "FAIL: the pinned Go 1.27.5 is required, found: $(go version)"; exit 1; }

INVENTORY=eval/fuzz/budget-run/targets.tsv
if [ ! -f "$INVENTORY" ]; then
  echo "FAIL: no targets: inventory $INVENTORY is missing"
  exit 1
fi

# Only the documented -target selector is accepted: a repeated or overriding
# -root/-retain (Go's flag package keeps the last value) could point the
# campaign or its retention outside the isolated tree.
TARGET_ARGS=()
while [ $# -gt 0 ]; do
  case "$1" in
    -target)
      [ $# -ge 2 ] || { echo "FAIL: -target needs a value"; exit 2; }
      TARGET_ARGS+=(-target "$2")
      shift 2
      ;;
    -target=*)
      TARGET_ARGS+=("$1")
      shift
      ;;
    *)
      echo "FAIL: unsupported argument '$1' (only -target is documented)"
      exit 2
      ;;
  esac
done

TMP=$(mktemp -d) || { echo "FAIL: cannot create a private temporary directory"; exit 1; }
KEEP=0
cleanup() {
  if [ "$KEEP" -eq 0 ]; then
    rm -rf "$TMP"
  else
    echo "FAIL: campaign artifacts retained in $TMP"
  fi
}
trap cleanup EXIT

# One disposable clone of the committed source supplies the runner, the
# inventory and the campaign: one provenance, and no campaign write can reach
# the invoking worktree.
SRC="$TMP/src"
git clone -q --no-hardlinks "$ROOT" "$SRC" || { echo "FAIL: cannot clone the repository for the isolated campaign"; exit 1; }

BIN="$TMP/fuzzbudget"
( cd "$SRC" && go build -trimpath -o "$BIN" ./cmd/fuzzbudget ) || { echo "FAIL: cannot build the fuzz budget runner from the isolated source"; exit 1; }

# Bounded reproducers are kept outside the disposable tree when the host has a
# persistent temp root; CI uploads that path as an artifact.
if [ -n "${ASP_FUZZ_RETAIN:-}" ]; then
  RETAIN="$ASP_FUZZ_RETAIN"
elif [ -n "${RUNNER_TEMP:-}" ]; then
  RETAIN="$RUNNER_TEMP/asp-fuzz-crashers"
else
  RETAIN="$TMP/retained"
fi

"$BIN" run -root "$SRC" -retain "$RETAIN" ${TARGET_ARGS[@]+"${TARGET_ARGS[@]}"} > "$TMP/run.out" 2>&1
STATUS=$?
cat "$TMP/run.out"
if [ "$STATUS" -ne 0 ] && grep -q '^fuzzbudget: retained ' "$TMP/run.out"; then
  case "$RETAIN" in
    "$TMP"/*) KEEP=1 ;;
    *) echo "FAIL: reproducers retained in $RETAIN" ;;
  esac
fi

# Both locations are checked on both paths: the isolated campaign output and
# the source intended for the gate (read-only).
CRASHERS=0
"$BIN" check-crashers -root "$SRC" || CRASHERS=1
"$BIN" check-crashers -root "$ROOT" || CRASHERS=1
[ "$STATUS" -eq 0 ] || exit "$STATUS"
[ "$CRASHERS" -eq 0 ] || exit 1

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
