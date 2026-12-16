#!/usr/bin/env bash
# TASK-0005 / TASK-0001 eval support: apply a recorded bootstrap verdict.
# Test-only CI helper under scripts/eval/ (ADR-0002). The bootstrap-eval job
# records the eval's exit status, uploads bounded reproducers, and calls this
# script last, so a failed eval both exports its inputs and keeps the job red.
# Fails closed: a missing, empty, non-numeric or out-of-range verdict is a
# failure, never a pass.
set -u

if [ "$#" -ne 1 ]; then
  echo "usage: apply-verdict.sh FILE" >&2
  exit 2
fi

FILE=$1
if [ ! -f "$FILE" ]; then
  echo "FAIL: bootstrap verdict file $FILE is missing" >&2
  exit 1
fi

VERDICT=$(cat "$FILE") || { echo "FAIL: cannot read $FILE" >&2; exit 1; }
case "$VERDICT" in
  '' | *[!0-9]*)
    echo "FAIL: invalid bootstrap verdict '$VERDICT' (want a non-negative integer)" >&2
    exit 1
    ;;
esac
if [ "$VERDICT" -gt 255 ]; then
  echo "FAIL: bootstrap verdict $VERDICT is out of range (0-255)" >&2
  exit 1
fi
if [ "$VERDICT" -ne 0 ]; then
  echo "FAIL: bootstrap eval exited $VERDICT" >&2
fi
exit "$VERDICT"
