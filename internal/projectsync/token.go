package projectsync

// Token resolution. The token is read from the environment (ASP_PROJECTSYNC_TOKEN,
// then GITHUB_TOKEN) or from `gh auth token`. It is never printed, and errors
// never carry it.

import (
	"context"
	"errors"
	"strings"
)

// TokenEnvVars are the environment variables checked, in order.
var TokenEnvVars = []string{"ASP_PROJECTSYNC_TOKEN", "GITHUB_TOKEN"}

// ResolveToken returns the first non-blank token from the environment, else the
// output of gh (which is the caller's `gh auth token` runner).
func ResolveToken(ctx context.Context, getenv func(string) string, gh func(context.Context) (string, error)) (string, error) {
	if getenv != nil {
		for _, k := range TokenEnvVars {
			if v := strings.TrimSpace(getenv(k)); v != "" {
				return v, nil
			}
		}
	}
	if gh == nil {
		return "", errors.New("no token: set ASP_PROJECTSYNC_TOKEN or GITHUB_TOKEN, or log in with gh")
	}
	v, err := gh(ctx)
	if err != nil {
		return "", errors.New("no token: set ASP_PROJECTSYNC_TOKEN or GITHUB_TOKEN, or log in with gh (gh auth token failed)")
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return "", errors.New("no token: gh auth token returned nothing")
	}
	return v, nil
}
