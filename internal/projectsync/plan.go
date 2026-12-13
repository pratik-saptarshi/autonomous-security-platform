package projectsync

// The comparison between the repository projection (desired) and the live board
// (actual). Items are identified by exact title only. Anything ambiguous or
// unknown fails the whole plan; foreign items are reported and never changed;
// a live value outside the tool's own vocabulary is never overwritten.

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Creates, Updates and Drift are views over a SyncPlan.
func (p *SyncPlan) Creates() []Change {
	var out []Change
	for _, c := range p.Changes {
		if c.Kind == ChangeCreate {
			out = append(out, c)
		}
	}
	return out
}

func (p *SyncPlan) Updates() []Change {
	var out []Change
	for _, c := range p.Changes {
		if c.Kind == ChangeUpdate {
			out = append(out, c)
		}
	}
	return out
}

// Drift reports whether anything would change.
func (p *SyncPlan) Drift() bool { return len(p.Creates())+len(p.Updates()) > 0 }

// writable is the closed set of values the tool may ever write.
func writable(field, value string) bool {
	switch field {
	case StatusField:
		return value == StatusTodo || value == StatusDone
	case ReleaseField:
		return releases[value]
	}
	return false
}

// MakePlan compares the projection with the live board.
func MakePlan(p Projection, v *ProjectView) (*SyncPlan, error) {
	if v == nil {
		return nil, errors.New("no project view")
	}
	if v.ID == "" || v.Title == "" {
		return nil, errors.New("project view has no id or title")
	}
	sp := &SyncPlan{}
	// Validate the board's fields before planning anything against them.
	seenField := map[string]string{}
	for name := range v.Fields {
		fold := strings.ToLower(name)
		if other, dup := seenField[fold]; dup {
			return nil, fmt.Errorf("duplicate project field name %q (also %q)", name, other)
		}
		seenField[fold] = name
	}
	// checkWrite proves that a planned value can actually be written.
	checkWrite := func(title, field, value string) error {
		f, ok := v.Fields[field]
		if !ok {
			return fmt.Errorf("%s: project has no field %q", title, field)
		}
		if f.ID == "" {
			return fmt.Errorf("%s: field %q has no id", title, field)
		}
		if _, ok := f.Options[value]; !ok {
			return fmt.Errorf("%s: field %q has no option %q", title, field, value)
		}
		return nil
	}
	byTitle := map[string]Node{}
	for _, it := range v.Items {
		if it.ID == "" || it.Title == "" {
			return nil, fmt.Errorf("unknown item: a live node has no id or title (%+v)", it)
		}
		if _, dup := byTitle[it.Title]; dup {
			return nil, fmt.Errorf("duplicate live item title %q (ambiguous identity)", it.Title)
		}
		byTitle[it.Title] = it
	}
	planned := map[string]bool{}
	for _, it := range p.Items {
		if it.Title == "" {
			return nil, errors.New("the projection holds an item with an empty title")
		}
		if planned[it.Title] {
			return nil, fmt.Errorf("duplicate projected title %q", it.Title)
		}
		planned[it.Title] = true
		var fieldNames []string
		for f := range it.Fields {
			fieldNames = append(fieldNames, f)
		}
		sort.Strings(fieldNames)
		for _, f := range fieldNames {
			if !writable(f, it.Fields[f]) {
				return nil, fmt.Errorf("%s: refusing to plan a write of %s=%q (outside the tool's vocabulary)", it.Title, f, it.Fields[f])
			}
			if err := checkWrite(it.Title, f, it.Fields[f]); err != nil {
				return nil, err
			}
		}
		live, exists := byTitle[it.Title]
		if !exists {
			sp.Changes = append(sp.Changes, Change{Kind: ChangeCreate, Title: it.Title, Fields: it.Fields})
			continue
		}
		for _, f := range fieldNames {
			want := it.Fields[f]
			from, has := live.Values[f]
			if has && from != "" && !writable(f, from) {
				// A human-set value (for example "In progress") is left alone.
				sp.Changes = append(sp.Changes, Change{Kind: ChangeUnchanged, Title: it.Title, Field: f, From: from, To: from, ItemID: live.ID})
				continue
			}
			switch {
			case !has || from == "":
				sp.Changes = append(sp.Changes, Change{Kind: ChangeUpdate, Title: it.Title, Field: f, From: from, To: want, ItemID: live.ID})
			case from == want:
				sp.Changes = append(sp.Changes, Change{Kind: ChangeUnchanged, Title: it.Title, Field: f, From: from, To: want, ItemID: live.ID})
			default:
				sp.Changes = append(sp.Changes, Change{Kind: ChangeUpdate, Title: it.Title, Field: f, From: from, To: want, ItemID: live.ID})
			}
		} // A field the live item carries but the projection does not manage is
		// reported as unchanged, never cleared.
		var extra []string
		for f := range live.Values {
			if _, ok := it.Fields[f]; !ok {
				extra = append(extra, f)
			}
		}
		sort.Strings(extra)
		for _, f := range extra {
			sp.Changes = append(sp.Changes, Change{Kind: ChangeUnchanged, Title: it.Title, Field: f, From: live.Values[f], To: live.Values[f], ItemID: live.ID})
		}
	}
	var foreign []string
	for title := range byTitle {
		if !planned[title] {
			foreign = append(foreign, title)
		}
	}
	sort.Strings(foreign)
	sp.Foreign = foreign
	return sp, nil
}

// FormatPlan renders the plan: creates, updates, unchanged entries, foreign
// items and a count line.
func FormatPlan(sp *SyncPlan) string {
	var b strings.Builder
	for _, c := range sp.Changes {
		switch c.Kind {
		case ChangeCreate:
			fmt.Fprintf(&b, "CREATE    %s", c.Title)
			if len(c.Fields) > 0 {
				var keys []string
				for k := range c.Fields {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				b.WriteString(" [")
				for i, k := range keys {
					if i > 0 {
						b.WriteString(", ")
					}
					fmt.Fprintf(&b, "%s=%s", k, c.Fields[k])
				}
				b.WriteString("]")
			}
			b.WriteString("\n")
		case ChangeUpdate:
			fmt.Fprintf(&b, "UPDATE    %s %s: %q -> %q\n", c.Title, c.Field, c.From, c.To)
		case ChangeUnchanged:
			fmt.Fprintf(&b, "UNCHANGED %s %s: %q\n", c.Title, c.Field, c.From)
		}
	}
	for _, f := range sp.Foreign {
		fmt.Fprintf(&b, "FOREIGN   %s (not owned by this tool; left untouched)\n", f)
	}
	fmt.Fprintf(&b, "%d to create, %d to update, %d foreign item(s) untouched\n", len(sp.Creates()), len(sp.Updates()), len(sp.Foreign))
	return b.String()
}
