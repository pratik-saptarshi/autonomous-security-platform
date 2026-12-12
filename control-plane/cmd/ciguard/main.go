// Command ciguard holds the repository-discipline checks that CI runs:
//
//	ciguard subjects           read commit subjects (one per line) on stdin
//	ciguard promotion BASE HEAD BASE_REPO HEAD_REPO  allow PRs into main only from develop of the same repository
//
// Exit codes: 0 accepted, 1 rejected, 2 usage or input error. It fails closed:
// empty input is an error, never a pass.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

var conventional = regexp.MustCompile(
	`^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-z0-9][a-z0-9._/-]*\))?!?: \S.*$`)

// checkSubjects returns the rejected subjects, or an error if there was nothing to check.
func checkSubjects(r io.Reader) (rejected []string, err error) {
	n := 0
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		n++
		line := strings.TrimSuffix(sc.Text(), "\r")
		if !conventional.MatchString(line) {
			rejected = append(rejected, line)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("no commit subjects to check (failing closed)")
	}
	return rejected, nil
}

// allowedPromotion: main accepts promotion merges from develop of the same
// repository only (a fork branch named develop is not a promotion).
func allowedPromotion(base, head, baseRepo, headRepo string) bool {
	return base != "main" || (head == "develop" && baseRepo == headRepo)
}

func run(args []string, in io.Reader, errw io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(errw, "usage: ciguard subjects | ciguard promotion BASE HEAD BASE_REPO HEAD_REPO (all non-empty)")
		return 2
	}
	switch args[0] {
	case "subjects":
		rejected, err := checkSubjects(in)
		if err != nil {
			fmt.Fprintln(errw, "ciguard:", err)
			return 2
		}
		for _, s := range rejected {
			fmt.Fprintf(errw, "non-Conventional commit subject: %q\n", s)
		}
		if len(rejected) > 0 {
			return 1
		}
		return 0
	case "promotion":
		if len(args) != 5 || args[1] == "" || args[2] == "" || args[3] == "" || args[4] == "" {
			fmt.Fprintln(errw, "usage: ciguard promotion BASE HEAD BASE_REPO HEAD_REPO (all non-empty)")
			return 2
		}
		if !allowedPromotion(args[1], args[2], args[3], args[4]) {
			fmt.Fprintf(errw, "main accepts promotion merges from develop of the same repository only; got head %q in %q\n", args[2], args[4])
			return 1
		}
		return 0
	}
	fmt.Fprintf(errw, "ciguard: unknown command %q\n", args[0])
	return 2
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stderr)) }
