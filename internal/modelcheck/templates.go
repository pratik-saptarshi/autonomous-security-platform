package modelcheck

import (
	"fmt"
	"regexp"
	"strings"
)

// TASK-0097: the pillar templates for the SDD loop (docs/sdd/templates/) and
// their validators. A mandatory field is a required "## " heading (matched by
// prefix, case-insensitively) with non-placeholder content, plus, where the
// field has a defined shape, required "Key: value" lines inside it. The
// validators check presence and form, never truth: a fabricated failing-run
// record passes. They fail closed and name the missing field.
//
// Placeholder, precisely (isPlaceholder): a value is a placeholder when it is
//   - empty (after trimming blanks and the punctuation . : ; - — – _ * `),
//   - exactly TODO, TBD, TBA or N/A (any case) with no reason after it, or
//     starts with TODO or TBD as a word,
//   - exactly "..." or "…",
//   - or contains an angle-bracket token such as <...>, <n> or <paste card>
//     (HTML tags from a fixed list, and closing tags, are not tokens), or a
//     template token such as {{TASK}}.
//
// "N/A: <reason>" with a reason is content. HTML comments are guidance for
// the template author and are stripped before any check.

var (
	reComment  = regexp.MustCompile(`(?s)<!--.*?-->`)
	reAngle    = regexp.MustCompile(`<[^<>\n]*>`)
	reHTMLTag  = regexp.MustCompile(`(?i)^</?(a|b|i|p|br|em|td|th|tr|li|ul|ol|pre|div|span|code|table|strong|article|h[1-6])(\s[^<>]*)?/?>$`)
	reToken    = regexp.MustCompile(`\{\{[A-Z_]+\}\}`)
	reTodoWord = regexp.MustCompile(`(?i)^(todo|tbd)\b`)
	reStory    = regexp.MustCompile(`^US-\d+\.\d+$`)
	reTaskID   = regexp.MustCompile(`^TASK-\d{4}$`)
	reHash     = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
	reSeverity = regexp.MustCompile(`(?i)\b(critical|important|minor|blocker|info)\b`)
)

func isPlaceholder(v string) bool {
	v = strings.TrimSpace(v)
	switch strings.Trim(strings.ToLower(v), " \t.:;-—–_*`") {
	case "", "todo", "tbd", "tba", "n/a", "na", "…":
		return true
	}
	if v == "..." || v == "…" || reTodoWord.MatchString(v) || reToken.MatchString(v) {
		return true
	}
	for _, m := range reAngle.FindAllString(v, -1) {
		if !reHTMLTag.MatchString(m) {
			return true
		}
	}
	return false
}

type section struct {
	Heading string
	Lines   []string // raw lines, fences included
}

// parseSections splits src into level-2 sections (fenced "## " lines do not
// start a section); HTML comments are stripped first.
func parseSections(src []byte) []section {
	text := reComment.ReplaceAllString(strings.ReplaceAll(string(src), "\r\n", "\n"), "")
	var out []section
	inFence := false
	for _, l := range strings.Split(text, "\n") {
		if isFence(l) {
			inFence = !inFence
		}
		if !inFence && strings.HasPrefix(l, "## ") {
			out = append(out, section{Heading: strings.TrimSpace(l[3:])})
			continue
		}
		if len(out) > 0 {
			out[len(out)-1].Lines = append(out[len(out)-1].Lines, l)
		}
	}
	return out
}

// find returns the first section whose heading starts with one of the aliases.
func find(secs []section, aliases ...string) *section {
	for i := range secs {
		h := strings.ToLower(secs[i].Heading)
		for _, a := range aliases {
			if strings.HasPrefix(h, strings.ToLower(a)) {
				return &secs[i]
			}
		}
	}
	return nil
}

// textLines are the non-blank trimmed lines outside fenced blocks.
func (s *section) textLines() []string {
	var out []string
	in := false
	for _, l := range s.Lines {
		if isFence(l) {
			in = !in
			continue
		}
		if !in && strings.TrimSpace(l) != "" {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return out
}

// realContent reports whether body holds at least one non-blank line that is
// not a placeholder (empty, TODO/TBD, an angle-bracket token, a lone ellipsis).
func realContent(body string) bool {
	for _, l := range strings.Split(body, "\n") {
		if t := strings.TrimSpace(l); t != "" && !isPlaceholder(t) {
			return true
		}
	}
	return false
}

// fenceHasContent reports whether any fenced block of s holds real content.
func (s *section) fenceHasContent() bool {
	for _, b := range s.fenceBodies() {
		if realContent(b) {
			return true
		}
	}
	return false
}

// fenceBodies returns the trimmed bodies of fenced blocks.
func (s *section) fenceBodies() []string {
	var out []string
	in := false
	var body []string
	for _, l := range s.Lines {
		if isFence(l) {
			if in {
				out = append(out, strings.TrimSpace(strings.Join(body, "\n")))
				body = nil
			}
			in = !in
			continue
		}
		if in {
			body = append(body, l)
		}
	}
	return out
}

func stripBullet(l string) string {
	l = strings.TrimSpace(l)
	for _, p := range []string{"- ", "* ", "> "} {
		l = strings.TrimSpace(strings.TrimPrefix(l, p))
	}
	return l
}

// key returns the value of the first "Key: value" line (key includes the
// colon, matched case-insensitively at the start of the line).
func (s *section) key(k string) (string, bool) {
	for _, l := range s.textLines() {
		l = stripBullet(l)
		if len(l) >= len(k) && strings.EqualFold(l[:len(k)], k) {
			return strings.TrimSpace(l[len(k):]), true
		}
	}
	return "", false
}

func (s *section) hasKeyLine(k string) bool { _, ok := s.key(k); return ok }

// placeholderLines are the text lines that are placeholders.
func (s *section) placeholderLines() []string {
	var out []string
	for _, l := range s.textLines() {
		if isPlaceholder(stripBullet(l)) {
			out = append(out, l)
		} else if i := strings.Index(l, ":"); i > 0 && i < 40 && isPlaceholder(stripBullet(l[i+1:])) && strings.TrimSpace(l[i+1:]) != "" {
			// "Key: <value>" with a placeholder value
			out = append(out, l)
		}
	}
	return out
}

// need checks that a required section exists with non-placeholder content.
func need(fs *[]string, doc string, secs []section, name string, aliases ...string) *section {
	s := find(secs, aliases...)
	if s == nil {
		*fs = append(*fs, fmt.Sprintf("%s: missing section %q", doc, name))
		return nil
	}
	if len(s.textLines()) == 0 && !s.fenceHasContent() {
		*fs = append(*fs, fmt.Sprintf("%s: section %q is empty", doc, name))
		return s
	}
	if pl := s.placeholderLines(); len(pl) > 0 {
		*fs = append(*fs, fmt.Sprintf("%s: section %q has placeholder content: %s", doc, name, pl[0]))
	}
	return s
}

// needKey checks a "Key:" line with a non-placeholder value inside s.
func needKey(fs *[]string, doc, secName string, s *section, k string) (string, bool) {
	v, ok := s.key(k)
	if !ok {
		*fs = append(*fs, fmt.Sprintf("%s: section %q: missing field %q", doc, secName, k))
		return "", false
	}
	if isPlaceholder(v) {
		*fs = append(*fs, fmt.Sprintf("%s: section %q: field %q is empty or a placeholder", doc, secName, k))
		return "", false
	}
	return v, true
}

// CheckBrief returns the problems found in an implementer brief (nil =
// conforming): the verbatim task card, the verbatim spec excerpt with its
// source, the anchor (a story id, or for an INTERNAL feature a named task-level
// fixture anchor), the eval id and path, the independently stated RED reason,
// the domain-model-check requirement, the library-skills pack record and the
// run budget line.
func CheckBrief(src []byte) []string {
	var fs []string
	secs := parseSections(src)
	need(&fs, "brief", secs, "Task card", "task card")

	if s := need(&fs, "brief", secs, "Spec excerpt", "spec excerpt"); s != nil {
		needKey(&fs, "brief", "Spec excerpt", s, "Source:")
		body := 0
		for _, l := range s.textLines() {
			if _, isKey := keyOf(l, "Source:"); !isKey {
				body++
			}
		}
		if body == 0 && !s.fenceHasContent() {
			fs = append(fs, `brief: section "Spec excerpt": no excerpt text after its Source: line`)
		}
	}

	if s := need(&fs, "brief", secs, "Anchor", "anchor"); s != nil {
		class, _ := needKey(&fs, "brief", "Anchor", s, "Feature class:")
		internal := strings.EqualFold(class, "INTERNAL")
		storyV, hasStory := s.key("Story:")
		storyOK := hasStory && reStory.MatchString(storyV)
		if hasStory && !isPlaceholder(storyV) && !reStory.MatchString(storyV) {
			fs = append(fs, fmt.Sprintf(`brief: section "Anchor": field "Story:" is not a story id of the form US-<n>.<n>: %q`, storyV))
		}
		fixV, hasFix := s.key("Fixture anchor:")
		fixOK := hasFix && !isPlaceholder(fixV)
		switch {
		case class == "":
			// already reported
		case internal:
			if !storyOK && !fixOK {
				fs = append(fs, `brief: section "Anchor": an INTERNAL feature needs a story anchor (Story: US-n.n) or a task-level fixture anchor (Fixture anchor: <name>)`)
			}
		default:
			if !storyOK {
				fs = append(fs, `brief: section "Anchor": a feature that is not INTERNAL needs a story anchor (Story: US-n.n); a fixture anchor does not substitute`)
			}
		}
	}

	if s := need(&fs, "brief", secs, "Eval", "eval"); s != nil {
		needKey(&fs, "brief", "Eval", s, "Eval id:")
		needKey(&fs, "brief", "Eval", s, "Eval path:")
	}
	need(&fs, "brief", secs, "Independently stated RED reason", "independently stated red reason", "red reason")
	need(&fs, "brief", secs, "Domain-model check", "domain-model check", "domain model check")
	need(&fs, "brief", secs, "Library skills", "library skills", "skills pack")
	need(&fs, "brief", secs, "Run budget", "run budget")
	return fs
}

func keyOf(line, k string) (string, bool) {
	l := stripBullet(line)
	if len(l) >= len(k) && strings.EqualFold(l[:len(k)], k) {
		return strings.TrimSpace(l[len(k):]), true
	}
	return "", false
}

// ---- reviews -------------------------------------------------------------

// Verdicts are the three permitted review verdicts.
var verdicts = []string{"APPROVE", "APPROVE WITH CORRECTIONS", "REJECT"}

func normVerdict(v string) (string, bool) {
	u := strings.ToUpper(strings.Join(strings.Fields(v), " "))
	for _, a := range verdicts {
		if u == a {
			return a, true
		}
	}
	return "", false
}

// reviewVerdicts extracts the two verdicts of a review (empty when absent or
// invalid); used by CheckReview and the completion helper.
func reviewVerdicts(src []byte) (spec, quality string) {
	s := find(parseSections(src), "verdicts")
	if s == nil {
		return "", ""
	}
	if v, ok := s.key("Spec-compliance verdict:"); ok {
		spec, _ = normVerdict(v)
	}
	if v, ok := s.key("Code-quality verdict:"); ok {
		quality, _ = normVerdict(v)
	}
	return spec, quality
}

// CheckReview returns the problems found in a review file: reviewer and
// implementer identity (they must differ), reviewer model family, SEPARATE
// spec-compliance and code-quality verdicts (spec first), the domain-model
// check result, findings with severity, and the not-verified list.
func CheckReview(src []byte) []string {
	var fs []string
	secs := parseSections(src)

	if s := need(&fs, "review", secs, "Identity", "identity"); s != nil {
		rev, okR := needKey(&fs, "review", "Identity", s, "Reviewer:")
		needKey(&fs, "review", "Identity", s, "Reviewer model family:")
		imp, okI := needKey(&fs, "review", "Identity", s, "Implementer:")
		if okR && okI && sameIdentity(rev, imp) {
			fs = append(fs, `review: section "Identity": the reviewer must differ from the implementer (P-SDD)`)
		}
	}

	if s := need(&fs, "review", secs, "Verdicts", "verdicts"); s != nil {
		specIdx, qualIdx := -1, -1
		for i, l := range s.textLines() {
			if _, ok := keyOf(l, "Spec-compliance verdict:"); ok && specIdx < 0 {
				specIdx = i
			}
			if _, ok := keyOf(l, "Code-quality verdict:"); ok && qualIdx < 0 {
				qualIdx = i
			}
			if _, ok := keyOf(l, "Verdict:"); ok {
				fs = append(fs, `review: section "Verdicts": a merged verdict ("Verdict:") is refused; give "Spec-compliance verdict:" and "Code-quality verdict:" separately`)
			}
		}
		for _, k := range []string{"Spec-compliance verdict:", "Code-quality verdict:"} {
			v, ok := needKey(&fs, "review", "Verdicts", s, k)
			if !ok {
				continue
			}
			if _, valid := normVerdict(v); !valid {
				fs = append(fs, fmt.Sprintf("review: section %q: field %q must be exactly APPROVE, APPROVE WITH CORRECTIONS or REJECT, got %q", "Verdicts", k, v))
			}
		}
		if specIdx >= 0 && qualIdx >= 0 && qualIdx < specIdx {
			fs = append(fs, `review: section "Verdicts": the spec-compliance verdict must come before the code-quality verdict (spec review precedes quality review)`)
		}
	}

	need(&fs, "review", secs, "Domain-model check", "domain-model check", "domain model check")

	if s := need(&fs, "review", secs, "Findings", "findings"); s != nil {
		none := false
		sev := false
		for _, l := range s.textLines() {
			if strings.HasPrefix(strings.ToLower(stripBullet(l)), "none") {
				none = true
			}
			if reSeverity.MatchString(l) {
				sev = true
			}
		}
		if !none && !sev {
			fs = append(fs, `review: section "Findings": every finding needs a severity (Critical, Important, Minor, Info, Blocker) or the section must state "None"`)
		}
	}
	need(&fs, "review", secs, "Not verified", "not verified")
	return fs
}
