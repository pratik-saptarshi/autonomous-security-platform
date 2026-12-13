#!/usr/bin/env bash
# TASK-0001 SUB-0001.4 eval: reproducible kernel build.
# Thin harness: the build is 'go build'; this script only arranges two clean
# clones, hashes, and compares. Fails closed: any missing tool, failed build,
# empty hash or mismatch is a non-zero exit.
#
#   reproducible_build.sh build OUTDIR
#     Two clean clones of this commit, one fixed target (linux/amd64, no cgo),
#     one build each. Writes OUTDIR/kernel.sha256 for the cross-runner compare.
#   reproducible_build.sh compare ARTIFACTDIR
#     Compares every */kernel.sha256 under ARTIFACTDIR (one per runner).
#     Fewer than two, an empty one, or any difference fails.
#
# The target is fixed so that a hash from one runner is comparable with a hash
# from another; the point is that the host does not change the bytes. This is
# not a claim that Go builds are always reproducible: the check is what proves
# it, per run.
set -u

# sha256 FILE: one hash, with whichever tool the platform has.
sha256() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1
  elif command -v shasum >/dev/null 2>&1; then shasum -a 256 "$1" | cut -d' ' -f1
  else echo "FAIL: no sha256 tool (sha256sum or shasum)" >&2; return 1
  fi
}

build() {
  local out=$1 root commit a b h1 h2
  [ -n "$out" ] || { echo "FAIL: build: empty output directory"; return 1; }
  root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "FAIL: not inside a git repository"; return 1; }
  commit=$(git -C "$root" rev-parse HEAD) || { echo "FAIL: cannot resolve HEAD"; return 1; }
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
  printf '%s\n' "$h1" > "$out/kernel.sha256" || { echo "FAIL: build: cannot write $out/kernel.sha256"; return 1; }
  echo "runner build: commit $commit target linux/amd64"
  echo "  sha256 #1: $h1"
  echo "  sha256 #2: $h2"
  if [ "$h1" != "$h2" ]; then echo "FAIL: two clean builds on this runner differ"; return 1; fi
  echo "PASS: two clean builds on this runner are byte-identical"
}

compare() {
  local dir=$1 f h n=0 first="" firstfile=""
  [ -d "$dir" ] || { echo "FAIL: compare: $dir is not a directory"; return 1; }
  for f in "$dir"/*/kernel.sha256; do
    [ -f "$f" ] || continue
    h=$(tr -d '[:space:]' < "$f") || return 1
    if [ -z "$h" ]; then echo "FAIL: compare: $f is empty"; return 1; fi
    n=$((n + 1))
    echo "  $f: $h"
    if [ -z "$first" ]; then
      first=$h; firstfile=$f
    elif [ "$h" != "$first" ]; then
      echo "FAIL: cross-runner hashes differ: $firstfile=$first $f=$h"; return 1
    fi
  done
  if [ "$n" -lt 2 ]; then echo "FAIL: compare: need at least two runner hashes, found $n"; return 1; fi
  echo "OK: $n runners produced identical kernel hashes ($first)"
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
