package modelcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TASK-0096 Part A: defects carried from the TASK-0080 re-review (S1, M10,
// R1, L1). Names start with TestGlossaryCompleteness so the registered
// runner of eval/model/glossary-completeness runs them.

const evSharpeningRow = "| Attestation | Bare use in the cards is ambiguous; only the Coverage Attestation is defined here. |"

// S1: a pipe-prefixed line that is not part of a recognised table is stray text.
func TestGlossaryCompletenessStrayPipeLines(t *testing.T) {
	const hidden = "| config.yaml in Trivy |"
	cases := []struct {
		name string
		mut  func(t *testing.T, m string) string
	}{
		{"between two sections", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "\n\n## Context terms", "\n\n"+hidden+"\n\n## Context terms")
		}},
		{"at the end of the file after a blank line", func(t *testing.T, m string) string {
			return m + "\n" + hidden + "\n"
		}},
		{"under the context statement before the first heading", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "\n\n## Canonical terms", "\n\n"+hidden+"\n\n## Canonical terms")
		}},
		{"between a heading and its table", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "## Context terms\n\n", "## Context terms\n\n"+hidden+"\n\n")
		}},
		{"a table-looking pair without a separator row", func(t *testing.T, m string) string {
			return m + "\n| a | b |\n| c | d |\n"
		}},
		{"a pipe line with leading spaces", func(t *testing.T, m string) string {
			return m + "\n   " + hidden + "\n"
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := fixtureGlossarySpec(t)
			f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string { return c.mut(t, m) })
			errs := CheckGlossaries(f, s)
			if !errsContain(errs, "unexpected text outside the tables") {
				t.Fatalf("a pipe line outside any table was accepted: %v", errs)
			}
		})
	}
	t.Run("the hidden implementation detail is named", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string { return m + "\n" + hidden + "\n" })
		if errs := CheckGlossaries(f, s); !errsContain(errs, `implementation detail in unexpected text: file name "config.yaml"`) {
			t.Fatalf("want the file name reported, got %v", errs)
		}
	})
	t.Run("the real glossaries still pass", func(t *testing.T) {
		spec, err := LoadGlossarySpec(repoFile(t, planPath), repoFile(t, breakdownPath), repoFile(t, mapPath))
		if err != nil {
			t.Fatal(err)
		}
		files := map[string][]byte{}
		for _, c := range spec.Contexts {
			b, err := os.ReadFile(filepath.Join("..", "..", c.Path))
			if err != nil {
				t.Fatal(err)
			}
			files[c.Path] = b
		}
		if errs := CheckGlossaries(files, spec); len(errs) != 0 {
			t.Fatalf("real glossaries rejected: %v", errs)
		}
	})
}

// M10: the Term cell of a sharpening row is scanned for implementation detail.
// The guard exists; the test pins it so a mutant that scans the note only is killed.
func TestGlossaryCompletenessSharpeningTermScanned(t *testing.T) {
	cases := []struct{ name, row string }{
		{"file name in the term", "| Attestation in att.json | A plain note without any detail. |"},
		{"tool name in the term", "| Attestation for Trivy | A plain note without any detail. |"},
		{"code span in the term", "| Attestation `x` | A plain note without any detail. |"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := fixtureGlossarySpec(t)
			f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string {
				return replaceOnce(t, m, evSharpeningRow, evSharpeningRow+"\n"+c.row)
			})
			if errs := CheckGlossaries(f, s); !errsContain(errs, "implementation detail in sharpening entry") {
				t.Fatalf("an implementation detail in a sharpening row's term was not reported: %v", errs)
			}
		})
	}
}

// R1: the hyphenated spelling of Run record is the same term, in both tables.
func TestGlossaryCompletenessRunRecordSpellings(t *testing.T) {
	spellings := []string{"Run-record", "run-record", "RUN-RECORD", "Run_record", "Run - record", "run  record"}
	for _, sp := range spellings {
		t.Run("context term "+sp, func(t *testing.T) {
			s := fixtureGlossarySpec(t)
			f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string {
				return replaceOnce(t, m, "| Canonical Event Ledger |", "| "+sp+" | It is a receipt of a run. | Not a log. |\n| Canonical Event Ledger |")
			})
			if errs := CheckGlossaries(f, s); !errsContain(errs, `"Run record" must not be defined as a receipt`) {
				t.Fatalf("%q was not recognised as Run record: %v", sp, errs)
			}
		})
		t.Run("sharpening note "+sp, func(t *testing.T) {
			s := fixtureGlossarySpec(t)
			f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string {
				return replaceOnce(t, m, evSharpeningRow, evSharpeningRow+"\n| "+sp+" | The signed record of one gate evaluation. |")
			})
			if errs := CheckGlossaries(f, s); !errsContain(errs, `"Run record" must not be defined as a receipt`) {
				t.Fatalf("%q was not recognised as Run record: %v", sp, errs)
			}
		})
	}
	t.Run("an unrelated hyphenated term is not Run record", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string {
			return replaceOnce(t, m, evSharpeningRow, evSharpeningRow+"\n| Run-time note | A receipt is mentioned here. |")
		})
		if errsContain(CheckGlossaries(f, s), `"Run record" must not be defined as a receipt`) {
			t.Fatal("Run-time note was taken for Run record")
		}
	})
}

// L1: locked numbers inside the glossaries equal AGENTS.md section 3.
func realGlossariesAndAgents(t *testing.T) (map[string][]byte, []byte) {
	t.Helper()
	spec, err := LoadGlossarySpec(repoFile(t, planPath), repoFile(t, breakdownPath), repoFile(t, mapPath))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, c := range spec.Contexts {
		b, err := os.ReadFile(filepath.Join("..", "..", c.Path))
		if err != nil {
			t.Fatal(err)
		}
		files[c.Path] = b
	}
	return files, repoFile(t, "AGENTS.md")
}

func TestGlossaryCompletenessLockedNumbers(t *testing.T) {
	files, agents := realGlossariesAndAgents(t)
	t.Run("the real glossaries agree with AGENTS.md", func(t *testing.T) {
		if errs := CheckLockedNumbers(files, agents); len(errs) != 0 {
			t.Fatalf("%v", errs)
		}
	})
	mutate := func(t *testing.T, path, old, new string) map[string][]byte {
		t.Helper()
		out := map[string][]byte{}
		for k, v := range files {
			out[k] = v
		}
		src := string(files[path])
		if strings.Count(src, old) != 1 {
			t.Fatalf("%q occurs %d times in %s, want 1", old, strings.Count(src, old), path)
		}
		out[path] = []byte(strings.Replace(src, old, new, 1))
		return out
	}
	const ex, ev, po = "contexts/exception-domain/GLOSSARY.md", "contexts/evidence-domain/GLOSSARY.md", "contexts/policy-domain/GLOSSARY.md"
	glossaryCases := []struct{ name, path, old, new, want string }{
		{"budget total 15 to 16", ex, "at most 15 active in total", "at most 16 active in total", "locks 15"},
		{"budget critical 3 to 4", ex, "at most 3 active Critical or KEV", "at most 4 active Critical or KEV", "locks 3"},
		{"TTL critical 30 to 31", ex, "30 days for Critical or KEV", "31 days for Critical or KEV", "locks 30"},
		{"TTL other 90 to 91", ex, "90 days for High and below", "91 days for High and below", "locks 90"},
		{"emergency 72 to 73 hours", ex, "at most 72 hours", "at most 73 hours", "locks 72"},
		{"snapshot freshness four to five hours", po, "four hours for a snapshot", "five hours for a snapshot", "locks 4"},
		{"revocation feed fifteen to sixteen minutes", po, "fifteen minutes for the revocation feed", "sixteen minutes for the revocation feed", "locks 15"},
		{"retention three to four years", ev, "three years", "four years", "locks 3"},
		{"five outcomes to six", po, "there are exactly five", "there are exactly six", "locks 5"},
		{"revocation 15 to 16 minutes in a canonical row", ev, "(15 minutes)", "(16 minutes)", "locks 15"},
	}
	for _, c := range glossaryCases {
		t.Run(c.name, func(t *testing.T) {
			errs := CheckLockedNumbers(mutate(t, c.path, c.old, c.new), agents)
			if !errsContain(errs, c.path) || !errsContain(errs, c.want) {
				t.Fatalf("changing %q to %q went undetected or unnamed (want an error naming %s and %q): %v", c.old, c.new, c.path, c.want, errs)
			}
		})
	}
	agentCases := []struct{ name, old, new string }{
		{"AGENTS budget total 15 to 16", "≤15 total", "≤16 total"},
		{"AGENTS TTL 90d to 91d", "90d otherwise", "91d otherwise"},
		{"AGENTS emergency 72h to 71h", "≤72h", "≤71h"},
		{"AGENTS snapshot 4h to 5h", "snapshot freshness 4h", "snapshot freshness 5h"},
		{"AGENTS revocation 15 min to 10 min", "revocation feed 15 min", "revocation feed 10 min"},
		{"AGENTS retention 3 years to 5 years", "evidence retention 3 years", "evidence retention 5 years"},
		{"AGENTS outcome list loses one", "`INDETERMINATE 30`, ", ""},
	}
	for _, c := range agentCases {
		t.Run(c.name, func(t *testing.T) {
			if strings.Count(string(agents), c.old) != 1 {
				t.Fatalf("%q occurs %d times in AGENTS.md, want 1", c.old, strings.Count(string(agents), c.old))
			}
			a := strings.Replace(string(agents), c.old, c.new, 1)
			if errs := CheckLockedNumbers(files, []byte(a)); len(errs) == 0 {
				t.Fatalf("changing AGENTS.md %q to %q went undetected", c.old, c.new)
			}
		})
	}
	t.Run("a locked value dropped from a row fails closed", func(t *testing.T) {
		errs := CheckLockedNumbers(mutate(t, ex, "at most 15 active in total", "a limited number in total"), agents)
		if !errsContain(errs, ex) {
			t.Fatalf("a row that no longer states its locked number was accepted: %v", errs)
		}
	})
	t.Run("AGENTS.md without the locked values fails closed", func(t *testing.T) {
		for _, a := range []string{"", "# AGENTS\n\nNo section three here.\n"} {
			if errs := CheckLockedNumbers(files, []byte(a)); len(errs) == 0 {
				t.Fatalf("an AGENTS.md without locked numbers (%q) was accepted", a)
			}
		}
	})
	t.Run("an expected row missing from every glossary fails closed", func(t *testing.T) {
		out := map[string][]byte{}
		for k, v := range files {
			out[k] = []byte(strings.Replace(string(v), "| Retention |", "| Keeping |", 1))
		}
		if errs := CheckLockedNumbers(out, agents); len(errs) == 0 {
			t.Fatal("a missing Retention row was accepted")
		}
	})
}
