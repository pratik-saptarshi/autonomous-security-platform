package modelcheck

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Git is a handle on the repository whose history the validators consult.
// Bin is the git executable (default "git"); Dir is a directory inside the
// repository (default ".").
type Git struct{ Dir, Bin string }

// run executes git and returns stdout, the exit code, and an error only when
// git could not be run at all.
func (g Git) run(args ...string) (string, int, error) {
	bin := g.Bin
	if bin == "" {
		bin = "git"
	}
	path, err := exec.LookPath(bin)
	if err != nil {
		return "", -1, fmt.Errorf("git unavailable (%s): the commit checks fail closed: %v", bin, err)
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = g.Dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return strings.TrimSpace(out.String()), ee.ExitCode(), nil
		}
		return "", -1, fmt.Errorf("git %s: %v", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(out.String()), 0, nil
}

// ready fails closed unless git runs here, inside a repository that is not
// shallow (ancestry in a shallow clone proves nothing).
func (g Git) ready() error {
	out, code, err := g.run("rev-parse", "--is-shallow-repository")
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("git: %q is not inside a git repository (cannot check commits)", g.Dir)
	}
	if out == "true" {
		return fmt.Errorf("git: the repository is shallow; commit ancestry cannot be established (fetch full history)")
	}
	return nil
}

// resolve returns the full hash of the commit named by h, or "" when unknown.
func (g Git) resolve(h string) (string, error) {
	out, code, err := g.run("rev-parse", "--verify", "--quiet", "--end-of-options", h+"^{commit}")
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", nil
	}
	return out, nil
}

// isAncestor reports whether a is an ancestor of (or equal to) b.
func (g Git) isAncestor(a, b string) (bool, error) {
	_, code, err := g.run("merge-base", "--is-ancestor", "--end-of-options", a, b)
	if err != nil {
		return false, err
	}
	switch code {
	case 0:
		return true, nil
	case 1:
		return false, nil
	}
	return false, fmt.Errorf("git merge-base --is-ancestor %s %s failed (exit %d)", a, b, code)
}
