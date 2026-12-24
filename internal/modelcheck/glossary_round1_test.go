package modelcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fix round 1 (independent review findings F1, F2, F3, F4, F6, F9). Names
// start with TestGlossaryCompleteness so the registered runner runs them.

const evPath = "contexts/evidence-domain/GLOSSARY.md"

func lowerSpec(t *testing.T) *GlossarySpec {
	t.Helper()
	s := fixtureGlossarySpec(t)
	s.LowerMinCards = 3
	s.StopWords = map[string]bool{"title": true}
	return s
}

func TestGlossaryCompletenessStructureAndProse(t *testing.T) {
	cases := []struct {
		name string
		mut  func(t *testing.T, m string) string
		want []string
	}{
		{"prose with a file name, code span and tool name appended to the context sentence", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "identical in every glossary.", "identical in every glossary. See notes.md for `code` via SecObserve.")
		}, []string{"context statement must be exactly", "implementation detail"}},
		{"extra section with prose", func(t *testing.T, m string) string {
			return m + "\n## Implementation notes\n\nUses `x` and config.yaml.\n"
		}, []string{`unexpected heading "Implementation notes"`, "unexpected text outside the tables"}},
		{"free prose under a section heading", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "## Context terms\n\n", "## Context terms\n\nSome free prose here.\n\n")
		}, []string{"unexpected text outside the tables"}},
		{"code fence outside the tables", func(t *testing.T, m string) string {
			return m + "\n~~~\nrun it\n~~~\n"
		}, []string{"unexpected text outside the tables"}},
		{"second prose line before the first heading", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "\n\n## Canonical terms", "\n\nA second sentence.\n\n## Canonical terms")
		}, []string{"unexpected text outside the tables"}},
		{"title line wrong", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "# Glossary — Evidence Domain", "# Glossary of Evidence")
		}, []string{"title must be"}},
		{"no title line", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "# Glossary — Evidence Domain\n", "")
		}, []string{"title must be"}},
		{"belongs-to sentence differs in a letter", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "belongs to the Evidence Domain context.", "belongs to the Evidence Domain context!")
		}, []string{"must state that it belongs to"}},
		{"headings out of order", func(t *testing.T, m string) string {
			i, j := strings.Index(m, "## Context terms"), strings.Index(m, "## Sharpening notes")
			return m[:i] + m[j:] + "\n" + m[i:j]
		}, []string{"headings must be exactly"}},
		{"duplicate heading", func(t *testing.T, m string) string {
			return m + "\n## Sharpening notes\n\n| Term | Sharpening note |\n|---|---|\n"
		}, []string{"headings must be exactly"}},
		{"implementation detail in a term name", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| Canonical Event Ledger |", "| Canonical Event Ledger in ledger.json |")
		}, []string{"implementation detail"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := fixtureGlossarySpec(t)
			f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string { return c.mut(t, m) })
			errs := CheckGlossaries(f, s)
			if len(errs) == 0 {
				t.Fatal("defective glossary accepted")
			}
			for _, w := range c.want {
				if !errsContain(errs, w) {
					t.Errorf("want an error containing %q, got %v", w, errs)
				}
			}
		})
	}
}

// The reviewer's probes, replayed on the real evidence-domain glossary.
func TestGlossaryCompletenessRealFileProbes(t *testing.T) {
	plan, bd, mp := repoFile(t, planPath), repoFile(t, breakdownPath), repoFile(t, mapPath)
	spec, err := LoadGlossarySpec(plan, bd, mp)
	if err != nil {
		t.Fatal(err)
	}
	load := func() map[string][]byte {
		files := map[string][]byte{}
		for _, c := range spec.Contexts {
			b, err := os.ReadFile(filepath.Join("..", "..", c.Path))
			if err != nil {
				t.Fatal(err)
			}
			files[c.Path] = b
		}
		return files
	}
	if errs := CheckGlossaries(load(), spec); len(errs) != 0 {
		t.Fatalf("real glossaries rejected before probing: %v", errs)
	}
	probes := []struct {
		name string
		mut  func(t *testing.T, m string) string
		want string
	}{
		{"context sentence extended", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "identical in every glossary.", "identical in every glossary. Stored in notes.md via `code` and SecObserve.")
		}, "context statement must be exactly"},
		{"implementation notes section", func(t *testing.T, m string) string {
			return m + "\n## Implementation notes\n\nUses `x`.\n"
		}, `unexpected heading "Implementation notes"`},
		{"real Run record note edited to say receipt", func(t *testing.T, m string) string {
			i := strings.Index(m, "| Run record |")
			j := i + strings.Index(m[i:], "\n")
			return m[:i] + "| Run record | It is a receipt of a run. |" + m[j:]
		}, `"Run record" must not be defined as a receipt`},
	}
	for _, p := range probes {
		t.Run(p.name, func(t *testing.T) {
			files := load()
			files[evPath] = []byte(p.mut(t, string(files[evPath])))
			if errs := CheckGlossaries(files, spec); !errsContain(errs, p.want) {
				t.Errorf("want an error containing %q, got %v", p.want, errs)
			}
		})
	}
}

func TestGlossaryCompletenessSharpeningAndRunRecord(t *testing.T) {
	const att = "| Attestation | Bare use in the cards is ambiguous; only the Coverage Attestation is defined here. |"
	cases := []struct {
		name string
		mut  func(t *testing.T, m string) string
		want string
	}{
		{"sharpening row named Receipt", func(t *testing.T, m string) string {
			return replaceOnce(t, m, att, att+"\n| Receipt | A receipt is the run record. |")
		}, `sharpening note "Receipt" carries a canonical term's name`},
		{"sharpening row named Hard Floor", func(t *testing.T, m string) string {
			return replaceOnce(t, m, att, att+"\n| Hard Floor | A floor of some kind. |")
		}, `sharpening note "Hard Floor" carries a canonical term's name`},
		{"sharpening row named with a plural", func(t *testing.T, m string) string {
			return replaceOnce(t, m, att, att+"\n| findings | Many of them. |")
		}, `sharpening note "findings" carries a canonical term's name`},
		{"sharpening row named with the short form VEX", func(t *testing.T, m string) string {
			return replaceOnce(t, m, att, att+"\n| VEX | Short for the statement. |")
		}, `sharpening note "VEX" carries a canonical term's name`},
		{"sharpening Run record says receipt", func(t *testing.T, m string) string {
			return replaceOnce(t, m, att, att+"\n| Run record | It is a receipt of a run. |")
		}, `"Run record" must not be defined as a receipt`},
		{"sharpening Run record describes a signed gate evaluation", func(t *testing.T, m string) string {
			return replaceOnce(t, m, att, att+"\n| Run record | The signed record of one gate evaluation. |")
		}, `"Run record" must not be defined as a receipt`},
		{"context term Run record describes a signed gate evaluation", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| Canonical Event Ledger |", "| Run record | The signed record of one gate evaluation. | Not a log. |\n| Canonical Event Ledger |")
		}, `"Run record" must not be defined as a receipt`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := fixtureGlossarySpec(t)
			f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string { return c.mut(t, m) })
			if errs := CheckGlossaries(f, s); !errsContain(errs, c.want) {
				t.Errorf("want an error containing %q, got %v", c.want, errs)
			}
		})
	}
	t.Run("a Run record note that avoids both is accepted", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		f := gl(t, cleanGlossaries(t, s), "evidence-domain", func(m string) string {
			return replaceOnce(t, m, att, att+"\n| Run record | The record of one run of the platform. |")
		})
		if errs := CheckGlossaries(f, s); len(errs) != 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
	})
}

func TestGlossaryCompletenessLowercaseNet(t *testing.T) {
	t.Run("clean fixture passes at the lowered threshold", func(t *testing.T) {
		s := lowerSpec(t)
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); len(errs) != 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
	})
	t.Run("an unlisted lowercase word used in enough cards fails", func(t *testing.T) {
		s := lowerSpec(t)
		s.Cards = mustCards(t, fixtureCardsWith(" quibbleword"))
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); !errsContain(errs, `word "quibbleword" appears in 4 task cards`) {
			t.Errorf("want an uncovered-word error, got %v", errs)
		}
	})
	t.Run("below the threshold it is not flagged", func(t *testing.T) {
		s := lowerSpec(t)
		s.LowerMinCards = 5
		s.Cards = mustCards(t, fixtureCardsWith(" quibbleword"))
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); len(errs) != 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
	})
	t.Run("a word covered by a lexicon pattern is not flagged", func(t *testing.T) {
		s := lowerSpec(t)
		s.Cards = mustCards(t, fixtureCardsWith(" producers"))
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); len(errs) != 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
	})
	t.Run("a stop word is not flagged", func(t *testing.T) {
		s := lowerSpec(t)
		s.StopWords["quibbleword"] = true
		s.Cards = mustCards(t, fixtureCardsWith(" quibbleword"))
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); len(errs) != 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
	})
	t.Run("a reasoned exclusion passes, an unreasoned one fails", func(t *testing.T) {
		s := lowerSpec(t)
		s.Cards = mustCards(t, fixtureCardsWith(" quibbleword"))
		s.Excluded["quibbleword"] = ""
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); !errsContain(errs, `exclusion "quibbleword" has no reason`) {
			t.Errorf("want a no-reason error, got %v", errs)
		}
		s.Excluded["quibbleword"] = "invented for this test"
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); len(errs) != 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
	})
	t.Run("a stale lowercase exclusion fails", func(t *testing.T) {
		s := lowerSpec(t)
		s.Excluded["nosuchword"] = "x"
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); !errsContain(errs, `exclusion "nosuchword" matches no token`) {
			t.Errorf("want a stale-exclusion error, got %v", errs)
		}
	})
	t.Run("the real interim exclusions say pending owner", func(t *testing.T) {
		ex := DefaultExcluded()
		for _, w := range []string{"agents", "artifact", "digest", "contract", "decision", "store"} {
			if !strings.Contains(ex[w], "pending owner") {
				t.Errorf("exclusion %q must say 'pending owner', got %q", w, ex[w])
			}
		}
	})
	t.Run("the real defaults are wired into the spec", func(t *testing.T) {
		s, err := LoadGlossarySpec(repoFile(t, planPath), repoFile(t, breakdownPath), repoFile(t, mapPath))
		if err != nil {
			t.Fatal(err)
		}
		if s.LowerMinCards != 10 || !s.StopWords["because"] {
			t.Errorf("want LowerMinCards 10 and a stop-word list, got %d / %d words", s.LowerMinCards, len(s.StopWords))
		}
	})
}

// F6: the guard "canonical term has no lexicon entry" had no test.
func TestGlossaryCompletenessCanonicalWithoutLexiconEntry(t *testing.T) {
	p := replaceOnce(t, string(fixturePlanGlossary()), "</table>\n<h3>2.3", "<tr><td><strong>Waiver</strong></td><td>A tenth term.</td><td>Not a ninth.</td></tr>\n</table>\n<h3>2.3")
	s, err := LoadGlossarySpec([]byte(p), fixtureCards(), cleanMap())
	if err != nil {
		t.Fatal(err)
	}
	s.Lexicon, s.Excluded = fixtureLexicon(), fixtureExcluded()
	if len(s.Canonical) != 10 {
		t.Fatalf("fixture plan should now hold 10 terms, got %d", len(s.Canonical))
	}
	if errs := CheckGlossaries(cleanGlossaries(t, fixtureGlossarySpec(t)), s); !errsContain(errs, `canonical term "Waiver" has no lexicon entry`) {
		t.Errorf("want a no-lexicon-entry error, got %v", errs)
	}
}

// F4: widened deny set.
func TestGlossaryCompletenessDenySetWidened(t *testing.T) {
	bad := []string{
		"parsed by parseFinding", "the fooBar value", "calls run() first", "set EVIDENCE_DIR first", "a value in ANOTHER_VAR_NAME",
		"hosted at example.com", "see example.org/page", "wrapped in <code>x</code>", "a ~~~ fence",
		"built by the Makefile", "a Dockerfile step", "stored under data/receipts", "kept in var/log", "listed in config/policy",
		"via Hugging Face", "using fastembed", "an ONNX model", "NeuroStrata memory", "scanned by Trivy", "scanned by Semgrep",
		"cached in Redis", "published to Kafka", "planned in Terraform", "installed by npm", "pushed with git", "fetched by curl",
	}
	for _, s := range bad {
		if len(ImplementationDetails(s)) == 0 {
			t.Errorf("implementation detail not caught: %q", s)
		}
	}
	good := []string{
		"Governance / Reporting owns the projection.", "see D4 and D6 and P9", "e.g. confirmed, false-positive", "a KEV-listed finding",
		"the outcome EXECUTION_ERROR is one of five", "allow / deny / review", "true/false and and/or", "upstream/downstream",
		"A signed, versioned, point-in-time assembly", "at most 72 hours (not renewable)", "Component / Application",
	}
	for _, s := range good {
		if d := ImplementationDetails(s); len(d) != 0 {
			t.Errorf("false positive on %q: %v", s, d)
		}
	}
}

// F9: the Exception budget entry must not extrapolate beyond plan §2.3.
func TestGlossaryCompletenessExceptionBudgetWording(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "contexts", "exception-domain", "GLOSSARY.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "tunable for one repository") {
		t.Error("Exception budget says 'tunable for one repository': plan §2.3 says no repo-wide Critical exception can be constructed")
	}
	if !strings.Contains(string(b), "no repository-wide Critical exception can be constructed") {
		t.Error("Exception budget should use the plan §2.3 wording (no repository-wide Critical exception can be constructed)")
	}
}
