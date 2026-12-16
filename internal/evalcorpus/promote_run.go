package evalcorpus

// The evalpromote command line. It audits the SUB-0008.3 status promotion rule
// against a real PR diff: the registry at the merge base of BASE and HEAD
// against the registry at HEAD, plus the paths changed between them. Exit
// codes: 0 accepted, 1 promotion violation, 2 usage, git or index-parse error.
// It fails closed: an unreadable revision, missing registry or malformed index
// is an error, never a pass.

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

const promoteUsage = "usage: evalpromote audit [-root DIR] BASE HEAD\n"

// Run executes the evalpromote command line and returns its exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, promoteUsage)
		return 2
	}
	switch args[0] {
	case "audit":
		fs := flag.NewFlagSet("audit", flag.ContinueOnError)
		fs.SetOutput(stderr)
		root := fs.String("root", ".", "repository root")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if fs.NArg() != 2 || *root == "" {
			fmt.Fprint(stderr, promoteUsage)
			return 2
		}
		base, head := fs.Arg(0), fs.Arg(1)
		if badRevision(base) || badRevision(head) {
			fmt.Fprint(stderr, promoteUsage)
			return 2
		}
		problems, err := auditRevisions(*root, base, head)
		if err != nil {
			fmt.Fprintf(stderr, "evalpromote: %v\n", err)
			return 2
		}
		if len(problems) > 0 {
			for _, p := range problems {
				fmt.Fprintf(stderr, "evalpromote: %v\n", p)
			}
			return 1
		}
		fmt.Fprintln(stdout, "evalpromote: ok")
		return 0
	}
	fmt.Fprint(stderr, promoteUsage)
	return 2
}

// badRevision refuses an empty revision, one carrying a line break, or one
// that starts with '-' (which git could read as an option).
func badRevision(rev string) bool {
	return rev == "" || strings.HasPrefix(rev, "-") || strings.ContainsAny(rev, "\r\n")
}

// auditRevisions computes the PR's changed paths and both registry versions
// through git in root, then applies CheckPromotion. The base registry is read
// at the merge base, so an unrelated commit on the base branch cannot supply
// a changed path or a status the PR did not make.
func auditRevisions(root, base, head string) ([]error, error) {
	mbOut, err := gitOut(root, "merge-base", base, head)
	if err != nil {
		return nil, err
	}
	mb := strings.TrimSpace(mbOut)
	if mb == "" || strings.ContainsAny(mb, " \t\r\n") {
		return nil, fmt.Errorf("git merge-base %s %s returned no single commit", base, head)
	}
	diffOut, err := gitOut(root, "diff", "--name-only", "-z", mb, head)
	if err != nil {
		return nil, err
	}
	changed := splitNUL(diffOut)
	baseIdx, err := indexAt(root, mb, "base")
	if err != nil {
		return nil, err
	}
	headIdx, err := indexAt(root, head, "head")
	if err != nil {
		return nil, err
	}
	return CheckPromotion(baseIdx, headIdx, changed), nil
}

func indexAt(root, rev, what string) (*Index, error) {
	data, err := gitOut(root, "show", rev+":"+IndexFile)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %v", what, rev, err)
	}
	idx, err := ParseIndex([]byte(data))
	if err != nil {
		return nil, fmt.Errorf("%s %s: %v", what, rev, err)
	}
	return idx, nil
}

func splitNUL(s string) []string {
	var out []string
	for _, p := range strings.Split(s, "\x00") {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func gitOut(root string, args ...string) (string, error) {
	cmdArgs := append([]string{"-C", root}, args...)
	cmd := exec.Command("git", cmdArgs...)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errBuf.String())
		if len(msg) > 300 {
			msg = msg[:300] + "..."
		}
		if msg != "" {
			return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, msg)
		}
		return "", fmt.Errorf("git %s: %v", strings.Join(args, " "), err)
	}
	return out.String(), nil
}
