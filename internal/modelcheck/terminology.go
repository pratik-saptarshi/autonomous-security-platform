package modelcheck

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// TASK-0096 ubiquitous-language lint: the banned-synonym table, the matcher
// and the configuration. The lint reads; it never writes. It is lexical: it
// sees words, not meanings, so a synonym that is not in the table passes, and
// it checks declared Go identifiers, contract-schema names and event-catalogue
// names, not comments, string literals or prose.

// TermInfo is one glossary term the lint knows: a canonical term of plan v2
// section 2.2, a context term, or a sharpening-note name of a per-context
// glossary.
type TermInfo struct {
	Name       string
	Path       string // glossary file that defines it
	NotThis    string // its "Not this" cell, normalised
	Canonical  bool
	Sharpening bool // named in a Sharpening notes table only: not a definition, so never a target
}

// TermCatalog is the set of glossary terms a banned-synonym table is
// validated against.
type TermCatalog struct{ terms map[string]TermInfo }

// NewTermCatalog builds a catalog from terms (lookup is case-insensitive).
func NewTermCatalog(ts []TermInfo) *TermCatalog {
	c := &TermCatalog{terms: map[string]TermInfo{}}
	for _, t := range ts {
		k := strings.ToLower(strings.TrimSpace(t.Name))
		if _, dup := c.terms[k]; !dup || t.Canonical {
			c.terms[k] = t
		}
	}
	return c
}

// Lookup finds a term by name, case-insensitively.
func (c *TermCatalog) Lookup(name string) (TermInfo, bool) {
	t, ok := c.terms[strings.ToLower(strings.TrimSpace(name))]
	return t, ok
}

func (c *TermCatalog) sorted() []TermInfo {
	var out []TermInfo
	for _, t := range c.terms {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ---- fragments and inflections ------------------------------------------------

// SplitFragments splits an identifier into lower-case fragments on CamelCase,
// acronym, digit and separator boundaries: AlertCount, alert_count and
// ALERT-COUNT all give [alert count]; HTTPServer gives [http server].
func SplitFragments(identifier string) []string {
	rs := []rune(identifier)
	const (
		sep = iota
		lower
		upper
		digit
	)
	class := func(r rune) int {
		switch {
		case unicode.IsDigit(r):
			return digit
		case unicode.IsUpper(r):
			return upper
		case unicode.IsLetter(r):
			return lower
		}
		return sep
	}
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.ToLower(string(cur)))
			cur = nil
		}
	}
	for i, r := range rs {
		c := class(r)
		if c == sep {
			flush()
			continue
		}
		if len(cur) > 0 {
			prev := class(cur[len(cur)-1])
			switch {
			case c == digit && prev != digit, c != digit && prev == digit:
				flush()
			case c == upper && prev == lower:
				flush()
			case c == upper && prev == upper && i+1 < len(rs) && class(rs[i+1]) == lower:
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return out
}

// forms is the closed set of spellings of one banned word that count as the
// word: itself, plurals, the -ed, -ing and -er forms, with the dropped final
// "e" and the doubled final consonant. Whole fragments only: "mute" matches
// muted and muting, never "mutex".
func forms(w string) map[string]bool {
	f := map[string]bool{w: true}
	for _, s := range []string{"s", "es", "ed", "ing", "er", "ers"} {
		f[w+s] = true
	}
	if strings.HasSuffix(w, "e") {
		b := strings.TrimSuffix(w, "e")
		f[w+"d"], f[b+"ing"], f[w+"r"], f[w+"rs"] = true, true, true, true
	}
	if n := len(w); n >= 2 {
		last := w[n-1:]
		if strings.Contains("bdgmnprt", last) {
			f[w+last+"ed"], f[w+last+"ing"], f[w+last+"er"] = true, true, true
		}
	}
	return f
}

// sameLexeme reports whether two fragments are the same word up to inflection.
func sameLexeme(a, b string) bool { return a == b || forms(a)[b] || forms(b)[a] }

// ---- the table ----------------------------------------------------------------

// BannedRow is one row of contexts/terminology.tsv.
type BannedRow struct {
	Words    []string // lower-case words of the banned word or phrase
	Term     string   // the glossary term to use instead
	Quote    string   // verbatim text of that term's "Not this" cell that grounds the row
	TermPath string   // glossary file that defines Term
}

// Key is the banned word or phrase as written in the table.
func (r BannedRow) Key() string { return strings.Join(r.Words, " ") }

// TermTable is the parsed banned-synonym table.
type TermTable struct{ Rows []BannedRow }

const termTableHeader = "banned\tterm\tgrounding"

var termWordsRe = regexp.MustCompile(`^[a-z0-9]+( [a-z0-9]+)*$`)

// ParseTermTable parses contexts/terminology.tsv and validates it against the
// catalogue: the first line is the header; blank lines and lines starting
// with # after it are ignored; every other line has exactly three tab-separated
// fields (banned word or phrase, glossary term to use, grounding). Every row
// is checked: the banned text is lower-case words (at most four), the term is
// defined in a glossary, the grounding is text found verbatim in that term's
// "Not this" cell, every word of the banned text occurs in that grounding
// (case-insensitively, as a whole fragment or an inflection of one), the banned
// text is not itself a glossary term, and no row repeats or overlaps another.
// The one exemption is the qualifier word "signing" in a phrase of two or more
// words: it need not occur in the grounding, but every other word must. A
// quote that shares no word with the banned text therefore cannot ground it.
// All defects are reported together.
func ParseTermTable(src []byte, cat *TermCatalog) (*TermTable, error) {
	var errs []string
	addf := func(line int, f string, a ...any) {
		errs = append(errs, fmt.Sprintf("table line %d: %s", line, fmt.Sprintf(f, a...)))
	}
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	if lines[0] != termTableHeader {
		return nil, fmt.Errorf("table: the first line must be the header %q (a byte-order mark or a comment before it is refused)", termTableHeader)
	}
	t := &TermTable{}
	seen := map[string]int{}
	for i := 1; i < len(lines); i++ {
		n := i + 1
		l := lines[i]
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 3 {
			addf(n, "want 3 tab-separated fields (banned, term, grounding), got %d", len(f))
			continue
		}
		banned, term, quote := strings.TrimSpace(f[0]), strings.TrimSpace(f[1]), strings.TrimSpace(f[2])
		ok := true
		switch {
		case banned == "":
			addf(n, "banned word is empty")
			ok = false
		case !termWordsRe.MatchString(banned):
			addf(n, "banned word %q must be lower-case letters, digits and single spaces", banned)
			ok = false
		case len(strings.Fields(banned)) > 4:
			addf(n, "banned phrase %q has more than four words: at most four words", banned)
			ok = false
		}
		if term == "" {
			addf(n, "term is empty")
			ok = false
		}
		if quote == "" {
			addf(n, "grounding is empty")
			ok = false
		}
		if !ok {
			continue
		}
		info, found := cat.Lookup(term)
		if !found || info.Sharpening {
			addf(n, "term %q is not defined in any glossary", term)
			continue
		}
		if !strings.Contains(info.NotThis, quote) {
			addf(n, "grounding %q is not in the \"Not this\" cell of %s", quote, info.Name)
		}
		words := strings.Fields(banned)
		if strings.Contains(info.NotThis, quote) {
			qf := SplitFragments(quote)
			for _, w := range words {
				if w == "signing" && len(words) >= 2 {
					continue
				}
				found := false
				for _, f := range qf {
					if sameLexeme(w, f) {
						found = true
						break
					}
				}
				if !found {
					addf(n, "banned word %q: the word %q does not occur in its grounding %q", banned, w, quote)
				}
			}
		}
		for _, g := range cat.sorted() {
			gf := SplitFragments(g.Name)
			if len(gf) != len(words) {
				continue
			}
			same := true
			for k := range gf {
				if !sameLexeme(words[k], gf[k]) {
					same = false
				}
			}
			if same {
				addf(n, "banned word %q is itself a glossary term (%s); a term of the language cannot be banned", banned, g.Name)
			}
		}
		if prev, dup := seen[banned]; dup {
			addf(n, "banned word %q is listed twice (first on line %d)", banned, prev)
			continue
		}
		for _, r := range t.Rows {
			if len(r.Words) != len(words) {
				continue
			}
			same := true
			for k := range words {
				if !sameLexeme(words[k], r.Words[k]) {
					same = false
				}
			}
			if same {
				addf(n, "banned word %q overlaps %q (the same word up to inflection)", banned, r.Key())
			}
		}
		seen[banned] = n
		t.Rows = append(t.Rows, BannedRow{Words: words, Term: info.Name, Quote: quote, TermPath: info.Path})
	}
	if len(errs) == 0 && len(t.Rows) == 0 {
		errs = append(errs, "table: no rows after the header")
	}
	if len(errs) > 0 {
		return nil, errors.New(strings.Join(errs, "\n"))
	}
	return t, nil
}

// Check returns the rows whose banned word or phrase occurs as consecutive
// whole fragments of name, in table order.
func (t *TermTable) Check(name string) []BannedRow {
	frags := SplitFragments(name)
	var out []BannedRow
	for _, r := range t.Rows {
		for i := 0; i+len(r.Words) <= len(frags); i++ {
			hit := true
			for j, w := range r.Words {
				if !forms(w)[frags[i+j]] {
					hit = false
					break
				}
			}
			if hit {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// ---- configuration ------------------------------------------------------------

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

// TermConfig is eval/model/terminology-lint/config.json.
type TermConfig struct {
	Version         int            `json:"version"`
	Table           string         `json:"table"`
	Roots           []string       `json:"roots"`
	Exclude         []ExcludeEntry `json:"exclude"`
	EventCatalogues []string       `json:"eventCatalogues"`
	Allowlist       []AllowEntry   `json:"allowlist"`
}

// cleanRel reports whether p is a clean, relative, slash-separated path that
// stays inside the repository.
func cleanRel(p string) bool {
	return p != "" && p != "." && !path.IsAbs(p) && !strings.Contains(p, "\\") && path.Clean(p) == p && p != ".." && !strings.HasPrefix(p, "../")
}

// IsACLPath reports whether p may carry an allowlist entry: a clean relative
// slash path with at least one element named exactly "acl" (so a directory is
// an ACL package when its path has an "acl" element; "acls", "acl.go" and
// "Acl" are not).
func IsACLPath(p string) bool {
	if !cleanRel(p) {
		return false
	}
	for _, e := range strings.Split(p, "/") {
		if e == "acl" {
			return true
		}
	}
	return false
}

// ParseTermConfig parses and validates the configuration. Every defect is
// reported; unknown fields, trailing data, an allowlist entry for a path that
// is not an ACL package and an entry without a reason are all errors.
func ParseTermConfig(src []byte) (*TermConfig, error) {
	dec := json.NewDecoder(bytes.NewReader(src))
	dec.DisallowUnknownFields()
	var c TermConfig
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("config: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("config: trailing data after the JSON object")
	}
	var errs []string
	addf := func(f string, a ...any) { errs = append(errs, "config: "+fmt.Sprintf(f, a...)) }
	if c.Version != 1 {
		addf("version must be 1, got %d", c.Version)
	}
	if !cleanRel(c.Table) {
		addf("table %q must be a clean relative path inside the repository", c.Table)
	}
	if len(c.Roots) == 0 {
		addf("roots must not be empty: a lint with nothing to scan is not configured")
	}
	seenRoot := map[string]bool{}
	for _, r := range c.Roots {
		switch {
		case !cleanRel(r):
			addf("root %q must be a clean relative path inside the repository", r)
		case seenRoot[r]:
			addf("root %q is listed twice", r)
		}
		seenRoot[r] = true
	}
	for _, e := range c.Exclude {
		if !cleanRel(e.Path) {
			addf("exclude path %q must be a clean relative path inside the repository", e.Path)
		}
		if isPlaceholder(e.Reason) {
			addf("exclude %q needs a reason", e.Path)
		}
	}
	for _, p := range c.EventCatalogues {
		if !cleanRel(p) {
			addf("event catalogue path %q must be a clean relative path inside the repository", p)
		}
	}
	seenAllow := map[string]bool{}
	for _, e := range c.Allowlist {
		if !IsACLPath(e.Path) {
			addf("allowlist entry %q is not an ACL package (a clean relative path with an element named exactly \"acl\"); an allowlist entry anywhere else is refused", e.Path)
		}
		if len(e.Words) == 0 {
			addf("allowlist entry %q lists no words", e.Path)
		}
		if isPlaceholder(e.Reason) {
			addf("allowlist entry %q needs a reason", e.Path)
		}
		for _, w := range e.Words {
			k := e.Path + "\x00" + strings.ToLower(strings.TrimSpace(w))
			if seenAllow[k] {
				addf("allowlist word %q for %q is listed twice", w, e.Path)
			}
			seenAllow[k] = true
		}
	}
	if len(errs) > 0 {
		return nil, errors.New(strings.Join(errs, "\n"))
	}
	return &c, nil
}

// CheckAgainst validates the allowlist against the table: an entry may exempt
// only a word the table bans.
func (c *TermConfig) CheckAgainst(t *TermTable) error {
	keys := map[string]bool{}
	for _, r := range t.Rows {
		keys[r.Key()] = true
	}
	var errs []string
	for _, e := range c.Allowlist {
		for _, w := range e.Words {
			if !keys[strings.ToLower(strings.TrimSpace(w))] {
				errs = append(errs, fmt.Sprintf("config: allowlist word %q (entry %q) is not a banned word of the table", w, e.Path))
			}
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}
	return nil
}

// allowed reports whether banned row r is exempt in the file at path: only
// inside an allowlist entry's directory, and only for the words it lists.
func (c *TermConfig) allowed(filePath string, r BannedRow) bool {
	if c == nil {
		return false
	}
	for _, e := range c.Allowlist {
		if !IsACLPath(e.Path) || (filePath != e.Path && !strings.HasPrefix(filePath, e.Path+"/")) {
			continue
		}
		for _, w := range e.Words {
			if strings.ToLower(strings.TrimSpace(w)) == r.Key() {
				return true
			}
		}
	}
	return false
}
