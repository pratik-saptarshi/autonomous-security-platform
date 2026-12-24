package modelcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Eval eval/model/glossary-map-coverage (TASK-0079). Every test name starts
// with TestContextCoverage so the registered runner
// (-run TestContextCoverage) executes all of them.

const (
	planPath      = "docs/plans/2026-12-08-execution-plan-v2.html"
	breakdownPath = "docs/plans/2026-12-08-execution-breakdown.html"
	mapPath       = "GLOSSARY-MAP.md"
)

func repoFile(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return b
}

func fixtureSpec(t *testing.T) *Spec {
	t.Helper()
	s, err := LoadSpec(cleanPlan(), cleanBreakdown())
	if err != nil {
		t.Fatalf("LoadSpec on clean fixtures: %v", err)
	}
	return s
}

func errsContain(errs []error, sub string) bool {
	for _, e := range errs {
		if strings.Contains(e.Error(), sub) {
			return true
		}
	}
	return false
}

// The real eval: the repository's own map against the repository's own plan
// and breakdown.
func TestContextCoverage(t *testing.T) {
	mapSrc, err := os.ReadFile(filepath.Join("..", "..", mapPath))
	if err != nil {
		t.Fatalf("no GLOSSARY-MAP: %s is missing (%v)", mapPath, err)
	}
	spec, err := LoadSpec(repoFile(t, planPath), repoFile(t, breakdownPath))
	if err != nil {
		t.Fatalf("derive spec from plan and breakdown: %v", err)
	}
	if len(spec.Capabilities) != 10 || len(spec.Contexts) != 7 {
		t.Fatalf("spec has %d capabilities and %d contexts, want 10 and 7", len(spec.Capabilities), len(spec.Contexts))
	}
	for _, e := range Check(mapSrc, spec) {
		t.Errorf("%v", e)
	}
}

func TestContextCoverageSpecDerivation(t *testing.T) {
	s := fixtureSpec(t)
	if len(s.Capabilities) != 10 || s.Capabilities[0].ID != "CAP-0" || s.Capabilities[9].ID != "CAP-9" {
		t.Fatalf("capabilities not derived from the breakdown: %+v", s.Capabilities)
	}
	if s.Capabilities[1].Name != "Canonical contracts & untrusted-input parsers" {
		t.Errorf("HTML entities not decoded: %q", s.Capabilities[1].Name)
	}
	if len(s.Contexts) != 7 || s.Contexts[6].Name != "Governance / Reporting" || s.Contexts[6].Kind != "Supporting" {
		t.Errorf("contexts not derived from plan §2.1: %+v", s.Contexts)
	}
}

func TestContextCoverageCleanFixturePasses(t *testing.T) {
	for _, e := range Check(cleanMap(), fixtureSpec(t)) {
		t.Errorf("clean fixture rejected: %v", e)
	}
}

func replaceOnce(t *testing.T, src, old, new string) string {
	t.Helper()
	if strings.Count(src, old) != 1 {
		t.Fatalf("mutation target %q occurs %d times, want exactly 1 (vacuous mutation)", old, strings.Count(src, old))
	}
	return strings.Replace(src, old, new, 1)
}

func dropLine(t *testing.T, src, prefix string) string {
	t.Helper()
	lines := strings.Split(src, "\n")
	var out []string
	n := 0
	for _, l := range lines {
		if strings.HasPrefix(l, prefix) {
			n++
			continue
		}
		out = append(out, l)
	}
	if n != 1 {
		t.Fatalf("dropLine %q removed %d lines, want 1", prefix, n)
	}
	return strings.Join(out, "\n")
}

func TestContextCoverageNegativeFixtures(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, m string) string
		want   string
	}{
		{"map missing a context", func(t *testing.T, m string) string {
			return dropLine(t, m, "| Governance / Reporting | governance-reporting")
		}, `context "Governance / Reporting" missing`},
		{"context with no capability row", func(t *testing.T, m string) string {
			m = replaceOnce(t, m, "Exception Domain; Identity Domain; Governance / Reporting | plan", "Exception Domain; Identity Domain | plan")
			return replaceOnce(t, m, "Identity Domain; Governance / Reporting | inferred-pending-owner | Cross", "Identity Domain | inferred-pending-owner | Cross")
		}, `context "Governance / Reporting" has no capability row`},
		{"capability without a row", func(t *testing.T, m string) string {
			return dropLine(t, m, "| CAP-6 |")
		}, "CAP-6 has no row"},
		{"bad Basis value", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| Evidence Domain; Policy Domain | inferred-pending-owner |", "| Evidence Domain; Policy Domain | assumed |")
		}, "unknown Basis"},
		{"missing Basis", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| Policy Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |\n| CAP-4", "| Policy Domain |  | Plan §2.1 Maps-to column. |\n| CAP-4")
		}, "unknown Basis"},
		{"plan basis claimed for an unmapped capability", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| Evidence Domain; Policy Domain | inferred-pending-owner |", "| Evidence Domain; Policy Domain | plan-v2-§2.1 |")
		}, "CAP-2"},
		{"inferred basis claimed for a plan-mapped capability", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| Policy Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |\n| CAP-4", "| Policy Domain | inferred-pending-owner | x |\n| CAP-4")
		}, "CAP-3"},
		{"plan-mapped capability pointing at the wrong context", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| CAP-5 | Component domain — Dependency-Track | Component Domain |", "| CAP-5 | Component domain — Dependency-Track | Application Domain |")
		}, "CAP-5"},
		{"inferred row without justification", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| inferred-pending-owner | Workers hand validated artifacts to the publisher. |", "| inferred-pending-owner |  |")
		}, "CAP-6"},
		{"unknown context named in a capability row", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| CAP-9 | Agent surface & demand-gated extensions | Evidence Domain; Exception Domain |", "| CAP-9 | Agent surface & demand-gated extensions | Evidence Domain; Billing Domain |")
		}, `unknown context "Billing Domain"`},
		{"map missing a relationship", func(t *testing.T, m string) string {
			return dropLine(t, m, "| Exception Domain → Policy |")
		}, "Exception Domain → Policy"},
		{"relationship with the wrong pattern", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| Dependency-Track → Component Domain | anti-corruption layer |", "| Dependency-Track → Component Domain | shared kernel |")
		}, "Dependency-Track → Component Domain"},
		{"context with the wrong kind", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| identity-domain | Supporting |", "| identity-domain | Core |")
		}, `context "Identity Domain" has kind "Core"`},
		{"duplicate glossary location", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "contexts/policy-domain/GLOSSARY.md", "contexts/evidence-domain/GLOSSARY.md")
		}, "glossary location"},
		{"absolute glossary location", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "contexts/policy-domain/GLOSSARY.md", "/etc/GLOSSARY.md")
		}, "glossary location"},
		{"diagram lacks the anti-corruption edge", func(t *testing.T, m string) string {
			m = replaceOnce(t, m, `DT["Dependency-Track"] -->|"anti-corruption layer"| COMP`, `DT["Dependency-Track"] --> COMP`)
			return m
		}, "diagram"},
		{"diagram lacks a context", func(t *testing.T, m string) string {
			return strings.ReplaceAll(m, `"Policy Domain"]`, `"Gate"]`)
		}, "diagram"},
		{"no diagram", func(t *testing.T, m string) string {
			return strings.ReplaceAll(m, "mermaid", "text")
		}, "diagram"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mutated := c.mutate(t, string(cleanMap()))
			errs := Check([]byte(mutated), fixtureSpec(t))
			if len(errs) == 0 {
				t.Fatalf("defective map accepted")
			}
			if !errsContain(errs, c.want) {
				t.Errorf("failed for the wrong reason: want an error containing %q, got %v", c.want, errs)
			}
		})
	}
}

func TestContextCoverageSourceMutations(t *testing.T) {
	t.Run("breakdown without CAP-9 (map keeps a stale row)", func(t *testing.T) {
		b := string(cleanBreakdown())
		i := strings.Index(b, "<h3>CAP-9")
		if i < 0 {
			t.Fatal("fixture has no CAP-9")
		}
		s, err := LoadSpec(cleanPlan(), []byte(b[:i]))
		if err != nil {
			t.Fatalf("LoadSpec: %v", err)
		}
		errs := Check(cleanMap(), s)
		if !errsContain(errs, "CAP-9") {
			t.Errorf("want an error naming CAP-9, got %v", errs)
		}
	})
	t.Run("breakdown gains CAP-10 (map has no row)", func(t *testing.T) {
		b := string(cleanBreakdown()) + "<h3>CAP-10 · New thing</h3>\n"
		s, err := LoadSpec(cleanPlan(), []byte(b))
		if err != nil {
			t.Fatalf("LoadSpec: %v", err)
		}
		if errs := Check(cleanMap(), s); !errsContain(errs, "CAP-10 has no row") {
			t.Errorf("want 'CAP-10 has no row', got %v", errs)
		}
	})
	t.Run("renamed capability in the breakdown", func(t *testing.T) {
		b := strings.Replace(string(cleanBreakdown()), "Policy gate (OPA)", "Policy gate", 1)
		s, err := LoadSpec(cleanPlan(), []byte(b))
		if err != nil {
			t.Fatalf("LoadSpec: %v", err)
		}
		if errs := Check(cleanMap(), s); !errsContain(errs, "CAP-3") {
			t.Errorf("want an error naming CAP-3, got %v", errs)
		}
	})
	t.Run("plan with no context table", func(t *testing.T) {
		if _, err := LoadSpec([]byte("<h3>nothing</h3>"), cleanBreakdown()); err == nil {
			t.Error("LoadSpec accepted a plan without §2.1")
		}
	})
	t.Run("breakdown with no capabilities", func(t *testing.T) {
		if _, err := LoadSpec(cleanPlan(), []byte("<h3>nothing</h3>")); err == nil {
			t.Error("LoadSpec accepted a breakdown without capabilities")
		}
	})
}

// Fix round 1 (review findings 4, 5, 8).

func TestContextCoverageRelationshipsDerivedFromPlan(t *testing.T) {
	s := fixtureSpec(t)
	if len(s.Relationships) != 6 {
		t.Fatalf("relationships not derived from plan §2.1.1: %+v", s.Relationships)
	}
	if s.Relationships[1].Name != "Component / Application → Policy" || s.Relationships[1].Pattern != "Upstream/downstream with conformist downstream" {
		t.Errorf("relationship 2 wrong: %+v", s.Relationships[1])
	}
	if s.Relationships[5].Name != "Governance / Reporting ← all" || s.Relationships[5].Pattern != "Downstream projection" {
		t.Errorf("relationship 6 wrong: %+v", s.Relationships[5])
	}
}

func planWith(t *testing.T, old, new string) []byte {
	t.Helper()
	return []byte(replaceOnce(t, string(cleanPlan()), old, new))
}

func TestContextCoverageRelationshipSourceMutations(t *testing.T) {
	check := func(t *testing.T, plan []byte, want string) {
		t.Helper()
		s, err := LoadSpec(plan, cleanBreakdown())
		if err != nil {
			t.Fatalf("LoadSpec: %v", err)
		}
		errs := Check(cleanMap(), s)
		if !errsContain(errs, want) {
			t.Errorf("want an error containing %q, got %v", want, errs)
		}
	}
	t.Run("plan renames a relationship", func(t *testing.T) {
		check(t, planWith(t, "<td>Exception Domain → Policy</td>", "<td>Exception Domain → Gate</td>"), `relationship "Exception Domain → Gate" missing`)
	})
	t.Run("plan drops a relationship (map keeps a stale row)", func(t *testing.T) {
		p := string(cleanPlan())
		i := strings.Index(p, "<tr><td>Exception Domain → Policy</td>")
		j := i + strings.Index(p[i:], "</tr>\n") + len("</tr>\n")
		check(t, []byte(p[:i]+p[j:]), `unknown relationship "Exception Domain → Policy"`)
	})
	t.Run("plan changes a pattern name", func(t *testing.T) {
		check(t, planWith(t, "<strong>Anti-corruption layer.</strong>", "<strong>Gateway.</strong>"), `relationship "Dependency-Track → Component Domain": pattern`)
	})
	t.Run("plan has no relationship table", func(t *testing.T) {
		p := string(cleanPlan())
		i := strings.Index(p, "<h3>2.1.1")
		if _, err := LoadSpec([]byte(p[:i]), cleanBreakdown()); err == nil {
			t.Error("LoadSpec accepted a plan without the §2.1.1 relationship table")
		}
	})
	t.Run("spec without relationships fails closed", func(t *testing.T) {
		s := fixtureSpec(t)
		s.Relationships = nil
		if errs := Check(cleanMap(), s); !errsContain(errs, "no relationships") {
			t.Errorf("want 'no relationships', got %v", errs)
		}
	})
}

func TestContextCoverageEmptyDocument(t *testing.T) {
	for name, doc := range map[string]string{"empty": "", "whitespace only": " \n\t\r\n  "} {
		t.Run(name, func(t *testing.T) {
			errs := Check([]byte(doc), fixtureSpec(t))
			if len(errs) != 1 || errs[0].Error() != "no GLOSSARY-MAP: document is empty" {
				t.Errorf("want exactly [no GLOSSARY-MAP: document is empty], got %v", errs)
			}
		})
	}
}

func TestContextCoverageMalformedRows(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, m string) string
		want   string
	}{
		{"capability row missing its Justification cell", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| inferred-pending-owner | Workers hand validated artifacts to the publisher. |", "| inferred-pending-owner |")
		}, "4 cells, want 5"},
		{"context row with an extra cell", func(t *testing.T, m string) string {
			return replaceOnce(t, m, "| Third-party component posture. |", "| Third-party component posture. | extra |")
		}, "6 cells, want 5"},
		{"duplicated relationship row", func(t *testing.T, m string) string {
			row := "| Exception Domain → Policy | upstream/downstream | Policy consumes the signed exception snapshot. |"
			return replaceOnce(t, m, row, row+"\n"+row)
		}, `relationship "Exception Domain → Policy" listed twice`},
		{"unknown extra relationship row", func(t *testing.T, m string) string {
			row := "| Exception Domain → Policy | upstream/downstream | Policy consumes the signed exception snapshot. |"
			return replaceOnce(t, m, row, row+"\n| Billing → Policy | upstream/downstream | x |")
		}, `unknown relationship "Billing → Policy"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := Check([]byte(c.mutate(t, string(cleanMap()))), fixtureSpec(t))
			if !errsContain(errs, c.want) {
				t.Errorf("want an error containing %q, got %v", c.want, errs)
			}
		})
	}
}
