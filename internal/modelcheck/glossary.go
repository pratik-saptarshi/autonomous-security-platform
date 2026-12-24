package modelcheck

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// TASK-0080 glossary completeness checker. Everything it compares against is
// derived on every run from the plan (§2.2), the execution breakdown (the 78
// v1 task cards) and GLOSSARY-MAP.md (glossary locations). The term-extraction
// rule is documented in docs/sdd/TASK-0080/report.md and on ExtractTerms.

// CanonTerm is one row of plan v2 §2.2 (term, definition, "not this").
type CanonTerm struct{ Name, Definition, NotThis string }

// GlossaryContext is a bounded context and the glossary path the map records.
type GlossaryContext struct{ Name, Slug, Path string }

// Card is the plain text of one v1 task card.
type Card struct{ ID, Text string }

// LexTerm is a candidate domain term of the extraction rule: the glossary
// entry name it must resolve to, and case-insensitive word patterns that find
// it in the cards.
type LexTerm struct {
	Name     string
	Patterns []string
}

// GlossarySpec is derived from the plan, the breakdown and the map.
type GlossarySpec struct {
	Canonical []CanonTerm
	Contexts  []GlossaryContext
	Cards     []Card
	Lexicon   []LexTerm
	Excluded  map[string]string // token -> reason it is not a domain term
	// LowerMinCards and StopWords configure the lowercase-word frequency net:
	// a lowercase word of 5+ letters used in at least LowerMinCards distinct
	// cards must be a lexicon term, a stop word or a reasoned exclusion.
	LowerMinCards int
	StopWords     map[string]bool
}

// ExtractedTerm is one candidate found in the cards and where it resolved
// ("canonical", a glossary path, or "" when unresolved).
type ExtractedTerm struct {
	Name       string
	Cards      int
	ResolvedIn string
}

var (
	spaceRe   = regexp.MustCompile(`\s+`)
	termRowRe = regexp.MustCompile(`(?s)<tr><td><strong>([^<]+)</strong></td><td>(.*?)</td><td>(.*?)</td></tr>`)
)

const termSectionMarker = "2.2 Ubiquitous language"

// NormalizeText strips tags, decodes entities and collapses whitespace.
func NormalizeText(s string) string {
	return strings.TrimSpace(spaceRe.ReplaceAllString(html.UnescapeString(tagRe.ReplaceAllString(s, "")), " "))
}

func cardText(s string) string {
	return strings.TrimSpace(spaceRe.ReplaceAllString(html.UnescapeString(tagRe.ReplaceAllString(s, " ")), " "))
}

// LoadGlossarySpec derives the spec from the plan, breakdown and map.
func LoadGlossarySpec(planHTML, breakdownHTML, mapSrc []byte) (*GlossarySpec, error) {
	s := &GlossarySpec{Lexicon: DefaultLexicon(), Excluded: DefaultExcluded(), LowerMinCards: DefaultLowerMinCards, StopWords: DefaultStopWords()}
	plan := string(planHTML)
	i := strings.Index(plan, termSectionMarker)
	if i < 0 {
		return nil, fmt.Errorf("plan: section %q (§2.2) not found", termSectionMarker)
	}
	sec := plan[i:]
	if j := strings.Index(sec, "</table>"); j >= 0 {
		sec = sec[:j]
	}
	for _, m := range termRowRe.FindAllStringSubmatch(sec, -1) {
		s.Canonical = append(s.Canonical, CanonTerm{Name: NormalizeText(m[1]), Definition: NormalizeText(m[2]), NotThis: NormalizeText(m[3])})
	}
	if rows := strings.Count(sec, "<tr><td"); rows != len(s.Canonical) {
		return nil, fmt.Errorf("plan §2.2: %d table rows but only %d have a bold term and two cells (a row that cannot be read)", rows, len(s.Canonical))
	}
	if len(s.Canonical) == 0 {
		return nil, errors.New("plan §2.2: no canonical term rows found")
	}
	seen := map[string]bool{}
	for _, c := range s.Canonical {
		if c.Name == "" || c.Definition == "" || c.NotThis == "" || seen[c.Name] {
			return nil, fmt.Errorf("plan §2.2: canonical term %q is empty, incomplete or duplicated", c.Name)
		}
		seen[c.Name] = true
	}

	ct, ok := TableUnder(mapSrc, "Contexts")
	if !ok {
		return nil, errors.New(`map: no "Contexts" table`)
	}
	ni, si, li := ct.Col("Context"), ct.Col("Slug"), ct.Col("Glossary location")
	if ni < 0 || si < 0 || li < 0 {
		return nil, fmt.Errorf(`map: "Contexts" table needs columns Context, Slug, Glossary location (have %v)`, ct.Header)
	}
	for _, r := range ct.Rows {
		if len(r) != len(ct.Header) {
			return nil, fmt.Errorf("map: Contexts table row has %d cells, want %d", len(r), len(ct.Header))
		}
		s.Contexts = append(s.Contexts, GlossaryContext{Name: cell(r, ni), Slug: cell(r, si), Path: cell(r, li)})
	}
	if len(s.Contexts) == 0 {
		return nil, errors.New("map: no contexts listed")
	}

	for _, part := range strings.Split(string(breakdownHTML), `<article class="task" id="`)[1:] {
		id := part[:strings.Index(part, `"`)]
		if e := strings.Index(part, "</article>"); e >= 0 {
			part = part[:e]
		}
		s.Cards = append(s.Cards, Card{ID: id, Text: cardText(part)})
	}
	if len(s.Cards) == 0 {
		return nil, errors.New("breakdown: no task cards found")
	}
	return s, nil
}

// Implementation-detail deny set (documented in the report). A glossary entry
// may not name a file, a path, a flag, a code span, a URL, a language or a
// product/tool. Verbatim canonical text wins over this set: a narrow per-term
// allowance (canonicalAllowance) exists for that case.
var denyPatterns = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"code span", regexp.MustCompile("`")},
	{"URL", regexp.MustCompile(`(?i)https?://|\bwww\.|\bgithub\.com`)},
	{"file name", regexp.MustCompile(`(?i)\b[\w-]+\.(?:md|go|rs|json|ya?ml|toml|sh|html?|txt|tsv|csv|sql|proto|rego|py|js|ts|mod|sum|lock|cfg|conf|ini|xml|log)\b`)},
	{"path", regexp.MustCompile(`(?:^|\s)(?:\./|~/|/[\w.-])|[\w.-]+/[\w.-]+/[\w.-]+|\b(?:internal|cmd|docs|src|pkg|scripts|testdata|contexts)/`)},
	{"flag", regexp.MustCompile(`(?:^|\s)--?[A-Za-z][\w-]*`)},
	{"identifier", regexp.MustCompile(`\b(?:[a-z]+[A-Z][A-Za-z0-9]*|[A-Z][a-z0-9]+[A-Z][A-Za-z0-9]*)\b`)},
	{"call shape", regexp.MustCompile(`\w\(\)`)},
	{"environment-variable shape", regexp.MustCompile(`\b[A-Z][A-Z0-9]*(?:_[A-Z0-9]+)+\b`)},
	{"domain name", regexp.MustCompile(`(?i)\b[a-z0-9-]+\.(?:com|org|net|io|dev|ai|co|app|cloud|info|xyz)\b`)},
	{"code markup", regexp.MustCompile(`(?i)</?code\b|~~~`)},
	{"build file", regexp.MustCompile(`\b(?:Makefile|Dockerfile|Jenkinsfile|Procfile|Gemfile|Vagrantfile|Rakefile|CODEOWNERS)\b`)},
	{"directory path", regexp.MustCompile(`(?:^|[^\w/])(?:data|var|usr|etc|tmp|home|opt|bin|lib|src|pkg|cmd|build|dist|config|configs|receipts|snapshots|logs|out|output|eval|rust|kernel|gateway)/[\w.-]+`)},
	{"language or tool", regexp.MustCompile(`\b(?:Hugging Face|fastembed|ONNX|Trivy|Semgrep|Redis|Kafka|Terraform|npm|git|curl|Python|Rust|Go|Cargo|Dependency-Track|SecObserve|DefectDojo|Faraday|RiskRancher|OPA|Rego|[Cc]osign|Sigstore|in-toto|CycloneDX|SPDX|SARIF|GitHub|NeuroStrata|GUAC|Mermaid|gitleaks|OpenCode|PostgreSQL|SQLite|Docker|Kubernetes|JSON|YAML|TOML|SQL|HTTPS?|REST|gRPC|SDK|CLI|MCP)\b`)},
}

// canonicalAllowance holds narrow, documented per-term allowances for
// verbatim canonical text that trips the deny set. Empty: no canonical text
// trips it (see the report).
var canonicalAllowance = map[string][]string{}

// allowedConstants are named gate outcomes, which have the environment-variable
// shape but are domain vocabulary (plan v2 §2.3).
var allowedConstants = map[string]bool{"EXECUTION_ERROR": true}

// ImplementationDetails returns the deny-pattern matches found in text. A fixed
// deny set can never prove that no implementation detail is present.
func ImplementationDetails(text string) []string {
	var out []string
	for _, d := range denyPatterns {
		for _, m := range d.re.FindAllString(text, -1) {
			if allowedConstants[strings.TrimSpace(m)] {
				continue
			}
			out = append(out, d.kind+" "+fmt.Sprintf("%q", strings.TrimSpace(m)))
		}
	}
	return out
}

func lexRegexp(l LexTerm) (*regexp.Regexp, error) {
	if len(l.Patterns) == 0 {
		return nil, errors.New("no patterns")
	}
	return regexp.Compile(`(?i)\b(?:` + strings.Join(l.Patterns, "|") + `)\b`)
}

func lexFull(l LexTerm) (*regexp.Regexp, error) {
	return regexp.Compile(`(?i)^(?:` + strings.Join(l.Patterns, "|") + `)$`)
}

func sectionTable(src []byte, heading string) (Table, int) {
	n := 0
	var first Table
	for _, t := range ParseTables(src) {
		if t.Heading == heading {
			if n == 0 {
				first = t
			}
			n++
		}
	}
	return first, n
}

type localEntry struct{ name, path string }

// CheckGlossaries validates the glossary files (keyed by repo path) against
// the spec and returns every defect found (nil means sound).
func CheckGlossaries(files map[string][]byte, spec *GlossarySpec) []error {
	var errs []error
	addf := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	if len(spec.Canonical) == 0 || len(spec.Contexts) == 0 || len(spec.Cards) == 0 {
		return []error{errors.New("glossary spec is empty (no canonical terms, contexts or cards): failing closed")}
	}

	canonByName := map[string]CanonTerm{}
	canonLower := map[string]string{}
	for _, c := range spec.Canonical {
		canonByName[c.Name] = c
		canonLower[strings.ToLower(c.Name)] = c.Name
	}
	// Patterns of lexicon entries that are canonical terms: a local entry whose
	// name fully matches one of them is a redefinition (plural, bare "VEX").
	var canonFull []struct {
		name string
		re   *regexp.Regexp
	}
	for _, l := range spec.Lexicon {
		if _, ok := canonLower[strings.ToLower(l.Name)]; !ok {
			continue
		}
		if re, err := lexFull(l); err == nil {
			canonFull = append(canonFull, struct {
				name string
				re   *regexp.Regexp
			}{l.Name, re})
		}
	}
	redefines := func(name string) string {
		n := strings.ToLower(strings.TrimSpace(name))
		if c, ok := canonLower[n]; ok {
			return c
		}
		for _, c := range canonFull {
			if c.re.MatchString(n) {
				return c.name
			}
		}
		return ""
	}

	known := map[string]bool{}
	index := map[string]string{} // lower-case local or sharpening name -> path
	for _, c := range spec.Contexts {
		known[c.Path] = true
	}
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if !known[p] {
			addf("%s: not a glossary location in the map", p)
		}
	}

	for _, c := range spec.Contexts {
		p := c.Path
		src, present := files[p]
		if !present {
			addf("%s: file missing", p)
			continue
		}
		if len(strings.TrimSpace(string(src))) == 0 {
			addf("%s: file is empty", p)
			continue
		}
		text := string(src)
		if !strings.Contains(text, "This glossary belongs to the "+c.Name+" context.") {
			addf(`%s: must state that it belongs to the %s context ("This glossary belongs to the %s context.")`, p, c.Name, c.Name)
		}
		if !strings.Contains(text, "canonical terms are shared across all contexts") {
			addf("%s: must state that the canonical terms are shared across all contexts", p)
		}
		errs = append(errs, checkStructure(p, c.Name, text)...)
		detail := func(section, entry, cellText string) {
			for _, d := range ImplementationDetails(cellText) {
				allowed := false
				for _, a := range canonicalAllowance[entry] {
					if strings.Contains(d, a) {
						allowed = true
					}
				}
				if !allowed {
					addf("%s: implementation detail in %s entry %q: %s", p, section, entry, d)
				}
			}
		}
		get := func(heading string) (Table, bool) {
			t, n := sectionTable(src, heading)
			switch {
			case n == 0:
				addf(`%s: no %q table`, p, heading)
			case n > 1:
				addf(`%s: %q table appears %d times`, p, heading, n)
			default:
				return t, true
			}
			return Table{}, false
		}
		need := func(t Table, heading string, cols ...string) (idx []int, ok bool) {
			ok = true
			for _, col := range cols {
				i := t.Col(col)
				if i < 0 {
					addf("%s: %q table needs column %q (have %v)", p, heading, col, t.Header)
					ok = false
				}
				idx = append(idx, i)
			}
			return
		}
		label := func(h string) string { return h }

		// Canonical terms.
		if t, ok := get("Canonical terms"); ok {
			for _, e := range checkWidths(t, label("Canonical terms")) {
				addf("%s: %v", p, e)
			}
			if idx, ok := need(t, "Canonical terms", "Term", "Definition (canonical)", "Not this"); ok {
				rows := map[string][]string{}
				for _, r := range t.Rows {
					n := NormalizeText(cell(r, idx[0]))
					if _, dup := rows[n]; dup {
						addf("%s: canonical term %q listed twice", p, n)
					}
					rows[n] = r
					if _, isCanon := canonLower[strings.ToLower(n)]; !isCanon {
						addf("%s: unknown term %q in the Canonical terms table (only the plan §2.2 terms belong here)", p, n)
					}
					if ct, known := canonByName[n]; !known || NormalizeText(cell(r, idx[1])) != ct.Definition || NormalizeText(cell(r, idx[2])) != ct.NotThis {
						detail("canonical", n, n+" "+cell(r, idx[1])+" "+cell(r, idx[2]))
					}
				}
				for _, ct := range spec.Canonical {
					r, ok := rows[ct.Name]
					if !ok {
						addf("%s: canonical term %q is undefined", p, ct.Name)
						continue
					}
					if NormalizeText(cell(r, idx[1])) != ct.Definition {
						addf("%s: canonical term %q: definition differs from plan §2.2", p, ct.Name)
					}
					if NormalizeText(cell(r, idx[2])) != ct.NotThis {
						addf(`%s: canonical term %q: "not this" differs from plan §2.2`, p, ct.Name)
					}
				}
			}
		}

		// Context terms.
		if t, ok := get("Context terms"); ok {
			for _, e := range checkWidths(t, "Context terms") {
				addf("%s: %v", p, e)
			}
			if len(t.Rows) == 0 {
				addf("%s: Context terms table has no rows", p)
			}
			if idx, ok := need(t, "Context terms", "Term", "Definition", "Not this"); ok {
				seen := map[string]bool{}
				for _, r := range t.Rows {
					n := NormalizeText(cell(r, idx[0]))
					def, not := NormalizeText(cell(r, idx[1])), NormalizeText(cell(r, idx[2]))
					if n == "" {
						addf("%s: context term with an empty name", p)
						continue
					}
					if seen[strings.ToLower(n)] {
						addf("%s: context term %q listed twice", p, n)
					}
					seen[strings.ToLower(n)] = true
					index[strings.ToLower(n)] = p
					if c := redefines(n); c != "" {
						addf("%s: context term %q redefines a canonical term (%s); local glossaries may never redefine them", p, n, c)
					}
					if def == "" {
						addf("%s: context term %q has an empty definition", p, n)
					}
					if not == "" {
						addf(`%s: context term %q has an empty "not this"`, p, n)
					}
					if isRunRecord(n) && runRecordAsReceipt(def) {
						addf(`%s: "Run record" must not be defined as a receipt (amendment A4-R5: it is not a plan §2.2 Receipt)`, p)
					}
					detail("context", n, n+" "+def+" "+not)
				}
			}
		}

		// Sharpening notes.
		if t, ok := get("Sharpening notes"); ok {
			for _, e := range checkWidths(t, "Sharpening notes") {
				addf("%s: %v", p, e)
			}
			if idx, ok := need(t, "Sharpening notes", "Term", "Sharpening note"); ok {
				seen := map[string]bool{}
				for _, r := range t.Rows {
					n := NormalizeText(cell(r, idx[0]))
					note := NormalizeText(cell(r, idx[1]))
					if n == "" {
						addf("%s: sharpening note with an empty term", p)
						continue
					}
					if seen[strings.ToLower(n)] {
						addf("%s: sharpening note for %q listed twice", p, n)
					}
					seen[strings.ToLower(n)] = true
					if cn := redefines(n); cn != "" {
						addf("%s: sharpening note %q carries a canonical term's name (%s); sharpening notes may never stand in for a canonical entry", p, n, cn)
					}
					if isRunRecord(n) && runRecordAsReceipt(note) {
						addf(`%s: "Run record" must not be defined as a receipt (amendment A4-R5: it is not a plan §2.2 Receipt)`, p)
					}
					if note == "" {
						addf("%s: sharpening note for %q is empty", p, n)
						continue
					}
					if _, dup := index[strings.ToLower(n)]; !dup {
						index[strings.ToLower(n)] = p
					}
					detail("sharpening", n, n+" "+note)
				}
			}
		}
	}

	// Term extraction and resolution.
	lexRe := map[string]*regexp.Regexp{}
	for _, c := range spec.Canonical {
		found := false
		for _, l := range spec.Lexicon {
			if strings.EqualFold(l.Name, c.Name) {
				found = true
			}
		}
		if !found {
			addf("canonical term %q has no lexicon entry (the extraction rule would not see it)", c.Name)
		}
	}
	for _, l := range spec.Lexicon {
		re, err := lexRegexp(l)
		if err != nil {
			addf("lexicon term %q: bad pattern: %v", l.Name, err)
			continue
		}
		lexRe[l.Name] = re
	}
	for _, e := range extract(spec, index, lexRe) {
		switch {
		case e.Cards == 0:
			addf("lexicon term %q occurs in no v1 task card (stale entry)", e.Name)
		case e.ResolvedIn == "":
			addf("term %q used in the v1 task cards has no glossary entry (add a context term or a sharpening note)", e.Name)
		}
	}
	errs = append(errs, discover(spec, lexRe)...)
	return errs
}

func extract(spec *GlossarySpec, index map[string]string, lexRe map[string]*regexp.Regexp) []ExtractedTerm {
	canon := map[string]bool{}
	for _, c := range spec.Canonical {
		canon[strings.ToLower(c.Name)] = true
	}
	var out []ExtractedTerm
	for _, l := range spec.Lexicon {
		re, ok := lexRe[l.Name]
		if !ok {
			continue
		}
		e := ExtractedTerm{Name: l.Name}
		for _, c := range spec.Cards {
			if re.MatchString(c.Text) {
				e.Cards++
			}
		}
		switch {
		case canon[strings.ToLower(l.Name)]:
			e.ResolvedIn = "canonical"
		default:
			e.ResolvedIn = index[strings.ToLower(l.Name)]
		}
		out = append(out, e)
	}
	return out
}

// ExtractTerms applies the extraction rule to the spec's cards: for every
// lexicon term, the number of cards that use it and where it resolves.
func ExtractTerms(spec *GlossarySpec, files map[string][]byte) []ExtractedTerm {
	index := map[string]string{}
	for _, c := range spec.Contexts {
		src := files[c.Path]
		for _, h := range []string{"Context terms", "Sharpening notes"} {
			if t, n := sectionTable(src, h); n == 1 && t.Col("Term") >= 0 {
				for _, r := range t.Rows {
					k := strings.ToLower(NormalizeText(cell(r, t.Col("Term"))))
					if _, dup := index[k]; !dup {
						index[k] = c.Path
					}
				}
			}
		}
	}
	lexRe := map[string]*regexp.Regexp{}
	for _, l := range spec.Lexicon {
		if re, err := lexRegexp(l); err == nil {
			lexRe[l.Name] = re
		}
	}
	return extract(spec, index, lexRe)
}

var (
	idRe        = regexp.MustCompile(`\b(?:TASK|SUB|FEAT|CAP|FN)-[0-9.]+`)
	capsRe      = regexp.MustCompile(`\b[A-Z][A-Z0-9]{2,}\b`)
	camelRe     = regexp.MustCompile(`\b[A-Z][a-z0-9]+(?:[A-Z][a-z0-9]+)+\b`)
	capsMinimum = 3 // an ALL-CAPS token must appear in this many distinct cards to be a candidate
	lowerRe     = regexp.MustCompile(`\b[a-z]{5,}\b`)
)

// discover is the safety net of the extraction rule. Three nets, each failing on a
// token that is neither covered by a lexicon pattern nor excluded with a reason:
// ALL-CAPS tokens used in at least capsMinimum (3) distinct cards; every
// CamelCase token other than Test* function names; and (round 1) lowercase
// words of 5+ letters used in at least spec.LowerMinCards (10) distinct cards,
// after the stop-word list. It stops a new domain word from slipping past the
// fixed lexicon, but only at those frequencies: see the report for what it
// does not catch.
func discover(spec *GlossarySpec, lexRe map[string]*regexp.Regexp) []error {
	var errs []error
	covered := func(tok string) bool {
		for _, l := range spec.Lexicon {
			if re, err := lexFull(l); err == nil && re.MatchString(tok) {
				return true
			}
		}
		return false
	}
	caps := map[string]int{}
	camel := map[string]bool{}
	present := map[string]bool{}
	lower := map[string]int{}
	for _, c := range spec.Cards {
		text := idRe.ReplaceAllString(c.Text, " ")
		seen := map[string]bool{}
		for _, tok := range capsRe.FindAllString(text, -1) {
			present[tok] = true
			if !seen[tok] {
				seen[tok] = true
				caps[tok]++
			}
		}
		lseen := map[string]bool{}
		for _, w := range lowerRe.FindAllString(text, -1) {
			present[w] = true
			if !lseen[w] {
				lseen[w] = true
				lower[w]++
			}
		}
		for _, tok := range camelRe.FindAllString(text, -1) {
			present[tok] = true
			if !strings.HasPrefix(tok, "Test") {
				camel[tok] = true
			}
		}
		for w := range spec.Excluded {
			if !present[w] && strings.Contains(text, w) {
				present[w] = true
			}
		}
	}
	for tok, why := range spec.Excluded {
		if strings.TrimSpace(why) == "" {
			errs = append(errs, fmt.Errorf("exclusion %q has no reason", tok))
		}
		if !present[tok] {
			errs = append(errs, fmt.Errorf("exclusion %q matches no token in the v1 task cards (stale exclusion)", tok))
		}
	}
	var toks []string
	for tok, n := range caps {
		if n >= capsMinimum {
			toks = append(toks, tok)
		}
	}
	sort.Strings(toks)
	for _, tok := range toks {
		if _, ex := spec.Excluded[tok]; !ex && !covered(tok) {
			errs = append(errs, fmt.Errorf("token %q appears in %d task cards and is neither a lexicon term nor excluded with a reason", tok, caps[tok]))
		}
	}
	if spec.LowerMinCards > 0 {
		var ws []string
		for w, n := range lower {
			if n >= spec.LowerMinCards {
				ws = append(ws, w)
			}
		}
		sort.Strings(ws)
		for _, w := range ws {
			if _, ex := spec.Excluded[w]; !ex && !spec.StopWords[w] && !covered(w) {
				errs = append(errs, fmt.Errorf("word %q appears in %d task cards and is not a lexicon term, a stop word or excluded with a reason", w, lower[w]))
			}
		}
	}
	var cs []string
	for tok := range camel {
		cs = append(cs, tok)
	}
	sort.Strings(cs)
	for _, tok := range cs {
		if _, ex := spec.Excluded[tok]; !ex && !covered(tok) {
			errs = append(errs, fmt.Errorf("token %q in the v1 task cards is neither a lexicon term nor excluded with a reason", tok))
		}
	}
	return errs
}

var (
	receiptWordRe  = regexp.MustCompile(`(?i)\breceipts?\b`)
	signedWordRe   = regexp.MustCompile(`(?i)\bsigned\b`)
	gateEvalPhrase = regexp.MustCompile(`(?i)\bgate evaluations?\b`)
)

// runRecordAsReceipt reports text that describes the run record as a Receipt:
// it uses the word, or it says "signed" together with "gate evaluation" (the
// plan §2.2 Receipt definition, which amendment A4-R5 says a run record is not).
func runRecordAsReceipt(text string) bool {
	return receiptWordRe.MatchString(text) || (signedWordRe.MatchString(text) && gateEvalPhrase.MatchString(text))
}

// checkStructure pins the shape of one glossary file: the exact title, the one
// context-statement line, the three headings in order, tables under them, and
// no other text. Any other line is rejected (and scanned for implementation
// detail so the message says what it contained).
func checkStructure(p, ctxName, text string) []error {
	var errs []error
	addf := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	title := "# Glossary — " + ctxName
	stmt := "This glossary belongs to the " + ctxName + " context. The canonical terms are shared across all contexts and are identical in every glossary."
	want := []string{"Canonical terms", "Context terms", "Sharpening notes"}
	var headings []string
	first, sawStmt, inFence := true, false, false
	stray := func(l string) {
		addf("%s: unexpected text outside the tables: %q", p, l)
		for _, d := range ImplementationDetails(l) {
			addf("%s: implementation detail in unexpected text: %s", p, d)
		}
	}
	// Pipe lines belong only to a recognised table (a header line, its
	// separator row and the rows directly under it, outside any fence); every
	// other pipe-prefixed line is stray text (TASK-0096 S1).
	inTable := map[int]bool{}
	for _, tb := range ParseTables([]byte(text)) {
		for i := tb.first; i <= tb.last; i++ {
			inTable[i] = true
		}
	}
	for idx, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		l := strings.TrimSpace(raw)
		if l == "" {
			continue
		}
		if first {
			first = false
			if l == title {
				continue
			}
			addf("%s: title must be %q", p, title)
		}
		switch {
		case isFence(l) || strings.HasPrefix(l, "~~~"):
			inFence = !inFence
			stray(l)
		case inFence:
			stray(l)
		case strings.HasPrefix(l, "## "):
			h := strings.TrimSpace(strings.TrimPrefix(l, "## "))
			headings = append(headings, h)
			if h != want[0] && h != want[1] && h != want[2] {
				addf("%s: unexpected heading %q", p, h)
			}
		case strings.HasPrefix(l, "#"):
			addf("%s: unexpected heading %q", p, strings.TrimSpace(strings.TrimLeft(l, "#")))
		case strings.HasPrefix(l, "|"):
			if !inTable[idx] {
				stray(l)
			}
		case !sawStmt && len(headings) == 0:
			sawStmt = true
			if l != stmt {
				addf("%s: context statement must be exactly %q", p, stmt)
				for _, d := range ImplementationDetails(l) {
					addf("%s: implementation detail in the context statement: %s", p, d)
				}
			}
		default:
			stray(l)
		}
	}
	if !sawStmt {
		addf("%s: context statement must be exactly %q", p, stmt)
	}
	if strings.Join(headings, "|") != strings.Join(want, "|") {
		addf("%s: headings must be exactly %v in this order (found %v)", p, want, headings)
	}
	return errs
}

// isRunRecord reports whether a glossary entry name is the term Run record in
// any spelling that differs only in case, hyphens, underscores or spacing
// ("Run record", "run-record", "Run_record", "Run - record"). TASK-0096 R1.
func isRunRecord(name string) bool {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) })
	return strings.Join(words, " ") == "run record"
}
