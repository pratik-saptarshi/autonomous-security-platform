package vendorpin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	// RegistryDir holds one manifest per vendored tree. The set of manifests
	// is the registry of pinned trees.
	RegistryDir    = ".github/vendor"
	manifestSuffix = ".sha256"
)

// treeComponentOK: components must not contain "__" or start or end with "_",
// which keeps the manifest-name encoding (tree path with "/" -> "__") unambiguous.
func treeComponentOK(c string) bool {
	return c != "" && !strings.Contains(c, "__") && !strings.HasPrefix(c, "_") && !strings.HasSuffix(c, "_")
}

// ManifestPathFor returns the conventional manifest path of a tree:
// ".github/vendor/<tree with / replaced by __>.sha256".
func ManifestPathFor(tree string) (string, error) {
	if !validPath(tree) {
		return "", fmt.Errorf("invalid tree path %q", tree)
	}
	parts := strings.Split(tree, "/")
	for _, c := range parts {
		if !treeComponentOK(c) {
			return "", fmt.Errorf("tree path %q: component %q must be non-empty, contain no \"__\" and not start or end with \"_\"", tree, c)
		}
	}
	return RegistryDir + "/" + strings.Join(parts, "__") + manifestSuffix, nil
}

// TreeForManifest is the inverse of ManifestPathFor for a manifest file name.
func TreeForManifest(name string) (string, error) {
	base, ok := strings.CutSuffix(name, manifestSuffix)
	if !ok || base == "" || strings.Contains(base, "/") {
		return "", fmt.Errorf("invalid manifest name %q", name)
	}
	tree := strings.Join(strings.Split(base, "__"), "/")
	if back, err := ManifestPathFor(tree); err != nil || back != RegistryDir+"/"+name {
		return "", fmt.Errorf("invalid manifest name %q", name)
	}
	return tree, nil
}

// registry lists the manifest file names under RegistryDir. Any problem, an
// empty registry included, is reported (fail closed).
func registry(root string) ([]string, []string) {
	fi, err := lstatChain(root, RegistryDir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, []string{RegistryDir + ": no manifests: directory does not exist"}
	case err != nil:
		return nil, []string{RegistryDir + ": " + err.Error()}
	case fi.Mode()&os.ModeSymlink != 0:
		return nil, []string{RegistryDir + ": is a symlink (symlink not allowed)"}
	case !fi.IsDir():
		return nil, []string{RegistryDir + ": not a directory"}
	}
	ents, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(RegistryDir)))
	if err != nil {
		return nil, []string{RegistryDir + ": " + err.Error()}
	}
	var names, fails []string
	for _, e := range ents {
		if _, err := TreeForManifest(e.Name()); err != nil || !e.Type().IsRegular() {
			fails = append(fails, fmt.Sprintf("%s/%s: unexpected entry (only regular <tree>.sha256 manifests belong here)", RegistryDir, e.Name()))
			continue
		}
		names = append(names, e.Name())
	}
	if len(names) == 0 && len(fails) == 0 {
		fails = append(fails, RegistryDir+": no manifests registered")
	}
	return names, fails
}

// exemptProvenance is the one PROVENANCE.md that may exist outside a
// registered tree: the deliberately broken eval fixture (eval/vendor/broken-pin).
// Exact path only; nothing beneath or beside it is exempt.
const exemptProvenance = "eval/vendor/broken-pin/tree/PROVENANCE.md"

// unregisteredProvenance walks root (without following symlinks, skipping only
// the top-level .git) and reports every entry named PROVENANCE.md (any case,
// any file type) that is neither inside a registered tree nor the exempt
// fixture. A walk error is itself a failure (fail closed).
func unregisteredProvenance(root string, registered []string) []string {
	var fails []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			fails = append(fails, fmt.Sprintf("%s: cannot scan for unregistered PROVENANCE.md: %v", p, err))
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			fails = append(fails, fmt.Sprintf("%s: cannot scan for unregistered PROVENANCE.md: %v", p, rerr))
			return nil
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() && rel == ".git" {
			return filepath.SkipDir
		}
		if !strings.EqualFold(d.Name(), provenanceName) || rel == exemptProvenance {
			return nil
		}
		for _, t := range registered {
			if strings.HasPrefix(rel, t+"/") {
				return nil
			}
		}
		fails = append(fails, fmt.Sprintf("%s: unregistered: %s outside any registered tree (no manifest in %s)", rel, provenanceName, RegistryDir))
		return nil
	})
	if err != nil {
		fails = append(fails, "scan for unregistered PROVENANCE.md: "+err.Error())
	}
	return fails
}

// VerifyAll verifies every tree registered under RegistryDir and fails any
// PROVENANCE.md that lives outside a registered tree.
func VerifyAll(root string) []string {
	if root == "" {
		return []string{"empty root (refusing to read it as the current directory)"}
	}
	names, fails := registry(root)
	var trees []string
	for _, n := range names {
		tree, _ := TreeForManifest(n)
		trees = append(trees, tree)
		fails = append(fails, Verify(root, tree, RegistryDir+"/"+n)...)
	}
	return append(fails, unregisteredProvenance(root, trees)...)
}

// ensureDir creates the directory rel below root, one component at a time,
// refusing symlinks and non-directories.
func ensureDir(root, rel string) error {
	cur := root
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		cur = filepath.Join(cur, p)
		fi, err := os.Lstat(cur)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if err := os.Mkdir(cur, 0o755); err != nil {
				return err
			}
		case err != nil:
			return err
		case fi.Mode()&os.ModeSymlink != 0:
			return fmt.Errorf("%s: path component is a symlink", strings.Join(parts[:i+1], "/"))
		case !fi.IsDir():
			return fmt.Errorf("%s: path component is not a directory", strings.Join(parts[:i+1], "/"))
		}
	}
	return nil
}

// WriteManifest writes data to manifest (root-relative) atomically. It refuses
// a symlink or non-regular file at the target and symlinks in any parent. It
// is the only writer in this package apart from WriteFreshness and is invoked
// only by the deliberate `generate` command.
func WriteManifest(root, manifest string, data []byte) error {
	if !validPath(manifest) {
		return fmt.Errorf("invalid manifest path %q", manifest)
	}
	dir := path0(manifest)
	if dir != "" {
		if err := ensureDir(root, dir); err != nil {
			return err
		}
	}
	if fi, err := os.Lstat(filepath.Join(root, filepath.FromSlash(manifest))); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s: symlink not allowed at the manifest path", manifest)
		}
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("%s: not a regular file", manifest)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	target := filepath.Join(root, filepath.FromSlash(manifest))
	tmp, err := os.CreateTemp(filepath.Dir(target), ".vendorpin-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

func path0(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[:i]
	}
	return ""
}

type freshTree struct {
	Tree      string `json:"tree"`
	Pinned    string `json:"pinned"`
	Integrity string `json:"integrity"`
}

type freshRecord struct {
	SchemaVersion   int         `json:"schema_version"`
	Lane            string      `json:"lane"`
	Mode            string      `json:"mode"`
	At              string      `json:"at"`
	UpstreamChecked bool        `json:"upstream_checked"`
	AutoUpdate      bool        `json:"auto_update"`
	Trees           []freshTree `json:"trees"`
}

// runRecord re-verifies every registered tree and builds one record-only run
// record. "at" is supplied by the caller (never the wall clock), RFC 3339.
func runRecord(root, at string) (freshRecord, error) {
	if root == "" {
		return freshRecord{}, errors.New("empty root (refusing to read it as the current directory)")
	}
	if _, err := time.Parse(time.RFC3339, at); err != nil {
		return freshRecord{}, fmt.Errorf("-at must be an RFC 3339 timestamp: %v", err)
	}
	names, fails := registry(root)
	if len(fails) > 0 {
		return freshRecord{}, fmt.Errorf("registry problem: %s", strings.Join(fails, "; "))
	}
	rec := freshRecord{SchemaVersion: 1, Lane: "vendor-freshness", Mode: "record-only", At: at}
	sort.Strings(names)
	for _, n := range names {
		tree, _ := TreeForManifest(n)
		f := Verify(root, tree, RegistryDir+"/"+n)
		t := freshTree{Tree: tree, Integrity: "ok"}
		if len(f) > 0 {
			t.Integrity = "fail"
		}
		if b, err := readRegular(root, tree+"/"+provenanceName, MaxProvenanceBytes); err == nil {
			t.Pinned = pinnedOf(b)
		}
		rec.Trees = append(rec.Trees, t)
	}
	return rec, nil
}

// WriteFreshness is the R0 freshness-lane stub (SUB-0007.3). It re-verifies
// every registered tree and writes one JSON run record to out, which must be
// inside root and must not exist. It contacts no network, compares nothing
// with upstream and updates nothing; "at" is supplied by the caller (never the
// wall clock) as an RFC 3339 timestamp.
func WriteFreshness(root, at, out string) error {
	rec, err := runRecord(root, at)
	if err != nil {
		return err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	absOut, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absRoot, absOut)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return errors.New("output path must be inside -root")
	}
	rel = filepath.ToSlash(rel)
	if !validPath(rel) {
		return fmt.Errorf("invalid output path %q", rel)
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if d := path0(rel); d != "" {
		if err := ensureDir(root, d); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(filepath.Join(root, filepath.FromSlash(rel)), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// RegisterFile is the cron register: an append-only JSONL log of freshness-lane
// run records, one compact record per line. Nothing is scheduled in R0; a run
// appends a line and updates nothing.
const RegisterFile = "docs/deps/cron-register.jsonl"

// AppendRegister is the register sink of the R0 freshness-lane stub
// (SUB-0007.3). It re-verifies every registered tree exactly like
// WriteFreshness and appends the resulting record as one JSON line to register,
// which must be inside root. The register is created when absent and only ever
// appended to: existing lines are never rewritten, and a register whose last
// line is incomplete (no trailing newline) is refused rather than repaired. It
// contacts no network and updates no tree.
func AppendRegister(root, at, register string) error {
	rec, err := runRecord(root, at)
	if err != nil {
		return err
	}
	line, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	line = append(line, '\n')

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	absReg, err := filepath.Abs(register)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absRoot, absReg)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return errors.New("register path must be inside -root")
	}
	rel = filepath.ToSlash(rel)
	if !validPath(rel) {
		return fmt.Errorf("invalid register path %q", rel)
	}
	fi, err := lstatChain(root, rel)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if d := path0(rel); d != "" {
			if err := ensureDir(root, d); err != nil {
				return err
			}
		}
	case err != nil:
		return err
	case fi.Mode()&os.ModeSymlink != 0:
		return errors.New("register: symlink not allowed")
	case !fi.Mode().IsRegular():
		return errors.New("register: not a regular file")
	}
	// One descriptor for both the check and the append: the last-byte check
	// and the write must apply to the same file, or a register rotated in
	// between is written without ever being validated.
	f, err := openRegister(filepath.Join(root, filepath.FromSlash(rel)), os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	if err := appendChecked(f, line); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// openRegister is a seam so a test can simulate a register replaced between
// the path check and the open (the same pattern as goldentest's renameFile).
var openRegister = func(name string, flag int, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(name, flag, perm)
}

// appendChecked validates and appends through one already-open descriptor: a
// regular file, and an existing last line that ends with a newline.
func appendChecked(f *os.File, line []byte) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return errors.New("register: not a regular file")
	}
	if fi.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, fi.Size()-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			return errors.New("register: last line is incomplete (no trailing newline); refusing to append")
		}
	}
	_, err = f.Write(line)
	return err
}
