# eval/ci/bootgate-fixtures (TASK-0006)

Fixtures for `scripts/eval/bootgate_test.sh`. The eval drives the real `bootgate` binary
(`control-plane/cmd/bootgate`) through the shim `scripts/ci/bootgate.sh`.

- `policy-present/policy.blob`: placeholder bytes standing in for a required policy blob.
  There is no policy bundle yet; this file is **not** policy content. The "missing blob"
  fixture is a path that does not exist, built by the eval in a temp directory.
- `scan/valid.json`: scanner output the gate accepts (parseable JSON object).
- `scan/garbage.txt`, `scan/empty.json`, `scan/null.json`: scanner outputs the gate must block on
  (unparsable, empty, JSON that is not an object or array).

Scanners are simulated with ordinary commands (`cp FIXTURE OUT`, `false`, a self-killing `sh -c`),
so there are no fixture scripts. The eval also runs the same assertions against an
accept-everything stub and requires specific assertions to FAIL there (mutation proof).
