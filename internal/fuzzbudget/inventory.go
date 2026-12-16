// Package fuzzbudget is the M0 fuzz infrastructure of TASK-0005: a strict
// target inventory, golden-seed checks, a bounded native-Go fuzz runner with
// planted-failure self-tests, and the crasher-promotion check (SUB-0005.3).
//
// It is repository test tooling, not platform runtime: no gate, policy,
// signing, receipt or evidence path imports it. Under Amendment A5-R1 the M0
// scope is the infrastructure only; live decoder fuzz targets (SUB-0005.1) and
// Rust parser targets (SUB-0005.2) move with their decoders and are not
// claimed here.
package fuzzbudget

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// InventoryPath is the explicit working target inventory.
	InventoryPath = "eval/fuzz/budget-run/targets.tsv"
	// MaxInventoryBytes caps the inventory document.
	MaxInventoryBytes = 1 << 20
	// MaxBudgetSeconds bounds a per-target fuzz run.
	MaxBudgetSeconds = 600
)

// Kind distinguishes a working target from the planted-crasher self-test.
type Kind string

const (
	KindWorking  Kind = "working"
	KindSelfTest Kind = "selftest"
)

// Target is one fuzz target in the inventory.
type Target struct {
	Package string   // repo-relative package pattern, e.g. ./internal/fuzztargets
	Fuzz    string   // FuzzX function name
	Kind    Kind     // working or selftest
	Budget  int      // seconds of the positive fuzz run
	Seeds   []string // golden seed files (repo-relative); none for the self-test
}

// Inventory is the parsed targets.tsv document.
type Inventory struct {
	Targets []Target
}

var (
	fuzzNameRe = regexp.MustCompile(`^Fuzz[A-Z][A-Za-z0-9_]*$`)
)

// badField reports text that cannot appear in an inventory field: a control
// character, U+FFFD, or surrounding whitespace (fields are matched strictly).
func badField(s string) bool {
	if strings.TrimSpace(s) != s {
		return true
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == utf8.RuneError {
			return true
		}
	}
	return false
}

// validRepoRel is a clean, relative, slash-separated repository path.
func validRepoRel(p string) bool {
	return p != "" && !strings.Contains(p, `\`) && path.Clean(p) == p && !path.IsAbs(p) &&
		p != ".." && !strings.HasPrefix(p, "../")
}

// ParseInventory strictly decodes the targets.tsv contract. Fail closed: an
// empty inventory, a duplicate fuzz name, an unknown kind or field, a budget
// outside 1..MaxBudgetSeconds, or a seed path that is not a clean repository
// path is an error.
func ParseInventory(data []byte) (*Inventory, error) {
	if len(data) > MaxInventoryBytes {
		return nil, fmt.Errorf("inventory: too large (%d bytes, max %d)", len(data), MaxInventoryBytes)
	}
	if !utf8.Valid(data) {
		return nil, errors.New("inventory: document is not valid UTF-8")
	}
	inv := &Inventory{}
	seen := map[string]bool{}
	selftests, workings := 0, 0
	for n, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			return nil, fmt.Errorf("inventory:%d: %d fields, want 5 (package, fuzz, kind, budget_seconds, seeds)", n+1, len(fields))
		}
		pkg, fuzz, kind, budget, seeds := fields[0], fields[1], fields[2], fields[3], fields[4]
		for _, f := range fields {
			if badField(f) {
				return nil, fmt.Errorf("inventory:%d: field %q has surrounding whitespace or a control character", n+1, f)
			}
		}
		if rel := strings.TrimPrefix(pkg, "./"); rel == pkg || rel == "" || !validRepoRel(rel) {
			return nil, fmt.Errorf("inventory:%d: package %q is not a clean repo-relative pattern (./dir)", n+1, pkg)
		}
		if !fuzzNameRe.MatchString(fuzz) {
			return nil, fmt.Errorf("inventory:%d: fuzz %q is not a FuzzX name", n+1, fuzz)
		}
		if seen[fuzz] {
			return nil, fmt.Errorf("inventory:%d: duplicate fuzz target %q", n+1, fuzz)
		}
		seen[fuzz] = true
		t := Target{Package: pkg, Fuzz: fuzz}
		switch Kind(kind) {
		case KindWorking:
			t.Kind = KindWorking
			workings++
		case KindSelfTest:
			t.Kind = KindSelfTest
			selftests++
		default:
			return nil, fmt.Errorf("inventory:%d: unknown kind %q (want working or selftest)", n+1, kind)
		}
		b, err := strconv.Atoi(budget)
		if err != nil || b < 1 || b > MaxBudgetSeconds {
			return nil, fmt.Errorf("inventory:%d: budget %q is not an integer in 1..%d", n+1, budget, MaxBudgetSeconds)
		}
		t.Budget = b
		if seeds != "-" {
			for _, s := range strings.Split(seeds, ",") {
				if !validRepoRel(s) {
					return nil, fmt.Errorf("inventory:%d: seed %q is not a clean repo-relative path", n+1, s)
				}
				for _, prev := range t.Seeds {
					if prev == s {
						return nil, fmt.Errorf("inventory:%d: duplicate seed %q", n+1, s)
					}
				}
				t.Seeds = append(t.Seeds, s)
			}
		}
		switch t.Kind {
		case KindWorking:
			if len(t.Seeds) == 0 {
				return nil, fmt.Errorf("inventory:%d: working target %s lists no golden seeds", n+1, fuzz)
			}
		case KindSelfTest:
			if len(t.Seeds) != 0 {
				return nil, fmt.Errorf("inventory:%d: self-test target %s must not list seeds (they are planted in code)", n+1, fuzz)
			}
		}
		inv.Targets = append(inv.Targets, t)
	}
	if len(inv.Targets) == 0 {
		return nil, errors.New("inventory: no targets")
	}
	if selftests != 1 {
		return nil, fmt.Errorf("inventory: %d self-test targets, want exactly 1", selftests)
	}
	if workings == 0 {
		return nil, errors.New("inventory: no working targets (a self-test alone proves nothing)")
	}
	return inv, nil
}

// LoadInventoryFile reads and validates an inventory at rel under root. rel
// must be a clean repository-relative path, and the root, rel and every parent
// component must be real (no symlink). The read is bounded before allocation.
func LoadInventoryFile(root, rel string) (*Inventory, error) {
	if !validRepoRel(rel) {
		return nil, fmt.Errorf("inventory path %q is not a clean repo-relative path", rel)
	}
	if fi, err := os.Lstat(root); err != nil {
		return nil, err
	} else if fi.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("inventory root %s is a symlink", root)
	}
	fi, err := lstatUnder(root, rel)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s: is a symlink", rel)
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: not a regular file", rel)
	}
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxInventoryBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > MaxInventoryBytes {
		return nil, fmt.Errorf("inventory: too large (over %d bytes)", MaxInventoryBytes)
	}
	return ParseInventory(b)
}

// LoadInventory reads the inventory at the fixed InventoryPath under root.
func LoadInventory(root string) (*Inventory, error) {
	return LoadInventoryFile(root, InventoryPath)
}

// SeedsFor returns the golden seeds of one target (nil when unknown).
func (inv *Inventory) SeedsFor(fuzz string) []string {
	for _, t := range inv.Targets {
		if t.Fuzz == fuzz {
			return t.Seeds
		}
	}
	return nil
}

// Select filters the inventory by fuzz name, preserving inventory order. An
// empty list selects every target; an unknown or repeated name, or a selection
// that resolves to nothing, is an error.
func (inv *Inventory) Select(fuzzNames []string) ([]Target, error) {
	if len(fuzzNames) == 0 {
		return append([]Target(nil), inv.Targets...), nil
	}
	want := map[string]bool{}
	for _, n := range fuzzNames {
		if want[n] {
			return nil, fmt.Errorf("target %s selected twice", n)
		}
		want[n] = true
	}
	var out []Target
	for _, t := range inv.Targets {
		if want[t.Fuzz] {
			out = append(out, t)
			delete(want, t.Fuzz)
		}
	}
	for n := range want {
		return nil, fmt.Errorf("no target %q in the inventory (%d selected)", n, len(out))
	}
	if len(out) == 0 {
		return nil, errors.New("no targets selected")
	}
	return out, nil
}

// lstatUnder Lstats rel below root one component at a time, refusing a symlink
// or non-directory in any parent position; the final component is returned.
func lstatUnder(root, rel string) (fs.FileInfo, error) {
	parts := strings.Split(rel, "/")
	cur := root
	var fi fs.FileInfo
	for i, part := range parts {
		cur = filepath.Join(cur, part)
		var err error
		if fi, err = os.Lstat(cur); err != nil {
			return nil, err
		}
		if i == len(parts)-1 {
			break
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%s: path component %q is a symlink", rel, strings.Join(parts[:i+1], "/"))
		}
		if !fi.IsDir() {
			return nil, fmt.Errorf("%s: path component %q is not a directory", rel, strings.Join(parts[:i+1], "/"))
		}
	}
	return fi, nil
}

// CheckSeeds verifies every listed golden seed exists as a regular, non-empty
// file with no symlink on its path.
func CheckSeeds(root string, inv *Inventory) []error {
	var problems []error
	addf := func(f string, a ...any) { problems = append(problems, fmt.Errorf(f, a...)) }
	for _, t := range inv.Targets {
		for _, seed := range t.Seeds {
			fi, err := lstatUnder(root, seed)
			switch {
			case errors.Is(err, os.ErrNotExist):
				addf("%s: golden seed %s is missing", t.Fuzz, seed)
			case err != nil:
				addf("%s: golden seed %s: %v", t.Fuzz, seed, err)
			case fi.Mode()&os.ModeSymlink != 0:
				addf("%s: golden seed %s is a symlink", t.Fuzz, seed)
			case !fi.Mode().IsRegular():
				addf("%s: golden seed %s is not a regular file", t.Fuzz, seed)
			case fi.Size() == 0:
				addf("%s: golden seed %s is empty", t.Fuzz, seed)
			}
		}
	}
	return problems
}
