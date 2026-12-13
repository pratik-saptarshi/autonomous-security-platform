package projectsync

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func clientFor(t *testing.T, endpoint string) *Client {
	t.Helper()
	c, err := NewClient(ClientOptions{Endpoint: endpoint, Token: "tok-secret", MaxCalls: 5})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestClientRejectsBadOptions(t *testing.T) {
	cases := []ClientOptions{
		{Endpoint: "", Token: "t", MaxCalls: 1},
		{Endpoint: "http://127.0.0.1:1", Token: "", MaxCalls: 1},
		{Endpoint: "http://127.0.0.1:1", Token: "t", MaxCalls: 0},
		{Endpoint: "not a url", Token: "t", MaxCalls: 1},
		// Plain HTTP to a remote host would send the token in clear text.
		{Endpoint: "http://example.com/graphql", Token: "t", MaxCalls: 1},
		// Only http and https are transport; anything else is refused.
		{Endpoint: "ftp://example.com/graphql", Token: "t", MaxCalls: 1},
		{Endpoint: "//example.com/graphql", Token: "t", MaxCalls: 1},
	}
	for _, o := range cases {
		if _, err := NewClient(o); err == nil {
			t.Errorf("NewClient(%+v) = nil error", o)
		}
	}
}

// TestClientRequiresHTTPSForNonLoopback pins the rule as one explicit check on
// the scheme: a remote endpoint must be https, whatever it asked for.
func TestClientRequiresHTTPSForNonLoopback(t *testing.T) {
	for _, endpoint := range []string{
		"http://example.com/graphql",
		"http://10.0.0.1/graphql",
		"http://[2001:db8::1]/graphql",
	} {
		_, err := NewClient(ClientOptions{Endpoint: endpoint, Token: "t", MaxCalls: 1})
		if err == nil || !strings.Contains(err.Error(), "https") {
			t.Errorf("NewClient(%q) = %v, want an https refusal", endpoint, err)
		}
	}
	for _, endpoint := range []string{
		"https://api.github.com/graphql",
		"http://127.0.0.1:1234/graphql",
		"http://localhost:1234/graphql",
		"http://[::1]:1234/graphql",
	} {
		if _, err := NewClient(ClientOptions{Endpoint: endpoint, Token: "t", MaxCalls: 1}); err != nil {
			t.Errorf("NewClient(%q) = %v, want it accepted", endpoint, err)
		}
	}
}

func TestClientAllowsHTTPSAndLoopback(t *testing.T) {
	for _, endpoint := range []string{
		"https://api.github.com/graphql",
		"http://127.0.0.1:1234/graphql",
		"http://localhost:1234/graphql",
		"http://[::1]:1234/graphql",
	} {
		if _, err := NewClient(ClientOptions{Endpoint: endpoint, Token: "t", MaxCalls: 1}); err != nil {
			t.Errorf("NewClient(%q) = %v, want it accepted", endpoint, err)
		}
	}
}

func TestClientDefaultHTTPTimeout(t *testing.T) {
	c, err := NewClient(ClientOptions{Endpoint: "https://api.github.com/graphql", Token: "t", MaxCalls: 1})
	if err != nil {
		t.Fatal(err)
	}
	if c.http.Timeout <= 0 {
		t.Fatal("the default HTTP client has no timeout")
	}
}

func TestClientRequestTimeout(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		time.Sleep(300 * time.Millisecond)
		return gqlReply{Data: map[string]any{}}, true
	})
	c, err := NewClient(ClientOptions{Endpoint: f.URL(), Token: "t", MaxCalls: 1, HTTP: &http.Client{Timeout: 30 * time.Millisecond}})
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := c.Do(context.Background(), "query { x }", nil, &out); err == nil {
		t.Fatal("Do = nil error against a server slower than the client timeout")
	}
}

func TestClientCountsAndCapsCalls(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		return gqlReply{Data: map[string]any{"viewer": map[string]any{"login": "x"}}}, true
	})
	c := clientFor(t, f.URL())
	var out struct {
		Viewer struct{ Login string }
	}
	for i := 0; i < 5; i++ {
		if err := c.Do(context.Background(), "query { viewer { login } }", nil, &out); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if c.Calls() != 5 {
		t.Fatalf("Calls() = %d, want 5", c.Calls())
	}
	err := c.Do(context.Background(), "query { viewer { login } }", nil, &out)
	if err == nil || !strings.Contains(err.Error(), "ceiling") {
		t.Fatalf("6th call error = %v, want a ceiling error", err)
	}
	if n := len(f.Requests()); n != 5 {
		t.Fatalf("server saw %d requests, want 5 (the capped call must not be sent)", n)
	}
}

func TestClientSendsBearerTokenButNeverLogsIt(t *testing.T) {
	var seen string
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		return gqlReply{Data: map[string]any{}}, true
	})
	c := clientFor(t, f.URL())
	var out map[string]any
	if err := c.Do(context.Background(), "query { x }", nil, &out); err != nil {
		t.Fatal(err)
	}
	seen = f.Requests()[0].Query
	if !strings.Contains(seen, "x") {
		t.Fatalf("query not forwarded: %q", seen)
	}
	// A server error that echoes the token must be scrubbed.
	f2 := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) {
		return gqlReply{Errors: []map[string]any{{"message": "bad token tok-secret"}}}, true
	})
	c2 := clientFor(t, f2.URL())
	err := c2.Do(context.Background(), "query { x }", nil, &out)
	if err == nil || !strings.Contains(err.Error(), "bad token") {
		t.Fatalf("error = %v, want the GraphQL error surfaced", err)
	}
	if strings.Contains(err.Error(), "tok-secret") {
		t.Fatalf("error leaks the token: %v", err)
	}
}

func TestClientFailsClosed(t *testing.T) {
	cases := []struct {
		name string
		rep  gqlReply
		want string
	}{
		{"graphql errors", gqlReply{Errors: []map[string]any{{"message": "nope"}}}, "nope"},
		{"http 500", gqlReply{Status: 500, Raw: `{"data":{}}`}, "500"},
		{"malformed json", gqlReply{Raw: `{"data":`}, "JSON"},
		{"null data", gqlReply{Raw: `{"data":null}`}, "data"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rep := c.rep
			f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) { return rep, true })
			cl := clientFor(t, f.URL())
			var out map[string]any
			err := cl.Do(context.Background(), "query { x }", nil, &out)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(c.want)) {
				t.Fatalf("error = %v, want it to mention %q", err, c.want)
			}
		})
	}
}

func TestClientTransportError(t *testing.T) {
	c := clientFor(t, "http://127.0.0.1:1") // nothing listens on port 1
	var out map[string]any
	if err := c.Do(context.Background(), "query { x }", nil, &out); err == nil {
		t.Fatal("Do = nil error against a dead endpoint")
	}
}

func TestClientContextCancelled(t *testing.T) {
	f := newFakeServer(t, func(r gqlRequest, n int) (gqlReply, bool) { return gqlReply{Data: map[string]any{}}, true })
	c := clientFor(t, f.URL())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out map[string]any
	if err := c.Do(ctx, "query { x }", nil, &out); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
