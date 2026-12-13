package projectsync

// Shared types of the projectsync tool. The projection, client, plan, apply,
// export, token and CLI code live in their own files.

import (
	"context"
	"net/http"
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
	Foreign   []string // live titles this tool does not own
	Unmanaged []string // live items it owns the identity of but never writes
}

// Deps injects the process environment for tests.
type Deps struct {
	Getenv func(string) string
	GH     func(context.Context) (string, error)
	HTTP   *http.Client
}
