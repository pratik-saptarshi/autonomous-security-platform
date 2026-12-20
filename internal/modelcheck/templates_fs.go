package modelcheck

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// Filesystem guards for the SDD gate (TASK-0097 fix round 1). Every artifact,
// template and input file is read through readRegular: the final component is
// Lstat-ed (a symlink, a directory, a FIFO or a device is refused before any
// open, so nothing blocks or follows), and the size is capped at 1 MiB. The
// directories above an artifact are Lstat-ed one by one (checkDirChain,
// checkAncestorsOf): a symlinked docs, docs/sdd or task directory is refused,
// so a path cannot resolve outside the repository's docs/sdd. The checks are
// Lstat-then-open, so a file swapped between the two calls is not covered.
//
// Exit-code policy: a violation on an artifact, a check target or the output
// path is a refusal (exit 1); the same on a template or on the -spec-file and
// -card-file inputs is an execution error (exit 2).

const (
	maxInputBytes = 1 << 20
	maxInputLabel = "1 MiB"
)

// fsRefusal is a path the gate refuses to read or write.
type fsRefusal struct{ msg string }

func (e *fsRefusal) Error() string { return e.msg }

func asRefusal(err error) (*fsRefusal, bool) {
	var r *fsRefusal
	if errors.As(err, &r) {
		return r, true
	}
	return nil, false
}

// lstatDir checks that p is a real directory (not a symlink). exists is false
// when p is absent.
func lstatDir(p string) (exists bool, err error) {
	fi, err := os.Lstat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return true, &fsRefusal{fmt.Sprintf("%s is a symlink; symlinks are refused", p)}
	}
	if !fi.IsDir() {
		return true, &fsRefusal{fmt.Sprintf("%s is not a directory", p)}
	}
	return true, nil
}

// checkDirChain Lstats root/parts[0], root/parts[0]/parts[1], ... in order.
// exists is false once a component is absent.
func checkDirChain(root string, parts ...string) (bool, error) {
	p := root
	for _, part := range parts {
		p = filepath.Join(p, part)
		ok, err := lstatDir(p)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// ensureDirChain is checkDirChain that creates missing components.
func ensureDirChain(root string, parts ...string) error {
	p := root
	for _, part := range parts {
		p = filepath.Join(p, part)
		ok, err := lstatDir(p)
		if err != nil {
			return err
		}
		if !ok {
			if err := os.Mkdir(p, 0o755); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkAncestorsOf refuses a path whose parent directories include a symlink:
// every component from "docs/sdd" down when the path runs through docs/sdd,
// otherwise the immediate parent only.
func checkAncestorsOf(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	parts := strings.Split(filepath.ToSlash(abs), "/")
	start := len(parts) - 2 // the parent directory
	for i := 0; i+1 < len(parts)-1; i++ {
		if parts[i] == "docs" && parts[i+1] == "sdd" {
			start = i
			break
		}
	}
	if start < 1 {
		start = 1
	}
	for end := start + 1; end <= len(parts)-1; end++ {
		p := strings.Join(parts[:end], "/")
		if p == "" {
			continue
		}
		if _, err := lstatDir(filepath.FromSlash(p)); err != nil {
			return err
		}
	}
	return nil
}

// readRegular reads a regular file of at most 1 MiB. Absent files keep their
// os.IsNotExist error; everything else the gate refuses is an *fsRefusal.
func readRegular(path string) ([]byte, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	switch {
	case fi.Mode()&os.ModeSymlink != 0:
		return nil, &fsRefusal{fmt.Sprintf("%s is a symlink; symlinks are refused", path)}
	case !fi.Mode().IsRegular():
		return nil, &fsRefusal{fmt.Sprintf("%s is not a regular file", path)}
	case fi.Size() > maxInputBytes:
		return nil, &fsRefusal{fmt.Sprintf("%s exceeds the %s input limit", path, maxInputLabel)}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return nil, &fsRefusal{fmt.Sprintf("%s is not a regular file", path)}
	}
	b, err := io.ReadAll(io.LimitReader(f, maxInputBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxInputBytes {
		return nil, &fsRefusal{fmt.Sprintf("%s exceeds the %s input limit", path, maxInputLabel)}
	}
	return b, nil
}

// hasDotDot reports whether any element of path is "..". Either separator
// counts, so the check does not depend on the host's path syntax (TASK-0096 F1).
func hasDotDot(path string) bool {
	for _, e := range strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' }) {
		if e == ".." {
			return true
		}
	}
	return false
}

// readChecked is readRegular preceded by the ancestor-directory check; it is
// what the check-* subcommands use for an arbitrary path.
func readChecked(path string) ([]byte, error) {
	if hasDotDot(path) {
		return nil, &fsRefusal{fmt.Sprintf("%s has a \"..\" element; \"..\" is refused in check paths (a symlink before it would make the lexical and the real path differ)", path)}
	}
	if err := checkAncestorsOf(path); err != nil {
		return nil, err
	}
	return readRegular(path)
}

// identityKey normalises a reviewer or implementer identity: lower-case with
// every non-alphanumeric removed, so "Sonnet 5.5", "sonnet-5.5" and
// "sonnet55" are the same identity.
func identityKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// sameIdentity reports whether two reviewer or implementer identities are the
// same: equal under identityKey, or, when both keys are empty (symbol-only
// identities such as two robot emoji), equal as trimmed, whitespace-folded
// text compared without regard to case. One empty key and one non-empty key
// are different identities (TASK-0096 F2).
func sameIdentity(a, b string) bool {
	ka, kb := identityKey(a), identityKey(b)
	if ka != "" || kb != "" {
		return ka == kb
	}
	ta, tb := strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " ")
	return ta != "" && strings.EqualFold(ta, tb)
}
