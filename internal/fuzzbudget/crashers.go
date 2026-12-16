package fuzzbudget

// Crasher-promotion check (SUB-0005.3).
//
// A fuzz-found crasher is written by Go under a package's
// testdata/fuzz/<FuzzName>/<hash>. The shared corpus integrity check walks only
// the repository-level testdata/ root, so it never sees those package-level
// trees. This check closes that gap: every crasher file must be promoted to a
// golden fixture first, recorded by a shared corpus manifest entry whose
// sha256 is the crasher's hash AND whose fixture path exists on disk with that
// digest. A declared digest alone is not promotion.
//
// It also refuses uninspectable corpus paths: a symlinked root or a symlinked
// testdata/fuzz path is reported, never silently skipped by WalkDir. File
// hashes are streamed; a whole crasher is never read into memory.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/evalcorpus"
)

const (
	// MaxRetainedCrashers bounds how many failure inputs are kept for promotion.
	MaxRetainedCrashers = 16
	// MaxRetainedCrasherBytes bounds one retained crasher.
	MaxRetainedCrasherBytes = 1 << 20
)

// crasher is one file found under a package-level testdata/fuzz tree.
type crasher struct {
	rel  string
	hash string
	size int64
}

// hashRegularFile streams the sha256 of one regular file below root, refusing
// a symlink or non-regular file on the path. It never reads the whole file into
// memory.
func hashRegularFile(root, rel string) (hash string, size int64, err error) {
	fi, err := lstatUnder(root, rel)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", 0, fmt.Errorf("%s: is missing on disk", rel)
		}
		return "", 0, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return "", 0, fmt.Errorf("%s: is a symlink", rel)
	}
	if !fi.Mode().IsRegular() {
		return "", 0, fmt.Errorf("%s: is not a regular file", rel)
	}
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// scanCrashers collects every file under a testdata/fuzz tree below root,
// streaming each hash, and reports uninspectable relevant paths.
func scanCrashers(root string) ([]crasher, []error) {
	var problems []error
	addf := func(f string, a ...any) { problems = append(problems, fmt.Errorf(f, a...)) }

	fi, err := os.Lstat(root)
	switch {
	case err != nil:
		return nil, []error{fmt.Errorf("%s: %v", root, err)}
	case fi.Mode()&os.ModeSymlink != 0:
		return nil, []error{fmt.Errorf("%s: repository root is a symlink; refuse uninspectable traversal", root)}
	case !fi.IsDir():
		return nil, []error{fmt.Errorf("%s: repository root is not a directory", root)}
	}

	var found []crasher
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() && d.Name() == ".git" {
			return fs.SkipDir
		}
		if d.Type()&fs.ModeSymlink != 0 {
			// WalkDir does not descend into symlinks, so a symlinked corpus
			// path would otherwise look clean.
			if d.Name() == "testdata" || d.Name() == "fuzz" || inFuzzTree(rel) {
				addf("%s: symlink in a fuzz-corpus path; refuse uninspectable traversal", rel)
			}
			return nil
		}
		if d.IsDir() || !inFuzzTree(rel) {
			return nil
		}
		if !d.Type().IsRegular() {
			addf("%s: crasher is not a regular file", rel)
			return nil
		}
		hash, size, herr := hashRegularFile(root, rel)
		if herr != nil {
			addf("%s", herr)
			return nil
		}
		found = append(found, crasher{rel: rel, hash: hash, size: size})
		return nil
	})
	if err != nil {
		addf("walk %s: %v", root, err)
	}
	sort.Slice(found, func(i, j int) bool { return found[i].rel < found[j].rel })
	return found, problems
}

// CheckCrashers verifies that every fuzz crasher under root is promoted: its
// digest has a shared corpus manifest entry whose fixture bytes exist and match.
func CheckCrashers(root string) []error {
	found, problems := scanCrashers(root)
	if len(found) == 0 {
		return problems
	}
	m, err := evalcorpus.Load(filepath.Join(root, "testdata", "manifest.json"))
	if err != nil {
		return append(problems, fmt.Errorf("crashers exist but the shared corpus manifest cannot be read: %v", err))
	}
	byHash := map[string][]evalcorpus.Entry{}
	for _, f := range m.Fixtures {
		byHash[f.SHA256] = append(byHash[f.SHA256], f)
	}
	for _, c := range found {
		entries := byHash[c.hash]
		if len(entries) == 0 {
			problems = append(problems, fmt.Errorf("%s: crasher has no manifest entry (sha256 %s); promote it to a golden fixture before the fix lands", c.rel, c.hash))
			continue
		}
		verified := 0
		for _, e := range entries {
			fixture := "testdata/" + e.Path
			got, size, herr := hashRegularFile(root, fixture)
			switch {
			case herr != nil:
				problems = append(problems, fmt.Errorf("%s: promoted fixture %s for crasher %s: %v", e.ID, fixture, c.rel, herr))
			case got != e.SHA256:
				problems = append(problems, fmt.Errorf("%s: promoted fixture %s sha256 mismatch (manifest %s, disk %s, %d bytes)", e.ID, fixture, e.SHA256, got, size))
			default:
				verified++
			}
		}
		if verified == 0 {
			problems = append(problems, fmt.Errorf("%s: crasher sha256 %s has manifest entries but none verifies", c.rel, c.hash))
		}
	}
	return problems
}

// RetainCrashers copies up to maxFiles crashers (each at most maxBytes) from
// srcRoot into dstDir, named <FuzzName>-<sha256> so a rerun is idempotent. It is
// the defined retention path for a genuine campaign failure: the eval runs in a
// disposable clone, and this keeps the reproducers without touching the
// invoking worktree.
func RetainCrashers(srcRoot, dstDir string, maxFiles int, maxBytes int64) ([]string, []error) {
	if maxFiles <= 0 || maxBytes <= 0 {
		return nil, []error{fmt.Errorf("retention bounds must be positive (files %d, bytes %d)", maxFiles, maxBytes)}
	}
	found, problems := scanCrashers(srcRoot)
	if len(found) == 0 {
		return nil, problems
	}
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return nil, append(problems, err)
	}
	var retained []string
	for i, c := range found {
		if i >= maxFiles {
			problems = append(problems, fmt.Errorf("retention bound reached: %d of %d crashers not retained; rerun the campaign to reproduce", len(found)-maxFiles, len(found)))
			break
		}
		if c.size > maxBytes {
			problems = append(problems, fmt.Errorf("%s: crasher is %d bytes, over the %d-byte retention bound", c.rel, c.size, maxBytes))
			continue
		}
		dst := filepath.Join(dstDir, filepath.Base(filepath.Dir(c.rel))+"-"+c.hash)
		if err := copyRegular(filepath.Join(srcRoot, filepath.FromSlash(c.rel)), dst, maxBytes); err != nil {
			if errors.Is(err, os.ErrExist) {
				retained = append(retained, dst)
				continue
			}
			problems = append(problems, fmt.Errorf("%s: %v", c.rel, err))
			continue
		}
		retained = append(retained, dst)
	}
	return retained, problems
}

// copyRegular copies src to a new dst (O_EXCL) with a hard byte bound.
func copyRegular(src, dst string, maxBytes int64) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(in, maxBytes+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxBytes {
		err = fmt.Errorf("crasher grew past the %d-byte retention bound while copying", maxBytes)
	}
	if err != nil {
		os.Remove(dst)
	}
	return err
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
