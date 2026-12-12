// Package evalcorpus defines the fixture-corpus manifest (schema v1) and the
// integrity check that keeps testdata/ and its manifest in agreement.
// Stdlib only. The schema is documented in testdata/README.md.
package evalcorpus

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	// ManifestFile is the manifest's name inside the corpus root.
	ManifestFile = "manifest.json"
	// SchemaVersion is the only manifest schema version this package accepts.
	SchemaVersion = 1
	// NormalizedDir holds pinned normalized outputs for accept fixtures.
	NormalizedDir = "normalized"
	// MaxManifestBytes caps Parse input.
	MaxManifestBytes = 1 << 20

	OutcomeAccept = "accept"
	OutcomeReject = "reject"
)

// Formats are the per-format corpus directories (and valid Entry.Format values).
var Formats = []string{"sarif", "cyclonedx", "vex", "in-toto", "snapshots", "policies", "receipts"}

var sha256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Manifest is the corpus manifest.
type Manifest struct {
	SchemaVersion int        `json:"schema_version"`
	ExcludedDirs  []Excluded `json:"excluded_dirs,omitempty"`
	Fixtures      []Entry    `json:"fixtures"`
}

// Excluded names a top-level testdata dir that is deliberately not corpus.
type Excluded struct {
	Dir    string `json:"dir"`
	Reason string `json:"reason"`
}

// Entry describes one fixture file.
type Entry struct {
	ID         string   `json:"id"`
	Format     string   `json:"format"`
	Path       string   `json:"path"` // slash-separated, relative to the corpus root
	SHA256     string   `json:"sha256"`
	Expected   Expected `json:"expected"`
	Provenance string   `json:"provenance"`
}

// Expected pins the expected outcome. Normalized/NormalizedSHA256 are required
// for accept and forbidden for reject.
type Expected struct {
	Outcome          string `json:"outcome"`
	Normalized       string `json:"normalized,omitempty"`
	NormalizedSHA256 string `json:"normalized_sha256,omitempty"`
}

// Load reads and validates the manifest at path.
func Load(p string) (*Manifest, error) {
	info, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("manifest: %s is not a regular file", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Parse strictly decodes and validates a manifest document.
func Parse(data []byte) (*Manifest, error) {
	if len(data) > MaxManifestBytes {
		return nil, fmt.Errorf("manifest: too large (%d bytes, max %d)", len(data), MaxManifestBytes)
	}
	if err := rejectDuplicateKeys(data); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("manifest: trailing data after JSON document")
	}
	if err := m.validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

func validRel(p, dir string) bool {
	return p != "" && !strings.Contains(p, `\`) && path.Clean(p) == p && !path.IsAbs(p) &&
		!strings.HasPrefix(p, "../") && strings.HasPrefix(p, dir+"/") && len(p) > len(dir)+1
}

func (m *Manifest) validate() error {
	if m.SchemaVersion != SchemaVersion {
		return fmt.Errorf("manifest: unsupported schema_version %d (want %d)", m.SchemaVersion, SchemaVersion)
	}
	ids, paths := map[string]bool{}, map[string]bool{}
	for _, x := range m.ExcludedDirs {
		if x.Dir == "" || strings.ContainsAny(x.Dir, `/\`) || x.Dir == "." || x.Dir == ".." || x.Reason == "" {
			return fmt.Errorf("manifest: invalid excluded_dirs entry %+v", x)
		}
		for _, reserved := range append([]string{NormalizedDir, ManifestFile, "README.md"}, Formats...) {
			if strings.EqualFold(x.Dir, reserved) {
				return fmt.Errorf("manifest: excluded_dirs may not name corpus path %q (would disable its integrity check)", x.Dir)
			}
		}
	}
	for _, e := range m.Fixtures {
		if e.ID == "" {
			return errors.New("manifest: fixture with empty id")
		}
		if ids[strings.ToLower(e.ID)] {
			return fmt.Errorf("manifest: duplicate fixture id %q", e.ID)
		}
		if strings.TrimSpace(e.ID) != e.ID {
			return fmt.Errorf("manifest: fixture id %q has leading/trailing whitespace", e.ID)
		}
		if ids[strings.ToLower(e.ID)] {
			return fmt.Errorf("manifest: duplicate fixture id %q (case-insensitive)", e.ID)
		}
		ids[strings.ToLower(e.ID)] = true
		if !contains(Formats, e.Format) {
			return fmt.Errorf("manifest: fixture %q has unknown format %q", e.ID, e.Format)
		}
		if !validRel(e.Path, e.Format) {
			return fmt.Errorf("manifest: fixture %q has invalid path %q (must be clean, relative, under %q/)", e.ID, e.Path, e.Format)
		}
		if paths[strings.ToLower(e.Path)] {
			return fmt.Errorf("manifest: duplicate path %q", e.Path)
		}
		paths[strings.ToLower(e.Path)] = true
		if !sha256Re.MatchString(e.SHA256) {
			return fmt.Errorf("manifest: fixture %q has invalid sha256", e.ID)
		}
		if strings.TrimSpace(e.Provenance) == "" {
			return fmt.Errorf("manifest: fixture %q has empty provenance", e.ID)
		}
		switch e.Expected.Outcome {
		case OutcomeAccept:
			if !validRel(e.Expected.Normalized, NormalizedDir) || !sha256Re.MatchString(e.Expected.NormalizedSHA256) {
				return fmt.Errorf("manifest: accept fixture %q needs a pinned normalized path under %q/ and a valid normalized_sha256", e.ID, NormalizedDir)
			}
			if paths[strings.ToLower(e.Expected.Normalized)] {
				return fmt.Errorf("manifest: duplicate path %q", e.Expected.Normalized)
			}
			paths[strings.ToLower(e.Expected.Normalized)] = true
		case OutcomeReject:
			if e.Expected.Normalized != "" || e.Expected.NormalizedSHA256 != "" {
				return fmt.Errorf("manifest: reject fixture %q must not pin normalized output", e.ID)
			}
		default:
			return fmt.Errorf("manifest: fixture %q has invalid outcome %q", e.ID, e.Expected.Outcome)
		}
	}
	return nil
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func hashFile(p string) (string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// Check verifies the corpus rooted at root against m and returns every
// problem found (empty means consistent). Fails closed: unknown directories,
// unlisted files, non-regular files, missing files and hash mismatches are all
// problems.
func Check(root string, m *Manifest) []error {
	var problems []error
	addf := func(f string, a ...any) { problems = append(problems, fmt.Errorf(f, a...)) }

	known := map[string]string{} // slash path -> expected sha256
	for _, e := range m.Fixtures {
		known[e.Path] = e.SHA256
		if e.Expected.Normalized != "" {
			known[e.Expected.Normalized] = e.Expected.NormalizedSHA256
		}
	}
	allowedDirs := append([]string{NormalizedDir}, Formats...)
	for _, x := range m.ExcludedDirs {
		allowedDirs = append(allowedDirs, x.Dir)
	}
	excluded := map[string]bool{}
	for _, x := range m.ExcludedDirs {
		excluded[x.Dir] = true
	}

	seen := map[string]bool{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		top := strings.SplitN(rel, "/", 2)[0]
		if d.IsDir() {
			if !strings.Contains(rel, "/") && !contains(allowedDirs, top) {
				addf("%s: unknown directory (not a format dir, %q or a listed excluded dir)", rel, NormalizedDir)
				return fs.SkipDir
			}
			if excluded[top] {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.Contains(rel, "/") { // top-level file
			if rel != ManifestFile && rel != "README.md" {
				addf("%s: unexpected top-level file", rel)
			}
			return nil
		}
		if !d.Type().IsRegular() {
			addf("%s: not a regular file", rel)
			return nil
		}
		want, ok := known[rel]
		if !ok {
			addf("%s: fixture on disk has no manifest entry", rel)
			return nil
		}
		seen[rel] = true
		got, herr := hashFile(p)
		if herr != nil {
			addf("%s: %v", rel, herr)
		} else if got != want {
			addf("%s: sha256 mismatch (manifest %s, disk %s)", rel, want, got)
		}
		return nil
	})
	if err != nil {
		addf("walk %s: %v", root, err)
	}

	var missing []string
	for p := range known {
		if !seen[p] {
			missing = append(missing, p)
		}
	}
	sort.Strings(missing)
	for _, p := range missing {
		// A listed path must have been validated as a regular file (seen).
		// A present symlink or other non-regular file was already reported
		// as such by the walk above; a directory is skipped by the walk, so
		// report it here rather than letting it pass as "present".
		fi, serr := os.Lstat(filepath.Join(root, filepath.FromSlash(p)))
		switch {
		case serr != nil:
			addf("%s: manifest entry file missing on disk", p)
		case fi.IsDir():
			addf("%s: not a regular file (a directory occupies a manifest-listed path)", p)
		}
	}
	return problems
}

// rejectDuplicateKeys fails if any JSON object in data repeats a key
// (encoding/json would silently keep the last one).
func rejectDuplicateKeys(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	var walk func() error
	walk = func() error {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		d, ok := tok.(json.Delim)
		if !ok {
			return nil
		}
		switch d {
		case '{':
			keys := map[string]bool{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return err
				}
				k, _ := kt.(string)
				if keys[k] {
					return fmt.Errorf("duplicate JSON key %q", k)
				}
				keys[k] = true
				if err := walk(); err != nil {
					return err
				}
			}
		case '[':
			for dec.More() {
				if err := walk(); err != nil {
					return err
				}
			}
		}
		_, err = dec.Token() // closing delimiter
		return err
	}
	// Malformed JSON is reported by the strict decode that follows.
	if err := walk(); err != nil && strings.Contains(err.Error(), "duplicate JSON key") {
		return err
	}
	return nil
}
