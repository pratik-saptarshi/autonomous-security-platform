package modelcheck

import (
	"strings"
	"testing"
)

// TASK-0096 fix round 1. Names start with TestTerminologyLint so the registered
// runner runs them.

func sameExcludes(got []ExcludeEntry, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for i, w := range want {
		if got[i].Path != w || strings.TrimSpace(got[i].Reason) == "" {
			return false
		}
	}
	return true
}

// Finding 2: the grounding must ground the banned word, not just be real text.
func TestTerminologyLintGroundingMustContainTheBannedWord(t *testing.T) {
	cat := testCatalog()
	bad := []struct{ name, row, want string }{
		{"word unrelated to the quote", "zap\tFinding\tNot an \"alert\"", "does not occur in its grounding"},
		{"quote that is a single unrelated letter", "foo\tFinding\ta", "does not occur in its grounding"},
		{"phrase sharing no word with the quote", "tidal wave\tFinding\tNot an \"alert\"", "does not occur in its grounding"},
		{"second word of a phrase missing from the quote", "ignore zap\tException\tNot a suppression, mute, or ignore flag", "does not occur in its grounding"},
		{"signing digest: digest is not in the quote", "signing digest\tSignature\tNot a hash, and not a checksum", "does not occur in its grounding"},
		{"signing alone is not grounded by the exemption", "signing\tSignature\tNot a hash, and not a checksum", "does not occur in its grounding"},
		{"signing zap: the exemption does not cover the other word", "signing zap\tSignature\tNot a hash, and not a checksum", "does not occur in its grounding"},
		{"the exemption is for the word signing only", "verifying hash\tSignature\tNot a hash, and not a checksum", "does not occur in its grounding"},
	}
	for _, c := range bad {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseTermTable([]byte(tsvHeader+c.row+"\n"), cat)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an error containing %q, got %v", c.want, err)
			}
		})
	}
	good := []string{
		"alert\tFinding\tNot an \"alert\"",
		"alerts\tFinding\tNot an \"alert\"",                       // an inflection of a quoted word
		"signing hash\tSignature\tNot a hash, and not a checksum", // the one documented exemption: the qualifier "signing"
		"signing checksums\tSignature\tNot a hash, and not a checksum",
	}
	for _, row := range good {
		if _, err := ParseTermTable([]byte(tsvHeader+row+"\n"), cat); err != nil {
			t.Errorf("row %q refused: %v", row, err)
		}
	}
	t.Run("the table header comment states the rule", func(t *testing.T) {
		src := string(repoFile(t, "contexts/terminology.tsv"))
		if !strings.Contains(src, "must occur in the grounding") || !strings.Contains(src, "signing") {
			t.Fatal("contexts/terminology.tsv must state the grounding rule and the signing exemption in its comments")
		}
	})
}

// Finding 1: the exclusion boundary.
const excludeCfg = `{
  "version": 1,
  "table": "contexts/terminology.tsv",
  "roots": ["control-plane"],
  "exclude": [
    {"path": "control-plane/cmd/bootgate", "reason": "CI gate helper, not platform code"},
    {"path": "control-plane/cmd/ciguard", "reason": "CI gate helper, not platform code"}
  ],
  "eventCatalogues": [],
  "allowlist": []
}
`

func TestTerminologyLintExclusionBoundary(t *testing.T) {
	const bad = "package x\n\ntype AlertBox struct{}\n"
	out := runTree(t, map[string]string{
		cfgRel:                                     excludeCfg,
		"contexts/terminology.tsv":                 cleanTSV(),
		"control-plane/cmd/bootgate/main.go":       bad, // excluded
		"control-plane/cmd/bootgate/sub/deep/y.go": bad, // nested under an excluded directory stays excluded
		"control-plane/cmd/ciguard/main.go":        bad, // excluded
		"control-plane/cmd/bootgate2/main.go":      bad, // shares a prefix only: scanned
		"control-plane/cmd/other/main.go":          bad, // sibling: scanned
		"control-plane/cmd/bootgate.go":            bad, // a file that shares the prefix: scanned
		"control-plane/internal/x.go":              bad, // elsewhere in the root: scanned
	})
	if out.Status != TermFail {
		t.Fatalf("status = %s, want FAIL: %+v", out.Status, out)
	}
	joined := strings.Join(out.Findings, "\n")
	for _, want := range []string{"control-plane/cmd/bootgate2/main.go", "control-plane/cmd/other/main.go", "control-plane/cmd/bootgate.go", "control-plane/internal/x.go"} {
		if !strings.Contains(joined, want+":") {
			t.Errorf("%s was not scanned:\n%s", want, joined)
		}
	}
	for _, not := range []string{"control-plane/cmd/bootgate/main.go", "control-plane/cmd/bootgate/sub/deep/y.go", "control-plane/cmd/ciguard/main.go"} {
		if strings.Contains(joined, not+":") {
			t.Errorf("%s is excluded but was scanned:\n%s", not, joined)
		}
	}
	if len(out.Findings) != 4 {
		t.Errorf("want exactly 4 findings, got %d:\n%s", len(out.Findings), joined)
	}
}

// Finding 3b: the value of a range clause declares a name too.
func TestTerminologyLintRangeValueIsDeclared(t *testing.T) {
	tb := mustTable(t)
	for name, src := range map[string]string{
		"range value":     "package x\n\nfunc F(xs []int) {\n\tfor _, alertVal := range xs {\n\t\t_ = alertVal\n\t}\n}\n",
		"range key+value": "package x\n\nfunc F(xs []int) {\n\tfor i, alertVal := range xs {\n\t\t_, _ = i, alertVal\n\t}\n}\n",
	} {
		_, fs := LintGo("x/a.go", []byte(src), tb, nil)
		if len(fs) != 1 || !strings.Contains(fs[0].Message, "alert") {
			t.Errorf("%s: want one finding for alertVal, got %v", name, fs)
		}
	}
}

// An event catalogue below an excluded directory stays excluded (a directory
// that is skipped wholesale never reaches the per-file check, so only the
// catalogue path exercises the nested-prefix rule of the exclusion).
func TestTerminologyLintExcludedCatalogueStaysExcluded(t *testing.T) {
	cfg := strings.Replace(excludeCfg, `"eventCatalogues": []`, `"eventCatalogues": ["control-plane/cmd/bootgate/events.txt", "control-plane/cmd/bootgate2/events.txt"]`, 1)
	out := runTree(t, map[string]string{
		cfgRel:                                   cfg,
		"contexts/terminology.tsv":               cleanTSV(),
		"control-plane/cmd/bootgate/events.txt":  "AlertRaised\n",
		"control-plane/cmd/bootgate2/events.txt": "AlertRaised\n",
	})
	joined := strings.Join(out.Findings, "\n")
	if strings.Contains(joined, "bootgate/events.txt") {
		t.Errorf("a catalogue under an excluded directory was linted:\n%s", joined)
	}
	if !strings.Contains(joined, "bootgate2/events.txt:") {
		t.Errorf("a catalogue under a prefix-sharing sibling was not linted:\n%s", joined)
	}
}
