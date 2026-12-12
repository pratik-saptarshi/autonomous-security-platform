package skillindex

import (
	"flag"
	"fmt"
	"io"
)

const usage = `usage:
  skillindex build -src DIR -pin SHA -routing FILE [-out DIR] [-upstream OWNER/REPO] [-branch NAME]
  skillindex verify [-root DIR]   (an explicit empty value for any flag is a usage error)
`

// Run is the CLI entry point. Exit codes: 0 ok, 1 build error or verify
// failures, 2 usage error.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "build":
		fs := flag.NewFlagSet("build", flag.ContinueOnError)
		fs.SetOutput(stderr)
		o := BuildOptions{}
		fs.StringVar(&o.Src, "src", "", "source skills/ checkout (untrusted)")
		fs.StringVar(&o.Pin, "pin", "", "upstream commit (40 hex)")
		fs.StringVar(&o.Routing, "routing", "", "routing.tsv")
		fs.StringVar(&o.Out, "out", defaultOut, "output directory")
		fs.StringVar(&o.Upstream, "upstream", defaultUpstream, "upstream OWNER/REPO")
		fs.StringVar(&o.Branch, "branch", defaultBranch, "upstream branch")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if fs.NArg() != 0 || o.Src == "" || o.Pin == "" || o.Routing == "" || o.Out == "" || o.Upstream == "" || o.Branch == "" {
			fmt.Fprint(stderr, usage)
			return 2
		}
		if err := Build(o); err != nil {
			fmt.Fprintf(stderr, "skillindex build: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, "skillindex build: ok")
		return 0
	case "verify":
		fs := flag.NewFlagSet("verify", flag.ContinueOnError)
		fs.SetOutput(stderr)
		root := fs.String("root", ".", "repository root")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if fs.NArg() != 0 || *root == "" {
			fmt.Fprint(stderr, usage)
			return 2
		}
		fails := Verify(*root)
		if len(fails) == 0 {
			fmt.Fprintln(stdout, "skillindex verify: ok")
			return 0
		}
		for _, f := range fails {
			fmt.Fprintf(stderr, "FAIL: %s\n", f)
		}
		fmt.Fprintf(stderr, "skillindex verify: %d failure(s)\n", len(fails))
		return 1
	}
	fmt.Fprint(stderr, usage)
	return 2
}
