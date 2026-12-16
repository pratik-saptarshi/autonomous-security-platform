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

exec go run ./cmd/fuzzbudget run -root "$ROOT" -inventory "$INVENTORY" "$@"
