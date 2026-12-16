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

# Validate the writer's exact record format byte-preservingly: one to three
# ASCII digits followed by exactly one newline. A shell variable drops NUL
# bytes, so the bytes are inspected with od before any lossy conversion.
RAW=$(od -An -tx1 -v "$FILE" | tr -d ' \n') || { echo "FAIL: cannot read $FILE" >&2; exit 1; }
case "$RAW" in
  3[0-9]0a | 3[0-9]3[0-9]0a | 3[0-9]3[0-9]3[0-9]0a) ;;
  *)
    echo "FAIL: invalid bootstrap verdict record (bytes: $RAW)" >&2
    exit 1
    ;;
esac
VERDICT=0
DIGITS=${RAW%0a}
while [ -n "$DIGITS" ]; do
  PAIR=${DIGITS%"${DIGITS#??}"}
  VERDICT=$((VERDICT * 10 + 16#$PAIR - 48))
  DIGITS=${DIGITS#??}
done
if [ "$VERDICT" -gt 255 ]; then
  echo "FAIL: bootstrap verdict $VERDICT is out of range (0-255)" >&2
  exit 1
fi
if [ "$VERDICT" -ne 0 ]; then
  echo "FAIL: bootstrap eval exited $VERDICT" >&2
fi
exit "$VERDICT"
