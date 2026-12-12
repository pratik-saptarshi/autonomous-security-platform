package skillindex

import (
	"fmt"
	"sort"
	"strings"
)

// RouteEntry is one row of routing.tsv.
type RouteEntry struct {
	ID     string
	Tier   string
	Phases []string
	Roles  []string
	Flags  []string
}

func splitList(s string) []string {
	if s == "-" || strings.TrimSpace(s) == "" {
		return []string{}
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// ParseRouting parses routing.tsv: tab-separated id tier phases roles flags,
// '#' comment lines, '-' for empty, comma lists. The result is sorted by id.
func ParseRouting(data []byte) ([]RouteEntry, error) {
	seen := map[string]bool{}
	var out []RouteEntry
	for n, line := range splitLines(string(data)) {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 5 {
			return nil, fmt.Errorf("routing line %d: want 5 tab-separated fields, got %d", n+1, len(f))
		}
		e := RouteEntry{ID: f[0], Tier: f[1], Phases: splitList(f[2]), Roles: splitList(f[3]), Flags: splitList(f[4])}
		if !validID(e.ID) {
			return nil, fmt.Errorf("routing line %d: invalid skill id %q", n+1, e.ID)
		}
		if _, ok := validTiers[e.Tier]; !ok {
			return nil, fmt.Errorf("routing line %d: skill %q: unknown tier %q", n+1, e.ID, e.Tier)
		}
		for _, p := range e.Phases {
			if !validPhases[p] {
				return nil, fmt.Errorf("routing line %d: skill %q: unknown phase %q", n+1, e.ID, p)
			}
		}
		for _, r := range e.Roles {
			if !validRoles[r] {
				return nil, fmt.Errorf("routing line %d: skill %q: unknown role %q", n+1, e.ID, r)
			}
		}
		if seen[e.ID] {
			return nil, fmt.Errorf("routing line %d: duplicate skill id %q", n+1, e.ID)
		}
		seen[e.ID] = true
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
