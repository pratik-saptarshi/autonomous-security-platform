// Package projectsync projects repository plan and task state into a GitHub
// Project (v2) board, one way. This file is the RED-phase stub: every entry
// point exists with the final signature and returns "not implemented", so the
// first test run fails on assertions rather than on a compile error.
package projectsync

import (
	"context"
	"errors"
	"io"
	"net/http"
)

var errNotImplemented = errors.New("not implemented")

// Kind says what produced a planned item.
type Kind string

const (
	KindPlan Kind = "plan"
	KindTask Kind = "task"
	KindEval Kind = "eval"
)

// Item is one planned board item.
type Item struct {
	Title  string
	Kind   Kind
	Fields map[string]string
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
	Kind   ChangeKind
	Title  string
	Field  string
	From   string
	To     string
	ItemID string
	Fields map[string]string // create: every field value to set
}

// SyncPlan is the diff between the projection and the live board.
type SyncPlan struct {
	Changes []Change
	Foreign []string
}

func (p *SyncPlan) Creates() []Change { return nil }
func (p *SyncPlan) Updates() []Change { return nil }
func (p *SyncPlan) Drift() bool       { return false }

// ClientOptions configure the GraphQL client.
type ClientOptions struct {
	Endpoint string
	Token    string
	MaxCalls int
}

// Client is a bounded GraphQL client.
type Client struct{ calls int }

func NewClient(o ClientOptions) (*Client, error) { return nil, errNotImplemented }
func (c *Client) Calls() int                     { return c.calls }
func (c *Client) Do(ctx context.Context, query string, vars map[string]any, out any) error {
	return errNotImplemented
}
func (c *Client) FetchProject(ctx context.Context, owner string, number int) (*ProjectView, error) {
	return nil, errNotImplemented
}
func (c *Client) FetchItems(ctx context.Context, v *ProjectView) error { return errNotImplemented }

func LoadProjection(root string) (Projection, error)   { return Projection{}, errNotImplemented }
func ParseLedger(data []byte) (map[string]bool, error) { return nil, errNotImplemented }
func ParseEvalIndex(data []byte) ([]Item, error)       { return nil, errNotImplemented }
func MakePlan(p Projection, v *ProjectView) (*SyncPlan, error) {
	return nil, errNotImplemented
}
func Apply(ctx context.Context, c *Client, v *ProjectView, sp *SyncPlan) (int, error) {
	return 0, errNotImplemented
}
func Export(root, out string) error                  { return errNotImplemented }
func MarshalProjection(p Projection) ([]byte, error) { return nil, errNotImplemented }
func FormatProjection(p Projection) string           { return "" }
func FormatPlan(sp *SyncPlan) string                 { return "" }
func ResolveToken(ctx context.Context, getenv func(string) string, gh func(context.Context) (string, error)) (string, error) {
	return "", errNotImplemented
}

// Deps injects the process environment for tests.
type Deps struct {
	Getenv func(string) string
	GH     func(context.Context) (string, error)
	HTTP   *http.Client
}

func Run(args []string, stdout, stderr io.Writer) int { return 99 }
func RunWith(ctx context.Context, args []string, stdout, stderr io.Writer, d Deps) int {
	return 99
}
