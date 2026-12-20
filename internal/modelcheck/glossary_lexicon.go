package modelcheck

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
		{"Evidence object", []string{`evidence`}},
		{"Canonical Event Ledger", []string{`ledger`}},
		{"Retention", []string{`retention`}},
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
	return map[string]string{
		"RED": method, "GREEN": method, "REFACTOR": method, "TDD": method,
		"API": product, "CLI": product, "MCP": product, "OPA": product, "SARIF": product, "SBOM": product,
		"GitHub": product, "DefectDojo": product, "OpenCode": product, "RiskRancher": product, "SecObserve": product,
		"CVE": "vulnerability identifier scheme; named only inside the verbatim Finding entry as reference data",
		"KPI": ops, "RTO": ops,
	}
}
