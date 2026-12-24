package ciworkflow

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This is a TEXT-SHAPE check of .github/workflows/ci.yml and nothing more. It
// uses no YAML parser (stdlib only) and models neither GitHub's expression
// evaluation, nor how GitHub treats skipped jobs, nor whether a step really runs.
// A workflow can pass every check here and still misbehave on GitHub; only a run
// on GitHub shows its behaviour.
//
// Permitted job-level conditions (every other `if:`, job- or step-level, fails):
//   - commit-subjects, promotion-guard, eval-promotion:
//     `if: github.event_name == 'pull_request'` (they need the PR base/head;
//     skipped on push by design)
//   - ci-required: `if: always() && github.event_name == 'pull_request'`
//     (the one aggregate context; it must run even when a needed job failed, and
//     only matters on PRs)

var requiredJobs = []string{
	"boot-gate",
	"bootstrap-eval", "commit-subjects", "promotion-guard", "eval-promotion", "skills-verify",
	"go-checks", "rust-checks", "security", "vendor-integrity", "docs-lint", "shell-lint", "policy-delta", "terminology-lint",
	"reproducible-build", "cross-runner-compare",
	"ci-required",
}

const aggregateJob = "ci-required"

// matrixJob is the one job that may run on more than one runner. SUB-0001.4
// asks for identical kernel artifact hashes from different runners, so it runs
// on ubuntu and macos; every other job stays on ubuntu-latest.
const matrixJob = "reproducible-build"

// reportedOnly lists jobs the aggregate reports but does not require until a real check exists.
var reportedOnly = []string{"policy-delta", "terminology-lint"}

func isReportedOnly(id string) bool {
	for _, r := range reportedOnly {
		if r == id {
			return true
		}
	}
	return false
}

const (
	prOnlyIf = "if: github.event_name == 'pull_request'"
	aggIf    = "if: always() && github.event_name == 'pull_request'"
)

var prOnlyJobs = map[string]bool{"commit-subjects": true, "promotion-guard": true, "eval-promotion": true}

const (
	checkoutPin    = "actions/checkout@11d5960a326750d5838078e36cf38b85af677262"
	setupGoPin     = "actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff"
	uploadPin      = "actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02"
	downloadPin    = "actions/download-artifact@d3f86a106a0bac45b974a628896c90dbdf5c8093"
	setupGoLine    = "      - uses: " + setupGoPin + " # v5.6.0\n"
	checkoutInputs = "        with:\n          persist-credentials: false"
	gitleaksSHA256 = "a65b5253807a68ac0cafa4414031fd740aeb55f54fb7e55f386acb52e6a840eb"
	gofmtLine      = `test -z "$out" || { echo "gofmt needed:"; echo "$out"; exit 1; }`
)

var allowedUses = map[string]bool{
	checkoutPin: true, setupGoPin: true, uploadPin: true, downloadPin: true,
}

// every job must contain all of these (what makes it that family's check)
var mustContain = map[string][]string{
	"boot-gate":       {"scripts/ci/bootgate.sh boot", "go build -trimpath -o bin/bootgate ./control-plane/cmd/bootgate"},
	"bootstrap-eval":  {"scripts/eval/record-verdict.sh", "bootstrap-verdict", "scripts/eval/apply-verdict.sh", uploadPin, "name: fuzz-crashers", "path: ${{ runner.temp }}/asp-fuzz-crashers", "if-no-files-found: ignore"},
	"commit-subjects": {"scripts/ci/commit-subjects.sh"},
	"promotion-guard": {"ciguard promotion"},
	"eval-promotion": {"fetch-depth: 0", "go build -trimpath -o bin/evalpromote ./cmd/evalpromote",
		`bin/evalpromote audit "$BASE_SHA" "$HEAD_SHA"`,
		"BASE_SHA: ${{ github.event.pull_request.base.sha }}",
		"HEAD_SHA: ${{ github.event.pull_request.head.sha }}"},
	"skills-verify":    {"go run ./cmd/skillindex verify"},
	"go-checks":        {"gofmt", "go vet", "go test", gofmtLine},
	"rust-checks":      {"cargo fmt", "cargo clippy", "cargo test", "-- -D warnings"},
	"security":         {"bin/securityscan"},
	"vendor-integrity": {"go run ./cmd/vendorpin verify -all"},
	"docs-lint":        {"go run ./cmd/doclint"},
	"shell-lint":       {"shellcheck"},
	"policy-delta":     {"scripts/ci/bootgate.sh notrun policy-delta"},
	"terminology-lint": {"go build -trimpath -o bin/termlint ./cmd/termlint", "scripts/ci/termlint.sh"},
	"reproducible-build": {"scripts/eval/reproducible_build.sh build", uploadPin,
		"path: ${{ runner.temp }}/repro/kernel.sha256", "if-no-files-found: error",
		"RUNNER_LABEL: ${{ matrix.os }}"},
	"cross-runner-compare": {"needs: reproducible-build", "scripts/eval/reproducible_build.sh compare", downloadPin},
	"ci-required":          {"scripts/ci/bootgate.sh needs", "NEEDS: ${{ toJSON(needs) }}", "go build -trimpath -o bin/bootgate ./control-plane/cmd/bootgate"},
}

// a failure must be attributable to exactly one toolchain: these tools may not appear in the job.
// security builds the Go gate binary that runs the scanner, so it may contain Go build steps.
var mustNotContain = map[string][]string{
	"boot-gate":            {"cargo", "shellcheck", "gitleaks", "go vet", "go test", "gofmt"},
	"go-checks":            {"cargo", "shellcheck", "gitleaks"},
	"rust-checks":          {"go ", "setup-go", "shellcheck", "gitleaks"},
	"eval-promotion":       {"cargo", "shellcheck", "gitleaks", "go vet", "go test", "gofmt"},
	"security":             {"cargo", "shellcheck", "go vet", "go test", "gofmt", "curl", "wget", "sha256sum", "tar "},
	"vendor-integrity":     {"cargo", "shellcheck", "gitleaks", "go vet", "go test", "gofmt"},
	"docs-lint":            {"cargo", "shellcheck", "gitleaks", "vendorpin", "go vet", "go test", "gofmt"},
	"shell-lint":           {"go ", "setup-go", "cargo", "gitleaks"},
	"policy-delta":         {"cargo", "shellcheck", "gitleaks", "PASS", "OK:"},
	"terminology-lint":     {"cargo", "shellcheck", "gitleaks", "go vet", "go test", "gofmt", "PASS", "OK:"},
	"reproducible-build":   {"cargo", "shellcheck", "gitleaks", "go vet", "go test", "gofmt"},
	"cross-runner-compare": {"cargo", "shellcheck", "gitleaks", "go vet", "go test", "gofmt"},
	"ci-required":          {"cargo", "shellcheck", "gitleaks"},
}

var (
	jobHeader   = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*$`)
	usesLine    = regexp.MustCompile(`^\s*-?\s*uses:\s*(\S+)`)
	orTrue      = regexp.MustCompile(`\|\|\s*(true|:|exit\s+0)\b`)
	pipeToSh    = regexp.MustCompile(`\|\s*(sudo\s+)?(ba|z)?sh\b`)
	xargsNoRun  = regexp.MustCompile(`xargs\s[^|\n]*(-r\b|--no-run-if-empty)`)
	runKey      = regexp.MustCompile(`^(\s*)(- )?run:\s*(.*)$`)
	needsLine   = regexp.MustCompile(`(?m)^    needs: \[([^\]]*)\]$`)
	timeoutLine = regexp.MustCompile(`(?m)^    timeout-minutes: ([0-9]+)$`)
	swallow     = regexp.MustCompile(`;\s*(true|:|exit\s+0)\b|\bset\s+\+e\b|\|\|\s*(echo|printf|:|true|exit\s+0)\b`)
	shellcheckL = regexp.MustCompile(`(?m)xargs -0 shellcheck( -S (warning|info|style))?$`)
)

// expectedSecurityJob is the whole security job exactly as it must appear.
// normalizeBlock drops blank lines and full-line comments. New steps, keys,
// flags, quoted keys, flow mappings and changes to inline comments require an
// explicit update to this block.
const expectedSecurityJob = `  security:
    runs-on: ubuntu-latest
    timeout-minutes: 20
    steps:
      - uses: ` + checkoutPin + ` # v4.4.0
` + checkoutInputs + `
          fetch-depth: 0
` + setupGoLine + `        with:
          go-version: "1.27.5"
      - name: Build the scan gate
        run: go build -trimpath -o bin/bootgate ./control-plane/cmd/bootgate
      - name: Build the security scanner driver
        run: go build -trimpath -o bin/securityscan ./control-plane/cmd/securityscan
      - name: gitleaks tree and history (through the scan gate)
        run: bin/securityscan -bootgate bin/bootgate -workdir "$RUNNER_TEMP"`

// allowedTopLevel is every top-level key ci.yml may use, each exactly once.
// A workflow-level env: or defaults:, a quoted key, a flow mapping or a
// duplicate changes what every step runs while the line-oriented checks still
// pass, so anything outside this list is a failure.
var allowedTopLevel = []string{"name", "on", "permissions", "jobs"}

// expectedBootFiles is every file the boot-gate job must require, by check
// name. Each is a real file that an existing job or gate reads; there is no
// policy bundle yet, so none is listed. A spec added, dropped, duplicated or
// re-pointed fails until this set and ci.yml change together.
var expectedBootFiles = map[string]string{
	"go-work":              "go.work",
	"root-go-mod":          "go.mod",
	"kernel-go-mod":        "kernel/go.mod",
	"control-plane-go-mod": "control-plane/go.mod",
	"gateway-go-mod":       "gateway/go.mod",
	"rust-manifest":        "rust/Cargo.toml",
	"rust-lockfile":        "rust/Cargo.lock",
	"rust-toolchain":       "rust-toolchain.toml",
	"ci-workflow":          ".github/workflows/ci.yml",
	"eval-index":           "eval/index.json",
	"corpus-manifest":      "testdata/manifest.json",
	"skills-manifest":      "skills/aep/MANIFEST.json",
	"readme":               "README.md",
	"agents":               "AGENTS.md",
}

// bootSpec matches one blob:NAME=PATH spec in the boot-gate job body. The
// path stops at whitespace or the shell line continuation.
var bootSpec = regexp.MustCompile(`blob:([a-z0-9][a-z0-9._-]*)=([^\s\\]+)`)

// checkBootFiles compares the boot specs in a job body with expectedBootFiles.
func checkBootFiles(body string) []string {
	var problems []string
	got := map[string][]string{}
	for _, m := range bootSpec.FindAllStringSubmatch(body, -1) {
		got[m[1]] = append(got[m[1]], m[2])
	}
	for name, want := range expectedBootFiles {
		paths := got[name]
		switch {
		case len(paths) == 0:
			problems = append(problems, fmt.Sprintf("job boot-gate: required file %s (%s) is not required", name, want))
		case len(paths) > 1:
			problems = append(problems, fmt.Sprintf("job boot-gate: required file %s appears %d times", name, len(paths)))
		case paths[0] != want:
			problems = append(problems, fmt.Sprintf("job boot-gate: required file %s points at %q, want %q", name, paths[0], want))
		}
		delete(got, name)
	}
	var extra []string
	for name := range got {
		extra = append(extra, name)
	}
	sort.Strings(extra)
	for _, name := range extra {
		problems = append(problems, fmt.Sprintf("job boot-gate: %s is required but is not in the expected set", name))
	}
	return problems
}

// checkBootstrapHandoff pins the ordered verdict handoff of the bootstrap-eval
// job: the eval's verdict is recorded first, the bounded artifact is uploaded
// next, and a mandatory final step applies the verdict. Without the recorded
// verdict the upload is skipped on failure by GitHub's default success()
// condition; without the final step a failed eval could leave the job green.
func checkBootstrapHandoff(body string) []string {
	var problems []string
	// Exact step lines, not substrings: a step that prints or comments a
	// command is not that command.
	recordLine := "        run: scripts/eval/record-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\"\n"
	applyLine := "        run: scripts/eval/apply-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\"\n"
	uploadLine := "      - uses: " + uploadPin + " # v4.6.2\n"
	record := strings.Index(body, recordLine)
	upload := strings.Index(body, uploadLine)
	apply := strings.Index(body, applyLine)
	switch {
	case record < 0:
		problems = append(problems, `job bootstrap-eval: lacks the exact invocation "scripts/eval/record-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\"" (the bootstrap verdict is not recorded)`)
	case upload < 0:
		problems = append(problems, "job bootstrap-eval: the fuzz crasher artifact is not uploaded")
	case apply < 0:
		problems = append(problems, `job bootstrap-eval: lacks the exact invocation "scripts/eval/apply-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\"" (the recorded bootstrap verdict is not applied)`)
	case !(record < upload && upload < apply):
		problems = append(problems, "job bootstrap-eval: verdict handoff out of order (record, upload, apply)")
	}
	if n := strings.Count(body, "name: fuzz-crashers"); n != 1 {
		problems = append(problems, fmt.Sprintf("job bootstrap-eval: %d fuzz crasher uploads, want exactly 1", n))
	}
	return problems
}

// normalizeBlock returns s's lines without blank lines and full-line comments.
// A line is a comment only when its first non-space character is '#'. Inline
// comments are kept and must match the expected block exactly. A real
// line that is commented out is therefore removed, not matched, and its
// absence fails the comparison.
func normalizeBlock(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// compareBlock reports the first difference between got and want, or the
// length difference when one is a prefix of the other.
func compareBlock(name string, got, want []string) []string {
	for i := 0; i < len(got) && i < len(want); i++ {
		if got[i] != want[i] {
			return []string{fmt.Sprintf("%s: block differs at line %d: got %q want %q (comments and blank lines are ignored; inline comments are not)",
				name, i+1, got[i], want[i])}
		}
	}
	if len(got) != len(want) {
		side, lines := "unexpected", got
		if len(got) < len(want) {
			side, lines = "missing", want
		}
		return []string{fmt.Sprintf("%s: block has %d lines, want %d: %s line %q",
			name, len(got), len(want), side, lines[len(got)])}
	}
	return nil
}

// checkTopLevel requires every non-indented, non-comment, non-blank line of
// the workflow to be one of allowedTopLevel, each exactly once. It is what
// rejects a workflow-level env: or defaults:, a quoted key, a flow mapping at
// column 0 and a duplicate key: YAML would honour them even though the per-job
// line checks never see them.
func checkTopLevel(text string) []string {
	var problems []string
	count := map[string]int{}
	for i, l := range strings.Split(text, "\n") {
		if l == "" || l[0] == ' ' || l[0] == '\t' {
			continue // blank, or indented content of a block
		}
		if t := strings.TrimSpace(l); t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		key, _, ok := strings.Cut(l, ":")
		if !ok {
			problems = append(problems, fmt.Sprintf("line %d: top-level line %q is not a key", i+1, l))
			continue
		}
		allowed := false
		for _, a := range allowedTopLevel {
			if key == a {
				allowed = true
				break
			}
		}
		if !allowed {
			problems = append(problems, fmt.Sprintf("line %d: top-level key %q is not allowed (allowed: %s)",
				i+1, key, strings.Join(allowedTopLevel, ", ")))
		}
		count[key]++
	}
	for _, k := range allowedTopLevel {
		switch n := count[k]; {
		case n == 0:
			problems = append(problems, fmt.Sprintf("top-level key %q is missing", k))
		case n > 1:
			problems = append(problems, fmt.Sprintf("top-level key %q appears %d times (each allowed key exactly once)", k, n))
		}
	}
	return problems
}

type job struct{ id, body string }

func parseJobs(text string) (jobs []job, problems []string) {
	in := false
	var cur *job
	var buf []string
	flush := func() {
		if cur != nil {
			cur.body = strings.Join(buf, "\n")
			jobs = append(jobs, *cur)
		}
		cur, buf = nil, nil
	}
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, "\t") {
			problems = append(problems, "tab character in workflow")
		}
		if !in {
			if l == "jobs:" {
				in = true
			}
			continue
		}
		if m := jobHeader.FindStringSubmatch(l); m != nil {
			flush()
			cur = &job{id: m[1]}
			continue
		}
		if cur != nil {
			buf = append(buf, l)
		}
	}
	flush()
	if !in {
		problems = append(problems, "no top-level jobs: section")
	}
	return
}

// runBodies returns the text of every run: value (inline or block scalar) in a job body.
func runBodies(body string) []string {
	lines := strings.Split(body, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		m := runKey.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		indent := len(m[1])
		if m[2] != "" {
			indent += 2
		}
		val := strings.TrimSpace(m[3])
		if strings.HasPrefix(val, "|") || strings.HasPrefix(val, ">") {
			var blk []string
			for i+1 < len(lines) {
				n := lines[i+1]
				if strings.TrimSpace(n) != "" && len(n)-len(strings.TrimLeft(n, " ")) <= indent {
					break
				}
				blk = append(blk, n)
				i++
			}
			out = append(out, strings.Join(blk, "\n"))
		} else {
			out = append(out, val)
		}
	}
	return out
}

func splitCSV(s string) []string {
	var r []string
	for _, p := range strings.Split(s, ",") {
		r = append(r, strings.TrimSpace(p))
	}
	return r
}

// checkPlainScalars targets one error that reached GitHub: an unquoted value
// holding ": " (or ending in ":") makes the whole workflow unparsable, so no job
// runs at all. It is not a YAML parser. It reads only "key: value" lines whose
// key is plain (letters, digits, "_", ".", "-"); quoted or templated keys, flow
// collections and tab indentation are out of its scope. Block scalar bodies are
// skipped.
func checkPlainScalars(text string) []string {
	var problems []string
	block := -1 // key indent of the open block scalar, or -1
	for i, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if block >= 0 && (trimmed == "" || indent > block) {
			continue
		}
		block = -1
		m := plainPairRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		value := m[2]
		if value[0] == '|' || value[0] == '>' {
			block = len(m[1])
			continue
		}
		if strings.ContainsRune("\"'[{&*#", rune(value[0])) {
			continue
		}
		value, _, _ = strings.Cut(value, " #")
		value = strings.TrimRight(value, " ")
		if strings.Contains(value, ": ") || strings.HasSuffix(value, ":") {
			problems = append(problems, fmt.Sprintf("line %d is not valid YAML: unquoted value %q holds a mapping colon", i+1, value))
		}
	}
	return problems
}

// plainPairRe splits "  - key: value" into the key's indent and the value.
var plainPairRe = regexp.MustCompile(`^( *(?:- )?)[A-Za-z0-9_.-]+: +(\S.*)$`)

func checkWorkflow(text string) []string {
	jobs, problems := parseJobs(text)
	problems = append(problems, checkTopLevel(text)...)
	problems = append(problems, checkPlainScalars(text)...)
	problems = append(problems, checkoutCredentialProblems(text)...)
	add := func(f string, a ...any) { problems = append(problems, fmt.Sprintf(f, a...)) }

	count := map[string]int{}
	byID := map[string]job{}
	var ids []string
	for _, j := range jobs {
		count[j.id]++
		byID[j.id] = j
		ids = append(ids, j.id)
	}
	for id, n := range count {
		if n > 1 {
			add("duplicate job id %s", id)
		}
	}
	for _, id := range requiredJobs {
		if count[id] == 0 {
			add("missing job %s", id)
		}
	}

	for _, want := range []string{
		"on:\n  push:\n    branches: [develop, main]\n  pull_request:\n    branches: [develop, main]\n",
		"permissions:\n  contents: read\n",
	} {
		if !strings.Contains(text, want) {
			add("trigger/permissions block weakened or changed: %q missing", strings.SplitN(want, "\n", 2)[0])
		}
	}
	for _, bad := range []string{"pull_request_target", "contents: write", "id-token", "secrets.", "write-all", "read-all"} {
		if strings.Contains(text, bad) {
			add("forbidden construct %q", bad)
		}
	}
	if strings.Contains(text, "continue-on-error") {
		add("continue-on-error is forbidden")
	}
	if orTrue.MatchString(text) {
		add("|| true (error swallowing) is forbidden")
	}

	for _, j := range jobs {
		body := "\n" + j.body
		if j.id == matrixJob {
			start := strings.Index(body, "\n    strategy:")
			end := strings.Index(body, "\n    runs-on:")
			if start < 0 || end < 0 || end < start {
				add("job %s: needs a strategy block followed by runs-on", j.id)
			} else if got := body[start+1 : end+1]; got != "    strategy:\n      matrix:\n        os: [ubuntu-latest, macos-latest]\n" {
				add("job %s: strategy must be exactly matrix.os = [ubuntu-latest, macos-latest], got %q", j.id, got)
			}
			if !strings.Contains(body, "\n    runs-on: ${{ matrix.os }}\n") {
				add("job %s: runs-on must be exactly ${{ matrix.os }}", j.id)
			}
		} else {
			if !strings.Contains(body, "\n    runs-on: ubuntu-latest\n") {
				add("job %s: runs-on must be ubuntu-latest", j.id)
			}
			if strings.Contains(j.body, "strategy:") || strings.Contains(j.body, "matrix.") {
				add("job %s: only %s may use a matrix strategy", j.id, matrixJob)
			}
		}
		if m := timeoutLine.FindStringSubmatch(j.body); m == nil {
			add("job %s: timeout-minutes missing (need an integer 1-60)", j.id)
		} else if n, _ := strconv.Atoi(m[1]); n < 1 || n > 60 {
			add("job %s: timeout-minutes %s out of range 1-60", j.id, m[1])
		}
		// job-level permissions: only the explicit least-privilege allowlist
		if i := strings.Index("\n"+j.body, "\n    permissions:"); i >= 0 {
			rest := strings.SplitN(("\n" + j.body)[i+1:], "\n", 3)
			if rest[0] != "    permissions:" || len(rest) < 2 || rest[1] != "      contents: read" {
				add("job %s: job-level permissions must be exactly 'contents: read'", j.id)
			}
		}
		wantIf := ""
		switch {
		case prOnlyJobs[j.id]:
			wantIf = prOnlyIf
		case j.id == aggregateJob:
			wantIf = aggIf
		}
		for _, l := range strings.Split(j.body, "\n") {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "if:") || strings.HasPrefix(t, "- if:") {
				if !(wantIf != "" && t == wantIf && strings.HasPrefix(l, "    if:")) {
					add("job %s: if: condition could skip a required job: %q", j.id, t)
				}
			}
			if m := usesLine.FindStringSubmatch(l); m != nil && !allowedUses[m[1]] {
				add("job %s: action %s is not in the pinned allowlist", j.id, m[1])
			}
		}
		if wantIf != "" && !strings.Contains("\n"+j.body, "\n    "+wantIf+"\n") {
			add("job %s: must carry the explicit condition %q", j.id, wantIf)
		}
		for _, s := range mustContain[j.id] {
			if !strings.Contains(j.body, s) {
				add("job %s: lacks %q", j.id, s)
			}
		}
		for _, s := range mustNotContain[j.id] {
			if regexp.MustCompile("(^|[^A-Za-z0-9_])" + regexp.QuoteMeta(s)).MatchString(j.body) {
				add("job %s: mixes toolchains: contains %q", j.id, s)
			}
		}
		for _, rb := range runBodies(j.body) {
			if strings.Contains(rb, "${{") {
				add("job %s: ${{ expression inside a run: body (pass it through env:)", j.id)
			}
			for _, l := range strings.Split(rb, "\n") {
				if swallow.MatchString(l) && !(strings.Contains(l, "||") && strings.Contains(l[strings.Index(l, "||"):], "exit 1")) {
					add("job %s: error swallowing in run: body: %q", j.id, strings.TrimSpace(l))
				}
			}
		}
		if (strings.Contains(j.body, "curl ") || strings.Contains(j.body, "wget ")) && !strings.Contains(j.body, "sha256sum -c") {
			add("job %s: downloads without a sha256sum -c check", j.id)
		}
		if pipeToSh.MatchString(j.body) {
			add("job %s: pipes into a shell", j.id)
		}
	}

	if sec, ok := byID["security"]; ok {
		// The whole job is compared, not hunted line by line: job-level
		// defaults: (a shell for every step), a step shell:, if: or
		// continue-on-error:, a quoted key, a flow mapping, a block scalar or an
		// inline comment all change what CI runs while the old pattern checks
		// still passed. This is still a TEXT check: it cannot prove a step
		// runs, that the binaries behave, or that GitHub honours the YAML.
		got := normalizeBlock("  security:\n" + sec.body)
		want := normalizeBlock(expectedSecurityJob)
		problems = append(problems, compareBlock("job security", got, want)...)
	}
	if bg, ok := byID["boot-gate"]; ok {
		problems = append(problems, checkBootFiles(bg.body)...)
	}
	if be, ok := byID["bootstrap-eval"]; ok {
		problems = append(problems, checkBootstrapHandoff(be.body)...)
	}
	if rc, ok := byID["rust-checks"]; ok {
		for _, bad := range []string{"-A ", "--allow", "--cap-lints", "RUSTFLAGS"} {
			if strings.Contains(rc.body, bad) {
				add("job rust-checks: clippy must not be weakened (%q)", bad)
			}
		}
	}
	if sh, ok := byID["shell-lint"]; ok {
		if xargsNoRun.MatchString(sh.body) {
			add("job shell-lint: xargs -r would pass vacuously on an empty file list")
		}
		if !strings.Contains(sh.body, "git ls-files -z '*.sh'") {
			add("job shell-lint: must lint git ls-files -z '*.sh'")
		}
		if !shellcheckL.MatchString(sh.body) {
			add("job shell-lint: shellcheck severity must stay at warning or stricter, with no exclusions")
		}
	}
	if agg, ok := byID[aggregateJob]; ok {
		var others []string
		for _, id := range ids {
			if id != aggregateJob {
				others = append(others, id)
			}
		}
		sort.Strings(others)
		m := needsLine.FindStringSubmatch(agg.body)
		if m == nil {
			add("job ci-required: needs: [...] list missing")
		} else if got := splitSorted(m[1]); strings.Join(got, ",") != strings.Join(others, ",") {
			add("job ci-required: needs %v must list exactly every other job %v", got, others)
		}
		req, rep := flagCSV(agg.body, "-required"), flagCSV(agg.body, "-reported")
		if strings.Join(rep, ",") != strings.Join(reportedOnly, ",") {
			add("job ci-required: -reported must be exactly %v, got %v", reportedOnly, rep)
		}
		var wantReq []string
		for _, id := range others {
			if !isReportedOnly(id) {
				wantReq = append(wantReq, id)
			}
		}
		sort.Strings(req)
		if strings.Join(req, ",") != strings.Join(wantReq, ",") {
			add("job ci-required: -required must be every job except the reported-only ones; want %v got %v", wantReq, req)
		}
	}
	return problems
}

func splitSorted(s string) []string {
	r := splitCSV(s)
	sort.Strings(r)
	return r
}

func flagCSV(body, flag string) []string {
	m := regexp.MustCompile(flag + ` ([a-z0-9,._-]+)`).FindStringSubmatch(body)
	if m == nil {
		return nil
	}
	return splitCSV(m[1])
}

func realWorkflow(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cur := root
	for _, c := range []string{".github", "workflows", "ci.yml"} {
		cur = filepath.Join(cur, c)
		fi, err := os.Lstat(cur)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			t.Fatalf("%s is a symlink", cur)
		}
	}
	b, err := os.ReadFile(cur)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRealWorkflowShape(t *testing.T) {
	if p := checkWorkflow(realWorkflow(t)); len(p) != 0 {
		t.Fatalf("ci.yml: %s", strings.Join(p, "\n  "))
	}
}

func TestActionsPinnedToCommitSHAs(t *testing.T) {
	commitRef := regexp.MustCompile(`@[0-9a-fA-F]{40}$`)
	for i, line := range strings.Split(realWorkflow(t), "\n") {
		if m := usesLine.FindStringSubmatch(line); m != nil && !commitRef.MatchString(m[1]) {
			t.Fatalf("ci.yml:%d: %s must use a full 40-hex commit SHA", i+1, m[1])
		}
	}
}

func TestCheckoutDoesNotPersistCredentials(t *testing.T) {
	if p := checkoutCredentialProblems(realWorkflow(t)); len(p) != 0 {
		t.Fatalf("ci.yml: %s", p[0])
	}
}

var checkoutStep = regexp.MustCompile(`(?m)^      (?:- |  )uses: actions/checkout@[^\n]+\n(?:^ {8,}[^\n]*\n)*`)

func checkoutCredentialProblems(text string) []string {
	steps := checkoutStep.FindAllString(strings.Join(normalizeBlock(text), "\n")+"\n", -1)
	if len(steps) == 0 {
		return []string{"no actions/checkout step in workflow"}
	}
	var problems []string
	// Compare the whole input block so duplicate or nested settings cannot
	// satisfy the check in place of the expected checkout input.
	for _, step := range steps {
		line, inputs, _ := strings.Cut(strings.TrimSuffix(step, "\n"), "\n")
		if inputs != checkoutInputs && inputs != checkoutInputs+"\n          fetch-depth: 0" {
			problems = append(problems, fmt.Sprintf("checkout must set with.persist-credentials: false: %q", strings.TrimSpace(line)))
		}
	}
	return problems
}

// The boot gate must run in CI over the real required files (T10). The GREEN
// commit wires it and moves the detail into checkWorkflow (mustContain and
// expectedBootFiles), where mutants cover each required spec.
func TestBootGateIsWired(t *testing.T) {
	if wf := realWorkflow(t); !strings.Contains(wf, "scripts/ci/bootgate.sh boot") {
		t.Fatalf("ci.yml does not run 'bootgate boot' over required files")
	}
}

// SUB-0001.4 asks for identical kernel artifact hashes from two clean builds on
// different runners. ci.yml must therefore run the per-runner build on ubuntu
// and macos and compare the uploaded hashes. This says nothing about whether
// they are identical: that has never run on GitHub, and reproducibility across
// runners is not verified until it does.
func TestCrossRunnerMatrixIsWired(t *testing.T) {
	wf := realWorkflow(t)
	for _, want := range []string{
		"os: [ubuntu-latest, macos-latest]",
		"runs-on: ${{ matrix.os }}",
		"RUNNER_LABEL: ${{ matrix.os }}",
		"scripts/eval/reproducible_build.sh build",
		"scripts/eval/reproducible_build.sh compare",
	} {
		if !strings.Contains(wf, want) {
			t.Fatalf("ci.yml is missing %q", want)
		}
	}
}

func mutator(t *testing.T) func(old, new string) func(string) string {
	return func(old, new string) func(string) string {
		return func(s string) string {
			if strings.Count(s, old) < 1 {
				t.Fatalf("mutation anchor %q not found", old)
			}
			return strings.Replace(s, old, new, 1)
		}
	}
}

// Each mutant is a deliberate defect; the checker must name the specific reason.
func TestCheckerCatchesMutants(t *testing.T) {
	base := realWorkflow(t)
	if p := checkWorkflow(base); len(p) != 0 {
		t.Fatalf("mutation tests need a clean base workflow: %v", p)
	}
	rep := mutator(t)
	gofmtHdr := "  go-checks:\n    runs-on: ubuntu-latest\n"
	evalHdr := "  eval-promotion:\n    " + prOnlyIf + "\n"
	replaceInEvalJob := func(old, new string) func(string) string {
		return func(s string) string {
			i := strings.Index(s, "  eval-promotion:\n")
			if i < 0 {
				return s
			}
			return s[:i] + strings.Replace(s[i:], old, new, 1)
		}
	}
	cases := []struct {
		name   string
		mutate func(string) string
		want   string
	}{
		{"unquoted step name holding a second colon", rep("      - run: go run ./cmd/doclint", "      - name: docs: links\n        run: go run ./cmd/doclint"), "is not valid YAML"},
		{"unquoted run command ending in a colon", rep("      - run: go run ./cmd/doclint", "      - run: go run ./cmd/doclint label:"), "is not valid YAML"},
		{"required job renamed away", rep("\n  shell-lint:\n", "\n  shell-lintx:\n"), "missing job shell-lint"},
		{"boot-gate: a required file dropped", rep(" blob:corpus-manifest=testdata/manifest.json", ""), "job boot-gate: required file corpus-manifest"},
		{"boot-gate: a required path changed", rep("blob:ci-workflow=.github/workflows/ci.yml", "blob:ci-workflow=.github/workflows/other.yml"), `job boot-gate: required file ci-workflow points at ".github/workflows/other.yml"`},
		{"boot-gate: an unexpected file added", rep("blob:agents=AGENTS.md", "blob:agents=AGENTS.md blob:extra=LICENSE"), "job boot-gate: extra is required but is not in the expected set"},
		{"boot-gate: a file required twice", rep("blob:readme=README.md", "blob:readme=README.md blob:readme=AGENTS.md"), "job boot-gate: required file readme appears 2 times"},
		{"boot-gate: boot invocation removed", rep("scripts/ci/bootgate.sh boot", "scripts/ci/bootgate.sh"), `job boot-gate: lacks "scripts/ci/bootgate.sh boot"`},
		{"matrix: a leg dropped", rep("        os: [ubuntu-latest, macos-latest]", "        os: [ubuntu-latest]"), "strategy must be exactly matrix.os"},
		{"matrix: runs-on not the matrix", rep("    runs-on: ${{ matrix.os }}", "    runs-on: ubuntu-latest"), "runs-on must be exactly ${{ matrix.os }}"},
		{"matrix: another job gains a strategy", rep(gofmtHdr, gofmtHdr+"    strategy:\n"), "only reproducible-build may use a matrix strategy"},
		{"matrix: upload step removed", func(s string) string {
			step := "      - uses: " + uploadPin + " # v4.6.2\n        with:\n          name: kernel-sha-${{ matrix.os }}\n          path: ${{ runner.temp }}/repro/kernel.sha256\n          if-no-files-found: error\n"
			return rep(step, "")(s)
		}, `job reproducible-build: lacks "actions/upload-artifact@`},
		{"bootstrap-eval: fuzz crasher artifact upload removed", func(s string) string {
			step := "      - uses: " + uploadPin + " # v4.6.2\n        with:\n          name: fuzz-crashers\n          path: ${{ runner.temp }}/asp-fuzz-crashers\n          if-no-files-found: ignore\n"
			return rep(step, "")(s)
		}, `job bootstrap-eval: lacks "name: fuzz-crashers"`},
		{"bootstrap-eval: verdict not recorded before the upload", func(s string) string {
			step := "      - name: bootstrap eval (verdict recorded)\n        run: scripts/eval/record-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\"\n"
			return rep(step, "      - run: scripts/eval/bootstrap.sh\n")(s)
		}, "the bootstrap verdict is not recorded"},
		{"bootstrap-eval: verdict path dropped from the record step", rep(`scripts/eval/record-verdict.sh "$RUNNER_TEMP/bootstrap-verdict"`, "scripts/eval/record-verdict.sh"), "lacks the exact invocation"},
		{"bootstrap-eval: upload before the verdict", func(s string) string {
			step := "      - uses: " + uploadPin + " # v4.6.2\n        with:\n          name: fuzz-crashers\n          path: ${{ runner.temp }}/asp-fuzz-crashers\n          if-no-files-found: ignore\n"
			s = strings.Replace(s, step, "", 1)
			anchor := "      - name: bootstrap eval (verdict recorded)\n"
			return strings.Replace(s, anchor, step+anchor, 1)
		}, "verdict handoff out of order"},
		{"bootstrap-eval: final verdict step removed", func(s string) string {
			step := "      - name: apply the bootstrap verdict\n        run: scripts/eval/apply-verdict.sh \"$RUNNER_TEMP/bootstrap-verdict\"\n"
			return rep(step, "")(s)
		}, "verdict is not applied"},
		{"bootstrap-eval: artifact upload made mandatory on green", rep("if-no-files-found: ignore", "if-no-files-found: error"), `lacks "if-no-files-found: ignore"`},
		{"bootstrap-eval: verdict error swallowed", rep(`run: scripts/eval/apply-verdict.sh "$RUNNER_TEMP/bootstrap-verdict"`, `run: scripts/eval/apply-verdict.sh "$RUNNER_TEMP/bootstrap-verdict" || true`), "error swallowing"},
		{"bootstrap-eval: apply command only printed", rep(`        run: scripts/eval/apply-verdict.sh "$RUNNER_TEMP/bootstrap-verdict"`, `        run: echo scripts/eval/apply-verdict.sh "$RUNNER_TEMP/bootstrap-verdict"`), "lacks the exact invocation"},
		{"bootstrap-eval: apply command only commented", rep(`        run: scripts/eval/apply-verdict.sh "$RUNNER_TEMP/bootstrap-verdict"`, `        # run: scripts/eval/apply-verdict.sh "$RUNNER_TEMP/bootstrap-verdict"`), "lacks the exact invocation"},
		{"matrix: runner label dropped", rep("        env:\n          RUNNER_LABEL: ${{ matrix.os }}\n", ""), `job reproducible-build: lacks "RUNNER_LABEL: ${{ matrix.os }}"`},
		{"compare: no need on the matrix", rep("    needs: reproducible-build\n", ""), `job cross-runner-compare: lacks "needs: reproducible-build"`},
		{"duplicate job", func(s string) string { return s + "\n  docs-lint:\n    runs-on: ubuntu-latest\n" }, "duplicate job id docs-lint"},
		{"continue-on-error", rep(gofmtHdr, gofmtHdr+"    continue-on-error: true\n"), "continue-on-error is forbidden"},
		{"or true", rep("go vet", "go vet || true #"), "|| true"},
		{"if skips go-checks", rep(gofmtHdr, "  go-checks:\n    if: github.ref == 'refs/heads/main'\n    runs-on: ubuntu-latest\n"), "job go-checks: if: condition could skip"},
		{"always() on go-checks", rep(gofmtHdr, "  go-checks:\n    if: always()\n    runs-on: ubuntu-latest\n"), "job go-checks: if: condition could skip"},
		{"step-level if", rep("      - run: go run ./cmd/doclint", "      - if: always()\n        run: go run ./cmd/doclint"), "job docs-lint: if: condition could skip"},
		{"pr-only condition removed", rep("    "+prOnlyIf+"\n", ""), "job commit-subjects: must carry the explicit condition"},
		{"eval-promotion: PR-only condition removed", rep(evalHdr, "  eval-promotion:\n"), "job eval-promotion: must carry the explicit condition"},
		{"eval-promotion: shallow checkout", replaceInEvalJob("          fetch-depth: 0\n", ""), `job eval-promotion: lacks "fetch-depth: 0"`},
		{"eval-promotion: audit command removed", replaceInEvalJob(`      - run: bin/evalpromote audit "$BASE_SHA" "$HEAD_SHA"`, "      - run: echo skipped"), "job eval-promotion: lacks"},
		{"eval-promotion: base SHA source changed", replaceInEvalJob("BASE_SHA: ${{ github.event.pull_request.base.sha }}", "BASE_SHA: ${{ github.sha }}"), "job eval-promotion: lacks"},
		{"aggregate: bare always()", rep(aggIf, "if: always()"), "job ci-required: if: condition could skip"},
		{"aggregate: success() condition", rep(aggIf, "if: success()"), "job ci-required: if: condition could skip"},
		{"aggregate: condition removed", rep("    "+aggIf+"\n", ""), "job ci-required: must carry the explicit condition"},
		{"aggregate: a job missing from needs", rep(", policy-delta,", ","), "job ci-required: needs"},
		{"aggregate: policy-delta required", rep("-reported policy-delta,terminology-lint", "-reported none"), "job ci-required: -reported must be exactly"},
		{"aggregate: a required job dropped", rep("-required boot-gate,", "-required "), "job ci-required: -required must be every job"},
		{"inline download reintroduced", rep("        run: bin/securityscan", "        run: curl -fsSL -o x https://example.invalid/a; bin/securityscan"), "job security: block differs"},
		{"checksum pin moved back into the workflow", rep("        run: bin/securityscan", "        run: echo \""+gitleaksSHA256+"  x\" | sha256sum -c -; bin/securityscan"), "job security: block differs"},
		{"driver build removed", rep("      - name: Build the security scanner driver\n        run: go build -trimpath -o bin/securityscan ./control-plane/cmd/securityscan\n", ""), "job security: block differs"},
		{"driver replaced by a raw scanner", rep("bin/securityscan -bootgate", "bin/gitleaks -bootgate"), "job security: block differs"},
		{"bootgate flag dropped", rep("-bootgate bin/bootgate ", ""), "job security: block differs"},
		{"driver gains a trailing override flag", rep(`run: bin/securityscan -bootgate bin/bootgate -workdir "$RUNNER_TEMP"`, `run: bin/securityscan -bootgate bin/bootgate -workdir "$RUNNER_TEMP" -url https://example.invalid/a`), "job security: block differs"},
		{"driver hidden behind a no-op prefix", rep("run: bin/securityscan", "run: : bin/securityscan"), "job security: block differs"},
		{"gate build step removed", rep("      - name: Build the scan gate\n        run: go build -trimpath -o bin/bootgate ./control-plane/cmd/bootgate\n", ""), "job security: block differs"},
		{"gate build replaced", rep("      - name: Build the scan gate\n        run: go build -trimpath -o bin/bootgate ./control-plane/cmd/bootgate", "      - name: Build the scan gate\n        run: go build -trimpath -o bin/bootgate ./control-plane/cmd/ciguard"), "job security: block differs"},
		{"driver build gains a flag", rep("go build -trimpath -o bin/securityscan ./control-plane/cmd/securityscan", "go build -trimpath -race -o bin/securityscan ./control-plane/cmd/securityscan"), "job security: block differs"},
		{"step-level env", rep("      - name: Build the scan gate\n", "      - name: Build the scan gate\n        env:\n          GOFLAGS: -mod=mod\n"), "job security: block differs"},
		{"step-level shell", rep("      - name: Build the scan gate\n", "      - name: Build the scan gate\n        shell: bash -x {0}\n"), "job security: block differs"},
		{"step-level if", rep("      - name: Build the scan gate\n", "      - name: Build the scan gate\n        if: always()\n"), "job security: block differs"},
		{"driver run as a literal block", rep(`        run: bin/securityscan -bootgate bin/bootgate -workdir "$RUNNER_TEMP"`, "        run: |\n          bin/securityscan -bootgate bin/bootgate -workdir \"$RUNNER_TEMP\""), "job security: block differs"},
		{"driver run as a folded block", rep(`        run: bin/securityscan -bootgate bin/bootgate -workdir "$RUNNER_TEMP"`, "        run: >\n          bin/securityscan -bootgate bin/bootgate -workdir \"$RUNNER_TEMP\""), "job security: block differs"},

		// Fix round 3: real YAML that changes what CI runs while the line
		// patterns above still pass. Each must be refused by the closed checks.
		{"job-level defaults flow mapping", rep("  security:\n    runs-on: ubuntu-latest\n", "  security:\n    defaults: {run: {shell: bash -x {0}}}\n    runs-on: ubuntu-latest\n"), "job security: block differs"},
		{"step-level continue-on-error", rep("      - name: Build the scan gate\n", "      - name: Build the scan gate\n        continue-on-error: true\n"), "continue-on-error is forbidden"},
		{"quoted step continue-on-error", rep("      - name: Build the scan gate\n", "      - name: Build the scan gate\n        \"continue-on-error\": true\n"), "job security: block differs"},
		{"step-level if false", rep("      - name: Build the scan gate\n", "      - name: Build the scan gate\n        if: false\n"), "job security: block differs"},
		{"quoted step if false", rep("      - name: Build the scan gate\n", "      - name: Build the scan gate\n        \"if\": false\n"), "job security: block differs"},
		{"flow-mapping step with", rep("      - name: Build the scan gate\n", "      - name: Build the scan gate\n        with: {fetch-depth: 0}\n"), "job security: block differs"},
		{"quoted step key", rep("      - name: Build the scan gate\n", "      - \"name\": Build the scan gate\n"), "job security: block differs"},
		{"inline comment in security", rep("  security:\n    runs-on: ubuntu-latest\n", "  security:\n    runs-on: ubuntu-latest # comment\n"), "job security: block differs"},
		{"commented-out real line", rep("  security:\n    runs-on: ubuntu-latest\n", "  security:\n    # runs-on: ubuntu-latest\n"), "job security: block differs"},
		{"workflow-level env", rep("permissions:\n  contents: read\n", "permissions:\n  contents: read\n\nenv:\n  GLOBAL: 1\n"), `top-level key "env" is not allowed`},
		{"workflow-level defaults", rep("permissions:\n  contents: read\n", "permissions:\n  contents: read\n\ndefaults:\n  run:\n    shell: bash\n"), `top-level key "defaults" is not allowed`},
		{"duplicate top-level key", rep("jobs:\n", "permissions:\n  contents: read\njobs:\n"), `top-level key "permissions" appears 2 times`},
		{"quoted top-level key", rep("permissions:\n  contents: read\n", "\"permissions\":\n  contents: read\n"), "top-level key"},
		{"unlisted action", rep(setupGoPin, "example/setup@"+strings.Repeat("a", 40)), "not in the pinned allowlist"},
		{"floating action ref", rep(checkoutPin, "actions/checkout@v4"), "not in the pinned allowlist"},
		{"checkout credential input removed", rep(checkoutInputs+"\n", ""), "checkout must set with.persist-credentials: false"},
		{"checkout credential input overridden", rep(checkoutInputs, checkoutInputs+"\n          persist-credentials: true"), "checkout must set with.persist-credentials: false"},
		{"cargo inside go-checks", rep("go vet", "cargo build; go vet"), "job go-checks: mixes toolchains: contains \"cargo\""},
		{"go inside rust-checks", rep("cargo fmt", "go version; cargo fmt"), "job rust-checks: mixes toolchains"},
		{"terminology-lint claims PASS", rep("scripts/ci/termlint.sh", "echo PASS && scripts/ci/termlint.sh"), "job terminology-lint: mixes toolchains: contains \"PASS\""},
		{"terminology-lint is counted as required", rep("-reported policy-delta,terminology-lint", "-reported policy-delta"), "job ci-required: -reported must be exactly"},
		{"terminology-lint dropped from needs", rep(", terminology-lint,", ","), "job ci-required: needs"},
		{"terminology-lint runs the binary without the shim", rep("scripts/ci/termlint.sh", "bin/termlint"), "job terminology-lint"},
		{"policy-delta claims PASS", rep("scripts/ci/bootgate.sh notrun policy-delta", "echo PASS && scripts/ci/bootgate.sh notrun policy-delta"), "job policy-delta: mixes toolchains: contains \"PASS\""},
		{"push trigger weakened", rep("  push:\n    branches: [develop, main]\n", "  push:\n    branches: [main]\n"), "trigger/permissions block weakened"},
		{"write permission", rep("contents: read", "contents: write"), "forbidden construct \"contents: write\""},
		{"write-all", rep(gofmtHdr, gofmtHdr+"    permissions: write-all\n"), "forbidden construct \"write-all\""},
		{"job permissions beyond allowlist", rep(gofmtHdr, gofmtHdr+"    permissions:\n      pull-requests: read\n"), "job go-checks: job-level permissions must be exactly"},
		{"pull_request_target", rep("  pull_request:\n", "  pull_request_target:\n"), "forbidden construct \"pull_request_target\""},
		{"xargs -r", rep("xargs -0 shellcheck", "xargs -r -0 shellcheck"), "xargs -r would pass vacuously"},
		{"expression in inline run", rep("      - run: go run ./cmd/doclint", "      - run: go run ./cmd/doclint ${{ github.head_ref }}"), "${{ expression inside a run: body"},
		{"expression in block run", rep(`test -z "$out" ||`, `echo ${{ github.actor }}; test -z "$out" ||`), "${{ expression inside a run: body"},
		{"clippy -A warnings", rep("-- -D warnings", "-- -A warnings"), "job rust-checks: clippy must not be weakened"},
		{"clippy allow flag", rep("-- -D warnings", "-- -D warnings -A clippy::all"), "job rust-checks: clippy must not be weakened"},
		{"shellcheck -S error", rep("shellcheck -S warning", "shellcheck -S error"), "shellcheck severity must stay"},
		{"shellcheck exclusion", rep("shellcheck -S warning", "shellcheck -S warning -e SC2086"), "shellcheck severity must stay"},
		{"swallow: ; true", rep("go vet ./...", "go vet ./... ; true"), "error swallowing in run: body"},
		{"swallow: || echo", rep("cargo test --locked", "cargo test --locked || echo ignored #"), "error swallowing in run: body"},
		{"swallow: set +e", rep("      - name: go vet\n        run: go vet", "      - name: go vet\n        run: set +e; go vet"), "error swallowing in run: body"},
		{"gofmt exit 1 removed", rep("; exit 1; }", "; }"), "job go-checks: lacks"},

		{"timeout removed", rep(gofmtHdr+"    timeout-minutes: 20\n", gofmtHdr), "job go-checks: timeout-minutes missing"},
		{"timeout too long", rep(gofmtHdr+"    timeout-minutes: 20\n", gofmtHdr+"    timeout-minutes: 360\n"), "job go-checks: timeout-minutes 360 out of range"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := checkWorkflow(c.mutate(base))
			for _, p := range got {
				if strings.Contains(p, c.want) {
					return
				}
			}
			t.Fatalf("no problem containing %q; got %q", c.want, got)
		})
	}
}

// Forms the checker must ACCEPT, so the forbidden-form tests above are not satisfied by blanket rejection.
func TestCheckerAcceptsPermittedForms(t *testing.T) {
	base := realWorkflow(t)
	rep := mutator(t)
	hdr := "  go-checks:\n    runs-on: ubuntu-latest\n"
	for name, m := range map[string]func(string) string{
		"unchanged":                                 func(s string) string { return s },
		"job permissions contents read":             rep(hdr, hdr+"    permissions:\n      contents: read\n"),
		"stricter shellcheck severity":              rep("shellcheck -S warning", "shellcheck -S style"),
		"${{ in env: is fine":                       rep(hdr, hdr+"    env:\n      X: ${{ github.sha }}\n"),
		"security full-line comment and blank line": rep("  security:\n    runs-on: ubuntu-latest\n", "  security:\n    # a comment is not a step\n\n    runs-on: ubuntu-latest\n"),
	} {
		if p := checkWorkflow(m(base)); len(p) != 0 {
			t.Errorf("%s: wrongly rejected: %v", name, p)
		}
	}
	// the permitted if: forms exist exactly where allowed
	if !strings.Contains(base, "    "+aggIf+"\n") || strings.Count(base, "    "+prOnlyIf+"\n") != len(prOnlyJobs) {
		t.Errorf("expected the aggregate condition once and one PR-only condition per PR-only job")
	}
}

// ---- fix round 2: degenerate input must fail, never pass by absence ----

func TestCheckerRejectsDegenerateInput(t *testing.T) {
	for name, text := range map[string]string{
		"empty":         "",
		"whitespace":    " \n\n",
		"jobs only":     "jobs:\n",
		"no jobs block": "name: ci\non:\n  push:\n",
	} {
		if p := checkWorkflow(text); len(p) == 0 {
			t.Errorf("%s: checker passed an empty or jobless workflow", name)
		}
	}
}

func TestCheckerCatchesEmptiedAggregateLists(t *testing.T) {
	base := realWorkflow(t)
	rep := mutator(t)
	needsRe := regexp.MustCompile(`(?m)^    needs: \[[^\]]*\]$`)
	reqRe := regexp.MustCompile(` -required [a-z0-9,._-]+`)
	for _, c := range []struct {
		name, text, want string
	}{
		{"needs emptied", needsRe.ReplaceAllString(base, "    needs: []"), "job ci-required: needs"},
		{"needs line removed", needsRe.ReplaceAllString(base, ""), "needs: [...] list missing"},
		{"required list removed", reqRe.ReplaceAllString(base, ""), "job ci-required: -required must be"},
		{"reported list removed", rep(" -reported policy-delta,terminology-lint", "")(base), "job ci-required: -reported must be exactly"},
		{"env NEEDS removed", rep("          NEEDS: ${{ toJSON(needs) }}\n", "")(base), "lacks"},
	} {
		got := checkWorkflow(c.text)
		found := false
		for _, p := range got {
			found = found || strings.Contains(p, c.want)
		}
		if !found {
			t.Errorf("%s: no problem containing %q; got %q", c.name, c.want, got)
		}
	}
}

// The verdict helper is the mandatory final step of bootstrap-eval: a failed
// bootstrap verdict must keep the job red, and a missing or invalid verdict
// must fail closed rather than passing.
func TestApplyVerdictScript(t *testing.T) {
	script := filepath.Join("..", "..", "scripts", "eval", "apply-verdict.sh")
	cases := []struct {
		name    string
		content string
		missing bool
		want    int
		wantOut string
	}{
		{"success", "0\n", false, 0, ""},
		{"failure is propagated", "7\n", false, 7, "exited 7"},
		{"two digits", "42\n", false, 42, "exited 42"},
		{"maximum", "255\n", false, 255, "exited 255"},
		{"missing verdict", "", true, 1, "missing"},
		{"empty verdict", "", false, 1, "invalid"},
		{"not a number", "x\n", false, 1, "invalid"},
		{"NUL byte after the digit", "0\x00\n", false, 1, "invalid"},
		{"two records", "0\n0\n", false, 1, "invalid"},
		{"negative", "-1\n", false, 1, "invalid"},
		{"out of range", "256\n", false, 1, "out of range"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := filepath.Join(t.TempDir(), "verdict")
			if !c.missing {
				if err := os.WriteFile(f, []byte(c.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			out, err := exec.Command("bash", script, f).CombinedOutput()
			code := 0
			if err != nil {
				ee, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatalf("run: %v", err)
				}
				code = ee.ExitCode()
			}
			if code != c.want {
				t.Fatalf("exit %d, want %d (output %q)", code, c.want, out)
			}
			if c.wantOut != "" && !strings.Contains(string(out), c.wantOut) {
				t.Fatalf("output %q lacks %q", out, c.wantOut)
			}
		})
	}
}

// runVerdictChain stages the real record/apply helpers around a synthetic
// bootstrap exit, so the failed-run export handoff is exercised end to end.
func runVerdictChain(t *testing.T, bootstrapExit int, mutateRecord func(string) string) (applyCode int, applyOut string) {
	t.Helper()
	repo := filepath.Join("..", "..")
	recordSrc, err := os.ReadFile(filepath.Join(repo, "scripts", "eval", "record-verdict.sh"))
	if err != nil {
		t.Fatal(err)
	}
	applySrc, err := os.ReadFile(filepath.Join(repo, "scripts", "eval", "apply-verdict.sh"))
	if err != nil {
		t.Fatal(err)
	}
	record := string(recordSrc)
	if mutateRecord != nil {
		record = mutateRecord(record)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "scripts", "eval"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"scripts/eval/bootstrap.sh":      fmt.Sprintf("#!/usr/bin/env bash\nexit %d\n", bootstrapExit),
		"scripts/eval/record-verdict.sh": record,
		"scripts/eval/apply-verdict.sh":  string(applySrc),
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	verdict := filepath.Join(root, "verdict")
	rec := exec.Command("bash", "scripts/eval/record-verdict.sh", verdict)
	rec.Dir = root
	if out, err := rec.CombinedOutput(); err != nil {
		t.Fatalf("record failed: %v (%s)", err, out)
	}
	app := exec.Command("bash", "scripts/eval/apply-verdict.sh", verdict)
	app.Dir = root
	out, err := app.CombinedOutput()
	if err == nil {
		return 0, string(out)
	}
	ee, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("apply: %v", err)
	}
	return ee.ExitCode(), string(out)
}

// TestVerdictHandoffPreservesFailure: a failed bootstrap is recorded exactly,
// exported (the record step succeeds), and applied so the job stays red. A
// mutation that records success instead of $? must be observable.
func TestVerdictHandoffPreservesFailure(t *testing.T) {
	if code, out := runVerdictChain(t, 7, nil); code != 7 || !strings.Contains(out, "exited 7") {
		t.Fatalf("failed bootstrap verdict = %d, %q; want 7", code, out)
	}
	if code, _ := runVerdictChain(t, 0, nil); code != 0 {
		t.Fatalf("successful bootstrap verdict = %d, want 0", code)
	}
	if code, _ := runVerdictChain(t, 7, func(s string) string {
		if !strings.Contains(s, "status=$?") {
			t.Fatalf("record helper no longer captures $?: %q", s)
		}
		return strings.Replace(s, "status=$?", "status=0", 1)
	}); code != 0 {
		t.Fatalf("mutation was not observable: apply exit %d, want 0", code)
	}
}
