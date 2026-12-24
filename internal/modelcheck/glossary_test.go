package modelcheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Eval eval/model/glossary-completeness (TASK-0080). Every test name starts
// with TestGlossaryCompleteness so the registered runner
// (-run TestGlossaryCompleteness) executes all of them.

var planTermRe = regexp.MustCompile(`<tr><td><strong>([^<]+)</strong></td><td>`)

// planTermNames is an independent, test-side derivation of the nine canonical
// term names from plan §2.2 (used in failure messages and as a cross-check of
// the checker's own derivation).
func planTermNames(plan []byte) []string {
	p := string(plan)
	i := strings.Index(p, "2.2 Ubiquitous language")
	if i < 0 {
		return nil
	}
	p = p[i:]
	if j := strings.Index(p, "</table>"); j >= 0 {
		p = p[:j]
	}
	var out []string
	for _, m := range planTermRe.FindAllStringSubmatch(p, -1) {
		out = append(out, m[1])
	}
	return out
}

// The real eval: the repository's glossaries against the repository's plan,
// breakdown and map.
func TestGlossaryCompleteness(t *testing.T) {
	plan, bd := repoFile(t, planPath), repoFile(t, breakdownPath)
	mapSrc := repoFile(t, mapPath)
	names := planTermNames(plan)
	if len(names) != 9 {
		t.Fatalf("plan §2.2 lists %d canonical terms, want 9: %v", len(names), names)
	}
	ct, ok := TableUnder(mapSrc, "Contexts")
	if !ok {
		t.Fatal(`GLOSSARY-MAP.md has no "Contexts" table`)
	}
	li := ct.Col("Glossary location")
	if li < 0 {
		t.Fatal(`"Contexts" table has no "Glossary location" column`)
	}
	files := map[string][]byte{}
	var missing []string
	for _, r := range ct.Rows {
		loc := cell(r, li)
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(loc)))
		if err != nil {
			missing = append(missing, loc)
			continue
		}
		files[loc] = b
	}
	if len(missing) > 0 {
		t.Errorf("undefined canonical terms %v: %d glossary files missing: %v", names, len(missing), missing)
	}
	spec, err := LoadGlossarySpec(plan, bd, mapSrc)
	if err != nil {
		t.Fatalf("derive glossary spec: %v", err)
	}
	if len(spec.Canonical) != 9 || len(spec.Contexts) != 7 || len(spec.Cards) != 78 {
		t.Fatalf("spec has %d canonical terms, %d contexts, %d cards; want 9, 7, 78", len(spec.Canonical), len(spec.Contexts), len(spec.Cards))
	}
	for i, n := range names {
		if spec.Canonical[i].Name != n {
			t.Errorf("checker derived canonical term %d as %q, independent derivation says %q", i, spec.Canonical[i].Name, n)
		}
	}
	for _, e := range CheckGlossaries(files, spec) {
		t.Errorf("%v", e)
	}
	// TASK-0096 L1: locked numbers in the glossaries equal AGENTS.md section 3.
	for _, e := range CheckLockedNumbers(files, repoFile(t, "AGENTS.md")) {
		t.Errorf("%v", e)
	}
}

func TestGlossaryCompletenessSpecDerivation(t *testing.T) {
	s := fixtureGlossarySpec(t)
	if len(s.Canonical) != 9 || s.Canonical[0].Name != "Finding" || s.Canonical[8].Name != "Hard Floor" {
		t.Fatalf("canonical terms not derived from plan §2.2: %+v", s.Canonical)
	}
	if s.Canonical[0].Definition != "A single, identified assertion & more. One home domain." {
		t.Errorf("entities not decoded or whitespace not normalised: %q", s.Canonical[0].Definition)
	}
	if s.Canonical[0].NotThis != "Not an alert or issue." || s.Canonical[2].Definition != "A time-boxed, scoped business acceptance." {
		t.Errorf("tags not stripped: %+v %+v", s.Canonical[0], s.Canonical[2])
	}
	if len(s.Contexts) != 7 || s.Contexts[0].Slug != "component-domain" || s.Contexts[0].Path != "contexts/component-domain/GLOSSARY.md" {
		t.Errorf("contexts not derived from the map: %+v", s.Contexts)
	}
	if len(s.Cards) != 4 || s.Cards[0].ID != "TASK-0001" || strings.Contains(s.Cards[0].Text, "<") {
		t.Errorf("cards not derived from the breakdown: %+v", s.Cards)
	}
}

func TestGlossaryCompletenessCleanFixturePasses(t *testing.T) {
	s := fixtureGlossarySpec(t)
	for _, e := range CheckGlossaries(cleanGlossaries(t, s), s) {
		t.Errorf("clean fixture rejected: %v", e)
	}
}

func gl(t *testing.T, files map[string][]byte, slug string, f func(string) string) map[string][]byte {
	t.Helper()
	p := "contexts/" + slug + "/GLOSSARY.md"
	if _, ok := files[p]; !ok {
		t.Fatalf("no fixture file %s", p)
	}
	out := map[string][]byte{}
	for k, v := range files {
		out[k] = v
	}
	out[p] = []byte(f(string(files[p])))
	return out
}

func TestGlossaryCompletenessNegativeFixtures(t *testing.T) {
	const ev, ap = "evidence-domain", "application-domain"
	cases := []struct {
		name string
		do   func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte
		want string
	}{
		{"file missing", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			delete(f, "contexts/policy-domain/GLOSSARY.md")
			return f
		}, "contexts/policy-domain/GLOSSARY.md: file missing"},
		{"file empty", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, "policy-domain", func(string) string { return " \n" })
		}, "contexts/policy-domain/GLOSSARY.md: file is empty"},
		{"unexpected extra file", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			f["contexts/billing/GLOSSARY.md"] = []byte("x")
			return f
		}, "contexts/billing/GLOSSARY.md: not a glossary location in the map"},
		{"context line missing", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "This glossary belongs to the Evidence Domain context.", "This glossary belongs somewhere.")
			})
		}, "must state that it belongs to the Evidence Domain context"},
		{"shared-canonical line missing", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "The canonical terms are shared across all contexts and are identical in every glossary.", "")
			})
		}, "canonical terms are shared across all contexts"},
		{"canonical section missing", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string { return replaceOnce(t, m, "## Canonical terms", "## Other") })
		}, `no "Canonical terms" table`},
		{"context terms section missing", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string { return replaceOnce(t, m, "## Context terms", "## Other") })
		}, `no "Context terms" table`},
		{"sharpening section missing", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string { return replaceOnce(t, m, "## Sharpening notes", "## Other") })
		}, `no "Sharpening notes" table`},
		{"canonical term absent from one file", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string { return dropLine(t, m, "| Hard Floor |") })
		}, `canonical term "Hard Floor" is undefined`},
		{"canonical definition altered", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "A signed, versioned, point-in-time assembly.", "A signed, point-in-time assembly.")
			})
		}, `canonical term "Snapshot": definition differs from plan §2.2`},
		{"canonical not-this altered", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string { return replaceOnce(t, m, "Not a live query.", "Not a query.") })
		}, `canonical term "Snapshot": "not this" differs from plan §2.2`},
		{"canonical not-this blank", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string { return replaceOnce(t, m, "| Not a live query. |", "|  |") })
		}, `canonical term "Snapshot": "not this" differs from plan §2.2`},
		{"duplicate canonical row", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				row := "| Receipt | The signed record of one gate evaluation. | Not a log line. |"
				return replaceOnce(t, m, row, row+"\n"+row)
			})
		}, `canonical term "Receipt" listed twice`},
		{"ragged canonical row", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "| Not a log line. |\n| Snapshot", "|\n| Snapshot")
			})
		}, "Canonical terms table row 5 has 2 cells, want 3"},
		{"narrow separator", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "| Term | Definition (canonical) | Not this |\n|---|---|---|", "| Term | Definition (canonical) | Not this |\n|---|---|")
			})
		}, "Canonical terms table separator has 2 cells, want 3"},
		{"unknown extra canonical row", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				row := "| Hard Floor | The non-tunable policy rule. | Not a threshold. |"
				return replaceOnce(t, m, row, row+"\n| Score | A number. | Not a floor. |")
			})
		}, `unknown term "Score" in the Canonical terms table`},
		{"local entry redefines a canonical term", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "| Canonical Event Ledger |", "| Receipt | A run-level record. | Not a decision. |\n| Canonical Event Ledger |")
			})
		}, `context term "Receipt" redefines a canonical term`},
		{"local plural redefines a canonical term", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				return replaceOnce(t, m, "| Producer |", "| findings | Many. | Not one. |\n| Producer |")
			})
		}, `context term "findings" redefines a canonical term`},
		{"local VEX alias redefines a canonical term", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				return replaceOnce(t, m, "| Producer |", "| vex statement | Local. | Not global. |\n| Producer |")
			})
		}, `context term "vex statement" redefines a canonical term`},
		{"run record defined as a receipt (A4-R5)", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "| Canonical Event Ledger |", "| Run record | A receipt of one run. | Not a gate record. |\n| Canonical Event Ledger |")
			})
		}, `"Run record" must not be defined as a receipt`},
		{"duplicate context term", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				row := "| Producer | A named source that reports findings. | Not a reviewer. |"
				return replaceOnce(t, m, row, row+"\n"+row)
			})
		}, `context term "Producer" listed twice`},
		{"context term without a definition", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				return replaceOnce(t, m, "| A named source that reports findings. |", "|  |")
			})
		}, `context term "Producer" has an empty definition`},
		{"context term without a not-this", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string { return replaceOnce(t, m, "| Not a reviewer. |", "|  |") })
		}, `context term "Producer" has an empty "not this"`},
		{"ragged context row", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string { return replaceOnce(t, m, "| Not a reviewer. |", "|") })
		}, "Context terms table row 1 has 2 cells, want 3"},
		{"no context terms at all", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string { return dropLine(t, m, "| Producer |") })
		}, "Context terms table has no rows"},
		{"implementation detail: code span", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				return replaceOnce(t, m, "A named source that reports findings.", "A named `source` that reports findings.")
			})
		}, "implementation detail"},
		{"implementation detail: file path", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				return replaceOnce(t, m, "A named source that reports findings.", "A source listed in internal/producers/list.")
			})
		}, "implementation detail"},
		{"implementation detail: file extension", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				return replaceOnce(t, m, "A named source that reports findings.", "A source read from sources.json.")
			})
		}, "implementation detail"},
		{"implementation detail: flag", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				return replaceOnce(t, m, "A named source that reports findings.", "A source enabled with --enable-source.")
			})
		}, "implementation detail"},
		{"implementation detail: tool name in not-this", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string {
				return replaceOnce(t, m, "| Not a reviewer. |", "| Not a SecObserve project. |")
			})
		}, "implementation detail"},
		{"implementation detail inside a sharpening note", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "only the Coverage Attestation is defined here.", "see docs/plans/x.html.")
			})
		}, "implementation detail"},
		{"candidate term unresolved", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ap, func(m string) string { return dropLine(t, m, "| Producer |") + "| Placeholder | x. | Not y. |\n" })
		}, `term "Producer" used in the v1 task cards has no glossary entry`},
		{"sharpening note removed leaves a term unresolved", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string { return dropLine(t, m, "| Attestation |") })
		}, `term "Attestation" used in the v1 task cards has no glossary entry`},
		{"sharpening note with an empty note", func(t *testing.T, s *GlossarySpec, f map[string][]byte) map[string][]byte {
			return gl(t, f, ev, func(m string) string {
				return replaceOnce(t, m, "| Attestation | Bare use in the cards is ambiguous; only the Coverage Attestation is defined here. |", "| Attestation |  |")
			})
		}, `sharpening note for "Attestation" is empty`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := fixtureGlossarySpec(t)
			errs := CheckGlossaries(c.do(t, s, cleanGlossaries(t, s)), s)
			if len(errs) == 0 {
				t.Fatalf("defective glossary set accepted")
			}
			if !errsContain(errs, c.want) {
				t.Errorf("failed for the wrong reason: want an error containing %q, got %v", c.want, errs)
			}
		})
	}
}

func TestGlossaryCompletenessSpecAndSourceMutations(t *testing.T) {
	t.Run("plan with eight canonical terms is still derived, and files with nine now have an unknown row", func(t *testing.T) {
		p := string(fixturePlanGlossary())
		i := strings.Index(p, "<tr><td><strong>Hard Floor")
		j := i + strings.Index(p[i:], "</tr>\n") + len("</tr>\n")
		s, err := LoadGlossarySpec([]byte(p[:i]+p[j:]), fixtureCards(), cleanMap())
		if err != nil {
			t.Fatalf("LoadSpec: %v", err)
		}
		s.Lexicon, s.Excluded = fixtureLexicon()[:8], fixtureExcluded()
		full := fixtureGlossarySpec(t)
		if errs := CheckGlossaries(cleanGlossaries(t, full), s); !errsContain(errs, `unknown term "Hard Floor" in the Canonical terms table`) {
			t.Errorf("want an unknown-term error, got %v", errs)
		}
	})
	t.Run("plan changes a canonical definition", func(t *testing.T) {
		p := replaceOnce(t, string(fixturePlanGlossary()), "The non-tunable policy rule.", "The tunable policy rule.")
		s, err := LoadGlossarySpec([]byte(p), fixtureCards(), cleanMap())
		if err != nil {
			t.Fatal(err)
		}
		s.Lexicon, s.Excluded = fixtureLexicon(), fixtureExcluded()
		if errs := CheckGlossaries(cleanGlossaries(t, fixtureGlossarySpec(t)), s); !errsContain(errs, `canonical term "Hard Floor": definition differs from plan §2.2`) {
			t.Errorf("want a definition-differs error, got %v", errs)
		}
	})
	t.Run("plan without §2.2", func(t *testing.T) {
		if _, err := LoadGlossarySpec([]byte("<h3>nothing</h3>"), fixtureCards(), cleanMap()); err == nil {
			t.Error("LoadGlossarySpec accepted a plan without §2.2")
		}
	})
	t.Run("plan §2.2 row that cannot be read", func(t *testing.T) {
		p := replaceOnce(t, string(fixturePlanGlossary()), "<td><strong>Snapshot</strong></td>", "<td>Snapshot</td>")
		_, err := LoadGlossarySpec([]byte(p), fixtureCards(), cleanMap())
		if err == nil || !strings.Contains(err.Error(), "§2.2") {
			t.Errorf("want an error naming §2.2, got %v", err)
		}
	})
	t.Run("breakdown without task cards", func(t *testing.T) {
		if _, err := LoadGlossarySpec(fixturePlanGlossary(), []byte("<h3>nothing</h3>"), cleanMap()); err == nil {
			t.Error("LoadGlossarySpec accepted a breakdown with no task cards")
		}
	})
	t.Run("map without a Contexts table", func(t *testing.T) {
		if _, err := LoadGlossarySpec(fixturePlanGlossary(), fixtureCards(), []byte("# nothing\n")); err == nil {
			t.Error("LoadGlossarySpec accepted a map without contexts")
		}
	})
	t.Run("empty spec fails closed", func(t *testing.T) {
		if errs := CheckGlossaries(map[string][]byte{}, &GlossarySpec{}); len(errs) == 0 {
			t.Error("an empty spec was accepted")
		}
	})
}

func TestGlossaryCompletenessExtractionRule(t *testing.T) {
	t.Run("extracted terms and resolutions", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		got := map[string]ExtractedTerm{}
		for _, e := range ExtractTerms(s, cleanGlossaries(t, s)) {
			got[e.Name] = e
		}
		if len(got) != len(fixtureLexicon()) {
			t.Fatalf("extracted %d terms, want %d: %v", len(got), len(fixtureLexicon()), got)
		}
		if g := got["Outcome"]; g.Cards != 3 || g.ResolvedIn != "contexts/policy-domain/GLOSSARY.md" {
			t.Errorf("Outcome: %+v", g)
		}
		if g := got["Attestation"]; g.Cards != 2 || g.ResolvedIn != "contexts/evidence-domain/GLOSSARY.md" {
			t.Errorf("Attestation (sharpening note): %+v", g)
		}
		if g := got["Finding"]; g.ResolvedIn != "canonical" {
			t.Errorf("Finding should resolve as canonical: %+v", g)
		}
	})
	t.Run("lexicon term that no card uses is stale", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		s.Lexicon = append(s.Lexicon, LexTerm{"Unicorn", []string{`unicorns?`}})
		f := cleanGlossaries(t, s)
		if errs := CheckGlossaries(f, s); !errsContain(errs, `lexicon term "Unicorn" occurs in no v1 task card`) {
			t.Errorf("want a stale-lexicon error, got %v", errs)
		}
	})
	t.Run("lexicon pattern that does not compile", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		s.Lexicon = append(s.Lexicon, LexTerm{"Broken", []string{`(`}})
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); !errsContain(errs, `lexicon term "Broken": bad pattern`) {
			t.Errorf("want a bad-pattern error, got %v", errs)
		}
	})
	t.Run("discovery: new ALL-CAPS token in three cards", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		s.Cards = mustCards(t, fixtureCardsWith(" ZORBLAT"))
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); !errsContain(errs, `token "ZORBLAT" appears in 4 task cards`) {
			t.Errorf("want an uncovered-token error, got %v", errs)
		}
	})
	t.Run("discovery: an excluded token needs a reason", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		s.Cards = mustCards(t, fixtureCardsWith(" ZORBLAT"))
		s.Excluded["ZORBLAT"] = ""
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); !errsContain(errs, `exclusion "ZORBLAT" has no reason`) {
			t.Errorf("want a no-reason error, got %v", errs)
		}
		s.Excluded["ZORBLAT"] = "invented for this test"
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); len(errs) != 0 {
			t.Errorf("an excluded token with a reason should pass, got %v", errs)
		}
	})
	t.Run("discovery: unlisted CamelCase token", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		s.Cards = mustCards(t, fixtureCardsWith(" WidgetFoo"))
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); !errsContain(errs, `token "WidgetFoo"`) {
			t.Errorf("want an uncovered CamelCase error, got %v", errs)
		}
	})
	t.Run("discovery: a stale exclusion is rejected", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		s.Excluded["NOSUCHTOKEN"] = "x"
		if errs := CheckGlossaries(cleanGlossaries(t, s), s); !errsContain(errs, `exclusion "NOSUCHTOKEN" matches no token`) {
			t.Errorf("want a stale-exclusion error, got %v", errs)
		}
	})
	t.Run("task ids and method words are not terms", func(t *testing.T) {
		s := fixtureGlossarySpec(t)
		for _, e := range CheckGlossaries(cleanGlossaries(t, s), s) {
			t.Errorf("clean fixture rejected: %v", e)
		}
	})
}

func mustCards(t *testing.T, bd []byte) []Card {
	t.Helper()
	s, err := LoadGlossarySpec(fixturePlanGlossary(), bd, cleanMap())
	if err != nil {
		t.Fatal(err)
	}
	return s.Cards
}

func TestGlossaryCompletenessImplementationDetailCheck(t *testing.T) {
	bad := []string{
		"uses `a code span`", "see docs/plans/x", "stored in ./local", "read from ~/store", "at /etc/hosts",
		"reads data.json", "edit notes.md", "run main.go", "the file lib.rs", "build.sh script", "a.yaml and b.toml",
		"call --verbose now", "pass -v flag", "written in Python", "built with Rust", "the Go module", "Go code",
		"via Dependency-Track", "by SecObserve", "using OPA", "with cosign", "in-toto layout", "CycloneDX bom", "a SARIF file",
		"served at /v1/receipts", "GET /api/items", "the https://example.org page", "see github.com/x",
	}
	for _, s := range bad {
		if len(ImplementationDetails(s)) == 0 {
			t.Errorf("implementation detail not caught: %q", s)
		}
	}
	good := []string{
		"A signed, versioned, point-in-time assembly of one domain's state.",
		"allow / deny / review, true/false, and/or",
		"e.g. confirmed, false-positive, not-applicable (with reason)",
		"Not a threshold on a score — there is no score (D6).",
		"a signed ⇒ INDETERMINATE decision; the 15 minutes bound",
		"Do not go home",
	}
	for _, s := range good {
		if d := ImplementationDetails(s); len(d) != 0 {
			t.Errorf("false positive on %q: %v", s, d)
		}
	}
}
