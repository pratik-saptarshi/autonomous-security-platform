package ciworkflow

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Text-level checks of ci.yml (no YAML library on purpose: stdlib only). They
// verify the shape of the file, not what GitHub does with it.

var requiredJobs = []string{
	"bootstrap-eval", "commit-subjects", "promotion-guard", "skills-verify",
	"go-checks", "rust-checks", "security", "vendor-integrity", "docs-lint", "shell-lint", "policy-delta",
}

// PR-only by design (they need the PR's base/head); every other job runs on push and pull_request.
var prOnlyJobs = map[string]bool{"commit-subjects": true, "promotion-guard": true}

const prOnlyIf = "if: github.event_name == 'pull_request'"

var allowedUses = map[string]bool{"actions/checkout@v4": true, "actions/setup-go@v5": true}

const (
	gitleaksVersion = "8.28.0"
	gitleaksSHA256  = "a65b5253807a68ac0cafa4414031fd740aeb55f54fb7e55f386acb52e6a840eb"
)

// every job must contain all of these (what makes it that family's check)
var mustContain = map[string][]string{
	"bootstrap-eval":   {"scripts/eval/bootstrap.sh"},
	"commit-subjects":  {"scripts/ci/commit-subjects.sh"},
	"promotion-guard":  {"ciguard promotion"},
	"skills-verify":    {"go run ./cmd/skillindex verify"},
	"go-checks":        {"gofmt", "go vet", "go test"},
	"rust-checks":      {"cargo fmt", "cargo clippy", "cargo test"},
	"security":         {"gitleaks", "sha256sum -c"},
	"vendor-integrity": {"go run ./cmd/vendorpin verify -all"},
	"docs-lint":        {"go run ./cmd/doclint"},
	"shell-lint":       {"shellcheck"},
	"policy-delta":     {"scripts/ci/bootgate.sh notrun policy-delta"},
}

// a failure must be attributable to exactly one toolchain: these tools may not appear in the job
var mustNotContain = map[string][]string{
	"go-checks":        {"cargo", "shellcheck", "gitleaks"},
	"rust-checks":      {"go ", "setup-go", "shellcheck", "gitleaks"},
	"security":         {"go ", "setup-go", "cargo", "shellcheck"},
	"vendor-integrity": {"cargo", "shellcheck", "gitleaks", "go vet", "go test", "gofmt"},
	"docs-lint":        {"cargo", "shellcheck", "gitleaks", "vendorpin", "go vet", "go test", "gofmt"},
	"shell-lint":       {"go ", "setup-go", "cargo", "gitleaks"},
	"policy-delta":     {"cargo", "shellcheck", "gitleaks", "PASS", "OK:"},
}

var (
	jobHeader  = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*$`)
	usesLine   = regexp.MustCompile(`^\s*-?\s*uses:\s*(\S+)`)
	orTrue     = regexp.MustCompile(`\|\|\s*(true|:|exit\s+0)\b`)
	pipeToSh   = regexp.MustCompile(`\|\s*(sudo\s+)?(ba|z)?sh\b`)
	hex64      = regexp.MustCompile(`\b[0-9a-f]{64}\b`)
	xargsNoRun = regexp.MustCompile(`xargs\s[^|\n]*(-r\b|--no-run-if-empty)`)
)

type job struct{ id, body string }

func parseJobs(text string) (jobs []job, problems []string) {
	lines := strings.Split(text, "\n")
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
	for _, l := range lines {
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

func checkWorkflow(text string) []string {
	jobs, problems := parseJobs(text)
	add := func(f string, a ...any) { problems = append(problems, strings.TrimSpace(sprintf(f, a...))) }

	count := map[string]int{}
	byID := map[string]job{}
	for _, j := range jobs {
		count[j.id]++
		byID[j.id] = j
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

	// triggers and permissions unchanged
	for _, want := range []string{
		"on:\n  push:\n    branches: [develop, main]\n  pull_request:\n    branches: [develop, main]\n",
		"permissions:\n  contents: read\n",
	} {
		if !strings.Contains(text, want) {
			add("trigger/permissions block weakened or changed: %q missing", strings.SplitN(want, "\n", 2)[0])
		}
	}
	for _, bad := range []string{"pull_request_target", "contents: write", "id-token", "secrets."} {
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
		if !strings.Contains(j.body, "runs-on: ubuntu-latest") {
			add("job %s: runs-on must be ubuntu-latest", j.id)
		}
		for _, l := range strings.Split(j.body, "\n") {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "if:") || strings.HasPrefix(t, "- if:") {
				if !(prOnlyJobs[j.id] && t == prOnlyIf && strings.HasPrefix(l, "    if:")) {
					add("job %s: if: condition could skip a required job: %q", j.id, t)
				}
			}
			if m := usesLine.FindStringSubmatch(l); m != nil && !allowedUses[m[1]] {
				add("job %s: action %s is not in the pinned allowlist", j.id, m[1])
			}
		}
		if prOnlyJobs[j.id] && !strings.Contains("\n"+j.body, "\n    "+prOnlyIf+"\n") {
			add("job %s: must carry the explicit PR-only condition", j.id)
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
		if (strings.Contains(j.body, "curl ") || strings.Contains(j.body, "wget ")) && !strings.Contains(j.body, "sha256sum -c") {
			add("job %s: downloads without a sha256sum -c check", j.id)
		}
		if pipeToSh.MatchString(j.body) {
			add("job %s: pipes into a shell", j.id)
		}
	}

	if sec, ok := byID["security"]; ok {
		if !strings.Contains(sec.body, "gitleaks/releases/download/v"+gitleaksVersion+"/gitleaks_"+gitleaksVersion+"_linux_x64.tar.gz") {
			add("job security: gitleaks release URL is not pinned to v%s", gitleaksVersion)
		}
		if !strings.Contains(sec.body, gitleaksSHA256+"  ") {
			add("job security: pinned sha256 of the gitleaks archive missing or changed")
		}
		for _, h := range hex64.FindAllString(sec.body, -1) {
			if h != gitleaksSHA256 {
				add("job security: unexpected 64-hex value %s", h)
			}
		}
		ck, tar := strings.Index(sec.body, "sha256sum -c"), strings.Index(sec.body, "tar ")
		if ck < 0 || tar < 0 || ck > tar {
			add("job security: the checksum must be verified before the archive is extracted")
		}
		if !strings.Contains(sec.body, "fetch-depth: 0") {
			add("job security: needs full history for the git scan (fetch-depth: 0)")
		}
	}
	if sh, ok := byID["shell-lint"]; ok {
		if xargsNoRun.MatchString(sh.body) {
			add("job shell-lint: xargs -r would pass vacuously on an empty file list")
		}
		if !strings.Contains(sh.body, "git ls-files -z '*.sh'") {
			add("job shell-lint: must lint git ls-files -z '*.sh'")
		}
	}
	return problems
}

func sprintf(f string, a ...any) string { return strings.TrimSpace(fmt.Sprintf(f, a...)) }

func realWorkflow(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, ".github", "workflows", "ci.yml")
	// no symlinks anywhere on the path below the repo root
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
	b, err := os.ReadFile(p)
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

// Each mutant is a deliberate defect; the checker must name the specific reason.
func TestCheckerCatchesMutants(t *testing.T) {
	base := realWorkflow(t)
	if p := checkWorkflow(base); len(p) != 0 {
		t.Fatalf("mutation tests need a clean base workflow: %v", p)
	}
	rep := func(old, new string) func(string) string {
		return func(s string) string {
			if strings.Count(s, old) < 1 {
				t.Fatalf("mutation anchor %q not found", old)
			}
			return strings.Replace(s, old, new, 1)
		}
	}
	cases := []struct {
		name   string
		mutate func(string) string
		want   string
	}{
		{"required job renamed away", rep("\n  shell-lint:\n", "\n  shell-lintx:\n"), "missing job shell-lint"},
		{"duplicate job", func(s string) string { return s + "\n  docs-lint:\n    runs-on: ubuntu-latest\n" }, "duplicate job id docs-lint"},
		{"continue-on-error", rep("  go-checks:\n    runs-on: ubuntu-latest\n", "  go-checks:\n    runs-on: ubuntu-latest\n    continue-on-error: true\n"), "continue-on-error is forbidden"},
		{"or true", rep("go vet", "go vet || true #"), "|| true"},
		{"if skips go-checks", rep("  go-checks:\n    runs-on: ubuntu-latest\n", "  go-checks:\n    if: github.ref == 'refs/heads/main'\n    runs-on: ubuntu-latest\n"), "job go-checks: if: condition could skip"},
		{"step-level if", rep("      - run: go run ./cmd/doclint", "      - if: always()\n        run: go run ./cmd/doclint"), "job docs-lint: if: condition could skip"},
		{"pr-only condition removed", rep("    if: github.event_name == 'pull_request'\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@v4\n        with:\n          fetch-depth: 0", "    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@v4\n        with:\n          fetch-depth: 0"), "job commit-subjects: must carry the explicit PR-only condition"},
		{"checksum check removed", rep("sha256sum -c", "sha256sum"), "lacks \"sha256sum -c\""},
		{"checksum value changed", rep(gitleaksSHA256, strings.Repeat("0", 64)), "pinned sha256 of the gitleaks archive missing or changed"},
		{"version unpinned", rep("download/v"+gitleaksVersion, "download/latest"), "not pinned to v"},
		{"pipe to shell", rep("tar ", "echo x | sh; tar "), "pipes into a shell"},
		{"unlisted action", rep("actions/setup-go@v5", "evil/setup@v1"), "not in the pinned allowlist"},
		{"floating action ref", rep("actions/checkout@v4", "actions/checkout@main"), "not in the pinned allowlist"},
		{"cargo inside go-checks", rep("go vet", "cargo build; go vet"), "job go-checks: mixes toolchains: contains \"cargo\""},
		{"go inside rust-checks", rep("cargo fmt", "go version; cargo fmt"), "job rust-checks: mixes toolchains"},
		{"push trigger weakened", rep("  push:\n    branches: [develop, main]\n", "  push:\n    branches: [main]\n"), "trigger/permissions block weakened"},
		{"write permission", rep("contents: read", "contents: write"), "forbidden construct \"contents: write\""},
		{"pull_request_target", rep("  pull_request:\n", "  pull_request_target:\n"), "forbidden construct \"pull_request_target\""},
		{"policy-delta claims PASS", rep("scripts/ci/bootgate.sh notrun policy-delta", "echo PASS && scripts/ci/bootgate.sh notrun policy-delta"), "job policy-delta: mixes toolchains: contains \"PASS\""},
		{"xargs -r", rep("xargs -0 shellcheck", "xargs -r -0 shellcheck"), "xargs -r would pass vacuously"},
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
