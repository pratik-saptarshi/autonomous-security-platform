#!/usr/bin/env bash
# Shim only: locate the ciguard binary, self-check it, feed it commit subjects.
# Usage: commit-subjects.sh BASE HEAD   (checks non-merge commits in BASE..HEAD)
# Fails closed: missing binary or failed self-check => non-zero.
set -euo pipefail
guard=${ASP_CIGUARD:-bin/ciguard}
[ -x "$guard" ] || { echo "ciguard binary not found at $guard (build it first)" >&2; exit 2; }
[ $# -eq 2 ] || { echo "usage: $0 BASE HEAD" >&2; exit 2; }
echo 'feat: self-check' | "$guard" subjects >/dev/null || { echo "ciguard self-check failed (should accept)" >&2; exit 2; }
if echo 'not conventional' | "$guard" subjects >/dev/null 2>&1; then
  echo "ciguard self-check failed (should reject)" >&2; exit 2
fi
git log --no-merges --format=%s "$1..$2" | "$guard" subjects
