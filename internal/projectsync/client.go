package projectsync

// The bounded GraphQL client. Every request counts against a per-run ceiling;
// the token travels only in the Authorization header and is scrubbed from
// every error. Responses are parsed strictly: an HTTP error, malformed JSON,
// a GraphQL error, a null node or a partial page is a failure, never a default.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// DefaultMaxCalls is the per-run GraphQL call ceiling.
const DefaultMaxCalls = 150

// DefaultEndpoint is GitHub's GraphQL API.
const DefaultEndpoint = "https://api.github.com/graphql"

const (
	maxReplyBytes = 32 << 20
	pageSize      = 50
	// defaultHTTPTimeout bounds one GraphQL request; a hung endpoint must not
	// hang the run.
	defaultHTTPTimeout = 30 * time.Second
)

// ClientOptions configure the GraphQL client.
type ClientOptions struct {
	Endpoint string
	Token    string
	MaxCalls int
	HTTP     *http.Client // nil: http.DefaultClient
}

// Client is a bounded GraphQL client. It is not safe for concurrent use.
type Client struct {
	endpoint string
	token    string
	max      int
	http     *http.Client
	calls    int
}

// isLoopback reports whether host names this machine.
func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// NewClient validates its options and returns a client with no calls spent.
func NewClient(o ClientOptions) (*Client, error) {
	u, err := url.Parse(o.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid GraphQL endpoint %q", o.Endpoint)
	}
	// The token travels in the Authorization header: a remote endpoint must be
	// https. Plain http is acceptable only to a loopback test server.
	if !isLoopback(u.Hostname()) && u.Scheme != "https" {
		return nil, fmt.Errorf("refusing endpoint %q: a non-loopback host requires https (the token would travel in clear text)", u.Host)
	}
	if strings.TrimSpace(o.Token) == "" {
		return nil, errors.New("empty token")
	}
	if o.MaxCalls <= 0 {
		return nil, fmt.Errorf("invalid call ceiling %d (must be positive)", o.MaxCalls)
	}
	h := o.HTTP
	if h == nil {
		h = &http.Client{Timeout: defaultHTTPTimeout}
	}
	return &Client{endpoint: o.Endpoint, token: o.Token, max: o.MaxCalls, http: h}, nil
}

// Calls reports how many requests were sent.
func (c *Client) Calls() int { return c.calls }

// Remaining reports how many requests are left under the run's ceiling.
func (c *Client) Remaining() int { return c.max - c.calls }

// scrub removes the token from text.
func (c *Client) scrub(s string) string {
	if c.token == "" {
		return s
	}
	return strings.ReplaceAll(s, c.token, "[REDACTED]")
}

type gqlError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

// Do sends one query and decodes its data into out (which may be nil).
func (c *Client) Do(ctx context.Context, query string, vars map[string]any, out any) error {
	if c.calls >= c.max {
		return fmt.Errorf("GraphQL call ceiling reached (%d calls); raise -max-calls deliberately or stop", c.max)
	}
	if vars == nil {
		vars = map[string]any{}
	}
	body, err := json.Marshal(map[string]any{"query": query, "variables": vars})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "bearer "+c.token)
	c.calls++
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("GraphQL request failed: %w", errors.Unwrap(err))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxReplyBytes+1))
	if err != nil {
		return fmt.Errorf("reading the GraphQL reply: %w", err)
	}
	if len(data) > maxReplyBytes {
		return errors.New("GraphQL reply too large")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GraphQL HTTP %d: %s", resp.StatusCode, c.scrub(oneLine(data, 300)))
	}
	var payload struct {
		Data   json.RawMessage `json:"data"`
		Errors []gqlError      `json:"errors"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("malformed GraphQL JSON reply: %v", err)
	}
	if len(payload.Errors) > 0 {
		var msgs []string
		for _, e := range payload.Errors {
			m := e.Message
			if e.Type != "" {
				m += " (" + e.Type + ")"
			}
			msgs = append(msgs, m)
		}
		return fmt.Errorf("GraphQL errors: %s", c.scrub(strings.Join(msgs, "; ")))
	}
	if len(payload.Data) == 0 || string(payload.Data) == "null" {
		return errors.New("GraphQL reply has no data")
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(payload.Data, out); err != nil {
		return fmt.Errorf("decoding GraphQL data: %v", err)
	}
	return nil
}

// oneLine collapses whitespace for single-line error text.
func oneLine(b []byte, max int) string {
	s := strings.Join(strings.Fields(string(b)), " ")
	if len(s) > max {
		s = s[:max] + "…"
	}
	return s
}

type pageInfo struct {
	HasNextPage bool    `json:"hasNextPage"`
	EndCursor   *string `json:"endCursor"`
}

// nextPage enforces the paging contract: a page that claims more must carry a
// usable cursor and must not be empty (an empty page claiming more would loop
// forever or silently drop items).
func nextPage(pi pageInfo, got int) (string, error) {
	if !pi.HasNextPage {
		return "", nil
	}
	if pi.EndCursor == nil || *pi.EndCursor == "" {
		return "", errors.New("partial page: hasNextPage is true but endCursor is missing")
	}
	if got == 0 {
		return "", errors.New("partial page: an empty page claims hasNextPage")
	}
	return *pi.EndCursor, nil
}

type projectField struct {
	Typename string `json:"__typename"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Options  []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"options"`
}

type projectNode struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// A pointer: an omitted connection must not decode as an empty one.
	Fields *struct {
		PageInfo *pageInfo      `json:"pageInfo"`
		Nodes    []projectField `json:"nodes"`
	} `json:"fields"`
}

// projectQuery asks through repositoryOwner: the board may belong to a user or
// to an organization, and ProjectV2Owner is the interface both implement.
const projectQuery = `query($owner: String!, $number: Int!, $after: String) {
  repositoryOwner(login: $owner) {
    ... on ProjectV2Owner {
      projectV2(number: $number) {
        id title
        fields(first: 50, after: $after) {
          pageInfo { hasNextPage endCursor }
          nodes { __typename ... on ProjectV2SingleSelectField { id name options { id name } } }
        }
      }
    }
  }
}`

// FetchProject reads the project's identity and its single-select fields,
// following field pages up to the ceiling.
func (c *Client) FetchProject(ctx context.Context, owner string, number int) (*ProjectView, error) {
	if strings.TrimSpace(owner) == "" || number <= 0 {
		return nil, errors.New("FetchProject needs an owner and a positive project number")
	}
	v := &ProjectView{Fields: map[string]Field{}}
	var after any
	for {
		var data struct {
			RepositoryOwner *struct {
				Project *projectNode `json:"projectV2"`
			} `json:"repositoryOwner"`
		}
		if err := c.Do(ctx, projectQuery, map[string]any{"owner": owner, "number": number, "after": after}, &data); err != nil {
			return nil, err
		}
		if data.RepositoryOwner == nil || data.RepositoryOwner.Project == nil {
			return nil, fmt.Errorf("project %d not found for owner %q", number, owner)
		}
		proj := data.RepositoryOwner.Project
		if proj.ID == "" {
			return nil, errors.New("project node has no id")
		}
		if proj.Title == "" {
			return nil, errors.New("project node has no title")
		}
		if proj.Fields == nil {
			return nil, errors.New("project node has no fields connection (partial data); refusing to plan on it")
		}
		if proj.Fields.PageInfo == nil {
			return nil, errors.New("project fields have no pageInfo (partial data); refusing to plan on it")
		}
		if v.ID != "" && (v.ID != proj.ID || v.Title != proj.Title) {
			return nil, errors.New("project changed between pages")
		}
		v.ID, v.Title = proj.ID, proj.Title
		for _, f := range proj.Fields.Nodes {
			if f.Typename != "ProjectV2SingleSelectField" {
				continue
			}
			if f.ID == "" || f.Name == "" {
				return nil, fmt.Errorf("single-select field without id or name: %+v", f)
			}
			for name := range v.Fields {
				if strings.EqualFold(name, f.Name) {
					return nil, fmt.Errorf("duplicate project field name %q", f.Name)
				}
			}
			opts := map[string]string{}
			for _, o := range f.Options {
				if o.ID == "" || o.Name == "" {
					return nil, fmt.Errorf("field %s: option without id or name", f.Name)
				}
				if _, dup := opts[o.Name]; dup {
					return nil, fmt.Errorf("field %s: duplicate option %q", f.Name, o.Name)
				}
				opts[o.Name] = o.ID
			}
			v.Fields[f.Name] = Field{ID: f.ID, Options: opts}
		}
		next, err := nextPage(*proj.Fields.PageInfo, len(proj.Fields.Nodes))
		if err != nil {
			return nil, err
		}
		if next == "" {
			return v, nil
		}
		after = next
	}
}

type itemFieldValue struct {
	Typename string `json:"__typename"`
	Name     string `json:"name"`
	Field    *struct {
		Typename string `json:"__typename"`
		Name     string `json:"name"`
	} `json:"field"`
}

type rawItem struct {
	ID      string `json:"id"`
	Content *struct {
		Typename string `json:"__typename"`
		Title    string `json:"title"`
	} `json:"content"`
	// Pointers: an omitted connection must not decode as an empty one.
	FieldValues *struct {
		PageInfo *pageInfo        `json:"pageInfo"`
		Nodes    []itemFieldValue `json:"nodes"`
	} `json:"fieldValues"`
}

const itemsQuery = `query($project: ID!, $after: String) {
  node(id: $project) {
    ... on ProjectV2 {
      items(first: 50, after: $after) {
        pageInfo { hasNextPage endCursor }
        nodes {
          id
          content { __typename ... on DraftIssue { title } ... on Issue { title } ... on PullRequest { title } }
          fieldValues(first: 100) { pageInfo { hasNextPage } nodes { __typename ... on ProjectV2ItemFieldSingleSelectValue { name field { ... on ProjectV2SingleSelectField { name } } } } }
        }
      }
    }
  }
}`

// FetchItems reads every live item of the project into v.Items, following
// pages up to the ceiling. A null project, an item without id/title, a
// non-single-select value with no field, or a partial page fails closed.
func (c *Client) FetchItems(ctx context.Context, v *ProjectView) error {
	if v == nil || v.ID == "" {
		return errors.New("FetchItems needs a project with an id")
	}
	var after any
	for {
		var data struct {
			Node *struct {
				Items *struct {
					ItemsPageInfo *pageInfo `json:"pageInfo"`
					Nodes         []rawItem `json:"nodes"`
				} `json:"items"`
			} `json:"node"`
		}
		if err := c.Do(ctx, itemsQuery, map[string]any{"project": v.ID, "after": after}, &data); err != nil {
			return err
		}
		if data.Node == nil {
			return fmt.Errorf("project %s vanished while listing its items", v.ID)
		}
		if data.Node.Items == nil {
			return fmt.Errorf("project %s: the items connection is missing from the reply (partial data); refusing to plan on it", v.ID)
		}
		if data.Node.Items.ItemsPageInfo == nil {
			return fmt.Errorf("project %s: items have no pageInfo (partial data); refusing to plan on it", v.ID)
		}
		for _, it := range data.Node.Items.Nodes {
			if it.ID == "" || it.Content == nil || it.Content.Title == "" {
				return fmt.Errorf("unknown item: a node with no id, content or title (%+v)", it.ID)
			}
			if it.FieldValues == nil {
				return fmt.Errorf("item %q: fieldValues is missing from the reply (partial data); refusing to plan on it", it.Content.Title)
			}
			if it.FieldValues.PageInfo == nil {
				return fmt.Errorf("item %q: fieldValues have no pageInfo (partial data); refusing to plan on it", it.Content.Title)
			}
			if it.FieldValues.PageInfo.HasNextPage {
				return fmt.Errorf("item %q: field values were truncated (more than one page); refusing to plan on partial data", it.Content.Title)
			}
			n := Node{ID: it.ID, Title: it.Content.Title, Values: map[string]string{}}
			for _, fv := range it.FieldValues.Nodes {
				if fv.Typename != "ProjectV2ItemFieldSingleSelectValue" {
					continue
				}
				if fv.Field == nil || fv.Field.Name == "" {
					return fmt.Errorf("item %q: a single-select value with no field name", n.Title)
				}
				if _, dup := n.Values[fv.Field.Name]; dup {
					return fmt.Errorf("item %q: duplicate value for field %s", n.Title, fv.Field.Name)
				}
				n.Values[fv.Field.Name] = fv.Name
			}
			v.Items = append(v.Items, n)
		}
		next, err := nextPage(*data.Node.Items.ItemsPageInfo, len(data.Node.Items.Nodes))
		if err != nil {
			return err
		}
		if next == "" {
			sort.SliceStable(v.Items, func(i, j int) bool { return v.Items[i].ID < v.Items[j].ID })
			return nil
		}
		after = next
	}
}
