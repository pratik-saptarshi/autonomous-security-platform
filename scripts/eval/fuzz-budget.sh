#!/usr/bin/env bash
# TASK-0005 eval: eval/fuzz/budget-run
# Test-only fuzz budget driver (ADR-0002). The budget, target inventory and
# result classification live in Go (cmd/fuzzbudget); this shim only locates the
# repository, refuses a missing inventory and hands over.
# Fails closed: a missing inventory, runner, target or budget is a failure.
set -u

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; exit 1; }
cd "$ROOT" || { echo "FAIL: cannot enter repository root $ROOT"; exit 1; }

INVENTORY=eval/fuzz/budget-run/targets.tsv
if [ ! -f "$INVENTORY" ]; then
  echo "FAIL: no targets: inventory $INVENTORY is missing"
  exit 1
fi

go run ./cmd/fuzzbudget run -root "$ROOT" -inventory "$INVENTORY" "$@"
STATUS=$?
if [ "$STATUS" -ne 0 ]; then
  exit "$STATUS"
fi

# SUB-0005.3 negative control: a crasher with no shared corpus manifest entry
# must be refused. The probe lives in a temporary tree, never the working one.
PROBE=$(mktemp -d) || { echo "FAIL: cannot create a probe directory"; exit 1; }
trap 'rm -rf "$PROBE"' EXIT
mkdir -p "$PROBE/testdata/fuzz/FuzzProbe" || { echo "FAIL: cannot create the crasher probe"; exit 1; }
printf 'go test fuzz v1\n[]byte("probe")\n' > "$PROBE/testdata/fuzz/FuzzProbe/deadbeef" || { echo "FAIL: cannot write the crasher probe"; exit 1; }
printf '{"schema_version":1,"fixtures":[]}\n' > "$PROBE/testdata/manifest.json" || { echo "FAIL: cannot write the probe manifest"; exit 1; }
if go run ./cmd/fuzzbudget check-crashers -root "$PROBE" >/dev/null 2>&1; then
  echo "FAIL: crasher-promotion check accepted a crasher with no manifest entry"
  exit 1
fi
echo "PASS: crasher-promotion check refused an unpromoted crasher"
