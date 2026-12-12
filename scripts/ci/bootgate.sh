#!/usr/bin/env bash
# Shim only: locate the bootgate binary, self-check it, exec it. No gate logic here.
# Binary: $ASP_BOOTGATE, else <repo>/bin/bootgate. Never searches PATH, never falls back.
# Fails closed: missing/non-executable binary or failed self-check => exit 2.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
gate=${ASP_BOOTGATE:-$here/../../bin/bootgate}
[ -f "$gate" ] && [ -x "$gate" ] || { echo "bootgate binary not found or not executable at $gate (build it first)" >&2; exit 2; }
# negative probe: a gate given no checks must block with a FAIL line
rc=0; probe=$("$gate" boot 2>/dev/null) || rc=$?
{ [ "$rc" -eq 1 ] && printf '%s\n' "$probe" | grep -q '^FAIL: boot gate'; } || { echo "bootgate self-check failed (empty gate must block)" >&2; exit 2; }
# positive probe: a real non-empty file must pass
"$gate" boot "blob:self-check=$gate" >/dev/null 2>&1 || { echo "bootgate self-check failed (present blob must pass)" >&2; exit 2; }
exec "$gate" "$@"
