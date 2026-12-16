package fuzzbudget

// Crasher-promotion check (SUB-0005.3).
//
// A fuzz-found crasher is written by Go under a package's
// testdata/fuzz/<FuzzName>/<hash>. The shared corpus integrity check walks only
// the repository-level testdata/ root, so it never sees those package-level
// trees. This check closes that gap: every crasher file must be promoted to a
// golden fixture first, which is recorded by a shared corpus manifest entry
// whose sha256 is the crasher's hash. A crasher without such an entry fails.
// Fail closed: a missing manifest when crashers exist, an unreadable manifest,
// or a non-regular crasher file is a problem, never a pass.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/evalcorpus"
)

// crasher is one file found under a package-level testdata/fuzz tree.
type crasher struct {
	rel  string
	hash string
}

// CheckCrashers verifies that every fuzz crasher under root has a shared
// corpus manifest entry.
func CheckCrashers(root string) []error {
	var problems []error
	addf := func(f string, a ...any) { problems = append(problems, fmt.Errorf(f, a...)) }

	var found []crasher
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !inFuzzTree(rel) {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || !d.Type().IsRegular() {
			addf("%s: crasher is not a regular file", rel)
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			addf("%s: %v", rel, rerr)
			return nil
		}
		sum := sha256.Sum256(b)
		found = append(found, crasher{rel: rel, hash: hex.EncodeToString(sum[:])})
		return nil
	})
	if err != nil {
		addf("walk %s: %v", root, err)
	}
	if len(found) == 0 {
		return problems
	}

	m, merr := evalcorpus.Load(filepath.Join(root, "testdata", "manifest.json"))
	if merr != nil {
		addf("crashers exist but the shared corpus manifest cannot be read: %v", merr)
		return problems
	}
	promoted := map[string]bool{}
	for _, f := range m.Fixtures {
		promoted[f.SHA256] = true
	}
	sort.Slice(found, func(i, j int) bool { return found[i].rel < found[j].rel })
	for _, c := range found {
		if !promoted[c.hash] {
			addf("%s: crasher has no manifest entry (sha256 %s); promote it to a golden fixture before the fix lands", c.rel, c.hash)
		}
	}
	return problems
}

// inFuzzTree reports whether rel lies under a testdata/fuzz directory.
func inFuzzTree(rel string) bool {
	parts := strings.Split(rel, "/")
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] == "testdata" && parts[i+1] == "fuzz" {
			return true
		}
	}
	return false
}
