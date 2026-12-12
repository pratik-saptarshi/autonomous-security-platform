// Package vendorpin is the vendor-pinning apparatus (TASK-0007, CAP-0 /
// FEAT-0.3 / FN-0.3.2).
//
// A vendored tree is pinned by (a) a PROVENANCE.md inside it (upstream, pinned
// commit/version, license, exclusions) and (b) one sha256 manifest outside it.
// Verify is read-only and fails closed: any difference between the tree on disk
// and its manifest (edited, added, removed or renamed file, empty directory,
// symlink, non-regular file, symlink in any path component) is a failure. A
// tree changes only by wholesale re-vendoring followed by a deliberate,
// reviewed `generate`, which never runs from CI.
//
// Hashing gives identity, not authenticity (P3): a manifest detects drift from
// what was reviewed; it is not a signature and does not authenticate upstream.
//
// The repository root passed to every function is trusted and is not itself
// required to be free of symlinks; every component below it is checked with
// Lstat. The check does not defend against a concurrent writer racing the
// verifier (CI checkouts are single-writer).
package vendorpin

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// MaxManifestBytes caps a manifest file.
	MaxManifestBytes = 1 << 20
	// MaxProvenanceBytes caps PROVENANCE.md.
	MaxProvenanceBytes = 64 << 10
	maxTreeEntries     = 100000
	provenanceName     = "PROVENANCE.md"
)

// provenanceFields are the four required fields (the task card's list).
var provenanceFields = []string{"Upstream", "Pinned", "License", "Exclusions"}

// Entry is one manifest line.
type Entry struct{ Sum, Path string }

// validPath reports whether p is a clean, relative, slash-separated path with
// no control characters, backslashes or edge spaces, and valid UTF-8.
func validPath(p string) bool {
	if p == "" || !utf8.ValidString(p) || strings.ContainsRune(p, '\\') || path.IsAbs(p) ||
		path.Clean(p) != p || p == "." || p == ".." || strings.HasPrefix(p, "../") ||
		p != strings.TrimSpace(p) {
		return false
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f || r == utf8.RuneError {
			return false
		}
	}
	return true
}

func validName(n string) bool { return validPath(n) && !strings.Contains(n, "/") }

func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < 64; i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// ParseManifest strictly parses a sha256sum-format manifest: "<64 lowercase
// hex>  <path>\n" lines, paths valid and strictly ascending (so duplicates are
// impossible), final newline required, no blank lines, no CR, size-capped.
func ParseManifest(data []byte) ([]Entry, error) {
	if len(data) > MaxManifestBytes {
		return nil, fmt.Errorf("manifest too large (%d bytes, max %d)", len(data), MaxManifestBytes)
	}
	if len(data) == 0 {
		return nil, errors.New("manifest is empty")
	}
	if !utf8.Valid(data) {
		return nil, errors.New("manifest is not valid UTF-8")
	}
	if bytes.IndexByte(data, '\r') >= 0 {
		return nil, errors.New("malformed manifest: carriage return")
	}
	if data[len(data)-1] != '\n' {
		return nil, errors.New("manifest lacks a final newline")
	}
	lines := strings.Split(string(data[:len(data)-1]), "\n")
	out := make([]Entry, 0, len(lines))
	for i, ln := range lines {
		n := i + 1
		if ln == "" {
			return nil, fmt.Errorf("line %d: blank line", n)
		}
		if len(ln) < 67 || !isHex64(ln[:64]) || ln[64:66] != "  " {
			return nil, fmt.Errorf("line %d: malformed (want <64 lowercase hex>, two spaces, path)", n)
		}
		p := ln[66:]
		if !validPath(p) {
			return nil, fmt.Errorf("line %d: invalid path %q", n, p)
		}
		if len(out) > 0 {
			switch prev := out[len(out)-1].Path; {
			case p == prev:
				return nil, fmt.Errorf("line %d: duplicate path %q", n, p)
			case p < prev:
				return nil, fmt.Errorf("line %d: paths are not sorted ascending (%q after %q)", n, p, prev)
			}
		}
		out = append(out, Entry{Sum: ln[:64], Path: p})
	}
	return out, nil
}

func formatManifest(sums map[string]string) []byte {
	paths := make([]string, 0, len(sums))
	for p := range sums {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var b bytes.Buffer
	for _, p := range paths {
		b.WriteString(sums[p] + "  " + p + "\n")
	}
	return b.Bytes()
}

func parseFields(data []byte) (map[string]string, []string) {
	vals := map[string]string{}
	var dups []string
	for _, ln := range strings.Split(string(data), "\n") {
		for _, k := range provenanceFields {
			if strings.HasPrefix(ln, k+":") {
				if _, seen := vals[k]; seen {
					dups = append(dups, k)
				}
				vals[k] = strings.TrimSpace(ln[len(k)+1:])
			}
		}
	}
	return vals, dups
}

// CheckProvenance enforces the four required fields as "Key: value" lines at
// the start of a line: each present exactly once, non-empty, not an unfilled
// <placeholder>. It does not interpret the values.
func CheckProvenance(data []byte) error {
	if len(data) > MaxProvenanceBytes {
		return fmt.Errorf("%s too large (%d bytes, max %d)", provenanceName, len(data), MaxProvenanceBytes)
	}
	if !utf8.Valid(data) {
		return fmt.Errorf("%s is not valid UTF-8", provenanceName)
	}
	for _, b := range data {
		if (b < 0x20 && b != '\n' && b != '\t') || b == 0x7f {
			return fmt.Errorf("%s contains a control character", provenanceName)
		}
	}
	vals, dups := parseFields(data)
	var problems []string
	for _, k := range dups {
		problems = append(problems, "duplicate field "+k)
	}
	for _, k := range provenanceFields {
		v, ok := vals[k]
		switch {
		case !ok:
			problems = append(problems, "missing field "+k)
		case v == "":
			problems = append(problems, "field "+k+" is empty")
		case strings.HasPrefix(v, "<") && strings.HasSuffix(v, ">"):
			problems = append(problems, "field "+k+" is an unfilled template placeholder")
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// pinnedOf returns the Pinned value of a PROVENANCE.md, or "".
func pinnedOf(data []byte) string {
	vals, _ := parseFields(data)
	return vals["Pinned"]
}

// lstatChain Lstats rel (already validated) below root one component at a
// time. A symlink or non-directory in a parent position is an error; the final
// component is returned for the caller to judge. A missing component returns
// an error wrapping fs.ErrNotExist.
func lstatChain(root, rel string) (fs.FileInfo, error) {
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
		pre := strings.Join(parts[:i+1], "/")
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%s: path component is a symlink", pre)
		}
		if !fi.IsDir() {
			return nil, fmt.Errorf("%s: path component is not a directory", pre)
		}
	}
	return fi, nil
}

// readRegular reads rel below root, which must be a regular file (never a
// symlink, no symlinked parent), at most max bytes.
func readRegular(root, rel string, max int) ([]byte, error) {
	fi, err := lstatChain(root, rel)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("symlink not allowed")
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	if fi.Size() > int64(max) {
		return nil, fmt.Errorf("too large (%d bytes, max %d)", fi.Size(), max)
	}
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !os.SameFile(fi, st) {
		return nil, errors.New("file changed while being read")
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(max)+1))
	if err != nil {
		return nil, err
	}
	if len(b) > max {
		return nil, fmt.Errorf("too large (more than %d bytes)", max)
	}
	return b, nil
}

type scan struct {
	sums  map[string]string // regular files only
	bad   map[string]bool   // paths already reported
	fails []string
	prov  []byte
	n     int
	dead  bool // tree path unusable: nothing was walked
}

func (s *scan) fail(rel, f string, a ...any) {
	s.bad[rel] = true
	s.fails = append(s.fails, rel+": "+fmt.Sprintf(f, a...))
}

func (s *scan) die(msg string) {
	s.dead = true
	s.fails = append(s.fails, msg)
}

func (s *scan) walk(root, rel string) {
	ents, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		s.fail(rel, "cannot read directory: %v", err)
		return
	}
	if len(ents) == 0 {
		s.fail(rel, "empty directory")
		return
	}
	for _, e := range ents {
		if s.n++; s.n > maxTreeEntries {
			if s.n == maxTreeEntries+1 {
				s.fail(rel, "tree has more than %d entries", maxTreeEntries)
			}
			return
		}
		name := e.Name()
		erel := rel + "/" + name
		if rel == "" {
			erel = name
		}
		switch {
		case !validName(name):
			s.fail(erel, "unrepresentable path (non-UTF-8, control character, backslash or edge space)")
		case e.Type()&fs.ModeSymlink != 0:
			s.fail(erel, "symlink not allowed")
		case e.IsDir():
			s.walk(root, erel)
		case e.Type().IsRegular():
			s.hash(root, erel, e)
		default:
			s.fail(erel, "not a regular file (%s)", e.Type())
		}
	}
}

func (s *scan) hash(root, rel string, e fs.DirEntry) {
	li, err := e.Info()
	if err != nil {
		s.fail(rel, "cannot stat: %v", err)
		return
	}
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		s.fail(rel, "cannot open: %v", err)
		return
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() || !os.SameFile(li, st) {
		s.fail(rel, "changed during verification or not a regular file")
		return
	}
	h := sha256.New()
	var r io.Reader = f
	var keep *bytes.Buffer
	if rel == provenanceName {
		keep = &bytes.Buffer{}
		r = io.TeeReader(io.LimitReader(f, MaxProvenanceBytes+1), keep)
	}
	if _, err := io.Copy(h, r); err != nil {
		s.fail(rel, "cannot read: %v", err)
		return
	}
	s.sums[rel] = hex.EncodeToString(h.Sum(nil))
	if keep != nil {
		s.prov = keep.Bytes()
	}
}

// scanTree validates the tree path and walks it, returning what was found and
// every problem encountered (without comparing to a manifest).
func scanTree(root, tree string) *scan {
	s := &scan{sums: map[string]string{}, bad: map[string]bool{}}
	if !validPath(tree) {
		s.die(fmt.Sprintf("invalid tree path %q", tree))
		return s
	}
	fi, err := lstatChain(root, tree)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		s.die("tree does not exist")
		return s
	case err != nil:
		s.die(err.Error())
		return s
	case fi.Mode()&os.ModeSymlink != 0:
		s.die("tree root is a symlink (symlink not allowed)")
		return s
	case !fi.IsDir():
		s.die("tree is not a directory")
		return s
	}
	s.walk(filepath.Join(root, filepath.FromSlash(tree)), "")
	s.checkProvenance()
	return s
}

func (s *scan) checkProvenance() {
	if _, ok := s.sums[provenanceName]; !ok {
		if !s.bad[provenanceName] {
			s.fail(provenanceName, "missing: required file absent from the tree")
		}
		return
	}
	if err := CheckProvenance(s.prov); err != nil {
		s.fails = append(s.fails, provenanceName+": "+err.Error()) // not marked bad: the hash comparison still runs
	}
}

func (s *scan) underBad(rel string) bool {
	for p := rel; p != "." && p != ""; p = path.Dir(p) {
		if s.bad[p] {
			return true
		}
	}
	return false
}

func loadManifest(root, manifest string) ([]Entry, error) {
	b, err := readRegular(root, manifest, MaxManifestBytes)
	if err != nil {
		return nil, err
	}
	return ParseManifest(b)
}

// Verify checks tree (root-relative, slash-separated) against manifest
// (root-relative, outside the tree). It never writes. An empty result means the
// tree is byte-for-byte what the manifest pins.
func Verify(root, tree, manifest string) []string {
	if root == "" {
		return []string{"empty root (refusing to read it as the current directory)"}
	}
	if !validPath(tree) {
		return []string{fmt.Sprintf("%q: invalid tree path", tree)}
	}
	if !validPath(manifest) {
		return []string{fmt.Sprintf("%q: invalid manifest path", manifest)}
	}
	if manifest == tree || strings.HasPrefix(manifest, tree+"/") {
		return []string{manifest + ": manifest is inside the tree it pins"}
	}
	entries, err := loadManifest(root, manifest)
	if err != nil {
		return []string{fmt.Sprintf("%s: cannot read manifest: %v", manifest, err)}
	}
	s := scanTree(root, tree)
	var out []string
	for _, f := range s.fails {
		out = append(out, tree+": "+f)
	}
	if s.dead {
		return out
	}
	want := map[string]string{}
	for _, e := range entries {
		want[e.Path] = e.Sum
	}
	var paths []string
	for p := range s.sums {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if s.bad[p] {
			continue
		}
		sum, ok := want[p]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("%s: %s: added: not in manifest", tree, p))
		case sum != s.sums[p]:
			out = append(out, fmt.Sprintf("%s: %s: content mismatch (sha256 differs from manifest)", tree, p))
		}
	}
	for _, e := range entries {
		if _, ok := s.sums[e.Path]; !ok && !s.underBad(e.Path) {
			out = append(out, fmt.Sprintf("%s: %s: missing: in manifest but absent from tree", tree, e.Path))
		}
	}
	return out
}

// Generate returns the manifest bytes for tree. It refuses a tree that would
// fail the structural checks (symlinks, non-regular files, empty directories,
// bad PROVENANCE.md). Writing the result is the caller's deliberate act.
func Generate(root, tree string) ([]byte, error) {
	if root == "" {
		return nil, errors.New("empty root (refusing to read it as the current directory)")
	}
	s := scanTree(root, tree)
	if len(s.fails) > 0 {
		return nil, fmt.Errorf("tree %s cannot be pinned: %s", tree, strings.Join(s.fails, "; "))
	}
	return formatManifest(s.sums), nil
}
