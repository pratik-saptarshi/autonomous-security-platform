#!/usr/bin/env bash
# TASK-0001 eval: eval/repo/bootstrap-clean-clone
# Shell harness only. Build/check logic lives in Go (control-plane/cmd/ciguard).
# Fails closed: any unmet assertion => non-zero exit.
set -u

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; exit 1; }

# The documented commands. README.md must contain these verbatim (asserted below).
GO_BUILD_CMD='go build ./kernel/... ./control-plane/... ./gateway/...'
GO_VET_CMD='go vet ./kernel/... ./control-plane/... ./gateway/...'
GO_TEST_CMD='go test ./kernel/... ./control-plane/... ./gateway/...'
CARGO_BUILD_CMD='(cd rust && cargo build --locked --offline)'
CARGO_TEST_CMD='(cd rust && cargo test --locked --offline)'

export GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local CARGO_NET_OFFLINE=true

TMP=$(mktemp -d) || exit 1
trap 'rm -rf "$TMP"' EXIT
FAILS=0
PASSES=0

pass() { PASSES=$((PASSES + 1)); echo "PASS: $1"; }
fail() { FAILS=$((FAILS + 1)); echo "FAIL: $1"; }
# check NAME CMD... : run CMD, pass on exit 0
check() {
  local name=$1; shift
  local out
  if out=$("$@" 2>&1); then pass "$name"; else fail "$name"; printf '%s\n' "$out" | sed 's/^/    | /' | tail -n 15; fi
}
# check_in DIR NAME CMDSTRING : run CMDSTRING via bash -c in DIR
check_in() {
  local dir=$1 name=$2 cmd=$3 out
  if out=$(cd "$dir" && bash -c "$cmd" 2>&1); then pass "$name"; else fail "$name"; printf '%s\n' "$out" | sed 's/^/    | /' | tail -n 15; fi
}

clone() { git clone -q --no-hardlinks "$ROOT" "$1"; }

echo "== TASK-0001 bootstrap-clean-clone eval =="
echo "repo HEAD: $(git -C "$ROOT" rev-parse --short HEAD) (committed files only)"

clone "$TMP/a" || { echo "FAIL: cannot clone repository"; exit 1; }
A="$TMP/a"

echo "-- structure"
for f in go.work kernel/go.mod control-plane/go.mod gateway/go.mod rust/Cargo.toml rust/Cargo.lock \
         rust/worker-runner/Cargo.toml rust/parsers/Cargo.toml .github/workflows/ci.yml docs/BRANCHING.md; do
  if [ -f "$A/$f" ]; then pass "exists: $f"; else fail "missing: $f (no workspace skeleton exists yet)"; fi
done

echo "-- Go workspace"
check_in "$A" "go build (documented)" "$GO_BUILD_CMD"
check_in "$A" "go vet" "$GO_VET_CMD"
check_in "$A" "go test" "$GO_TEST_CMD"

echo "-- Rust workspace (independent of Go)"
check_in "$A" "cargo build (documented)" "$CARGO_BUILD_CMD"
check_in "$A" "cargo test" "$CARGO_TEST_CMD"

echo "-- TASK-0002 fixture corpus integrity (root module)"
check_in "$A" "corpus manifest integrity (go test ./internal/evalcorpus)" "go vet ./internal/... && go test -count=1 ./internal/evalcorpus"
echo "-- TASK-0008 eval registry (index <-> filesystem <-> manifest)"
check_in "$A" "eval index consistency (go test ./internal/evalcorpus -run TestEvalIndex)" "go test -count=1 ./internal/evalcorpus -run TestEvalIndex"
echo "-- TASK-0005 fuzz infrastructure (A5-R1 M0 scope: native Go targets, budget runner)"
check_in "$A" "fuzz budget library and targets (go vet + go test)" 'go vet ./internal/fuzzbudget ./cmd/fuzzbudget ./internal/fuzztargets ./internal/fuzzselftest && go test -count=1 ./internal/fuzzbudget ./cmd/fuzzbudget ./internal/fuzztargets ./internal/fuzzselftest'
check_in "$A" "fuzz budget run (scripts/eval/fuzz-budget.sh)" 'bash scripts/eval/fuzz-budget.sh'
echo "-- TASK-0003 golden-file harness"
check_in "$A" "golden harness self-test (go test ./internal/goldentest -run TestSelf)" "go vet ./internal/goldentest && go test -count=1 ./internal/goldentest -run TestSelf"
check_in "$A" "golden harness self-test under CI=true (update mode refused)" "CI=true go test -count=1 ./internal/goldentest -run TestSelf"
check_in "$A" "byte-exact golden is checked out without EOL translation (.gitattributes -text)" 'test "$(git check-attr text -- internal/goldentest/testdata/bytes/payload.golden)" = "internal/goldentest/testdata/bytes/payload.golden: text: unset" && ! grep -q "$(printf "\r")" internal/goldentest/testdata/bytes/payload.golden'
check_in "$A" "self-test passes in a clone with core.autocrlf=true" "git clone -q -c core.autocrlf=true --no-hardlinks \"$A\" \"$TMP/crlf\" && cd \"$TMP/crlf\" && go test -count=1 ./internal/goldentest -run TestSelf"

check_in "$A" "root go.mod declares no require" 'test -f go.mod && ! grep -q "^[[:space:]]*require" go.mod'
check_in "$A" "skillindex build/verify tool (go vet + go test ./internal/skillindex)" 'go vet ./internal/skillindex ./cmd/skillindex && go test -count=1 ./internal/skillindex'

echo "-- TASK-0007 vendor pinning (library tests + eval/vendor/broken-pin)"
check_in "$A" "vendorpin library (go vet + go test ./internal/vendorpin ./cmd/vendorpin)" 'go vet ./internal/vendorpin ./cmd/vendorpin && go test -count=1 ./internal/vendorpin'
check_in "$A" "vendor-pin eval (scripts/eval/vendor_test.sh)" 'bash scripts/eval/vendor_test.sh'

echo "-- TASK-0006 CI gate wiring (boot/scan gates, ci.yml shape, docs-lint, vendor-integrity)"
check_in "$A" "boot/scan gate eval (scripts/eval/bootgate_test.sh)" 'bash scripts/eval/bootgate_test.sh'
check_in "$A" "ci.yml text shape (go vet + go test ./internal/ciworkflow)" 'go vet ./internal/ciworkflow && go test -count=1 ./internal/ciworkflow'
check_in "$A" "docs-lint library (go vet + go test ./internal/doclint ./cmd/doclint)" 'go vet ./internal/doclint ./cmd/doclint && go test -count=1 ./internal/doclint'
check_in "$A" "docs-lint on this repository (go run ./cmd/doclint)" 'go run ./cmd/doclint'
check_in "$A" "vendor-integrity on this repository (go run ./cmd/vendorpin verify -all)" 'go run ./cmd/vendorpin verify -all'

echo "-- zero third-party deps, no Python"
check_in "$A" "go.mod files declare no require" '
  for m in kernel control-plane gateway; do
    test -f $m/go.mod || exit 1
    if grep -q "^[[:space:]]*require" $m/go.mod; then echo "$m has require"; exit 1; fi
  done'
check_in "$A" "Cargo.lock lists only the 2 workspace crates" '
  test -f rust/Cargo.lock || exit 1
  test "$(grep -c "^\[\[package\]\]" rust/Cargo.lock)" = 2'
check_in "$A" "no Python files tracked" '
  if git ls-files | grep -E "\.py$|(^|/)(requirements[^/]*\.txt|pyproject\.toml|setup\.py|Pipfile)$"; then exit 1; fi'

echo "-- documented commands appear verbatim in README"
for c in "$GO_BUILD_CMD" "$CARGO_BUILD_CMD"; do
  if grep -qF -- "$c" "$A/README.md"; then pass "README has: $c"; else fail "README missing: $c"; fi
done

echo "-- commit-subject check (Conventional Commits)"
GUARD="$TMP/ciguard"
if (cd "$A" && go build -trimpath -o "$GUARD" ./control-plane/cmd/ciguard) >"$TMP/guard-build.log" 2>&1; then
  pass "ciguard builds"
  check "valid subjects accepted" bash -c "'$GUARD' subjects < '$A/testdata/commit-subjects/valid.txt'"
  NEG=0
  while IFS= read -r line; do
    [ -n "$line" ] || continue
    NEG=$((NEG + 1))
    printf '%s\n' "$line" | "$GUARD" subjects >/dev/null 2>&1
    code=$?
    if [ "$code" -eq 0 ]; then
      fail "non-conventional subject ACCEPTED: '$line'"
    elif [ "$code" -ne 1 ]; then
      # 1 is a rejection; 2 is a usage/input error, so a crash is not a control.
      fail "invalid subject exited $code (want 1, a rejection): '$line'"
    else
      pass "rejected: '$line'"
    fi
  done < "$A/testdata/commit-subjects/invalid.txt"
  if [ "$NEG" -eq 0 ]; then
    fail "negative controls: the invalid-subject corpus is empty, so nothing was tested"
  else
    pass "negative controls: $NEG invalid subjects, each rejected with exit 1"
  fi
  check "empty input rejected (fail closed)" bash -c "! '$GUARD' subjects < /dev/null"
  R=owner/repo
  check "promotion develop->main same repo allowed" "$GUARD" promotion main develop $R $R
  check "promotion feat/x->main same repo rejected" bash -c "! '$GUARD' promotion main feat/x $R $R"
  check "promotion into develop unrestricted (same repo)" "$GUARD" promotion develop feat/x $R $R
  check "fork spoof: develop->main from fork rejected" bash -c "! '$GUARD' promotion main develop $R attacker/repo"
  check "promotion without head repo rejected (fail closed)" bash -c "! '$GUARD' promotion main develop"
  check "promotion with empty head repo rejected (fail closed)" bash -c "! '$GUARD' promotion main develop $R ''"
  check "promotion with empty base repo rejected (fail closed)" bash -c "! '$GUARD' promotion main develop '' $R"
  # A non-empty range, so the test cannot pass on an empty commit range alone;
  # the shim must exit 2 (binary not found), not merely non-zero.
  check "shim fails closed without binary" bash -c "cd '$A' && ASP_CIGUARD=/nonexistent bash scripts/ci/commit-subjects.sh HEAD~1 HEAD; test \$? -eq 2"
else
  fail "ciguard builds (no Go workspace / control-plane/cmd/ciguard yet)"
  sed 's/^/    | /' "$TMP/guard-build.log" | tail -n 8
fi

echo "-- reproducible build (two clean clones, different directories, -trimpath)"
clone "$TMP/dir-one-xxxxxxxx" && clone "$TMP/d2"
H1="" H2=""
if (cd "$TMP/dir-one-xxxxxxxx" && go build -trimpath -buildvcs=false -o "$TMP/k1" ./kernel/cmd/kernel) >"$TMP/k1.log" 2>&1 \
   && (cd "$TMP/d2" && go build -trimpath -buildvcs=false -o "$TMP/k2" ./kernel/cmd/kernel) >"$TMP/k2.log" 2>&1; then
  H1=$(sha256sum "$TMP/k1" | cut -d' ' -f1); H2=$(sha256sum "$TMP/k2" | cut -d' ' -f1)
  echo "    sha256 #1: $H1"; echo "    sha256 #2: $H2"
  if [ -n "$H1" ] && [ "$H1" = "$H2" ]; then pass "kernel binary identical across directories (same machine only)"; else fail "kernel binary hashes differ"; fi
else
  fail "kernel binary build for reproducibility check (no kernel/cmd/kernel yet)"
  tail -n 4 "$TMP/k1.log" | sed 's/^/    | /'
fi

echo "-- SUB-0001.4 cross-runner artifact record (compare rejects every defect)"
check_in "$A" "reproducible build compare eval (scripts/eval/reproducible_build_test.sh)" 'bash scripts/eval/reproducible_build_test.sh'

echo "-- T7 toolchain pins"
check_in "$A" "go.work and every go.mod declare go 1.27.5 and toolchain go1.27.5" '
  for f in go.work go.mod kernel/go.mod control-plane/go.mod gateway/go.mod; do
    grep -qx "go 1.27.5" "$f" || { echo "$f does not declare go 1.27.5"; exit 1; }
    grep -qx "toolchain go1.27.5" "$f" || { echo "$f does not pin toolchain go1.27.5"; exit 1; }
  done'
check_in "$A" "the running Go is exactly go1.27.5 (GOTOOLCHAIN=local turns a mismatch into a failure)" '
  go version | grep -Eq "^go version go1\.27\.5 "'
check_in "$A" "rust-toolchain.toml at the repo root pins channel 1.100.1" '
  grep -qx "channel = \"1.100.1\"" rust-toolchain.toml'
check_in "$A" "no rust/rust-toolchain.toml (one pin at the root, found from rust/ by upward search)" '
  test ! -e rust/rust-toolchain.toml'
check_in "$A" "the running cargo is exactly 1.100.1" '
  cargo --version | grep -Eq "^cargo 1\.100\.1 "'

echo "-- README honesty: the pins are stated, the cross-runner limit is kept"
for v in "Go 1.27.5" "Rust 1.100.1"; do
  if grep -qF "$v" "$A/README.md"; then pass "README states the pinned toolchain: $v"; else fail "README does not state the pinned toolchain: $v"; fi
done
if grep -qiF "toolchains are not pinned" "$A/README.md"; then fail "README still says toolchains are not pinned"; else pass "README does not say toolchains are not pinned"; fi
if grep -qF "different runners" "$A/README.md"; then pass "README keeps the cross-runner limitation"; else fail "README dropped the cross-runner reproducibility limitation"; fi

echo "-- CI workflow wiring"
check_in "$A" "ci.yml runs the bootstrap eval" 'grep -Fxq "        run: scripts/eval/record-verdict.sh \"\$RUNNER_TEMP/bootstrap-verdict\"" .github/workflows/ci.yml && grep -Fxq "scripts/eval/bootstrap.sh || status=\$?" scripts/eval/record-verdict.sh'
check_in "$A" "ci.yml runs the commit-subject check" 'grep -q "scripts/ci/commit-subjects.sh" .github/workflows/ci.yml'
check_in "$A" "ci.yml runs the promotion guard" 'grep -q "promotion" .github/workflows/ci.yml'
check_in "$A" "ci.yml passes head repo and base repo to promotion guard" 'grep -q "github.event.pull_request.head.repo.full_name" .github/workflows/ci.yml && grep -q "github.repository" .github/workflows/ci.yml'
check_in "$A" "BRANCHING.md states develop default and main promotion-only" 'grep -qi "develop" docs/BRANCHING.md && grep -qi "promotion" docs/BRANCHING.md'
check_in "$A" "BRANCHING.md says only commit subjects are checked" 'grep -q "only commit subjects" docs/BRANCHING.md'

echo "== result: $PASSES passed, $FAILS failed =="
[ "$FAILS" -eq 0 ] && [ "$PASSES" -gt 0 ]
