package projectsync

// The comparison between the repository projection (desired) and the live board
// (actual). A live item's identity is the leading plan ID of its title
// ("TASK-0001" or "TASK-0001 — text"), never the whole title: titles are the
// tracker's text and are never changed. Anything ambiguous, unknown or
// near-missed fails the whole plan; foreign and unmanaged items are reported
// and never changed; a live value outside the tool's own vocabulary is never
// overwritten.

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// planIDRe matches a leading plan ID: a kind and at least one dash segment
// (TASK-0001, SUB-0001.1, FN-0.1.1, FEAT-0.1, CAP-0, ...).
var planIDRe = regexp.MustCompile(`^[A-Z][A-Z0-9]*(?:-[A-Z0-9]+(?:\.[0-9]+)*)+`)

// dashTitle is the separator between an ID and its title on the board.
const dashTitle = " \u2014 "

// planID returns the leading plan ID of a title, if the title is exactly the ID
// or the ID followed by " — ". A bracketed title ("[P1] ...") is never an ID.
func planID(title string) (string, bool) {
	if strings.HasPrefix(title, "[") {
		return "", false
	}
	id := planIDRe.FindString(title)
	if id == "" {
		return "", false
	}
	rest := title[len(id):]
	if rest != "" && !strings.HasPrefix(rest, dashTitle) {
		return "", false
	}
	return id, true
}

// idKind is the kind prefix of a plan ID ("TASK", "SUB", "FN", ...).
func idKind(id string) string {
	if i := strings.IndexByte(id, '-'); i > 0 {
		return id[:i]
	}
	return id
}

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

// Drift reports whether anything would change. An untitled task that is
// missing on the board counts: it is real drift the tool cannot fix itself.
func (p *SyncPlan) Drift() bool {
	return len(p.Creates())+len(p.Updates())+len(p.Untitled) > 0
}

// writable is the closed set of values the tool may ever write.
func writable(field, value string) bool {
	switch field {
	case StatusField:
		return value == StatusTodo || value == StatusInProgress || value == StatusDone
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
	byID := map[string]Node{}
	for _, it := range v.Items {
		if it.ID == "" || it.Title == "" {
			return nil, fmt.Errorf("unknown item: a live node has no id or title (%+v)", it)
		}
		if _, dup := byTitle[it.Title]; dup {
			return nil, fmt.Errorf("duplicate live item title %q (ambiguous identity)", it.Title)
		}
		byTitle[it.Title] = it
		if id, ok := planID(it.Title); ok {
			if other, dup := byID[id]; dup {
				return nil, fmt.Errorf("duplicate live item identity %q: %q and %q", id, other.Title, it.Title)
			}
			byID[id] = it
		}
	}

	// Collect the projected identities first: a live title that starts with one
	// of them but is not exactly it ("TASK-0001: text", "TASK-0001x") is a
	// near-miss. Creating the planned item anyway would duplicate it.
	seenProjected := map[string]bool{}
	taskIDs := map[string]bool{}
	var order []Item
	for _, it := range p.Items {
		if it.Title == "" {
			return nil, errors.New("the projection holds an item with an empty title")
		}
		if seenProjected[it.Title] {
			return nil, fmt.Errorf("duplicate projected title %q", it.Title)
		}
		seenProjected[it.Title] = true
		if it.Kind == KindTask {
			taskIDs[it.Title] = true
		}
		order = append(order, it)
	}
	var nearMiss []string
	for _, it := range v.Items {
		for id := range taskIDs {
			if !strings.HasPrefix(it.Title, id) || it.Title == id {
				continue
			}
			if !strings.HasPrefix(it.Title[len(id):], dashTitle) {
				nearMiss = append(nearMiss, fmt.Sprintf("%q is not %q", it.Title, id))
			}
		}
	}
	if len(nearMiss) > 0 {
		sort.Strings(nearMiss)
		return nil, fmt.Errorf("near-miss title(s), refusing to create duplicates: %s", strings.Join(nearMiss, "; "))
	}

	matched := map[string]bool{}
	exactUnmanaged := map[string]bool{}
	for _, it := range order {
		if it.Kind != KindTask {
			// R1: PLAN and EVAL items are never created or updated. A live one
			// with the projected title is reported as unmanaged.
			exactUnmanaged[it.Title] = true
			continue
		}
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
		live, exists := byID[it.Title]
		if !exists {
			if it.CreateTitle == "" {
				// Nothing is created and the rest of the plan goes on: the
				// repository defines no title, and one is never invented.
				sp.Untitled = append(sp.Untitled, it.Title)
				continue
			}
			sp.Changes = append(sp.Changes, Change{Kind: ChangeCreate, ID: it.Title, Title: it.CreateTitle, Fields: it.Fields})
			continue
		}
		matched[live.ID] = true
		for _, f := range fieldNames {
			want := it.Fields[f]
			from, has := live.Values[f]
			if has && from != "" && !writable(f, from) {
				// A live value outside the tool's vocabulary is left alone.
				sp.Changes = append(sp.Changes, Change{Kind: ChangeUnchanged, ID: it.Title, Title: it.Title, Field: f, From: from, To: from, ItemID: live.ID})
				continue
			}
			switch {
			case !has || from == "":
				sp.Changes = append(sp.Changes, Change{Kind: ChangeUpdate, ID: it.Title, Title: it.Title, Field: f, From: from, To: want, ItemID: live.ID})
			case from == want:
				sp.Changes = append(sp.Changes, Change{Kind: ChangeUnchanged, ID: it.Title, Title: it.Title, Field: f, From: from, To: want, ItemID: live.ID})
			default:
				sp.Changes = append(sp.Changes, Change{Kind: ChangeUpdate, ID: it.Title, Title: it.Title, Field: f, From: from, To: want, ItemID: live.ID,
					Downgrade: from == StatusDone && want == StatusTodo})
			}
		}
		// A field the live item carries but the projection does not manage is
		// reported as unchanged, never cleared.
		var extra []string
		for f := range live.Values {
			if _, ok := it.Fields[f]; !ok {
				extra = append(extra, f)
			}
		}
		sort.Strings(extra)
		for _, f := range extra {
			sp.Changes = append(sp.Changes, Change{Kind: ChangeUnchanged, ID: it.Title, Title: it.Title, Field: f, From: live.Values[f], To: live.Values[f], ItemID: live.ID})
		}
	}
	for _, it := range v.Items {
		if matched[it.ID] {
			continue
		}
		if exactUnmanaged[it.Title] {
			sp.Unmanaged = append(sp.Unmanaged, it.Title)
			continue
		}
		if id, ok := planID(it.Title); ok && idKind(id) != "TASK" {
			// SUB/FN/FEAT/US/CAP/GATE/ABUSE items: the identity is ours, but
			// the repository states no status for them (R2), so they are left
			// exactly as they are.
			sp.Unmanaged = append(sp.Unmanaged, it.Title)
			continue
		}
		sp.Foreign = append(sp.Foreign, it.Title)
	}
	sort.Strings(sp.Foreign)
	sort.Strings(sp.Unmanaged)
	return sp, nil
}

// FormatPlan renders the plan: creates, updates (downgrades distinctly),
// unchanged entries, foreign and unmanaged items, and a count line.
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
			if c.Downgrade {
				fmt.Fprintf(&b, "DOWNGRADE %s %s: %q -> %q (the repository states it is open)\n", c.Title, c.Field, c.From, c.To)
			} else {
				fmt.Fprintf(&b, "UPDATE    %s %s: %q -> %q\n", c.Title, c.Field, c.From, c.To)
			}
		case ChangeUnchanged:
			fmt.Fprintf(&b, "UNCHANGED %s %s: %q\n", c.Title, c.Field, c.From)
		}
	}
	for _, f := range sp.Foreign {
		fmt.Fprintf(&b, "FOREIGN   %s (not owned by this tool; left untouched)\n", f)
	}
	for _, f := range sp.Unmanaged {
		fmt.Fprintf(&b, "UNMANAGED %s (owned identity, never written by this tool)\n", f)
	}
	for _, id := range sp.Untitled {
		fmt.Fprintf(&b, "UNTITLED %s: missing on the board, not created\n", id)
	}
	fmt.Fprintf(&b, "%d to create, %d to update, %d untitled, %d foreign item(s) untouched, %d unmanaged item(s)\n",
		len(sp.Creates()), len(sp.Updates()), len(sp.Untitled), len(sp.Foreign), len(sp.Unmanaged))
	return b.String()
}
