package modelcheck

import "strings"

// The term-extraction rule (TASK-0080), part 1: the candidate lexicon.
//
// A term is "used in the v1 task cards" when one of its patterns (case
// insensitive, whole word) matches the plain text of at least one of the 78
// cards. Each lexicon term names the glossary entry it must resolve to: a
// canonical term (defined verbatim in every glossary), or a context term or
// sharpening note in some glossary. The lexicon holds the nine canonical terms
// with their plural and short forms, plus the other domain words the cards use
// that plan v2 §2 or the amendments ground. A word that cannot be grounded is
// not defined here; it is an owner question in the report.
//
// Every lexicon term must occur in at least one card (a stale entry fails),
// and the discovery net in glossary.go fails on any unlisted ALL-CAPS token
// used in three or more cards or any unlisted CamelCase token.
func DefaultLexicon() []LexTerm {
	return []LexTerm{
		// The nine canonical terms (plan v2 §2.2).
		{"Finding", []string{`findings?`}},
		{"Disposition", []string{`dispositions?`}},
		{"Exception", []string{`exceptions?`}},
		{"VEX statement", []string{`vex(?: statements?)?`}},
		{"Receipt", []string{`receipts?`}},
		{"Snapshot", []string{`snapshots?`}},
		{"Revocation", []string{`revocations?`}},
		{"Coverage Attestation", []string{`coverage attestations?`}},
		{"Hard Floor", []string{`hard[ -]floors?`}},
		// Context-local terms and sharpening notes.
		{"Producer", []string{`producers?`}},
		{"Provenance", []string{`provenance`}},
		{"Deduplication", []string{`dedup\w*`}},
		{"Exception budget", []string{`exception budgets?`}},
		{"TTL", []string{`TTL`}},
		{"Emergency exception", []string{`emergency exceptions?`}},
		{"Suppression", []string{`suppressions?`}},
		{"Scope", []string{`scopes?`, `scoped`}},
		{"Evidence object", []string{`evidence`}},
		{"Canonical Event Ledger", []string{`ledger`}},
		{"Retention", []string{`retention`}},
		{"Verification", []string{`verif\w+`}},
		{"Signature", []string{`signatures?`, `signed`, `signing`, `signs?`}},
		{"Domain event", []string{`events?`}},
		{"Attestation", []string{`attestations?`}},
		{"Run record", []string{`run records?`}},
		{"Policy bundle", []string{`policy bundles?`, `bundles?`}},
		{"Evaluation", []string{`evaluations?`}},
		{"Outcome", []string{`outcomes?`, `(?-i:ALLOW|DENY|REVIEW|INDETERMINATE|EXECUTION_ERROR)`}},
		{"Gate", []string{`gates?`}},
		{"Freshness", []string{`freshness`}},
		{"KEV listing", []string{`KEV(?:-listed)?`}},
		{"Canonical entity key", []string{`entity keys?`}},
		{"Alias", []string{`alias(?:es)?`}},
		{"Quarantine", []string{`quarantine[ds]?`}},
		{"High-water mark", []string{`high-water`}},
		{"Drift", []string{`drift`, `divergence`}},
		{"Projection", []string{`projections?`}},
	}
}

// DefaultExcluded is part 2 of the rule: tokens the discovery net finds in the
// cards that are deliberately not domain terms. Each carries its reason. A
// stale exclusion (a token no card contains) fails.
func DefaultExcluded() map[string]string {
	const method = "build-loop vocabulary (plan v2 §4), not a platform domain term"
	const product = "upstream product, tool or format name: an implementation detail, which a glossary entry may not name"
	const ops = "operational-target or pilot-metric vocabulary, not a domain-model concept; the owner may rule otherwise"
	const ctx = "bounded-context name, defined in GLOSSARY-MAP.md (plan v2 section 2.1), not a glossary entry"
	const arch = "architecture component name (implementation vocabulary), not a domain-model concept"
	return map[string]string{
		"RED": method, "GREEN": method, "REFACTOR": method, "TDD": method,
		"API": product, "CLI": product, "MCP": product, "OPA": product, "SARIF": product, "SBOM": product,
		"GitHub": product, "DefectDojo": product, "OpenCode": product, "RiskRancher": product, "SecObserve": product,
		"CVE": "vulnerability identifier scheme; named only inside the verbatim Finding entry as reference data",
		"KPI": ops, "RTO": ops,
		// Lowercase-word net (round 1): context names, architecture and programme words.
		"component": ctx, "domain": ctx, "governance": ctx, "identity": ctx, "policy": ctx,
		"kernel": arch, "service": arch, "controlplane": arch,
		"pilot":     "programme vocabulary (pilot order, plan v2 and AGENTS section 3), not a domain-model concept",
		"pinned":    "supply-chain and build vocabulary (vendor pinning), not a domain-model concept",
		"upstream":  "relationship-pattern word of plan v2 section 2.1.1 (upstream/downstream) and a name for third-party sources; not given an entry of its own",
		"canonical": "qualifier inside entries (canonical entity key, canonical serialisation, canonical contract); not a term of its own",
		"reason":    "ordinary word; reason codes are named inside the verbatim Receipt entry",
		"closed":    "part of the phrase fail closed (invariants P4/P5), which has no glossary entry; pending owner",
		// Interim exclusions the plan does not ground; each is an owner question in the TASK-0080 report.
		"agents":   "agent surface vocabulary (CAP-9); plan v2 maps no context to it, so no entry can be grounded; pending owner",
		"artifact": "used as a synonym of evidence object and as a build artifact; the synonym is not grounded in plan v2 section 2.3; pending owner",
		"digest":   "hash vocabulary (bundle digest, input digests); whether it is a term of its own or part of Evidence object is not grounded; pending owner",
		"contract": "the canonical contract and versioned contracts are named in plan v2 sections 2.2 and 2.4 but no owning context is given; pending owner",
		"decision": "used for the gate decision (Outcome), owner decisions and decision records alike; the senses are not separated in plan v2; pending owner",
		"store":    "storage vocabulary (sole-writer store, evidence store); which context owns the word is not grounded; pending owner",
	}
}

// DefaultLowerMinCards is the lowercase-word frequency net's threshold: a
// lowercase word of 5 or more letters used in at least this many distinct
// cards must be a lexicon term, a stop word or a reasoned exclusion.
const DefaultLowerMinCards = 10

// DefaultStopWords is part 3 of the rule: ordinary English, task-card
// boilerplate (the section labels every card carries) and build-loop or
// test vocabulary. A stop word is never a domain term. The list is the
// result of reading every word the net flagged on the real cards; adding a
// word here is a review decision, and a domain word must never be put here
// (give it a lexicon entry or a reasoned exclusion instead).
func DefaultStopWords() map[string]bool {
	const words = `above acceptance after against asserted asserts authored because before beyond cannot carries check
checklist class clean commit completion condition conventional criteria definition depends every exactly exist exists
fails failure first fixture fixtures format golden goldens green identical implement implementation inside language makes
milestone named names never normalized nothing posture refactor refined release returns review rolling second smallest
standard subtasks suite through unknown until without watch yields passes input inputs output error entry state record
records recorded rejected rejects refused schema scripts verifies wiring local capture drill control surface version
condition field config internal`
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return m
}
