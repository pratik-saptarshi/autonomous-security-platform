package vendorpin

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `usage:
  vendorpin verify    [-root DIR] (-all | -tree PATH [-manifest PATH])   read-only
  vendorpin generate  [-root DIR] -tree PATH [-manifest PATH]           deliberate, refused when CI or GITHUB_ACTIONS is set (even to empty)
  vendorpin freshness [-root DIR] -at RFC3339 (-out FILE | -register FILE)  record-only run record, no network
`

// Run is the CLI entry point. Exit codes: 0 ok, 1 verification or runtime
// failure, 2 usage error.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "repository root")
	tree := fs.String("tree", "", "vendored tree, root-relative")
	manifest := fs.String("manifest", "", "manifest, root-relative (default: "+RegistryDir+"/<tree>.sha256 convention)")
	all := fs.Bool("all", false, "verify every registered tree")
	at := fs.String("at", "", "freshness: run timestamp, RFC 3339")
	out := fs.String("out", "", "freshness: record file (must not exist)")
	register := fs.String("register", "", "freshness: append the run record to this register file (JSONL, inside -root)")
	switch args[0] {
	case "verify", "generate", "freshness":
	default:
		fmt.Fprint(stderr, usage)
		return 2
	}
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	usageErr := func() int { fmt.Fprint(stderr, usage); return 2 }
	if *root == "" {
		return usageErr() // an empty root would silently mean the current directory
	}
	resolve := func() (string, bool) {
		if *manifest != "" {
			return *manifest, true
		}
		m, err := ManifestPathFor(*tree)
		if err != nil {
			fmt.Fprintf(stderr, "vendorpin %s: %v\n", args[0], err)
			return "", false
		}
		return m, true
	}
	switch args[0] {
	case "verify":
		if *all == (*tree != "") || (*all && *manifest != "") {
			return usageErr()
		}
		var fails []string
		if *all {
			fails = VerifyAll(*root)
		} else {
			m, ok := resolve()
			if !ok {
				return 1
			}
			fails = Verify(*root, *tree, m)
		}
		if len(fails) == 0 {
			fmt.Fprintln(stdout, "vendorpin verify: ok")
			return 0
		}
		for _, f := range fails {
			fmt.Fprintf(stderr, "FAIL: %s\n", f)
		}
		fmt.Fprintf(stderr, "vendorpin verify: %d failure(s)\n", len(fails))
		return 1
	case "generate":
		if *tree == "" || *all || *at != "" || *out != "" {
			return usageErr()
		}
		for _, v := range []string{"CI", "GITHUB_ACTIONS"} {
			if _, set := os.LookupEnv(v); set { // existence, not content: CI= is still CI
				fmt.Fprintf(stderr, "vendorpin generate: refused: %s is set; regenerating a manifest is a deliberate, reviewed local action\n", v)
				return 1
			}
		}
		m, ok := resolve()
		if !ok {
			return 1
		}
		if m == *tree || len(m) > len(*tree) && m[:len(*tree)+1] == *tree+"/" {
			fmt.Fprintln(stderr, "vendorpin generate: manifest must be outside the tree")
			return 1
		}
		data, err := Generate(*root, *tree)
		if err == nil {
			err = WriteManifest(*root, m, data)
		}
		if err != nil {
			fmt.Fprintf(stderr, "vendorpin generate: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "vendorpin generate: wrote %s\n", m)
		return 0
	default: // freshness
		if *at == "" || (*out == "") == (*register == "") || *tree != "" || *all || *manifest != "" {
			return usageErr()
		}
		if *register != "" {
			if err := AppendRegister(*root, *at, *register); err != nil {
				fmt.Fprintf(stderr, "vendorpin freshness: %v\n", err)
				return 1
			}
			fmt.Fprintf(stdout, "vendorpin freshness: appended to %s\n", *register)
			return 0
		}
		if err := WriteFreshness(*root, *at, *out); err != nil {
			fmt.Fprintf(stderr, "vendorpin freshness: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "vendorpin freshness: wrote %s\n", *out)
		return 0
	}
}
