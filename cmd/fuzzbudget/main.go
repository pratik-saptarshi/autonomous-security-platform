// Command fuzzbudget is the TASK-0005 fuzz budget runner.
//
//	usage:
//	  fuzzbudget run [-root DIR] [-target FUZZ]... [-retain DIR]
//	  fuzzbudget check-crashers [-root DIR]
//
// Exit codes: 0 all checks pass, 1 a check failed, 2 usage or flag error. It is
// repository test tooling (ADR-0002); no platform path invokes it.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/fuzzbudget"
)

const usage = `usage:
  fuzzbudget run [-root DIR] [-target FUZZ]... [-retain DIR]
  fuzzbudget check-crashers [-root DIR]
`

// stringList is a repeatable string flag.
type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run":
		fs := flag.NewFlagSet("run", flag.ContinueOnError)
		fs.SetOutput(stderr)
		root := fs.String("root", ".", "repository root")
		retain := fs.String("retain", "", "on failure, copy found crashers here (bounded)")
		var targets stringList
		fs.Var(&targets, "target", "run only this fuzz target (repeatable)")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if fs.NArg() != 0 || *root == "" {
			fmt.Fprint(stderr, usage)
			return 2
		}
		return runBudget(ctx, *root, targets, *retain, stdout, stderr)
	case "check-crashers":
		fs := flag.NewFlagSet("check-crashers", flag.ContinueOnError)
		fs.SetOutput(stderr)
		root := fs.String("root", ".", "repository root")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if fs.NArg() != 0 || *root == "" {
			fmt.Fprint(stderr, usage)
			return 2
		}
		problems := fuzzbudget.CheckCrashers(*root)
		for _, p := range problems {
			fmt.Fprintf(stderr, "fuzzbudget: %v\n", p)
		}
		if len(problems) > 0 {
			return 1
		}
		fmt.Fprintln(stdout, "fuzzbudget: crasher promotion clean")
		return 0
	}
	fmt.Fprint(stderr, usage)
	return 2
}

func runBudget(ctx context.Context, root string, targets []string, retain string, stdout, stderr io.Writer) int {
	inv, err := fuzzbudget.LoadInventory(root)
	if err != nil {
		fmt.Fprintf(stderr, "fuzzbudget: %v\n", err)
		return 1
	}
	selected, err := inv.Select(targets)
	if err != nil {
		fmt.Fprintf(stderr, "fuzzbudget: %v\n", err)
		return 1
	}
	if problems := fuzzbudget.CheckSeeds(root, inv); len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintf(stderr, "fuzzbudget: %v\n", p)
		}
		return 1
	}
	r := &fuzzbudget.Runner{Root: root, Inv: inv, Run: fuzzbudget.GoRun(), Out: stdout}
	if problems := r.RunAll(ctx, selected); len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintf(stderr, "fuzzbudget: %v\n", p)
		}
		if ctx.Err() != nil {
			fmt.Fprintf(stderr, "fuzzbudget: interrupted: %v\n", ctx.Err())
		}
		for _, p := range fuzzbudget.CheckCrashers(root) {
			fmt.Fprintf(stderr, "fuzzbudget: crasher: %v\n", p)
		}
		if retain != "" {
			retained, notes := fuzzbudget.RetainCrashers(root, retain, fuzzbudget.MaxRetainedCrashers, fuzzbudget.MaxRetainedCrasherBytes)
			for _, p := range retained {
				fmt.Fprintf(stderr, "fuzzbudget: retained %s\n", p)
			}
			for _, n := range notes {
				fmt.Fprintf(stderr, "fuzzbudget: retention: %v\n", n)
			}
		}
		return 1
	}
	if problems := fuzzbudget.CheckCrashers(root); len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintf(stderr, "fuzzbudget: %v\n", p)
		}
		return 1
	}
	fmt.Fprintf(stdout, "fuzzbudget: %d target(s) green; crasher promotion clean\n", len(selected))
	return 0
}
