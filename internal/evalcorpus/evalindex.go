package evalcorpus

// Eval registry (TASK-0008, CAP-0 / FEAT-0.3 / FN-0.3.3).
//
// eval/index.json is the single machine-readable list of every eval named in
// the execution plan: task id, eval path, runner, what it asserts, release and
// status. It makes eval-first mechanical: an eval exists in the index as
// 'planned' before its task starts.
//
// Status promotion rule (SUB-0008.3, review-enforced): an entry moves
// planned -> implemented -> passing (or planned -> passing) only in the PR
// whose task implements that eval, and that PR's diff must touch both the
// eval's files and eval/index.json. Demotion is never a promotion; a status
// that must go backwards is a reviewed correction, not a transition. CanPromote
// encodes the allowed direction only; the same-PR condition is a review check.
//
// CheckIndex enforces, fail closed:
//   - every 'implemented' or 'passing' entry lists files, and each is a regular
//     file on disk (a removed fixture file fails the check);
//   - every eval directory eval/<area>/<name> has an index entry, and nothing
//     else sits under eval/ except eval/index.json;
//   - every corpus manifest fixture id (testdata/manifest.json) is referenced
//     by at least one entry's 'fixtures', and every reference resolves.

import (
	"bytes"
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
	"unicode/utf8"
)

const (
	// IndexFile is the index's repository-relative path.
	IndexFile = "eval/index.json"
	// IndexSchemaVersion is the only index schema version accepted.
	IndexSchemaVersion = 1
	// MaxIndexBytes caps ParseIndex input.
	MaxIndexBytes = 1 << 20
)

// Status is an eval's lifecycle state.
type Status string

const (
	StatusPlanned     Status = "planned"
	StatusImplemented Status = "implemented"
	StatusPassing     Status = "passing"
)

var statusRank = map[Status]int{StatusPlanned: 0, StatusImplemented: 1, StatusPassing: 2}

// CanPromote reports whether from -> to is a forward (or no-op) transition
// between two valid statuses.
func CanPromote(from, to Status) bool {
	f, okF := statusRank[from]
	t, okT := statusRank[to]
	return okF && okT && t >= f
}

// IndexEntry registers one eval.
type IndexEntry struct {
	Task     string   `json:"task"`               // TASK-NNNN
	Path     string   `json:"path"`               // eval/<area>/<name>
	Runner   string   `json:"runner"`             // command or script that runs it
	Asserts  string   `json:"asserts"`            // what it asserts
	Release  string   `json:"release"`            // R0..R5
	Status   Status   `json:"status"`             // planned | implemented | passing
	Files    []string `json:"files,omitempty"`    // repo-relative files; required once implemented
	Fixtures []string `json:"fixtures,omitempty"` // corpus manifest fixture ids it covers
}

// Index is the eval registry document.
type Index struct {
	SchemaVersion int          `json:"schema_version"`
	Entries       []IndexEntry `json:"entries"`
}

var (
	taskRe     = regexp.MustCompile(`^TASK-[0-9]{4}$`)
	releaseRe  = regexp.MustCompile(`^R[0-5]$`)
	evalPathRe = regexp.MustCompile(`^eval/[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9][A-Za-z0-9_.-]*$`)
)

// LoadIndex reads and validates the index at p (a regular file).
func LoadIndex(p string) (*Index, error) {
	info, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("index: %s is not a regular file", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return ParseIndex(b)
}

// ParseIndex strictly decodes and validates an index document.
func ParseIndex(data []byte) (*Index, error) {
	if len(data) > MaxIndexBytes {
		return nil, fmt.Errorf("index: too large (%d bytes, max %d)", len(data), MaxIndexBytes)
	}
	if !utf8.Valid(data) {
		return nil, errors.New("index: document is not valid UTF-8")
	}
	if err := rejectDuplicateKeys(data); err != nil {
		return nil, fmt.Errorf("index: %w", err)
	}
	if err := rejectUnknownKeysCaseSensitive(data); err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var idx Index
	if err := dec.Decode(&idx); err != nil {
		return nil, fmt.Errorf("index: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("index: trailing data after JSON document")
	}
	if err := idx.validate(); err != nil {
		return nil, err
	}
	return &idx, nil
}

var (
	indexKeys = map[string]bool{"schema_version": true, "entries": true}
	entryKeys = map[string]bool{"task": true, "path": true, "runner": true, "asserts": true,
		"release": true, "status": true, "files": true, "fixtures": true}
)

// rejectUnknownKeysCaseSensitive closes the gap left by encoding/json, which
// matches keys case-insensitively: "TASK" next to "task" would otherwise
// decode silently. Structural errors are left to the typed decode.
func rejectUnknownKeysCaseSensitive(data []byte) error {
	var top map[string]json.RawMessage
	if json.Unmarshal(data, &top) != nil {
		return nil
	}
	for k := range top {
		if !indexKeys[k] {
			return fmt.Errorf("index: unknown field %q (keys are case-sensitive)", k)
		}
	}
	var entries []map[string]json.RawMessage
	if json.Unmarshal(top["entries"], &entries) != nil {
		return nil
	}
	for _, e := range entries {
		for k := range e {
			if !entryKeys[k] {
				return fmt.Errorf("index: unknown field %q (keys are case-sensitive)", k)
			}
		}
	}
	return nil
}

func badText(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == utf8.RuneError {
			return true
		}
	}
	return false
}

// lstatUnder Lstats rel (slash-separated, already validated) below root one
// component at a time. A symlink or non-directory in any parent position is
// an error; the final component is returned as is (callers check its mode).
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
			return nil, fmt.Errorf("path component %q is a symlink", strings.Join(parts[:i+1], "/"))
		}
		if !fi.IsDir() {
			return nil, fmt.Errorf("path component %q is not a directory", strings.Join(parts[:i+1], "/"))
		}
	}
	return fi, nil
}

func validRepoRel(p string) bool {
	return p != "" && !strings.Contains(p, `\`) && path.Clean(p) == p && !path.IsAbs(p) &&
		p != ".." && !strings.HasPrefix(p, "../")
}

func (idx *Index) validate() error {
	if idx.SchemaVersion != IndexSchemaVersion {
		return fmt.Errorf("index: unsupported schema_version %d (want %d)", idx.SchemaVersion, IndexSchemaVersion)
	}
	paths := map[string]bool{}
	for _, e := range idx.Entries {
		if !taskRe.MatchString(e.Task) {
			return fmt.Errorf("index: invalid task id %q", e.Task)
		}
		if !evalPathRe.MatchString(e.Path) {
			return fmt.Errorf("index: %s: invalid path %q (want eval/<area>/<name>)", e.Task, e.Path)
		}
		if k := strings.ToLower(e.Path); paths[k] {
			return fmt.Errorf("index: duplicate eval path %q", e.Path)
		} else {
			paths[k] = true
		}
		if strings.TrimSpace(e.Runner) == "" {
			return fmt.Errorf("index: %s: empty runner", e.Path)
		}
		if strings.TrimSpace(e.Asserts) == "" {
			return fmt.Errorf("index: %s: empty asserts", e.Path)
		}
		if badText(e.Runner) || badText(e.Asserts) {
			return fmt.Errorf("index: %s: runner or asserts contains a control character or U+FFFD", e.Path)
		}
		if !releaseRe.MatchString(e.Release) {
			return fmt.Errorf("index: %s: invalid release %q", e.Path, e.Release)
		}
		if _, ok := statusRank[e.Status]; !ok {
			return fmt.Errorf("index: %s: unknown status %q (want planned, implemented or passing)", e.Path, e.Status)
		}
		if e.Status != StatusPlanned && len(e.Files) == 0 {
			return fmt.Errorf("index: %s: status %q requires files", e.Path, e.Status)
		}
		for _, f := range e.Files {
			if !validRepoRel(f) {
				return fmt.Errorf("index: %s: invalid files entry %q", e.Path, f)
			}
		}
		seen := map[string]bool{}
		for _, id := range e.Fixtures {
			if id == "" || strings.TrimSpace(id) != id {
				return fmt.Errorf("index: %s: invalid fixtures id %q", e.Path, id)
			}
			if seen[id] {
				return fmt.Errorf("index: %s: duplicate fixtures id %q", e.Path, id)
			}
			seen[id] = true
		}
	}
	return nil
}

// CheckIndex verifies idx against the repository at root and the corpus
// manifest m, returning every problem found (empty means consistent).
func CheckIndex(root string, idx *Index, m *Manifest) []error {
	var problems []error
	addf := func(f string, a ...any) { problems = append(problems, fmt.Errorf(f, a...)) }

	registered := map[string]bool{}
	referenced := map[string]bool{}
	for _, e := range idx.Entries {
		registered[e.Path] = true
		for _, id := range e.Fixtures {
			referenced[id] = true
		}
		if e.Status == StatusPlanned {
			continue
		}
		for _, f := range e.Files {
			fi, err := lstatUnder(root, f)
			switch {
			case errors.Is(err, os.ErrNotExist):
				addf("%s: %s: file of %s eval %s is missing on disk", f, e.Path, e.Status, e.Task)
			case err != nil:
				addf("%s: %s: %v", f, e.Path, err)
			case !fi.Mode().IsRegular():
				addf("%s: %s: not a regular file", f, e.Path)
			}
		}
	}

	// Filesystem -> index: every eval dir is registered; nothing stray.
	evalDir := filepath.Join(root, "eval")
	evalInfo, evalErr := os.Lstat(evalDir)
	switch {
	case evalErr != nil && !errors.Is(evalErr, os.ErrNotExist):
		addf("eval: %v", evalErr)
	case evalErr != nil:
		// no eval/ directory: nothing to scan
	case evalInfo.Mode()&os.ModeSymlink != 0:
		addf("eval: is a symlink; the eval directory must be a real directory")
	case !evalInfo.IsDir():
		addf("eval: not a directory")
	default:
		scanEvalDir(evalDir, registered, addf)
	}

	// Manifest <-> index.
	if m == nil {
		addf("corpus manifest is required to check the index")
		return problems
	}
	ids := map[string]bool{}
	for _, f := range m.Fixtures {
		ids[f.ID] = true
		if !referenced[f.ID] {
			addf("manifest fixture %q is referenced by no index entry", f.ID)
		}
	}
	var unknown []string
	for id := range referenced {
		if !ids[id] {
			unknown = append(unknown, id)
		}
	}
	sort.Strings(unknown)
	for _, id := range unknown {
		addf("index references unknown manifest fixture %q", id)
	}
	return problems
}

// scanEvalDir reports unregistered eval directories and stray entries under a
// verified real eval/ directory. DirEntry types are Lstat-based, so a symlink
// at eval/<area> or eval/<area>/<name> is never treated as a directory.
func scanEvalDir(evalDir string, registered map[string]bool, addf func(string, ...any)) {
	if tops, err := os.ReadDir(evalDir); err == nil {
		for _, top := range tops {
			rel := "eval/" + top.Name()
			if !top.IsDir() {
				if rel != IndexFile || !top.Type().IsRegular() {
					addf("%s: unexpected file under eval/ (the index must be a regular file)", rel)
				}
				continue
			}
			subs, err := os.ReadDir(filepath.Join(evalDir, top.Name()))
			if err != nil {
				addf("%s: %v", rel, err)
				continue
			}
			for _, s := range subs {
				srel := rel + "/" + s.Name()
				switch {
				case !s.IsDir():
					addf("%s: unexpected file (eval fixtures are directories eval/<area>/<name>)", srel)
				case !registered[srel]:
					addf("%s: eval fixture directory has no index entry", srel)
				}
			}
		}
	} else {
		addf("eval: %v", err)
	}
}
