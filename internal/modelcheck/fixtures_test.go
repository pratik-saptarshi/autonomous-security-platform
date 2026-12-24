package modelcheck

import "strings"

// Embedded clean fixtures. The negative cases are built by mutating these, so
// every defect is one precise edit of a map that passes.

const fence = "```"

func cleanMap() []byte {
	return []byte(strings.ReplaceAll(cleanMapTemplate, "FENCE", fence))
}

const cleanMapTemplate = `# Glossary map (fixture)

## Contexts

| Context | Slug | Kind | Glossary location | Responsibility |
|---|---|---|---|---|
| Component Domain | component-domain | Core | contexts/component-domain/GLOSSARY.md | Third-party component posture. |
| Application Domain | application-domain | Core | contexts/application-domain/GLOSSARY.md | First-party findings. |
| Exception Domain | exception-domain | Core | contexts/exception-domain/GLOSSARY.md | Business exceptions to findings. |
| Evidence Domain | evidence-domain | Core | contexts/evidence-domain/GLOSSARY.md | Artifacts and their authenticity. |
| Policy Domain | policy-domain | Core | contexts/policy-domain/GLOSSARY.md | The gate. |
| Identity Domain | identity-domain | Supporting | contexts/identity-domain/GLOSSARY.md | Who and what things are. |
| Governance / Reporting | governance-reporting | Supporting | contexts/governance-reporting/GLOSSARY.md | Read-side accountability. |

## Capability coverage

| Capability | Name | Contexts | Basis | Justification |
|---|---|---|---|---|
| CAP-0 | Eval & TDD infrastructure | Component Domain; Application Domain; Exception Domain; Evidence Domain; Policy Domain; Identity Domain; Governance / Reporting | inferred-pending-owner | Cross-cutting method apparatus; maps to all seven. |
| CAP-1 | Canonical contracts & untrusted-input parsers | Identity Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-2 | Assurance kernel & CLI | Evidence Domain; Policy Domain | inferred-pending-owner | Kernel produces receipts and evaluates the gate. |
| CAP-3 | Policy gate (OPA) | Policy Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-4 | Signing & evidence store | Evidence Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-5 | Component domain — Dependency-Track | Component Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-6 | GitHub-native surface & worker runners | Evidence Domain | inferred-pending-owner | Workers hand validated artifacts to the publisher. |
| CAP-7 | Application domain — SecObserve | Application Domain | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-8 | Governance & control plane | Exception Domain; Identity Domain; Governance / Reporting | plan-v2-§2.1 | Plan §2.1 Maps-to column. |
| CAP-9 | Agent surface & demand-gated extensions | Evidence Domain; Exception Domain | inferred-pending-owner | Agents read evidence and may only request exceptions. |

## Context map

FENCEmermaid
flowchart TD
  DT["Dependency-Track"] -->|"anti-corruption layer"| COMP["Component Domain"]
  SO["SecObserve"] -->|"anti-corruption layer"| APP["Application Domain"]
  COMP -->|"FindingDispositioned events"| LEDGER["Canonical Event Ledger"]
  APP -->|"FindingDispositioned events"| LEDGER
  EXC["Exception Domain"] -->|"ExceptionGranted / ExceptionExpired events"| LEDGER
  LEDGER -->|"signed snapshots"| POL["Policy Domain"]
  LEDGER -->|"events (projection)"| GOV["Governance / Reporting"]
  COMP -.->|"conformist, keys only"| ID["Identity Domain"]
  APP -.->|"conformist, keys only"| ID
  EXC -.->|"conformist, keys only"| ID
  EVD["Evidence Domain"] -.->|"wraps every flow"| LEDGER
FENCE

## Relationships

| Relationship | Pattern | Terms |
|---|---|---|
| Dependency-Track → Component Domain | anti-corruption layer | Foreign model translated at the boundary. Same law, second instance: SecObserve → Application Domain. |
| Component / Application → Policy | upstream/downstream, conformist downstream | Policy conforms to the signed snapshot contract. |
| Exception Domain → Policy | upstream/downstream | Policy consumes the signed exception snapshot. |
| All contexts → Identity | conformist on keys only | Canonical entity key adopted verbatim. |
| All contexts → Evidence | shared transport discipline | Not a shared kernel of domain logic. |
| Governance / Reporting ← all | downstream projection, read-only | Projects the other contexts' events. |
`

func cleanBreakdown() []byte {
	var b strings.Builder
	b.WriteString("<h2>2 · Hierarchy index</h2>\n")
	for _, c := range [][2]string{
		{"CAP-0", "Eval &amp; TDD infrastructure"},
		{"CAP-1", "Canonical contracts &amp; untrusted-input parsers"},
		{"CAP-2", "Assurance kernel &amp; CLI"},
		{"CAP-3", "Policy gate (OPA)"},
		{"CAP-4", "Signing &amp; evidence store"},
		{"CAP-5", "Component domain — Dependency-Track"},
		{"CAP-6", "GitHub-native surface &amp; worker runners"},
		{"CAP-7", "Application domain — SecObserve"},
		{"CAP-8", "Governance &amp; control plane"},
		{"CAP-9", "Agent surface &amp; demand-gated extensions"},
	} {
		b.WriteString("<h3>" + c[0] + " · " + c[1] + "</h3><p class=\"mut\">x</p>\n<table><tr><th>Feature</th></tr></table>\n")
	}
	return []byte(b.String())
}

func cleanPlan() []byte {
	rows := [][3]string{
		{"Component Domain", "Core", "CAP-5 · v1.1 component domain · pilot #1"},
		{"Application Domain", "Core", "CAP-7 · v1.1 application domain · pilot #2"},
		{"Exception Domain", "Core", "CAP-8 (FEAT-8.2/8.3) · §12, D1"},
		{"Evidence Domain", "Core", "CAP-4 · §09, P3"},
		{"Policy Domain", "Core", "CAP-3 · §10, D2/D6/D7"},
		{"Identity Domain", "Supporting", "CAP-1 (FEAT-1.3) + CAP-8 (FEAT-8.1) · §08"},
		{"Governance / Reporting", "Supporting", "CAP-8 (FEAT-8.5) · §20 T2/T3/T7"},
	}
	var b strings.Builder
	b.WriteString("<h3>2.1 Bounded-context map</h3>\n<table>\n")
	b.WriteString("<tr><th>Context</th><th>Kind</th><th>Responsibility</th><th>Maps to (v1 / v1.1)</th></tr>\n")
	for _, r := range rows {
		b.WriteString("<tr><td><strong>" + r[0] + "</strong></td><td>" + r[1] + "</td><td>Responsibility text.</td><td>" + r[2] + "</td></tr>\n")
	}
	b.WriteString("</table>\n<h3>2.1.1 Context relationships</h3>\n<pre>ascii</pre>\n<table>\n")
	b.WriteString("<tr><th style=\"width:26%\">Relationship</th><th>Terms</th></tr>\n")
	for _, r := range [][2]string{
		{"Dependency-Track → Component Domain", "Anti-corruption layer."},
		{"Component / Application → Policy", "Upstream/downstream with conformist downstream."},
		{"Exception Domain → Policy", "Upstream/downstream."},
		{"All contexts → Identity", "Conformist on keys only."},
		{"All contexts → Evidence", "Shared transport discipline, not a shared kernel of domain logic."},
		{"Governance / Reporting ← all", "Downstream projection."},
	} {
		b.WriteString("<tr><td>" + r[0] + "</td><td><strong>" + r[1] + "</strong> Further terms.</td></tr>\n")
	}
	b.WriteString("</table>\n")
	return []byte(b.String())
}
