package modelcheck

import "io"

// TASK-0096 ubiquitous-language lint. STUB (RED commit): every function
// accepts everything and reports nothing, which is the "stub lint" the card's
// RED step names. The implementation follows the failing eval.

// TermInfo is one glossary term the lint knows: a canonical term of plan v2
// section 2.2, or a context term of a per-context glossary.
type TermInfo struct {
	Name      string
	Path      string // glossary file that defines it
	NotThis   string // its "Not this" cell
	Canonical bool
}

// TermCatalog is the set of glossary terms a banned-synonym table is
// validated against.
type TermCatalog struct{}

// NewTermCatalog builds a catalog from terms.
func NewTermCatalog(ts []TermInfo) *TermCatalog { return &TermCatalog{} }

// LoadRepoTermCatalog derives the catalog from the plan, the breakdown, the
// glossary map and the glossaries under root.
func LoadRepoTermCatalog(root string) (*TermCatalog, error) { return &TermCatalog{}, nil }

// BannedRow is one row of contexts/terminology.tsv.
type BannedRow struct {
	Words    []string // lower-case fragments of the banned word or phrase
	Term     string   // the glossary term to use instead
	Quote    string   // verbatim text of that term's "Not this" cell that grounds the row
	TermPath string   // glossary file that defines Term
}

// Key is the banned word or phrase as written in the table.
func (r BannedRow) Key() string { return "" }

// TermTable is the parsed banned-synonym table.
type TermTable struct{ Rows []BannedRow }

// ParseTermTable parses and validates contexts/terminology.tsv against cat.
func ParseTermTable(src []byte, cat *TermCatalog) (*TermTable, error) { return &TermTable{}, nil }

// Check returns the rows whose banned word occurs as whole fragments of name.
func (t *TermTable) Check(name string) []BannedRow { return nil }

// SplitFragments splits an identifier into lower-case fragments on CamelCase,
// acronym, digit and separator boundaries.
func SplitFragments(identifier string) []string { return nil }

// AllowEntry exempts banned words inside one ACL package.
type AllowEntry struct {
	Path   string   `json:"path"`
	Words  []string `json:"words"`
	Reason string   `json:"reason"`
}

// ExcludeEntry removes a path from the scan.
type ExcludeEntry struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// TermConfig is eval/terminology/config.json.
type TermConfig struct {
	Version         int            `json:"version"`
	Table           string         `json:"table"`
	Roots           []string       `json:"roots"`
	Exclude         []ExcludeEntry `json:"exclude"`
	EventCatalogues []string       `json:"eventCatalogues"`
	Allowlist       []AllowEntry   `json:"allowlist"`
}

// IsACLPath reports whether p may carry an allowlist entry: a clean relative
// slash path with an element named exactly "acl".
func IsACLPath(p string) bool { return true }

// ParseTermConfig parses and validates the configuration.
func ParseTermConfig(src []byte) (*TermConfig, error) { return &TermConfig{}, nil }

// CheckAgainst validates the allowlist against the table.
func (c *TermConfig) CheckAgainst(t *TermTable) error { return nil }

// TermFinding is one violation.
type TermFinding struct {
	File    string
	Line    int
	Message string
}

// LintGo lints the declared identifiers of one Go source file.
func LintGo(path string, src []byte, t *TermTable, cfg *TermConfig) (int, []TermFinding) {
	return 0, nil
}

// LintSchema lints the property, definition, required, enum, const and title
// names of one JSON contract schema.
func LintSchema(path string, src []byte, t *TermTable, cfg *TermConfig) (int, []TermFinding) {
	return 0, nil
}

// LintEvents lints one event catalogue file (one event name per line).
func LintEvents(path string, src []byte, t *TermTable, cfg *TermConfig) (int, []TermFinding) {
	return 0, nil
}

// Outcomes of a lint run.
const (
	TermPass = "PASS"
	TermSkip = "SKIP"
	TermFail = "FAIL"
)

// TermOutcome is the result of one run.
type TermOutcome struct {
	Status      string
	Reason      string
	Findings    []string
	Identifiers int
	Files       int
}

// RunTerminologyLint runs the lint over the tree at root with the
// configuration at configRel; catalog is called only once a table exists.
func RunTerminologyLint(root, configRel string, catalog func() (*TermCatalog, error)) TermOutcome {
	return TermOutcome{Status: TermPass}
}

// RunTermlint is the cmd/termlint entry point. Exit codes: 0 pass or skip,
// 1 blocked, 2 usage or execution error.
func RunTermlint(args []string, stdout, stderr io.Writer) int { return 0 }

// Lookup finds a term by name, case-insensitively.
func (c *TermCatalog) Lookup(name string) (TermInfo, bool) { return TermInfo{}, false }
