package modelcheck

// TASK-0080 glossary completeness checker. STUB for the RED commit: it
// compiles and checks nothing. The implementation follows in a separate
// GREEN commit.

// CanonTerm is one row of plan v2 §2.2 (term, definition, "not this").
type CanonTerm struct{ Name, Definition, NotThis string }

// GlossaryContext is a bounded context and the glossary path the map records.
type GlossaryContext struct{ Name, Slug, Path string }

// Card is the plain text of one v1 task card.
type Card struct{ ID, Text string }

// LexTerm is a candidate domain term of the extraction rule.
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
	Excluded  map[string]string
}

// ExtractedTerm is one candidate found in the cards and where it resolved.
type ExtractedTerm struct {
	Name       string
	Cards      int
	ResolvedIn string
}

// NormalizeText strips tags, decodes entities and collapses whitespace.
func NormalizeText(s string) string { return s }

// LoadGlossarySpec derives the spec from the plan, breakdown and map.
func LoadGlossarySpec(planHTML, breakdownHTML, mapSrc []byte) (*GlossarySpec, error) {
	return &GlossarySpec{}, nil
}

// ImplementationDetails returns the deny-pattern matches found in text.
func ImplementationDetails(text string) []string { return nil }

// CheckGlossaries validates the glossary files (keyed by path).
func CheckGlossaries(files map[string][]byte, spec *GlossarySpec) []error { return nil }

// ExtractTerms applies the extraction rule to the spec's cards.
func ExtractTerms(spec *GlossarySpec, files map[string][]byte) []ExtractedTerm { return nil }
