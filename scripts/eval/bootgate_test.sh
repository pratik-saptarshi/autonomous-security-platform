#!/usr/bin/env bash
# TASK-0006 eval: eval/ci/bootgate-fixtures
# Test driver (ADR-0002): build the Go gate, run each fixture, assert the exit code and the
# specific token/reason. The same assertions are then run against deliberately
# broken gates (mutants); named assertions must FAIL there, or this eval is vacuous.
# All gate logic lives in Go (control-plane/cmd/bootgate).
set -u

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; exit 1; }
cd "$ROOT" || exit 1
export GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local

FIX=$ROOT/eval/ci/bootgate-fixtures
SHIM=$ROOT/scripts/ci/bootgate.sh
TMP=$(mktemp -d) || exit 1
# macOS mktemp returns a path under /var, which is a symlink to /private/var; the
# gate refuses a symlink anywhere on a path, so resolve the physical path first.
TMP=$(cd "$TMP" && pwd -P) || exit 1
trap 'rm -rf "$TMP"' EXIT
PASSES=0
FAILS=0
MODE=real
# Assertions that failed against a mutant, as "|name|name|". A plain string, not
# an associative array: macOS ships bash 3.2, which has no 'declare -A'.
FAILED='|'
N=0
# The long-value assertion: a 5000-byte value, and the pattern that must match
# a line carrying it (and must not match a 299-byte line). BSD grep caps a
# repeat count at 255, so the pattern must not use a single larger repeat; the
# self-check below proves it still matches a long line instead of erroring out
# (a grep error would make "forbidden line present" silently false).
LONG=$(head -c 5000 /dev/zero | tr '\0' A)
LONG_MUSTNOT='^(PASS|OK)|^.{255}.{45}'

echo "== TASK-0006 boot/scan gate eval (eval/ci/bootgate-fixtures) =="

# record NAME OK(0|1) DETAIL
record() {
  if [ "$MODE" = real ]; then
    if [ "$2" = 1 ]; then PASSES=$((PASSES + 1)); echo "PASS: $1"; else FAILS=$((FAILS + 1)); echo "FAIL: $1 ($3)"; fi
  elif [ "$2" != 1 ]; then
    FAILED="$FAILED$1|"
  fi
}

# failed_has NAME: true when NAME failed against the current mutant.
failed_has() { case "$FAILED" in *"|$1|"*) return 0 ;; esac; return 1; }

# t NAME WANT_RC MUST_MATCH MUST_NOT_MATCH -- CMD...   (stdout checked by ERE; empty pattern = skip)
t() {
  local name=$1 want=$2 must=$3 mustnot=$4 out rc why=""
  shift 5
  out=$("$@" 2>"$TMP/stderr"); rc=$?
  [ "$rc" -eq "$want" ] || why="exit $rc, want $want"
  if [ -n "$must" ] && ! printf '%s\n' "$out" | grep -Eq -- "$must"; then why="$why; no line matching /$must/"; fi
  if [ -n "$mustnot" ] && printf '%s\n' "$out" | grep -Eq -- "$mustnot"; then why="$why; forbidden line /$mustnot/ present"; fi
  if [ -n "$why" ]; then record "$name" 0 "$why: $(printf '%s' "$out" | tr '\n' '|' | cut -c1-300)"; else record "$name" 1 ""; fi
}

# shim_path NAME SHIMFILE: a decoy bootgate on PATH that PASSES the shim's self-check. The only
# acceptable outcome is exit 2 (binary not found): the shim must never search PATH.
shim_path() {
  N=$((N + 1))
  local d="$TMP/pathroot.$N"
  mkdir -p "$d/scripts/ci" "$d/decoy"
  cp "$2" "$d/scripts/ci/bootgate.sh"
  printf '#!/bin/sh\nif [ "$1" = boot ] && [ $# -eq 1 ]; then echo "FAIL: boot gate: no checks"; exit 1; fi\necho "PASS: decoy"\nexit 0\n' > "$d/decoy/bootgate"
  chmod +x "$d/decoy/bootgate"
  t "$1" 2 '' '^(PASS|OK)' -- env -u ASP_BOOTGATE PATH="$d/decoy:$PATH" bash "$d/scripts/ci/bootgate.sh" boot "blob:policy=$TMP/no-such-dir/policy.blob"
}

fresh_out() { N=$((N + 1)); o="$TMP/scan-out.$N.json"; }  # sets the caller's $o (no subshell, so N advances)

# suite BIN: the gate assertions, independent of which binary is behind BIN.
suite() {
  local B=$1 o
  local PRES=$FIX/policy-present/policy.blob MISSING=$TMP/no-such-dir/policy.blob

  t boot-missing-blob-fails 1 '^FAIL: policy: ' '^(PASS|OK)' -- "$B" boot "blob:policy=$MISSING"
  t boot-present-blob-passes 0 '^PASS: policy$' '^FAIL' -- "$B" boot "blob:policy=$PRES"
  t boot-first-failure-stops 1 '^FAIL: first: ' 'second' -- "$B" boot "blob:first=$MISSING" "blob:second=$PRES"
  t boot-skip-no-pass-token 1 '^SKIP: lint' '^(PASS: lint|OK:)' -- "$B" boot skip:lint
  t boot-skip-blocks-aggregate 1 '^FAIL: boot gate: .*skipped' '^OK:' -- "$B" boot "blob:policy=$PRES" skip:lint
  t boot-empty-run-fails 1 '^FAIL: boot gate: no checks' '^(PASS|OK)' -- "$B" boot
  : > "$TMP/empty.blob"
  t boot-empty-blob-fails 1 '^FAIL: policy: .*empty' '^(PASS|OK)' -- "$B" boot "blob:policy=$TMP/empty.blob"

  fresh_out
  t scan-valid-output-passes 0 '^PASS: sec' '^FAIL' -- "$B" scan -name sec -out "$o" -- cp "$FIX/scan/valid.json" "$o"
  fresh_out
  t scan-error-blocks 1 '^FAIL: sec: scanner exited with status 1' '^(PASS|OK)' -- "$B" scan -name sec -out "$o" -- false
  fresh_out
  t scan-valid-output-cannot-rescue-failing-scanner 1 '^FAIL: sec: scanner exited with status 3' '^(PASS|OK)' -- \
    "$B" scan -name sec -out "$o" -- sh -c 'cp "$1" "$2"; exit 3' sh "$FIX/scan/valid.json" "$o"
  fresh_out
  t scan-crash-blocks 1 '^FAIL: sec: scanner terminated by signal' '^(PASS|OK)' -- "$B" scan -name sec -out "$o" -- sh -c 'kill -s KILL $$'
  fresh_out
  t scan-garbage-output-blocks 1 '^FAIL: sec: .*unparsable' '^(PASS|OK)' -- "$B" scan -name sec -out "$o" -- cp "$FIX/scan/garbage.txt" "$o"
  fresh_out
  t scan-empty-output-blocks 1 '^FAIL: sec: .*empty' '^(PASS|OK)' -- "$B" scan -name sec -out "$o" -- cp "$FIX/scan/empty.json" "$o"
  fresh_out
  t scan-null-output-blocks 1 '^FAIL: sec: .*not a JSON object or array' '^(PASS|OK)' -- "$B" scan -name sec -out "$o" -- cp "$FIX/scan/null.json" "$o"
  fresh_out
  t scan-missing-output-blocks 1 '^FAIL: sec: .*no output' '^(PASS|OK)' -- "$B" scan -name sec -out "$o" -- true
  fresh_out
  t scan-missing-scanner-blocks 1 '^FAIL: sec: scanner did not start' '^(PASS|OK)' -- "$B" scan -name sec -out "$o" -- "$TMP/no-such-scanner"

  t aggregate-skip-blocks 1 '^FAIL: policy-delta: skipped' '^OK:' -- "$B" aggregate go-checks policy-delta -- go-checks=PASS policy-delta=SKIP
  t aggregate-missing-result-blocks 1 '^FAIL: policy-delta: no result' '^OK:' -- "$B" aggregate go-checks policy-delta -- go-checks=PASS
  t aggregate-all-pass 0 '^OK: aggregate' '^FAIL' -- "$B" aggregate go-checks docs-lint -- go-checks=PASS docs-lint=PASS

  t boot-name-injection-blocked 1 '^FAIL: ' '^(PASS|OK)' -- "$B" boot $'blob:x\nPASS: forged=/dev/null'
  t needs-all-success-passes 0 '^OK: needs' '^FAIL' -- env NEEDS='{"a":{"result":"success"},"r":{"result":"success"}}' "$B" needs -required a -reported r
  t needs-reported-prints-skip-not-pass 0 '^SKIP: r: reported only' '^PASS: r' -- env NEEDS='{"a":{"result":"success"},"r":{"result":"success"}}' "$B" needs -required a -reported r
  t needs-skipped-blocks 1 '^FAIL: a: skipped' '^OK:' -- env NEEDS='{"a":{"result":"skipped"},"r":{"result":"success"}}' "$B" needs -required a -reported r
  t needs-failure-blocks 1 '^FAIL: a: job result is "failure"' '^OK:' -- env NEEDS='{"a":{"result":"failure"},"r":{"result":"success"}}' "$B" needs -required a -reported r
  t needs-missing-result-blocks 1 '^FAIL: a: no result' '^OK:' -- env NEEDS='{"r":{"result":"success"}}' "$B" needs -required a -reported r

  t aggregate-empty-value-blocks 1 '^FAIL: security: unrecognised result ""' '^(PASS|OK)' -- "$B" aggregate security -- security=
  t aggregate-whitespace-value-blocks 1 '^FAIL: security: unrecognised result " "' '^(PASS|OK)' -- "$B" aggregate security -- "security= "
  t aggregate-missing-equals-blocks 1 '^FAIL: security: malformed result' '^(PASS|OK)' -- "$B" aggregate security -- security
  t aggregate-duplicate-empty-blocks 1 '^FAIL: security: unrecognised result ""' '^(PASS|OK)' -- "$B" aggregate security -- security=PASS security=
  t aggregate-lowercase-blocks 1 '^FAIL: security: unrecognised result "pass"' '^(PASS|OK)' -- "$B" aggregate security -- security=pass
  t aggregate-long-value-blocks 1 '^FAIL: security: unrecognised result' "$LONG_MUSTNOT" -- "$B" aggregate security -- "security=$LONG"
  t aggregate-unrequired-empty-value-blocks 1 '^FAIL: extra: unrecognised result ""' '^OK' -- "$B" aggregate a -- a=PASS extra=
  t needs-uppercase-result-key-blocks 1 '^FAIL: a: .*no "result" field' '^(PASS|OK)' -- env NEEDS='{"a":{"RESULT":"success"}}' "$B" needs -required a
  t notrun-empty-target-fails 1 '^FAIL: policy-delta: .*target path' '^(PASS|OK|SKIP)' -- "$B" notrun policy-delta ""
  t boot-empty-blob-path-fails 1 '^FAIL: policy: .*empty path' '^(PASS|OK)' -- "$B" boot "blob:policy="
  t needs-trailing-brace-blocks 1 '^FAIL: needs: .*trailing data' '^(PASS|OK)' -- env NEEDS='{"a":{"result":"success"}}}' "$B" needs -required a
  t needs-trailing-bracket-blocks 1 '^FAIL: needs: .*trailing data' '^(PASS|OK)' -- env NEEDS='{"a":{"result":"success"}} ]' "$B" needs -required a
  t needs-trailing-newline-passes 0 '^OK: needs' '^FAIL' -- env NEEDS='{"a":{"result":"success"}}
' "$B" needs -required a
  t needs-duplicate-result-key-blocks 1 '^FAIL: needs: .*duplicate key' '^(PASS|OK)' -- env NEEDS='{"a":{"result":"failure","result":"success"}}' "$B" needs -required a
  t needs-duplicate-required-name-blocks 1 '^FAIL: a: .*duplicate' '^(PASS|OK)' -- env NEEDS='{"a":{"result":"success"}}' "$B" needs -required a,a
  printf '  \n\t\n' > "$TMP/ws.blob"
  t boot-whitespace-only-blob-fails 1 '^FAIL: policy: .*(empty|whitespace)' '^(PASS|OK)' -- "$B" boot "blob:policy=$TMP/ws.blob"
  t scan-dashdash-no-command-fails 2 '' '^(PASS|OK)' -- "$B" scan -name sec -out "$TMP/nocmd.json" --

  t notrun-absent-reports-skip-only 0 '^SKIP: policy-delta: ' '(PASS|OK)' -- "$B" notrun policy-delta "$TMP/no-such-policy-dir"
  mkdir -p "$TMP/policy-dir-present"
  t notrun-present-fails 1 '^FAIL: policy-delta: .*exists' '^(PASS|OK|SKIP)' -- "$B" notrun policy-delta "$TMP/policy-dir-present"
}

echo "-- build the gate"
REAL=$TMP/bootgate
if ! go build -trimpath -o "$REAL" ./control-plane/cmd/bootgate >"$TMP/build.log" 2>&1; then
  echo "FAIL: bootgate builds (control-plane/cmd/bootgate does not exist yet or does not compile)"
  sed 's/^/    | /' "$TMP/build.log" | tail -n 8
  echo "== result: 0 passed, 1 failed =="
  exit 1
fi
PASSES=1; echo "PASS: bootgate builds"

echo "-- gate assertions against the real gate"
suite "$REAL"

echo "-- the long-value assertion is not vacuous"
SHORT299=$(head -c 299 /dev/zero | tr '\0' B)
if printf '%s\n' "$LONG" | grep -Eq -- "$LONG_MUSTNOT" \
   && ! printf '%s\n' "$SHORT299" | grep -Eq -- "$LONG_MUSTNOT"; then
  record long-value-pattern-matches-a-long-line 1 ""
else
  record long-value-pattern-matches-a-long-line 0 "pattern $LONG_MUSTNOT must match 5000 chars and not 299 (grep repeat limit?)"
fi

echo "-- shim (scripts/ci/bootgate.sh): locate / self-check / exec, never a fallback"
if [ ! -f "$SHIM" ]; then
  record shim-exists 0 "scripts/ci/bootgate.sh is missing"
else
  record shim-exists 1 ""
  t shim-forwards-failure 1 '^FAIL: policy: ' '^(PASS|OK)' -- env ASP_BOOTGATE="$REAL" bash "$SHIM" boot "blob:policy=$TMP/no-such-dir/policy.blob"
  t shim-forwards-success 0 '^PASS: policy$' '' -- env ASP_BOOTGATE="$REAL" bash "$SHIM" boot "blob:policy=$FIX/policy-present/policy.blob"
  t shim-missing-binary-fails-closed 2 '' '^(PASS|OK)' -- env ASP_BOOTGATE="$TMP/nonexistent" bash "$SHIM" boot "blob:policy=$FIX/policy-present/policy.blob"
  # no fallback: a decoy "bootgate" earlier on PATH, and a tree whose default bin/bootgate is absent
  mkdir -p "$TMP/decoy" "$TMP/shimroot/scripts/ci"
  printf '#!/bin/sh\necho "PASS: decoy"\nexit 0\n' > "$TMP/decoy/bootgate"; chmod +x "$TMP/decoy/bootgate"
  cp "$SHIM" "$TMP/shimroot/scripts/ci/bootgate.sh"
  t shim-no-fallback-to-path 2 '' '^(PASS|OK)' -- env -u ASP_BOOTGATE PATH="$TMP/decoy:$PATH" bash "$TMP/shimroot/scripts/ci/bootgate.sh" boot "blob:policy=$FIX/policy-present/policy.blob"
  printf '#!/bin/sh\necho "PASS: stub"\nexit 0\n' > "$TMP/accept-all"; chmod +x "$TMP/accept-all"
  t shim-rejects-accept-everything-binary 2 '' '^(PASS|OK)' -- env ASP_BOOTGATE="$TMP/accept-all" bash "$SHIM" boot "blob:policy=$TMP/no-such-dir/policy.blob"
  shim_path shim-never-searches-path "$SHIM"
  printf 'not executable' > "$TMP/notexec"
  t shim-rejects-non-executable 2 '' '^(PASS|OK)' -- env ASP_BOOTGATE="$TMP/notexec" bash "$SHIM" boot skip:x
fi

echo "-- mutation proof: broken gates must be caught by named assertions"
mutant() { # NAME BIN ASSERTION...
  local name=$1 bin=$2 a missing=""
  shift 2
  MODE=mutant; FAILED='|'
  suite "$bin"
  MODE=real
  for a in "$@"; do failed_has "$a" || missing="$missing $a"; done
  if [ -z "$missing" ]; then record "mutant '$name' is caught by: $*" 1 ""; else record "mutant '$name' escaped these assertions:$missing" 0 "assertion(s) still passed against a broken gate"; fi
}
printf '#!/bin/sh\necho "PASS: $*"\nexit 0\n' > "$TMP/m-accept-all"; chmod +x "$TMP/m-accept-all"
mutant accept-everything "$TMP/m-accept-all" boot-missing-blob-fails boot-skip-no-pass-token scan-error-blocks aggregate-skip-blocks boot-empty-run-fails
printf '#!/bin/sh\n%s "$@" | sed "s/^SKIP:/PASS:/"\n' "$REAL" > "$TMP/m-skip-as-pass"; chmod +x "$TMP/m-skip-as-pass"
mutant skip-printed-as-pass "$TMP/m-skip-as-pass" boot-skip-no-pass-token notrun-absent-reports-skip-only
printf '#!/bin/sh\n%s "$@"\nrc=$?\n[ "$1" = scan ] && exit 0\nexit $rc\n' "$REAL" > "$TMP/m-warn-continue"; chmod +x "$TMP/m-warn-continue"
mutant scanner-warn-and-continue "$TMP/m-warn-continue" scan-error-blocks scan-crash-blocks scan-garbage-output-blocks scan-missing-output-blocks scan-missing-scanner-blocks
printf '#!/bin/sh\n%s "$@"\nrc=$?\n[ "$1" = aggregate ] && exit 0\nexit $rc\n' "$REAL" > "$TMP/m-agg-ok"; chmod +x "$TMP/m-agg-ok"
mutant aggregate-accepts-skip "$TMP/m-agg-ok" aggregate-skip-blocks aggregate-missing-result-blocks
printf '#!/bin/sh\n%s "$@"\nrc=$?\n{ [ "$1" = aggregate ] || [ "$1" = needs ]; } && exit 0\nexit $rc\n' "$REAL" > "$TMP/m-needs-ok"; chmod +x "$TMP/m-needs-ok"
cat > "$TMP/m-empty-as-pass" <<MEOF
#!/usr/bin/env bash
a=(); for x in "\$@"; do [[ \$x == *= ]] && x+=PASS; a+=("\$x"); done
exec $REAL "\${a[@]}"
MEOF
chmod +x "$TMP/m-empty-as-pass"
mutant empty-result-value-treated-as-pass "$TMP/m-empty-as-pass" aggregate-empty-value-blocks aggregate-duplicate-empty-blocks aggregate-unrequired-empty-value-blocks
mutant needs-accepts-skip-and-failure "$TMP/m-needs-ok" needs-skipped-blocks needs-failure-blocks needs-missing-result-blocks
sed 's|^gate=.*|gate=${ASP_BOOTGATE:-$(command -v bootgate \|\| echo "$here/../../bin/bootgate")}|' "$SHIM" > "$TMP/m-shim-path.sh"
if grep -q 'command -v bootgate' "$TMP/m-shim-path.sh"; then
  MODE=mutant; FAILED='|'
  shim_path shim-never-searches-path "$TMP/m-shim-path.sh"
  MODE=real
  if failed_has shim-never-searches-path; then record "mutant 'shim falls back to PATH' is caught by: shim-never-searches-path" 1 ""; else record "mutant 'shim falls back to PATH' escaped shim-never-searches-path" 0 "decoy on PATH was accepted"; fi
else
  record "mutant 'shim falls back to PATH' could not be built (sed anchor)" 0 "shim layout changed"
fi

echo "== result: $PASSES passed, $FAILS failed =="
# Any failed assertion (and a run that asserted nothing) must exit non-zero:
# a bare '[ ... ] && [ ... ]' tail can be masked, and bash 3.2 once exited 0.
if [ "$FAILS" -ne 0 ] || [ "$PASSES" -eq 0 ]; then exit 1; fi
exit 0
