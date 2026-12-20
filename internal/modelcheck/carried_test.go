package modelcheck

import (
	"strings"
	"testing"
)

// Carried defects C1-C4 from the TASK-0079 re-review, fixed in TASK-0080
// Part A. Names start with TestContextCoverage so the TASK-0079 runner runs
// them too.

// C1: the Relationships table's own width check was untested.
func TestContextCoverageRelationshipRowWidths(t *testing.T) {
	row := "| Exception Domain → Policy | upstream/downstream | Policy consumes the signed exception snapshot. |"
	cases := []struct{ name, row, want string }{
		{"relationship row with fewer cells", "| Exception Domain → Policy | upstream/downstream |", "Relationships table row 3 has 2 cells, want 3"},
		{"relationship row with an extra cell", strings.TrimSuffix(row, "|") + "| extra |", "Relationships table row 3 has 4 cells, want 3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := replaceOnce(t, string(cleanMap()), row, c.row)
			if errs := Check([]byte(m), fixtureSpec(t)); !errsContain(errs, c.want) {
				t.Errorf("want an error containing %q, got %v", c.want, errs)
			}
		})
	}
}

// C2: a plan relationship row whose lead is unbolded, nested or empty must
// not be silently dropped or accepted.
func TestContextCoverageRelationshipLeadDefects(t *testing.T) {
	lead := "<strong>Anti-corruption layer.</strong>"
	cases := []struct{ name, repl, want string }{
		{"unbolded lead", "Anti-corruption layer.", "bold pattern lead"},
		{"nested tag in lead", "<strong>Anti-corruption <em>layer</em>.</strong>", "bold pattern lead"},
		{"empty lead", "<strong></strong>", "empty pattern lead"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := LoadSpec(planWith(t, lead, c.repl), cleanBreakdown())
			if err == nil {
				t.Fatal("LoadSpec accepted a relationship row it could not read")
			}
			if !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "unknown relationship") {
				t.Errorf("want a cause naming %q, got %v", c.want, err)
			}
		})
	}
}

// C3: requiredTerms (the SecObserve second-instance requirement).
func TestContextCoverageRequiredTermsDropped(t *testing.T) {
	m := replaceOnce(t, string(cleanMap()), " Same law, second instance: SecObserve → Application Domain.", " Same law.")
	if errs := Check([]byte(m), fixtureSpec(t)); !errsContain(errs, `terms must name "SecObserve → Application Domain"`) {
		t.Errorf("dropping the second-instance requirement went undetected: %v", errs)
	}
}

// C4: a table separator row of the wrong width.
func TestContextCoverageSeparatorWidth(t *testing.T) {
	hdr := "| Context | Slug | Kind | Glossary location | Responsibility |\n"
	cases := []struct{ name, sep string }{
		{"narrow separator", "|---|---|"},
		{"wide separator", "|---|---|---|---|---|---|"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := replaceOnce(t, string(cleanMap()), hdr+"|---|---|---|---|---|", hdr+c.sep)
			if errs := Check([]byte(m), fixtureSpec(t)); !errsContain(errs, "Contexts table separator has") {
				t.Errorf("want a separator-width error, got %v", errs)
			}
		})
	}
}
