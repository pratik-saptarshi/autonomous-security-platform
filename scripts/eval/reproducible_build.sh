#!/usr/bin/env bash
# TASK-0001 SUB-0001.4 eval: reproducible kernel build.
# Test driver with logic (ADR-0002): the build is 'go build'; this script arranges two clean
# clones, hashes, and compares. Fails closed: any missing tool, failed build,
# empty hash, malformed record or mismatch is a non-zero exit.
#
#   reproducible_build.sh build OUTDIR
#     Two clean clones of this commit, one fixed target (linux/amd64, no cgo),
#     one build each. Only when the two local hashes are equal does it write
#     OUTDIR/kernel.sha256, the record one runner uploads:
#       runner=<runner label> commit=<sha> target=linux/amd64 sha256=<hash>
#     (one key per line).
#   reproducible_build.sh compare ARTIFACTDIR
#     Reads every */kernel.sha256 under ARTIFACTDIR and requires exactly one
#     record each from ubuntu-latest and macos-latest, all for the expected
#     commit ($GITHUB_SHA in CI, HEAD locally) and the fixed target, with equal
#     kernel hashes. A duplicate or missing runner, a wrong commit or target, a
#     different hash, and an empty or malformed record all fail.
#
# The target is fixed so that a hash from one runner is comparable with a hash
# from another; the point is that the host does not change the bytes. This is
# not a claim that Go builds are always reproducible: the check is what proves
# it, per run.
set -u

TARGET=linux/amd64

# sha256 FILE: one hash, with whichever tool the platform has.
sha256() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1
  elif command -v shasum >/dev/null 2>&1; then shasum -a 256 "$1" | cut -d' ' -f1
  else echo "FAIL: no sha256 tool (sha256sum or shasum)" >&2; return 1
  fi
}

# runner_label: the runner this record is from. ci.yml passes the matrix value;
# otherwise the local OS maps to the same label.
runner_label() {
  if [ -n "${RUNNER_LABEL:-}" ]; then printf '%s\n' "$RUNNER_LABEL"; return 0; fi
  case "$(uname -s)" in
    Darwin) printf '%s\n' macos-latest ;;
    Linux) printf '%s\n' ubuntu-latest ;;
    *) echo "FAIL: unsupported runner OS $(uname -s) (set RUNNER_LABEL)" >&2; return 1 ;;
  esac
}

# expected_commit: the commit every record must name.
expected_commit() {
  if [ -n "${GITHUB_SHA:-}" ]; then printf '%s\n' "$GITHUB_SHA"; return 0; fi
  local root
  root=$(git rev-parse --show-toplevel 2>/dev/null) || {
    echo "FAIL: compare: not inside a git repository and GITHUB_SHA is unset"; return 1; }
  git -C "$root" rev-parse HEAD || { echo "FAIL: compare: cannot resolve HEAD"; return 1; }
}

build() {
  local out=$1 root commit runner a b h1 h2
  [ -n "$out" ] || { echo "FAIL: build: empty output directory"; return 1; }
  root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; return 1; }
  commit=$(git -C "$root" rev-parse HEAD) || { echo "FAIL: cannot resolve HEAD"; return 1; }
  runner=$(runner_label) || return 1
  a=$out/a; b=$out/b
  if [ -e "$a" ] || [ -e "$b" ] || [ -e "$out/kernel.sha256" ]; then
    echo "FAIL: build: $out already holds a run (refusing to overwrite; use a fresh directory)"; return 1
  fi
  mkdir -p "$out" || { echo "FAIL: build: cannot create $out"; return 1; }
  git clone -q --no-hardlinks "$root" "$a" || { echo "FAIL: build: clone 1"; return 1; }
  git clone -q --no-hardlinks "$root" "$b" || { echo "FAIL: build: clone 2"; return 1; }
  local d
  for d in "$a" "$b"; do
    if [ "$(git -C "$d" rev-parse HEAD)" != "$commit" ]; then
      echo "FAIL: build: $d is not at $commit"; return 1
    fi
  done
  export GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local
  (cd "$a" && go build -trimpath -buildvcs=false -o "$out/k1" ./kernel/cmd/kernel) || { echo "FAIL: build: clone 1 does not build"; return 1; }
  (cd "$b" && go build -trimpath -buildvcs=false -o "$out/k2" ./kernel/cmd/kernel) || { echo "FAIL: build: clone 2 does not build"; return 1; }
  h1=$(sha256 "$out/k1") || return 1
  h2=$(sha256 "$out/k2") || return 1
  if [ -z "$h1" ] || [ -z "$h2" ]; then echo "FAIL: build: empty hash"; return 1; fi
  echo "runner build: runner $runner commit $commit target $TARGET"
  echo "  sha256 #1: $h1"
  echo "  sha256 #2: $h2"
  if [ "$h1" != "$h2" ]; then echo "FAIL: two clean builds on this runner differ"; return 1; fi
  # Only a proven-equal pair is published: a record written before the
  # comparison would upload one runner's hash as if it were reproducible.
  printf 'runner=%s\ncommit=%s\ntarget=%s\nsha256=%s\n' "$runner" "$commit" "$TARGET" "$h1" \
    > "$out/kernel.sha256" || { echo "FAIL: build: cannot write $out/kernel.sha256"; return 1; }
  echo "PASS: two clean builds on this runner are byte-identical"
}

# parse_record FILE: set REC_RUNNER, REC_COMMIT, REC_TARGET and REC_HASH from
# one artifact record. Exactly four known keys, each once, none empty, and a
# 64-character lowercase hex hash; anything else is a malformed record.
parse_record() {
  local f=$1 line key val seen=' ' runner='' commit='' target='' hash=''
  if [ ! -s "$f" ]; then echo "FAIL: compare: $f: empty file"; return 1; fi
  while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in
      *=*) ;;
      *) echo "FAIL: compare: $f: malformed line: $line"; return 1 ;;
    esac
    key=${line%%=*}; val=${line#*=}
    case "$key" in
      runner|commit|target|sha256) ;;
      *) echo "FAIL: compare: $f: unknown key: $key"; return 1 ;;
    esac
    case "$seen" in *" $key "*) echo "FAIL: compare: $f: duplicate key: $key"; return 1 ;; esac
    seen="$seen$key "
    [ -n "$val" ] || { echo "FAIL: compare: $f: empty $key"; return 1; }
    case "$key" in
      runner) runner=$val ;;
      commit) commit=$val ;;
      target) target=$val ;;
      sha256) hash=$val ;;
    esac
  done < "$f"
  for key in runner commit target sha256; do
    case "$seen" in *" $key "*) ;; *) echo "FAIL: compare: $f: missing $key"; return 1 ;; esac
  done
  case "$hash" in
    *[!0-9a-f]*) echo "FAIL: compare: $f: sha256 is not lowercase hex: $hash"; return 1 ;;
  esac
  [ "${#hash}" -eq 64 ] || { echo "FAIL: compare: $f: sha256 is not 64 hex characters"; return 1; }
  REC_RUNNER=$runner REC_COMMIT=$commit REC_TARGET=$target REC_HASH=$hash
}

compare() {
  local dir=$1 f commit n=0 ubuntu=0 macos=0 first="" firstfile=""
  [ -d "$dir" ] || { echo "FAIL: compare: $dir is not a directory"; return 1; }
  commit=$(expected_commit) || return 1
  for f in "$dir"/*/kernel.sha256; do
    [ -f "$f" ] || continue
    parse_record "$f" || return 1
    n=$((n + 1))
    echo "  $f: runner=$REC_RUNNER commit=$REC_COMMIT target=$REC_TARGET sha256=$REC_HASH"
    case "$REC_RUNNER" in
      ubuntu-latest) ubuntu=$((ubuntu + 1)) ;;
      macos-latest) macos=$((macos + 1)) ;;
      *) echo "FAIL: compare: $f: unexpected runner $REC_RUNNER (want ubuntu-latest or macos-latest)"; return 1 ;;
    esac
    if [ "$ubuntu" -gt 1 ] || [ "$macos" -gt 1 ]; then
      echo "FAIL: compare: duplicate runner $REC_RUNNER (each runner must appear exactly once)"; return 1
    fi
    if [ "$REC_COMMIT" != "$commit" ]; then
      echo "FAIL: compare: $f: commit $REC_COMMIT, want $commit"; return 1
    fi
    if [ "$REC_TARGET" != "$TARGET" ]; then
      echo "FAIL: compare: $f: target $REC_TARGET, want $TARGET"; return 1
    fi
    if [ -z "$first" ]; then
      first=$REC_HASH; firstfile=$f
    elif [ "$REC_HASH" != "$first" ]; then
      echo "FAIL: compare: cross-runner hashes differ: $firstfile=$first $f=$REC_HASH"; return 1
    fi
  done
  [ "$ubuntu" -eq 1 ] || { echo "FAIL: compare: expected exactly one ubuntu-latest runner, got $ubuntu"; return 1; }
  [ "$macos" -eq 1 ] || { echo "FAIL: compare: expected exactly one macos-latest runner, got $macos"; return 1; }
  echo "OK: $n runners (ubuntu-latest, macos-latest) produced identical kernel hashes ($first)"
}

usage() {
  echo "usage: reproducible_build.sh build OUTDIR | reproducible_build.sh compare ARTIFACTDIR" >&2
  return 2
}

case "${1:-}" in
  build)
    shift
    [ $# -eq 1 ] || { usage; exit 2; }
    build "$1"
    ;;
  compare)
    shift
    [ $# -eq 1 ] || { usage; exit 2; }
    compare "$1"
    ;;
  *) usage; exit 2 ;;
esac
