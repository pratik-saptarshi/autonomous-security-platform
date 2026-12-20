# Required CI checks for `develop` and `main` (TASK-0006)

Status: **applied 2026-12-16 (owner instruction and D4).** Branch protection on both
`develop` and `main` requires the single status check `ci-required` (GitHub Actions app
id 15368), with admin enforcement enabled, no required pull request review, and force
pushes/deletions blocked. It is an owner setting: agents apply or change it only on the
owner's explicit instruction. Live readback evidence is recorded in `docs/sdd/progress.md`.
The workflow itself has run on GitHub: all 12 jobs of that run passed on PR #9 (2026-12-12).
On 2026-12-13 all 15 jobs passed on PR #11, including the three jobs added later
(`boot-gate`, `reproducible-build`, `cross-runner-compare`). `eval-promotion`
(SUB-0008.3) was added later in PR #17 and runs on pull requests only.

## The one context to mark required: `ci-required`

Mark exactly one status check as required on `develop`: **`ci-required`**
(job id in `.github/workflows/ci.yml`, workflow `ci`). It is the standard way to make
"each CI job a required check" hold without listing every job in the repository settings,
and it keeps the list in version control.

How it works:

- It runs on `pull_request` only, and with `always()`, so it still runs when a needed job failed.
- `needs:` lists every other job. It builds `bootgate` and runs `bootgate needs`, which reads
  `toJSON(needs)` from the `NEEDS` environment variable (never interpolated into the script body).
- Every job in `-required` must have result `success`. `skipped`, `cancelled`, `failure`,
  an empty result and a missing result all block. A job in `needs` that is in neither list also blocks.
- A matrix job appears in `needs` once, with the result of the whole job: one failed
  `reproducible-build` leg makes the result `failure`, so the aggregate blocks.
- `policy-delta` is `-reported`: it must be `success` (it fails if `policy/` appears) but it is
  printed as `SKIP: policy-delta: reported only ...`, never `PASS`. The list is explicit in the workflow and
  covered by `internal/ciworkflow`. When a real policy-delta check exists, move it to `-required`.
- `terminology-lint` (TASK-0096) is `-reported` the same way: it must be `success`, and its own `SKIP:` line is
  printed, never `PASS`. While `kernel/`, `control-plane/` (minus the excluded CI gate helpers) and `gateway/` declare
  no identifiers it prints `SKIP` and checks nothing. It fails on a banned synonym, on a malformed table or
  configuration, or on a symlinked, oversize or unparsable input. It has never run on GitHub (added after PR #11);
  move it to `-required` only after it has run green there and a platform root holds real code.

If `ci-required` is not marked required, nothing changes; and a required status check that is
skipped counts as passing on GitHub, which is why this job's `if:` is limited to PRs, where every needed job runs.

## Caveat: the aggregate is only as strong as who can change it

`ci-required` is computed by the same workflow file and the same gate binary that a pull request can edit. A PR can change
`.github/workflows/ci.yml` and the gate binary source in `control-plane/cmd/bootgate` and still make `ci-required` green
(for example by emptying the `-required` list or making `bootgate needs` always succeed). Making the aggregate meaningful needs,
on `develop`: a pull request review and code-owner review, in addition to the required `ci-required` check.
`.github/CODEOWNERS` exists and assigns `@pratik-saptarshi` as the default owner of every path, but branch protection
does not require code-owner review. GitHub does not let an author approve their own pull request, so while there is only
one maintainer, requiring code-owner review would block that maintainer's own pull requests. **D4 owner ruling
(2026-12-16):** keep `ci-required` required; protect `main`; record the bounded risk, and require an independent recorded
review for gate-touching PRs (`.github/workflows/ci.yml`, `control-plane/cmd/bootgate`, required-check scripts) as the
procedural control; otherwise accept and record the bounded risk. Main protection was applied on 2026-12-16 with the same
`ci-required` requirement and admin enforcement as `develop`.

## Individual jobs (informational; not separately required)

| Job | Family | Notes |
|---|---|---|
| `boot-gate` | preflight: `bootgate boot` over the required repository files | the exact `name=path` set is pinned by `internal/ciworkflow`; there is no policy bundle, so none is required |
| `bootstrap-eval` | all-family clean-clone eval (TASK-0001) | see overlap below |
| `go-checks` | Go: gofmt, vet, test over all workspaces | |
| `rust-checks` | Rust: fmt, clippy, test over `rust/` | no Rust tests exist yet |
| `security` | gitleaks tree and history, run through the scan gate | install and scans driven by `control-plane/cmd/securityscan` |
| `vendor-integrity` | `vendorpin verify -all` | also fails a PROVENANCE.md outside a registered tree |
| `docs-lint` | relative links and anchors in README, AGENTS, docs | README.md and AGENTS.md must exist |
| `shell-lint` | shellcheck (warning and above) on tracked `*.sh` | |
| `skills-verify` | skill library index | |
| `commit-subjects` | Conventional Commit subjects | pull_request only, by design |
| `promotion-guard` | `main` accepts only same-repo `develop` | pull_request only, by design |
| `eval-promotion` | SUB-0008.3: audit eval status promotions against the PR diff | pull_request only, by design; a forward transition, or a new entry at implemented or passing, requires `eval/index.json` and at least one listed eval file to change; a promotion-only diff, a promotion with no listed files, a backwards status and a git or index error all fail; added in PR #17 |
| `policy-delta` | placeholder: SKIP while no `policy/` exists | reported, not required; D5 dated bounded deferral until TASK-0023 activation gate (see below) |
| `terminology-lint` | banned synonyms for glossary terms in identifiers, schema names and event names (`cmd/termlint`, table `contexts/terminology.tsv`) | reported, not required; prints SKIP today because the platform roots hold stubs; lexical matching only; never run on GitHub yet |
| `reproducible-build` | ubuntu + macos matrix: two clean kernel builds per runner | SUB-0001.4; fixed linux/amd64 target; uploads one record per runner (`runner`, `commit`, `target`, `sha256`), written only after the two local builds agree; first passed on PR #11 (2026-12-13), for the empty kernel stub only |
| `cross-runner-compare` | compares the per-runner kernel records | requires exactly one `ubuntu-latest` and one `macos-latest` record, all at the expected commit (`GITHUB_SHA`) and `linux/amd64` target, with equal hashes; a duplicate or missing runner, wrong commit/target, different hash, or empty/malformed record fails; first passed on PR #11 (2026-12-13), for the empty kernel stub only |

## Known limits

- **Policy-delta deferral (D5, 2026-12-16).** The bootstrap-only `policy-delta` SKIP is accepted as a dated,
  scope-limited deferral only while no executable policy bundle exists. Its activation gate is TASK-0023; no
  production policy/bundle path or signing workflow may proceed without the real policy-delta check. Until then
  `policy-delta` stays reported-only and fails if `policy/` appears.
- **Overlap (SUB-0006.1 "only go-checks").** `bootstrap-eval` (TASK-0001) is a clean-clone, all-family eval. It runs
  `go build/vet/test` (overlaps `go-checks`), `cargo build/test` (overlaps `rust-checks`),
  `vendorpin verify -all` and the vendor eval (overlaps `vendor-integrity`), `doclint` (overlaps `docs-lint`), the
  gate eval and the ci.yml shape test (new here), the skill-index tests and the commit-subject checks. A deliberate Go
  vet failure therefore fails `go-checks` and `bootstrap-eval`, and a broken doc link fails `docs-lint` and `bootstrap-eval`.
  **D7 owner ruling (2026-12-16):** accept the documented overlap with a ban on redundant-only failure; record
  `policy-delta` separately from required checks consistently with D5. Slimming `bootstrap-eval` to remove the overlap
  is not done.
- `security` is driven by `control-plane/cmd/securityscan` (Go), and the workflow step is a thin call. The command
  downloads gitleaks v8.28.0, and refuses a non-200 response, a truncated or oversized body, a checksum mismatch, and an
  unsafe or missing archive member before anything is extracted or executed; it then runs both scans through the scan
  gate. The pinned version, URL and sha256 live in that command. The pinned checksum came from the same release channel,
  so this gives integrity, not authenticity (same limitation as NeuroStrata issue #750). The scan gate blocks on a
  non-zero gitleaks exit or unparsable report; it does not interpret findings itself.
- **Gate self-probe.** Before installing anything, `securityscan` probes the gate twice and requires its exact contract
  on stdout: an empty gate must print `FAIL: boot gate: no checks given (an empty gate proves nothing)` and exit 1, and
  a present blob must print `PASS: <name>` and `OK: boot gate (1 checks)` and exit 0. A gate that is silent, inert
  (always exit 0) or imitates only one line is refused, and nothing is downloaded. This is a liveness check, not an
  honesty proof: a hostile gate binary that prints exactly those lines and then ignores the scans would still pass it.
  The probe's expected strings are pinned by a test that compiles the real `bootgate` and probes it through
  `checkGate` with the gate path resolved the same way `run()` does, so a wording or path-resolution change fails the
  build instead of weakening the probe.
- Every action in `ci.yml` is pinned to a full commit SHA, with its release version in an inline comment.
  Every checkout sets `persist-credentials: false`, so checkout does not leave its Git credential for later steps.
- The Rust toolchain is pinned by the root `rust-toolchain.toml` (1.100.1); moving the pin can surface new clippy lints in `rust-checks`.
- `shell-lint` uses the shellcheck preinstalled on `ubuntu-latest` (version not pinned).
- `internal/ciworkflow` checks the text shape of `ci.yml` only, with no YAML parser. The `security` job is compared as
  a whole block against an expected block held in the checker: blank lines and full-line comments are ignored, inline
  comments are not, so an added step, key, flag, quoted key, flow mapping or change to an inline comment fails. Every non-indented,
  non-comment line of the workflow must be one of the top-level keys `ci.yml` uses (`name`, `on`, `permissions`,
  `jobs`), each exactly once, so a workflow-level `env:` or `defaults:`, a quoted key, a flow mapping at column 0 or a
  duplicate key is rejected. The other jobs keep their per-line checks (pinned actions, timeouts, conditions,
  toolchain purity, error swallowing, and so on). Only `reproducible-build` may carry a matrix: its strategy block
  (exactly `os: [ubuntu-latest, macos-latest]`) and `runs-on: ${{ matrix.os }}` are compared exactly, and every other
  job must be `runs-on: ubuntu-latest` with no strategy.
  A text check does not prove what GitHub executes: it cannot prove that a step runs, that the binaries behave, or
  that GitHub honours the YAML.
  The workflow has run on GitHub: PR #9 passed all 12 jobs, including the `ci-required` aggregate (its log shows PASS
  for the ten required jobs and `SKIP: policy-delta: reported only`), and on 2026-12-13 all 15 jobs passed on PR #11,
  including `ci-required`. On 2026-12-16 a throwaway PR (#18, closed unmerged) with a deliberately broken docs link saw
  `docs-lint` fail, `ci-required` fail, and `mergeStateStatus` BLOCKED; immediately after opening, with no checks
  reported yet, `mergeStateStatus` was also BLOCKED by the required `ci-required` context. Still unproven on GitHub:
  end-to-end blocking when a required context never reports after a workflow stalls.
