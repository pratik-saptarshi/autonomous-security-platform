package modelcheck

import (
	"strings"
	"testing"
)

// Clean fixtures for the glossary completeness eval. Negative cases are
// single-edit mutations of these; each mutation asserts its target occurs
// exactly once.

var fixtureCanon = []struct{ name, def, not string }{
	{"Finding", "A single, identified assertion &amp; more. One home domain.", "Not an <em>alert</em> or issue."},
	{"Disposition", "The technical judgement recorded against a finding.", "Not an exception."},
	{"Exception", "A time-boxed, scoped <em>business</em> acceptance.", "Not a suppression or mute."},
	{"VEX statement", "A signed statement about <em>applicability</em>.", "Not an exception."},
	{"Receipt", "The signed record of one gate evaluation.", "Not a log line."},
	{"Snapshot", "A signed, versioned, point-in-time assembly.", "Not a live query."},
	{"Revocation", "A signed, short-lived feed entry withdrawing something granted.", "Not an edit."},
	{"Coverage Attestation", "A signed statement of which producers ran.", "Not an exit code."},
	{"Hard Floor", "The non-tunable policy rule.", "Not a threshold."},
}

func fixturePlanGlossary() []byte {
	var b strings.Builder
	b.WriteString("<h3>2.2 Ubiquitous language — the glossary (canonical definitions)</h3>\n<p>intro</p>\n<table>\n")
	b.WriteString("<tr><th style=\"width:16%\">Term</th><th>Definition (canonical)</th><th>Not this</th></tr>\n")
	for _, r := range fixtureCanon {
		b.WriteString("<tr><td><strong>" + r.name + "</strong></td><td>" + r.def + "</td><td>" + r.not + "</td></tr>\n")
	}
	b.WriteString("</table>\n<h3>2.3 Aggregates</h3>\n")
	return []byte(b.String())
}

func fixtureCards() []byte { return fixtureCardsWith("") }

// fixtureCardsWith appends extra text to every card (used to plant tokens).
func fixtureCardsWith(extra string) []byte {
	card := func(id, body string) string {
		return `<article class="task" id="` + id + `"><h4><span class="tid">` + id + `</span> Title</h4>` +
			`<p class="meta">CAP-0 · FEAT-0.1</p><ul><li>` + body + extra + `</li></ul></article>` + "\n"
	}
	return []byte("<h2>cards</h2>\n" +
		card("TASK-0001", "Findings from a producer are recorded; each disposition and exception is stored; a VEX statement names a product.") +
		card("TASK-0002", "A receipt is signed over a snapshot; revocation of a grant; a coverage attestation per run; the hard floor blocks; INDETERMINATE.") +
		card("TASK-0003", "The ledger replays events; an expired exception has a TTL; outcome INDETERMINATE when evidence is stale; bare attestation records.") +
		card("TASK-0004", "INDETERMINATE again; INDETERMINATE a third time; TTL and TTL; SecObserve suppression is advisory. TestFoo runs."))
}

// fixtureLexicon: the nine canonical terms plus four context-local ones and one
// sharpening-note term.
func fixtureLexicon() []LexTerm {
	return []LexTerm{
		{"Finding", []string{`findings?`}},
		{"Disposition", []string{`dispositions?`}},
		{"Exception", []string{`exceptions?`}},
		{"VEX statement", []string{`vex(?: statements?)?`}},
		{"Receipt", []string{`receipts?`}},
		{"Snapshot", []string{`snapshots?`}},
		{"Revocation", []string{`revocations?`}},
		{"Coverage Attestation", []string{`coverage attestations?`}},
		{"Hard Floor", []string{`hard floor`}},
		{"Producer", []string{`producers?`}},
		{"Canonical Event Ledger", []string{`ledger`}},
		{"TTL", []string{`TTL`}},
		{"Outcome", []string{`INDETERMINATE`, `outcomes?`}},
		{"Attestation", []string{`attestation`}},
	}
}

func fixtureExcluded() map[string]string {
	return map[string]string{"SecObserve": "named upstream product; an implementation detail, never glossary text"}
}

// fixtureLocal gives each context's local terms: slug -> rows of
// {name, definition, not-this}. "Sharpening" rows are {name, note}.
var fixtureLocal = map[string][][3]string{
	"component-domain":     {{"Component finding", "A finding whose home is the Component Domain.", "Not an application finding."}},
	"application-domain":   {{"Producer", "A named source that reports findings.", "Not a reviewer."}},
	"exception-domain":     {{"TTL", "The bounded lifetime of an exception.", "Not a renewal."}},
	"evidence-domain":      {{"Canonical Event Ledger", "The append-only record of domain events.", "Not a log line."}},
	"policy-domain":        {{"Outcome", "The result of one evaluation.", "Not a score."}},
	"identity-domain":      {{"Alias", "A mapping to a canonical key.", "Not a second key."}},
	"governance-reporting": {{"Drift", "A projection disagreeing with a signed snapshot.", "Not a repair."}},
}

var fixtureSharpen = map[string][][2]string{
	"evidence-domain": {{"Attestation", "Bare use in the cards is ambiguous; only the Coverage Attestation is defined here."}},
}

const clean0080MapSlugs = "component-domain application-domain exception-domain evidence-domain policy-domain identity-domain governance-reporting"

func fixtureGlossarySpec(t *testing.T) *GlossarySpec {
	t.Helper()
	s, err := LoadGlossarySpec(fixturePlanGlossary(), fixtureCards(), cleanMap())
	if err != nil {
		t.Fatalf("LoadGlossarySpec on clean fixtures: %v", err)
	}
	s.Lexicon = fixtureLexicon()
	s.Excluded = fixtureExcluded()
	return s
}

// cleanGlossaries renders the seven glossary files from the spec.
func cleanGlossaries(t *testing.T, s *GlossarySpec) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, c := range s.Contexts {
		var b strings.Builder
		b.WriteString("# Glossary — " + c.Name + "\n\n")
		b.WriteString("This glossary belongs to the " + c.Name + " context. The canonical terms are shared across all contexts and are identical in every glossary.\n\n")
		b.WriteString("## Canonical terms\n\n| Term | Definition (canonical) | Not this |\n|---|---|---|\n")
		for _, k := range s.Canonical {
			b.WriteString("| " + k.Name + " | " + k.Definition + " | " + k.NotThis + " |\n")
		}
		b.WriteString("\n## Context terms\n\n| Term | Definition | Not this |\n|---|---|---|\n")
		for _, r := range fixtureLocal[c.Slug] {
			b.WriteString("| " + r[0] + " | " + r[1] + " | " + r[2] + " |\n")
		}
		b.WriteString("\n## Sharpening notes\n\n| Term | Sharpening note |\n|---|---|\n")
		for _, r := range fixtureSharpen[c.Slug] {
			b.WriteString("| " + r[0] + " | " + r[1] + " |\n")
		}
		out[c.Path] = []byte(b.String())
	}
	return out
}
