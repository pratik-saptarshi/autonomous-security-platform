package projectsync

// The CLI. Exit codes: 0 ok, 1 failure (including drift for verify),
// 2 usage. apply is a dry run unless -apply is given, and always prints the
// plan first. No subcommand deletes, archives, renames or reorders anything.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ghTimeout bounds the `gh auth token` fallback: a hung gh must not hang the run.
const ghTimeout = 30 * time.Second

const usage = `usage:
  projectsync plan   [-root DIR] [-json]                         offline: print the projection
  projectsync export [-root DIR] -out DIR                        offline: write DIR/plan.json (outside the repo)
  projectsync diff   [-root DIR] -owner OWNER -project N [...]   read-only comparison with the board
  projectsync verify [-root DIR] -owner OWNER -project N [...]   exit 1 when the board has drifted
  projectsync apply  [-root DIR] -owner OWNER -project N [-apply] dry run unless -apply

common flags for diff/verify/apply:
  -endpoint URL   GraphQL endpoint (default GitHub's)
  -max-calls N    GraphQL call ceiling for this run (default 150)

The token comes from ASP_PROJECTSYNC_TOKEN, GITHUB_TOKEN or 'gh auth token'.
The repository is the only source of truth: the board is written one way.`

// Run uses the real process environment.
func Run(args []string, stdout, stderr io.Writer) int {
	return RunWith(context.Background(), args, stdout, stderr, Deps{
		Getenv: os.Getenv,
		GH:     ghAuthToken,
		HTTP:   &http.Client{Timeout: defaultHTTPTimeout},
	})
}

// RunWith is Run with injected dependencies.
func RunWith(ctx context.Context, args []string, stdout, stderr io.Writer, d Deps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "plan", "export", "diff", "verify", "apply":
	case "-h", "--help", "help":
		fmt.Fprintln(stdout, usage)
		return 0
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "repository root")
	jsonOut := fs.Bool("json", false, "plan: print JSON")
	out := fs.String("out", "", "export: output directory (outside the repository)")
	owner := fs.String("owner", "", "board owner (organization or user login)")
	project := fs.Int("project", 0, "board number")
	endpoint := fs.String("endpoint", DefaultEndpoint, "GraphQL endpoint")
	maxCalls := fs.Int("max-calls", DefaultMaxCalls, "GraphQL call ceiling for this run")
	doApply := fs.Bool("apply", false, "apply: perform the mutations (default is a dry run)")
	if err := fs.Parse(rest); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if *root == "" { // an empty root would silently mean the current directory
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if cmd != "export" && *out != "" {
		// -out writes a directory; only export has an output to write.
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if cmd != "diff" && cmd != "verify" && cmd != "apply" && (*owner != "" || *project != 0 || *endpoint != DefaultEndpoint || *maxCalls != DefaultMaxCalls || *doApply) {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if cmd == "diff" || cmd == "verify" || cmd == "apply" {
		if *owner == "" || *project <= 0 || *maxCalls <= 0 {
			fmt.Fprintln(stderr, usage)
			return 2
		}
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "projectsync %s: "+format+"\n", append([]any{cmd}, a...)...)
		return 1
	}

	switch cmd {
	case "plan":
		p, err := LoadProjection(*root)
		if err != nil {
			return fail("%v", err)
		}
		if *jsonOut {
			data, err := MarshalProjection(p)
			if err != nil {
				return fail("%v", err)
			}
			stdout.Write(data)
			return 0
		}
		fmt.Fprint(stdout, FormatProjection(p))
		return 0
	case "export":
		if *out == "" {
			fmt.Fprintln(stderr, usage)
			return 2
		}
		if err := Export(*root, *out); err != nil {
			return fail("%v", err)
		}
		fmt.Fprintf(stdout, "projectsync export: wrote %s\n", *out+"/"+ExportFileName)
		return 0
	}

	// diff, verify and apply talk to the board.
	p, err := LoadProjection(*root)
	if err != nil {
		return fail("%v", err)
	}
	token, err := ResolveToken(ctx, d.Getenv, d.GH)
	if err != nil {
		return fail("%v", err)
	}
	client, err := NewClient(ClientOptions{Endpoint: *endpoint, Token: token, MaxCalls: *maxCalls, HTTP: d.HTTP})
	if err != nil {
		return fail("%v", err)
	}
	view, err := client.FetchProject(ctx, *owner, *project)
	if err != nil {
		return fail("%v", err)
	}
	if err := client.FetchItems(ctx, view); err != nil {
		return fail("%v", err)
	}
	sp, err := MakePlan(p, view)
	if err != nil {
		return fail("%v", err)
	}
	switch cmd {
	case "diff":
		fmt.Fprint(stdout, FormatPlan(sp))
		return 0
	case "verify":
		fmt.Fprint(stdout, FormatPlan(sp))
		if sp.Drift() {
			fmt.Fprintf(stderr, "projectsync verify: the board has drifted from the repository\n")
			return 1
		}
		return 0
	default: // apply
		fmt.Fprint(stdout, "projectsync apply: the plan, printed first:\n")
		fmt.Fprint(stdout, FormatPlan(sp))
		if !*doApply {
			fmt.Fprintf(stdout, "projectsync apply: dry run (%d to create, %d to update); pass -apply to perform them\n", len(sp.Creates()), len(sp.Updates()))
			return 0
		}
		res, err := Apply(ctx, client, view, sp)
		// The untitled tasks were never created; the report says so on
		// success and on a partial stop alike.
		res.Untitled = append([]string(nil), sp.Untitled...)
		if err != nil {
			fmt.Fprintf(stdout, "%s", FormatApplyResult(res))
			fmt.Fprintf(stderr, "projectsync apply: %d mutation(s) applied, then stopped: %v\n", res.Mutations, err)
			return 1
		}
		fmt.Fprintf(stdout, "%s", FormatApplyResult(res))
		fmt.Fprintf(stdout, "projectsync apply: %d mutation(s) in %d GraphQL call(s)\n", res.Mutations, client.Calls())
		return 0
	}
}

// ghAuthToken runs `gh auth token`, bounded by ghTimeout.
func ghAuthToken(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, ghTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gh", "auth", "token").Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			return "", fmt.Errorf("gh auth token: %s", strings.TrimSpace(string(ee.Stderr)))
		}
		return "", err
	}
	return string(out), nil
}
