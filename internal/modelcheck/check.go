package modelcheck

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Allowed values of the Basis column.
const (
	BasisPlan     = "plan-v2-§2.1"
	BasisInferred = "inferred-pending-owner"
)

var capRefRe = regexp.MustCompile(`CAP-\d+\b`)
var slugRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Relationship names and pattern names are derived from the plan's §2.1.1
// table on every run (Spec.Relationships). Only this one extra requirement is
// hard-coded: the plan's "second instance" sentence for the first relationship.
var requiredTerms = map[string][]string{
	"Dependency-Track → Component Domain": {"SecObserve → Application Domain"},
}

// patternPhrases splits the plan's pattern lead ("Upstream/downstream with
// conformist downstream", "Shared transport discipline, not a shared kernel
// of domain logic") into the phrases the map's Pattern cell must contain.
func patternPhrases(p string) []string {
	p = strings.ToLower(p)
	if i := strings.Index(p, ", not "); i >= 0 {
		p = p[:i]
	}
	var out []string
	for _, s := range strings.Split(p, " with ") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func checkWidths(t Table, label string) []error {
	var errs []error
	if t.SepCells != len(t.Header) {
		errs = append(errs, fmt.Errorf("%s table separator has %d cells, want %d", label, t.SepCells, len(t.Header)))
	}
	for i, r := range t.Rows {
		if len(r) != len(t.Header) {
			errs = append(errs, fmt.Errorf("%s table row %d has %d cells, want %d", label, i+1, len(r), len(t.Header)))
		}
	}
	return errs
}

type diagramEdge struct{ From, Label, To string }

// The nine labelled edges of the §2.1.1 diagram, with the SecObserve ACL
// edge that the plan states as the "second instance" of the first law.
var diagramEdges = []diagramEdge{
	{"Dependency-Track", "anti-corruption layer", "Component Domain"},
	{"SecObserve", "anti-corruption layer", "Application Domain"},
	{"Component Domain", "FindingDispositioned", "Canonical Event Ledger"},
	{"Application Domain", "FindingDispositioned", "Canonical Event Ledger"},
	{"Exception Domain", "ExceptionGranted / ExceptionExpired", "Canonical Event Ledger"},
	{"Canonical Event Ledger", "signed snapshots", "Policy Domain"},
	{"Canonical Event Ledger", "events (projection)", "Governance / Reporting"},
	{"Component Domain", "conformist, keys only", "Identity Domain"},
	{"Application Domain", "conformist, keys only", "Identity Domain"},
	{"Exception Domain", "conformist, keys only", "Identity Domain"},
	{"Evidence Domain", "wraps every flow", "Canonical Event Ledger"},
}

func cell(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.Trim(strings.TrimSpace(row[i]), "`")
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ";") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Check validates a GLOSSARY-MAP.md against the spec and returns every defect
// found (nil means the map is sound). Empty input is reported as "no
// GLOSSARY-MAP".
func Check(mapSrc []byte, spec *Spec) []error {
	if len(strings.TrimSpace(string(mapSrc))) == 0 {
		return []error{fmt.Errorf("no GLOSSARY-MAP: document is empty")}
	}
	var errs []error
	addf := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }

	known := map[string]ContextSpec{}
	for _, c := range spec.Contexts {
		known[c.Name] = c
	}

	// Contexts table.
	ct, ok := TableUnder(mapSrc, "Contexts")
	if !ok {
		addf(`no "Contexts" table`)
	} else {
		errs = append(errs, checkWidths(ct, "Contexts")...)
		ni, ki, si, gi := ct.Col("Context"), ct.Col("Kind"), ct.Col("Slug"), ct.Col("Glossary location")
		if ni < 0 || ki < 0 || si < 0 || gi < 0 {
			addf(`"Contexts" table needs columns Context, Slug, Kind, Glossary location (have %v)`, ct.Header)
		} else {
			rows := map[string][]string{}
			for _, r := range ct.Rows {
				n := cell(r, ni)
				if _, dup := rows[n]; dup {
					addf("context %q listed twice", n)
				}
				rows[n] = r
				if _, isKnown := known[n]; !isKnown {
					addf("unknown context %q in Contexts table (not in plan §2.1)", n)
				}
			}
			slugs, locs := map[string]string{}, map[string]string{}
			for _, c := range spec.Contexts {
				r, present := rows[c.Name]
				if !present {
					addf("context %q missing from the Contexts table", c.Name)
					continue
				}
				if k := cell(r, ki); k != c.Kind {
					addf("context %q has kind %q, want %q (plan §2.1)", c.Name, k, c.Kind)
				}
				slug := cell(r, si)
				if !slugRe.MatchString(slug) {
					addf("context %q has invalid slug %q", c.Name, slug)
				} else if prev, dup := slugs[slug]; dup {
					addf("slug %q used by both %q and %q", slug, prev, c.Name)
				}
				slugs[slug] = c.Name
				loc := cell(r, gi)
				switch {
				case loc == "" || path.IsAbs(loc) || strings.Contains(loc, `\`) || path.Clean(loc) != loc ||
					strings.HasPrefix(loc, "../") || path.Base(loc) != "GLOSSARY.md" ||
					!strings.Contains("/"+loc, "/"+slug+"/"):
					addf("glossary location %q for context %q is invalid (want a clean relative path ending %s/GLOSSARY.md)", loc, c.Name, slug)
				case locs[loc] != "":
					addf("glossary location %q used by both %q and %q", loc, locs[loc], c.Name)
				}
				if loc != "" {
					locs[loc] = c.Name
				}
			}
		}
	}

	// Capability table.
	covered := map[string]bool{}
	kt, ok := TableUnder(mapSrc, "Capability coverage")
	if !ok {
		addf(`no "Capability coverage" table`)
	} else {
		errs = append(errs, checkWidths(kt, "Capability coverage")...)
		ci, ni, xi, bi, ji := kt.Col("Capability"), kt.Col("Name"), kt.Col("Contexts"), kt.Col("Basis"), kt.Col("Justification")
		if ci < 0 || ni < 0 || xi < 0 || bi < 0 || ji < 0 {
			addf(`"Capability coverage" table needs columns Capability, Name, Contexts, Basis, Justification (have %v)`, kt.Header)
		} else {
			want := map[string]Capability{}
			for _, c := range spec.Capabilities {
				want[c.ID] = c
			}
			rows := map[string][]string{}
			for _, r := range kt.Rows {
				id := cell(r, ci)
				if _, dup := rows[id]; dup {
					addf("%s has more than one row", id)
				}
				rows[id] = r
				if _, isKnown := want[id]; !isKnown {
					addf("row for unknown capability %s (not in the execution breakdown)", id)
				}
			}
			for _, c := range spec.Capabilities {
				r, present := rows[c.ID]
				if !present {
					addf("%s has no row in the capability table", c.ID)
					continue
				}
				if n := cell(r, ni); n != c.Name {
					addf("%s name %q differs from the breakdown %q", c.ID, n, c.Name)
				}
				listed := splitList(cell(r, xi))
				if len(listed) == 0 {
					addf("%s maps to no context", c.ID)
				}
				for _, n := range listed {
					if _, isKnown := known[n]; !isKnown {
						addf("%s: unknown context %q", c.ID, n)
						continue
					}
					covered[n] = true
				}
				var planCtx []string
				for _, cx := range spec.Contexts {
					for _, ref := range capRefRe.FindAllString(cx.MapsTo, -1) {
						if ref == c.ID {
							planCtx = append(planCtx, cx.Name)
							break
						}
					}
				}
				switch basis := cell(r, bi); basis {
				case BasisPlan:
					if !sameSet(listed, planCtx) {
						addf("%s: Basis %s but its contexts %v differ from the plan §2.1 Maps-to column %v", c.ID, BasisPlan, listed, planCtx)
					}
				case BasisInferred:
					if len(planCtx) != 0 {
						addf("%s: Basis %s but plan §2.1 already maps it to %v", c.ID, BasisInferred, planCtx)
					}
					if cell(r, ji) == "" {
						addf("%s: inferred row has no justification", c.ID)
					}
				default:
					addf("%s: unknown Basis %q (allowed: %s, %s)", c.ID, basis, BasisPlan, BasisInferred)
				}
			}
		}
		for _, c := range spec.Contexts {
			if !covered[c.Name] {
				addf("context %q has no capability row", c.Name)
			}
		}
	}

	// Relationships.
	rt, ok := TableUnder(mapSrc, "Relationships")
	if !ok {
		addf(`no "Relationships" table`)
	} else {
		ri, pi, ti := rt.Col("Relationship"), rt.Col("Pattern"), rt.Col("Terms")
		if ri < 0 || pi < 0 || ti < 0 {
			addf(`"Relationships" table needs columns Relationship, Pattern, Terms (have %v)`, rt.Header)
		} else {
			errs = append(errs, checkWidths(rt, "Relationships")...)
			if len(spec.Relationships) == 0 {
				addf("spec has no relationships (plan §2.1.1 table not loaded)")
			}
			planRel := map[string]bool{}
			for _, e := range spec.Relationships {
				planRel[e.Name] = true
			}
			byName := map[string][]string{}
			for _, r := range rt.Rows {
				n := cell(r, ri)
				if _, dup := byName[n]; dup {
					addf("relationship %q listed twice", n)
				}
				byName[n] = r
				if !planRel[n] {
					addf("unknown relationship %q (not in plan §2.1.1)", n)
				}
			}
			for _, e := range spec.Relationships {
				r, present := byName[e.Name]
				if !present {
					addf("relationship %q missing", e.Name)
					continue
				}
				pat := strings.ToLower(cell(r, pi))
				for _, p := range patternPhrases(e.Pattern) {
					if !strings.Contains(pat, p) {
						addf("relationship %q: pattern %q lacks %q", e.Name, cell(r, pi), p)
					}
				}
				for _, term := range requiredTerms[e.Name] {
					if !strings.Contains(cell(r, ti), term) {
						addf("relationship %q: terms must name %q", e.Name, term)
					}
				}
			}
		}
	}

	errs = append(errs, checkDiagram(mapSrc, spec)...)
	return errs
}

var (
	nodeRe = regexp.MustCompile(`(\w+)\["([^"]+)"\]`)
	edgeRe = regexp.MustCompile(`(\w+)(?:\["[^"]*"\])?\s*(?:-->|-\.->)\|"([^"]*)"\|\s*(\w+)`)
)

func checkDiagram(mapSrc []byte, spec *Spec) []error {
	blocks := CodeBlocks(mapSrc, "mermaid", "Context map")
	if len(blocks) != 1 {
		return []error{fmt.Errorf(`diagram: want exactly one mermaid block under "Context map", found %d`, len(blocks))}
	}
	block := blocks[0]
	names := map[string]string{}
	for _, m := range nodeRe.FindAllStringSubmatch(block, -1) {
		names[m[1]] = m[2]
	}
	name := func(id string) string {
		if n, ok := names[id]; ok {
			return n
		}
		return id
	}
	have := map[string]bool{}
	for _, m := range edgeRe.FindAllStringSubmatch(block, -1) {
		have[name(m[1])+"\x00"+m[2]+"\x00"+name(m[3])] = true
	}
	var errs []error
	declared := map[string]bool{}
	for _, n := range names {
		declared[n] = true
	}
	for _, c := range spec.Contexts {
		if !declared[c.Name] {
			errs = append(errs, fmt.Errorf("diagram: context %q is not a node", c.Name))
		}
	}
	for _, e := range diagramEdges {
		found := false
		for k := range have {
			p := strings.Split(k, "\x00")
			if p[0] == e.From && p[2] == e.To && strings.Contains(p[1], e.Label) {
				found = true
				break
			}
		}
		if !found {
			errs = append(errs, fmt.Errorf("diagram: missing edge %q -[%s]-> %q", e.From, e.Label, e.To))
		}
	}
	return errs
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]int{}
	for _, x := range a {
		m[x]++
	}
	for _, x := range b {
		m[x]--
	}
	for _, v := range m {
		if v != 0 {
			return false
		}
	}
	return true
}
