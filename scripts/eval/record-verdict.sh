#!/usr/bin/env bash
# TASK-0005 / TASK-0001 eval support: run the bootstrap eval and record its
# exact verdict. Test-only CI helper under scripts/eval/ (ADR-0002).
# The bootstrap-eval job uploads bounded reproducers after this step and then
# applies the verdict (apply-verdict.sh), so a failed eval exports its inputs
# and still keeps the job red. Fails closed: an unwritable verdict file is an
# error (the job goes red either way).
set -u

if [ "$#" -ne 1 ]; then
  echo "usage: record-verdict.sh FILE" >&2
  exit 2
fi

OUT=$1
status=0
scripts/eval/bootstrap.sh || status=$?
printf '%s\n' "$status" > "$OUT" || { echo "FAIL: cannot write the bootstrap verdict to $OUT" >&2; exit 1; }
