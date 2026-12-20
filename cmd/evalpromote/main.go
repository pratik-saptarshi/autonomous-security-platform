// Command evalpromote audits eval registry status promotions against a pull
// request diff (SUB-0008.3): an entry may move to implemented or passing only
// in a PR whose diff touches eval/index.json and the eval's own files.
package main

import (
	"os"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/evalcorpus"
)

func main() {
	os.Exit(evalcorpus.Run(os.Args[1:], os.Stdout, os.Stderr))
}
