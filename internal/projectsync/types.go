package projectsync

// Shared types of the projectsync tool. The projection, client, plan, apply,
// export, token and CLI code live in their own files.

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// Kind says what produced a planned item.
type Kind string

const (
	KindPlan Kind = "plan"
	KindTask Kind = "task"
	KindEval Kind = "eval"
)

// Item is one planned board item. Title is the identity this tool reports
// (a plan ID such as TASK-0001, or the exact title of a PLAN/EVAL item).
// CreateTitle is the full title a missing task item would be created with
// ("ID — title"); it is empty when the repository defines no title or the item
// is never created. Fields holds only the values this tool owns.
type Item struct {
	Title       string
	CreateTitle string
	Kind        Kind
	Fields      map[string]string
}

// Projection is the whole repository-side desired state, sorted by title.
type Projection struct{ Items []Item }

// Field is one project single-select field.
type Field struct {
	ID      string
	Options map[string]string // option name -> option id
}

// Node is one live board item.
type Node struct {
	ID     string
	Title  string
	Values map[string]string // field name -> single-select option name
}

// ProjectView is what the tool reads from the live board.
type ProjectView struct {
	ID     string
	Title  string
	Fields map[string]Field
	Items  []Node
}

// ChangeKind classifies one entry of a sync plan.
type ChangeKind string

const (
	ChangeCreate    ChangeKind = "create"
	ChangeUpdate    ChangeKind = "update"
	ChangeUnchanged ChangeKind = "unchanged"
)

// Change is one planned difference (or one unchanged item).
type Change struct {
	Kind      ChangeKind
	ID        string // plan identity (TASK-0001); exact title for PLAN/EVAL items
	Title     string // create: the full title to send; otherwise the identity
	Field     string
	From      string
	To        string
	ItemID    string
	Fields    map[string]string // create: every field value to set
	Downgrade bool              // an explicit repository statement closes a live Done item
}

// SyncPlan is the diff between the projection and the live board.
type SyncPlan struct {
	Changes   []Change
	Untitled  []string // TASK IDs missing on the board that the repository gives no title
	Foreign   []string // live titles this tool does not own
	Unmanaged []string // live items it owns the identity of but never writes
}

// AppliedChange is one mutation that succeeded, as reported to the operator:
// kind, ID, field, old and new value. It never carries an item body.
type AppliedChange struct {
	Kind   ChangeKind
	ID     string
	Field  string
	From   string
	To     string
	ItemID string // the board item the mutation targeted
}

// ApplyResult is what Apply did: the mutations that succeeded in order, how
// many were sent, the created items whose fields were not all set, and the
// creates that failed and were therefore not made.
type ApplyResult struct {
	Mutations   int
	Applied     []AppliedChange
	Incomplete  []string // create IDs that exist on the board with missing fields
	Unconfirmed []string // create IDs whose create request failed: they may or may not exist
	Untitled    []string // TASK IDs missing on the board that were not created
}

// FormatApplyResult renders the report: one line per applied change (kind, ID,
// field, old and new value), then a note per item created with missing fields
// and per create that failed, then a count. It never prints an item body.
func FormatApplyResult(r ApplyResult) string {
	var b strings.Builder
	for _, a := range r.Applied {
		switch {
		case a.Kind == ChangeCreate:
			fmt.Fprintf(&b, "CREATED   %s (item %s)\n", a.ID, a.ItemID)
		case a.Field != "":
			fmt.Fprintf(&b, "APPLIED   %s %s: %q -> %q\n", a.ID, a.Field, a.From, a.To)
		default:
			fmt.Fprintf(&b, "APPLIED   %s\n", a.ID)
		}
	}
	for _, id := range r.Incomplete {
		fmt.Fprintf(&b, "INCOMPLETE %s: the item was created but not all its fields were set\n", id)
	}
	for _, id := range r.Unconfirmed {
		fmt.Fprintf(&b, "UNCONFIRMED %s: the create request failed; the item may or may not exist on the board (re-run diff to check)\n", id)
	}
	for _, id := range r.Untitled {
		fmt.Fprintf(&b, "UNTITLED %s: missing on the board, not created\n", id)
	}
	fmt.Fprintf(&b, "%d mutation(s) applied\n", r.Mutations)
	return b.String()
}

// Deps injects the process environment for tests.
type Deps struct {
	Getenv func(string) string
	GH     func(context.Context) (string, error)
	HTTP   *http.Client
}
