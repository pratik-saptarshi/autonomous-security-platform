# TASK-0006 fix round 3

Base `b4ed6a2`. RED `0ce1475`, GREEN `3dda9a3`. Nothing pushed.

## Fixes

| ID | Defect | Fix |
|---|---|---|
| F1 | `bootgate needs` accepted `}`, `]`, ` ]` after the document (`dec.More()` is false for a closer) | A second `Decode` must return `io.EOF`; otherwise `FAIL: needs: ... trailing data`. Trailing whitespace is allowed. |
| F2 | `skillindex verify -root ""` read as cwd and printed ok | `verify` with empty `-root` is usage exit 2; `Verify("")` returns a failure. Audit of the other flags: `build -out`, `-upstream`, `-branch` silently took defaults when given empty. Now usage exit 2, and `Build` refuses empty `Out`/`Upstream`/`Branch`. `-src`, `-pin`, `-routing` were already guarded. |
| F3 | Duplicate or case-folded keys in `needs` JSON were last-wins | `rejectDuplicateKeys` token walk, every object at every depth, case-insensitive, after unescaping (`result` counts). Local to bootgate; no cross-package import. |
| F4 | `boot` passed a whitespace-only blob | `checkBlob` reads the file and requires non-whitespace content. |
| F8 | `CI=` / `GITHUB_ACTIONS=` set to empty did not refuse | `goldentest.CheckUpdate` now takes `func(string) (string, bool)` and tests presence; `vendorpin generate` uses `os.LookupEnv`. Doc comments updated (`doc.go` already said "any value"). |
| F9 | `-required a,a` printed PASS twice | Duplicate names in `-required` or `-reported` are `FAIL: NAME: duplicate name in the job list`. |

Policy reversal to note: `TestSelfFix1EmptyCIIsNotCI` (round 1 of TASK-0003) pinned "empty CI is not CI by design". F8 reverses that; it is now `TestSelfFix1EmptyCIIsStillCI`. Existing vendorpin tests used `t.Setenv("CI","")` to mean "unset"; they now use `clearEnv` (set then `os.Unsetenv`, restored by the test framework).

## RED run (`0ce1475`)

Failed at RED, for the stated reason: needs `}`, `]`, ` ]` accepted; duplicate result/job/outputs keys accepted (two cases failed only because last-wins happened to give a different message: the reason line was not the duplicate-key line); whitespace blob passes boot; `a,a` and `a,b,a` pass twice; `reported b,b` blocked with the misleading "both required and reported"; `verify -root ""` and `-root=` exit 0 ok; `Verify("")` no failures; `build -out/-upstream/-branch ""` exit 0 and write output; `Build` with empty fields no error; `CI=`/`GITHUB_ACTIONS=` do not refuse (goldentest probe and vendorpin `Run`). 5 shell evals failed in `bootgate_test.sh`.

Passed at RED (already correct, kept as regression pins): trailing `,`, `garbage`, a second object, a second scalar (all caught by `dec.More()`); trailing whitespace (must pass); `scan --` with no command (exits 2 usage; the eval and test pin exit 2, not 1); `build -src/-pin/-routing ""` (already usage errors); the vendorpin both-absent control.

## Mutation tests (run by me)

Each mutant applied, targeted tests run, file restored. All killed by a test failure (not a compile error; three first attempts did not compile, were discarded and redone):

- trailing check `err != io.EOF && !dec.More()`: killed (3 FAIL)
- `rejectDuplicateKeys` bypassed: killed (10)
- key fold removed (`ToLower`): killed (3)
- whitespace check weakened: killed (4)
- duplicate-name check weakened: killed (4)
- skillindex `-root` guard removed: killed (1); build empty-flag guard removed: killed (4); `Verify("")` guard removed: killed (1); `Build` empty guard weakened: killed (4)
- goldentest presence check replaced by non-empty value: killed (7); vendorpin `LookupEnv` replaced by `Getenv != ""`: killed (3)

## Gates (at `3dda9a3`)

- `bash scripts/eval/bootstrap.sh`: 64 passed, 0 failed
- `bash scripts/eval/bootgate_test.sh`: 60 passed, 0 failed
- `bash scripts/eval/vendor_test.sh`: 30 passed, 0 failed (new `CI=` case added)
- `go vet ./...` root and `kernel`, `control-plane`, `gateway`: clean; `gofmt -l .`: empty
- `go test -count=1 -race ./... ./control-plane/...`: all ok
- `go run ./cmd/doclint`, `vendorpin verify -all`, `skillindex verify`: ok
- tracked `.py` files: 0

## Not verified

- The workflow has still never run on GitHub; none of this was exercised there.
- `needs` receives real `toJSON(needs)` output only in CI; duplicate-key rejection assumes GitHub never emits duplicate or case-colliding job ids (job ids are unique in a workflow; a case-colliding pair would now block, which is the safe side).
- `checkBlob` reads the whole blob to test for non-whitespace (no size cap).
- The bootstrap clean-clone check runs against committed state, so it only reflects fixes once committed.

## Follow-ups NOT fixed (as instructed)

F5 evalcorpus.Parse manifest case-insensitive keys and whitespace-only excluded_dirs reason; F6 ParseIndex absent/null entries, passing eval whose file is empty or unrelated, missing `eval/` dir; F7 ciguard invisible or lone-`\r` description; `internal/skillindex/verify.go:224` `_ = filepath.WalkDir` swallowing errors; goldentest empty-golden and volatile-object-subtree; doclint passing when `docs/` has no `.md` files.

## Addendum: shell-lint failure on PR #9 (head 752d76e)

The `shell-lint` job (`shellcheck -S warning` over tracked `*.sh`) failed on one finding I introduced in this round: `scripts/eval/vendor_test.sh` line 91, `if CI= "$BIN" generate ...`, SC1007. Fixed to `CI='' "$BIN" ...`, which still sets the variable to empty.

Plainly: shellcheck was not among the gates I ran for this round, so the "gates at 3dda9a3" list above did not include it and "gates green" did not cover shell lint. A shellcheck 0.10.0 binary was available in my scratch area from earlier work, but I did not re-run it after adding the shell cases, and the line was added in this round. The CI job caught what I should have.

- Before, `shellcheck -S warning` over all tracked `.sh`: one finding, SC1007 at `vendor_test.sh:91`; exit 123.
- After: no output, exit 0. No other warning-level findings.
- Mutation: `vendorpin generate` changed to refuse only a non-empty `CI` (`os.Getenv(v) != ""`). `vendor_test.sh` then fails with "generate must refuse when CI is set but empty and write nothing" (29 passed, 1 failed). Restored: 30 passed, 0 failed.
- `-S style` findings above warning level, listed and not fixed: SC2016 (single-quoted `$` that is intentional) at `bootgate_test.sh` 52, 79, 177, 179, 181, 190 and `bootstrap.sh` 67, 85, 90; SC2015 (`A && B || C`) at `scripts/ci/bootgate.sh:8` and `vendor_test.sh:97`.
