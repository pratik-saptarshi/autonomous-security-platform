# M0 docs honesty fix: report (ruling I1, I6 of the M0 milestone validation)

Docs-only. No invariant, locked value, language policy, trust-model text, plan document or Mermaid diagram/badge was changed. Domain-model check: no glossary term, invariant or context boundary is touched. Skills pack: master skill invoked; no library skills read (docs-only task).

## Items

1. AGENTS.md section 1 status.
   - Old: "The repo currently holds documentation only ... There is **no code, no build, no tests, no CI** yet".
   - New: a list of what exists (root Go module and `go.work` with `kernel`, `control-plane`, `gateway`; Rust workspace; eval registry `eval/index.json` 80 entries, 6 passing / 74 planned; `testdata/` corpus; golden harness; vendor-pinning verifier; skills library; 12 CI jobs), "The workflow has not yet run on GitHub", "Nothing is built beyond the R0 skeleton, and nothing is production-ready", toolchains unpinned, reproducibility one machine only.
   - Evidence: `ls`, `cat go.work`, `grep -c '"task"' eval/index.json` (80), `grep '"status"' eval/index.json | sort | uniq -c` (6 passing, 74 planned), `grep -n "^  [a-z-]*:$" .github/workflows/ci.yml` (12 jobs), `find kernel gateway rust -name '*.go' -o -name '*.rs'` (stubs only).
2. AGENTS.md open plan PRs and section 6 rows.
   - Old: "Open plan PRs (#1 ..., #3 ...) carry docs not yet on `develop`"; rows pointed to PR #1 / PR #3 branch names.
   - New: PRs #1, #3, #8 merged; rows point to `docs/plans/2026-12-08-execution-breakdown.html`, `2026-12-08-runtime-amendment.html` (A1), `2026-12-08-architecture-v1.2.html` and `2026-12-08-plan-amendments.html`; A3 row says "draft; merged in PR #8, file still marked DRAFT". Added an A2 row (file exists, status ADOPTED per its header).
   - Evidence: `gh api repos/pratik-saptarshi/autonomous-security-platform/pulls/{1,3,8} --jq .merged` -> true, true, true (base develop); `git ls-tree --name-only origin/develop docs/plans/`; first line of the A3 file is "Amendment A3 (DRAFT)".
3. AGENTS.md section 8 layout.
   - Old: "Planned layout once code starts (M0, not yet present): Go module(s) ... GLOSSARY ... testdata/".
   - New: states the layout that exists; keeps `GLOSSARY.md` per context and `GLOSSARY-MAP.md` as planned and not present (TASK-0079/0080).
   - Evidence: `ls GLOSSARY*` fails; `git ls-files | grep -i glossary` only matches a vendored skill file.
4. AGENTS.md section 9 commands.
   - Old: "There are no build, test, or lint commands yet."
   - New: the command list, with the `asp` CLI stated not runnable. All run once at 2026-12-12: `bash scripts/eval/bootstrap.sh` (64 passed, 0 failed), `go vet ./...` and `go test ./...` (root; ok), the same in `kernel`, `control-plane`, `gateway` (ok; kernel and gateway have no test files), `go build ./kernel/... ./control-plane/... ./gateway/...` (ok), `cargo build/test --locked --offline --manifest-path rust/Cargo.toml` (ok; 0 tests), `go run ./cmd/doclint` ("doclint: ok"), `go run ./cmd/vendorpin verify -all` ("vendorpin verify: ok"), `go run ./cmd/skillindex verify` ("skillindex verify: ok"). Go 1.24.7, cargo 1.97.0.
5. docs/deps/VENDOR-PINNING.md lines 3-4.
   - Old: "`vendor-integrity` is not wired yet: that belongs to TASK-0006."
   - New: defined in `ci.yml` (TASK-0006), "has not run on GitHub yet; exercised locally only". Evidence: `.github/workflows/ci.yml` line 128 `vendor-integrity:` runs `go run ./cmd/vendorpin verify -all`.
6. README.md.
   - "Real today" now also lists the scaffolding (explicitly "None of this is platform functionality"); "In progress" says M0 incomplete, CI defined but never run on GitHub, `ci-required` not required, no CODEOWNERS; "Planned" row adds "nothing in this repository is production-ready". Building section describes real module contents; verification commands added next to build commands; badges and Mermaid untouched.
   - SECURITY.md sentence. Old: "(A formal `SECURITY.md` lands with the first runnable release, M0.)" New: "There is no `SECURITY.md` yet; it needs the maintainer's private contact route and has not been written." Evidence: no such file in `git ls-files`. Not created.
7. docs/deps/REQUIRED-CHECKS.md: added section "Caveat: the aggregate is only as strong as who can change it" (PR can edit `ci.yml` and `control-plane/cmd/bootgate` and keep `ci-required` green; needs branch protection plus CODEOWNERS on `.github/` and `control-plane/cmd/bootgate`; none exists or applied; owner decision). No CODEOWNERS created. Evidence: `ls .github` shows only `vendor` and `workflows`.
8. Extra fixes: (a) README Status table Planned row; (b) AGENTS.md A2 row added (A2 is referenced in section 6 text but had no row). docs/ARCHITECTURE.md: grepped for stale existence claims, none found; unchanged.

## Checks (real output, after edits)
- `go run ./cmd/doclint` -> `doclint: ok`
- `go run ./cmd/vendorpin verify -all` -> `vendorpin verify: ok`
- `bash scripts/eval/bootstrap.sh` -> `== result: 64 passed, 0 failed ==` (note: its reproducible-build step clones committed HEAD, so it was also re-run after commit by the controller as needed; the README honesty check passes: no "pinned toolchains" string).

## Could not verify
- That CI works on GitHub at all: nothing has run there; job counts and names come from reading `ci.yml`.
- `gh` reported merge state only; I did not verify that merged content on `origin/develop` equals this branch's copies beyond `git ls-tree` listing.
- "6 passing" is as recorded in `eval/index.json`; I did not map each to a runner (ledger says verified by hand).
- Toolchain claims are for this machine only.

## Not changed, and why
- AGENTS.md section 4 shell policy vs. the eval drivers (ruling I5): owner ruling needed; normative text.
- No SECURITY.md, no CODEOWNERS (owner decisions). `docs/sdd/progress.md` and plan documents untouched.
- `eval/index.json` TASK-0001 "no network beyond pinned toolchains" wording: noted by validation, registry not in scope.

Follow-up (review Minors): README "Real today" no longer says "an empty Go workspace" (control-plane holds bootgate and ciguard); AGENTS.md section 1 now lists `internal/evalcorpus`. No other "empty" claim was false.
