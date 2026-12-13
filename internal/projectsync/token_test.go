package projectsync

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestResolveTokenPrecedence(t *testing.T) {
	noGH := func(context.Context) (string, error) { return "", errors.New("must not be called") }
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"asp env wins", map[string]string{"ASP_PROJECTSYNC_TOKEN": "a", "GITHUB_TOKEN": "b"}, "a"},
		{"github token", map[string]string{"GITHUB_TOKEN": "b"}, "b"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ResolveToken(context.Background(), env(c.env), noGH)
			if err != nil || got != c.want {
				t.Fatalf("ResolveToken = %q, %v", got, err)
			}
		})
	}
}

func TestResolveTokenFallsBackToGHAuth(t *testing.T) {
	got, err := ResolveToken(context.Background(), env(nil), func(context.Context) (string, error) { return "gh-token\n", nil })
	if err != nil || got != "gh-token" {
		t.Fatalf("ResolveToken = %q, %v", got, err)
	}
}

func TestResolveTokenFailsClosed(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		gh   func(context.Context) (string, error)
	}{
		{"no source", nil, func(context.Context) (string, error) { return "", errors.New("gh: not logged in") }},
		{"gh empty", nil, func(context.Context) (string, error) { return "  \n", nil }},
		{"env blank falls through", map[string]string{"ASP_PROJECTSYNC_TOKEN": "   "}, func(context.Context) (string, error) { return "", errors.New("no gh") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, err := ResolveToken(context.Background(), env(c.env), c.gh); err == nil {
				t.Fatalf("ResolveToken = %q, nil error", got)
			}
		})
	}
}

func TestResolveTokenErrorNeverEchoesToken(t *testing.T) {
	_, err := ResolveToken(context.Background(), env(map[string]string{"GITHUB_TOKEN": "tok-secret"}), func(context.Context) (string, error) {
		return "", errors.New("boom")
	})
	if err != nil && strings.Contains(err.Error(), "tok-secret") {
		t.Fatalf("error leaks the token: %v", err)
	}
}
