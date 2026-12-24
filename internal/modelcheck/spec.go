package modelcheck

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Capability is one v1 capability as listed in the execution breakdown.
type Capability struct{ ID, Name string }

// ContextSpec is one bounded context as listed in plan v2 §2.1.
type ContextSpec struct{ Name, Kind, MapsTo string }

// Spec is the source-derived expectation the map is checked against. It is
// derived from the plan and breakdown documents on every run, never copied.
type Spec struct {
	Capabilities  []Capability
	Contexts      []ContextSpec
	Relationships []RelSpec
}

// RelSpec is one relationship of plan v2 §2.1.1: its name and the pattern
// name the plan leads its Terms cell with.
type RelSpec struct{ Name, Pattern string }

var (
	capHeadingRe = regexp.MustCompile(`<h3>(CAP-\d+) · ([^<]*)</h3>`)
	ctxRowRe     = regexp.MustCompile(`(?s)<tr><td><strong>([^<]+)</strong></td><td>([^<]+)</td><td>.*?</td><td>(.*?)</td></tr>`)
	tagRe        = regexp.MustCompile(`<[^>]*>`)
)

const (
	planSectionMarker = "2.1 Bounded-context map</h3>"
	relSectionMarker  = "2.1.1 Context relationships</h3>"
)

var relRowRe = regexp.MustCompile(`<tr><td>([^<]+)</td><td><strong>([^<]*)</strong>`)

// LoadSpec derives the Spec from the plan (§2.1 table) and breakdown
// (capability headings) HTML.
func LoadSpec(planHTML, breakdownHTML []byte) (*Spec, error) {
	var s Spec
	seen := map[string]bool{}
	for _, m := range capHeadingRe.FindAllStringSubmatch(string(breakdownHTML), -1) {
		if seen[m[1]] {
			return nil, fmt.Errorf("breakdown lists %s twice", m[1])
		}
		seen[m[1]] = true
		s.Capabilities = append(s.Capabilities, Capability{ID: m[1], Name: html.UnescapeString(strings.TrimSpace(m[2]))})
	}
	if len(s.Capabilities) == 0 {
		return nil, errors.New("breakdown: no capability headings found")
	}
	plan := string(planHTML)
	i := strings.Index(plan, planSectionMarker)
	if i < 0 {
		return nil, fmt.Errorf("plan: section %q not found", planSectionMarker)
	}
	sec := plan[i+len(planSectionMarker):]
	if j := strings.Index(sec, "</table>"); j >= 0 {
		sec = sec[:j]
	}
	for _, m := range ctxRowRe.FindAllStringSubmatch(sec, -1) {
		s.Contexts = append(s.Contexts, ContextSpec{
			Name:   html.UnescapeString(strings.TrimSpace(m[1])),
			Kind:   html.UnescapeString(strings.TrimSpace(m[2])),
			MapsTo: html.UnescapeString(strings.TrimSpace(tagRe.ReplaceAllString(m[3], ""))),
		})
	}
	if len(s.Contexts) == 0 {
		return nil, errors.New("plan: no context rows found in §2.1")
	}
	rel := plan[i+len(planSectionMarker):]
	k := strings.Index(rel, relSectionMarker)
	if k < 0 {
		return nil, fmt.Errorf("plan: section %q not found", relSectionMarker)
	}
	rel = rel[k+len(relSectionMarker):]
	if e := strings.Index(rel, "</table>"); e >= 0 {
		rel = rel[:e]
	}
	dataRows := strings.Count(rel, "<tr><td")
	for _, m := range relRowRe.FindAllStringSubmatch(rel, -1) {
		pat := strings.TrimSuffix(html.UnescapeString(strings.TrimSpace(m[2])), ".")
		if strings.TrimSpace(pat) == "" {
			return nil, fmt.Errorf("plan §2.1.1: relationship %q has an empty pattern lead", html.UnescapeString(strings.TrimSpace(m[1])))
		}
		s.Relationships = append(s.Relationships, RelSpec{
			Name:    html.UnescapeString(strings.TrimSpace(m[1])),
			Pattern: pat,
		})
	}
	if dataRows != len(s.Relationships) {
		return nil, fmt.Errorf("plan §2.1.1: %d table rows but only %d have a plain bold pattern lead (a lead unbolded or with a nested tag cannot be read)", dataRows, len(s.Relationships))
	}
	if len(s.Relationships) == 0 {
		return nil, errors.New("plan: no relationship rows found in §2.1.1")
	}
	return &s, nil
}
