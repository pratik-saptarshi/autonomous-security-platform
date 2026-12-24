#!/usr/bin/env bash
# Shim only: locate the termlint binary and exec it. No lint logic here.
# Binary: $ASP_TERMLINT, else <repo>/bin/termlint. Never searches PATH, never falls back.
# Fails closed: missing/non-executable binary => exit 2.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
lint=${ASP_TERMLINT:-$here/../../bin/termlint}
[ -f "$lint" ] && [ -x "$lint" ] || { echo "termlint binary not found or not executable at $lint (build it first)" >&2; exit 2; }
cd "$here/../.."
exec "$lint" "$@"
