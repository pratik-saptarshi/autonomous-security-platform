package projectsync

// The repository-side projection: docs/plans, docs/sdd/progress.md (plus the
// docs/sdd/TASK-* directories) and eval/index.json become one sorted list of
// planned board items. This side is trusted input parsed strictly: any
// unknown value, duplicate or malformed row is an error, never a default.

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
)

const (
	// PlansDir holds the plan documents that travel with the repository.
	PlansDir = "docs/plans"
	// LedgerPath is the SDD ledger (the Tasks table is the task status source).
	LedgerPath = "docs/sdd/progress.md"
	// TasksDir holds per-task briefs and reports; a directory there registers
	// a task even without a ledger row.
	TasksDir = "docs/sdd/TASK-"
	// EvalIndexPath is the eval registry.
	EvalIndexPath = "eval/index.json"

	// StatusField and ReleaseField are the only project fields this tool writes.
	StatusField  = "Status"
	ReleaseField = "Release"
	// StatusTodo, StatusInProgress and StatusDone are the only Status values it
	// ever writes.
	StatusTodo       = "Todo"
	StatusInProgress = "In Progress"
	StatusDone       = "Done"

	maxSourceBytes = 8 << 20
)

// releases is the closed set of release names.
var releases = map[string]bool{"R0": true, "R1": true, "R2": true, "R3": true, "R4": true, "R5": true}

var (
	taskIDRe = regexp.MustCompile(`^TASK-[0-9]{4}$`)
	planName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*\.(md|html)$`)
)

// readSource reads a repository file through a symlink-refusing chain.
func readSource(root, rel string) ([]byte, error) {
	if root == "" {
		return nil, errors.New("empty root (refusing to read it as the current directory)")
	}
	parts := strings.Split(rel, "/")
	cur := root
	var fi fs.FileInfo
	for i, p := range parts {
		cur = filepath.Join(cur, p)
		var err error
		if fi, err = os.Lstat(cur); err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%s: symlink not allowed (path component %s)", rel, strings.Join(parts[:i+1], "/"))
		}
		if i < len(parts)-1 && !fi.IsDir() {
			return nil, fmt.Errorf("%s: path component %s is not a directory", rel, strings.Join(parts[:i+1], "/"))
		}
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: not a regular file", rel)
	}
	if fi.Size() > maxSourceBytes {
		return nil, fmt.Errorf("%s: too large (%d bytes, max %d)", rel, fi.Size(), maxSourceBytes)
	}
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !os.SameFile(fi, st) {
		return nil, fmt.Errorf("%s: changed while being read", rel)
	}
	data, err := readCapped(f, maxSourceBytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	return data, nil
}

func readCapped(f *os.File, max int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("too large (more than %d bytes)", max)
	}
	return data, nil
}

// planTitles lists docs/plans entries, refusing anything that is not a
// regular, plainly named plan document. A missing directory is an empty
// source, not an error: a repository may have no plan documents yet.
func planTitles(root string) ([]string, error) {
	dir := filepath.Join(root, filepath.FromSlash(PlansDir))
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", PlansDir, err)
	}
	var out []string
	for _, e := range ents {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue // .DS_Store and other editor/OS droppings are not plan documents
		}
		if e.Type()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("%s/%s: symlink not allowed", PlansDir, name)
		}
		if !e.Type().IsRegular() || !planName.MatchString(name) {
			return nil, fmt.Errorf("%s/%s: unexpected entry (only regular *.md and *.html plan documents belong here)", PlansDir, name)
		}
		if _, err := readSource(root, path.Join(PlansDir, name)); err != nil {
			return nil, err
		}
		out = append(out, "PLAN "+strings.TrimSuffix(name, path.Ext(name)))
	}
	return out, nil
}

// ParseLedger reads the Tasks table of docs/sdd/progress.md into one Status
// value per task: StatusDone for "complete", StatusInProgress for "in progress"
// or "blocked", StatusTodo for an explicit not-started word, and "" for anything
// else (an unknown word or an empty cell states no status, so the live field is
// left untouched).
func ParseLedger(data []byte) (map[string]string, error) {
	lines := strings.Split(string(data), "\n")
	inTasks := false
	seenHeader := false
	out := map[string]string{}
	for i, ln := range lines {
		n := i + 1
		trimmed := strings.TrimSpace(ln)
		if strings.HasPrefix(trimmed, "## ") {
			inTasks = strings.TrimSpace(strings.TrimPrefix(trimmed, "## ")) == "Tasks"
			if inTasks {
				seenHeader = true
			}
			continue
		}
		if !inTasks || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(trimmed, "|"), "|")
		for j := range cells {
			cells[j] = strings.TrimSpace(cells[j])
		}
		if len(cells) < 2 {
			return nil, fmt.Errorf("progress.md line %d: malformed Tasks row %q", n, trimmed)
		}
		id := cells[0]
		if id == "Task" && cells[1] == "Status" {
			continue
		}
		if strings.HasPrefix(id, "-") || strings.HasPrefix(id, ":") {
			continue // separator row
		}
		if !taskIDRe.MatchString(id) {
			return nil, fmt.Errorf("progress.md line %d: %q is not a TASK-#### id", n, id)
		}
		if _, dup := out[id]; dup {
			return nil, fmt.Errorf("progress.md line %d: duplicate task row %s", n, id)
		}
		out[id] = ledgerStatus(cells[1])
	}
	if !seenHeader {
		return nil, fmt.Errorf("progress.md: no ## Tasks section")
	}
	return out, nil
}

// ledgerStatus maps one ledger cell to a Status ("" = no statement). Bold
// markers and case are presentation. The vocabulary is closed: "complete"
// means done, "in progress" and "blocked" mean In Progress, and an explicit
// not-started word means Todo. Anything else ("fix round 1", an empty cell) is
// not a status this tool understands, so it leaves the live item alone.
func ledgerStatus(cell string) string {
	switch strings.ToLower(strings.Trim(cell, "* ")) {
	case "complete":
		return StatusDone
	case "in progress", "blocked":
		return StatusInProgress
	case "open", "todo", "not started":
		return StatusTodo
	}
	return ""
}

// briefTitleRe matches the task card line of a brief ("TASK-0001 <title>"),
// indented or not.
var briefTitleRe = regexp.MustCompile(`(?m)^\s*(TASK-[0-9]{4})\s+(\S.*?)\s*$`)

// taskTitles reads the title the repository plans give each task from its
// brief. A brief without a card line leaves the title unknown.
func taskTitles(root string, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		rel := path.Join("docs/sdd", id, "brief.md")
		data, err := readSource(root, rel)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}
		for _, m := range briefTitleRe.FindAllSubmatch(data, -1) {
			if string(m[1]) == id {
				out[id] = strings.TrimSpace(string(m[2]))
				break
			}
		}
	}
	return out, nil
}

// taskDirs lists the TASK-#### directories under docs/sdd.
func taskDirs(root string) ([]string, error) {
	ents, err := os.ReadDir(filepath.Join(root, "docs", "sdd"))
	if err != nil {
		return nil, fmt.Errorf("docs/sdd: %w", err)
	}
	var out []string
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "TASK-") {
			continue
		}
		if !taskIDRe.MatchString(name) {
			return nil, fmt.Errorf("docs/sdd/%s: malformed task directory name", name)
		}
		out = append(out, name)
	}
	return out, nil
}

type evalEntry struct {
	Task     string   `json:"task"`
	Path     string   `json:"path"`
	Runner   string   `json:"runner"`
	Asserts  string   `json:"asserts"`
	Release  string   `json:"release"`
	Status   string   `json:"status"`
	Files    []string `json:"files"`
	Fixtures []string `json:"fixtures"`
}

type evalIndex struct {
	SchemaVersion *int        `json:"schema_version"`
	Entries       []evalEntry `json:"entries"`
}

// ParseEvalIndex reads eval/index.json into eval items.
func ParseEvalIndex(data []byte) ([]Item, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var idx evalIndex
	if err := dec.Decode(&idx); err != nil {
		return nil, fmt.Errorf("eval/index.json: %w", err)
	}
	// dec.More() is not enough: a stray closing brace or bracket at the top
	// level reads as "no more elements". Only io.EOF proves the document ended.
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("eval/index.json: trailing data after the document")
	}
	if idx.SchemaVersion == nil || *idx.SchemaVersion != 1 {
		return nil, errors.New("eval/index.json: schema_version must be 1")
	}
	seen := map[string]bool{}
	var out []Item
	for i, e := range idx.Entries {
		where := fmt.Sprintf("eval/index.json entry %d", i+1)
		if !taskIDRe.MatchString(e.Task) {
			return nil, fmt.Errorf("%s: %q is not a TASK-#### id", where, e.Task)
		}
		if e.Path == "" || strings.ContainsAny(e.Path, "\n\r") {
			return nil, fmt.Errorf("%s: empty or malformed path", where)
		}
		if seen[e.Path] {
			return nil, fmt.Errorf("%s: duplicate path %q", where, e.Path)
		}
		seen[e.Path] = true
		if !releases[e.Release] {
			return nil, fmt.Errorf("%s: unknown release %q (want R0-R5)", where, e.Release)
		}
		var status string
		switch e.Status {
		case "passing":
			status = StatusDone
		case "planned", "implemented":
			// implemented: the eval exists but does not pass yet, so it is
			// not done. EVAL items are never written (ruling R1); this keeps
			// the registry's valid intermediate state from aborting the run.
			status = StatusTodo
		default:
			return nil, fmt.Errorf("%s: unknown status %q (want passing, implemented or planned)", where, e.Status)
		}
		out = append(out, Item{
			Title: "EVAL " + e.Task + " " + e.Path,
			Kind:  KindEval,
			Fields: map[string]string{
				ReleaseField: e.Release,
				StatusField:  status,
			},
		})
	}
	return out, nil
}

// LoadProjection reads the three repository sources into the sorted desired
// board state. Any problem fails the whole load (fail closed).
func LoadProjection(root string) (Projection, error) {
	var p Projection
	plans, err := planTitles(root)
	if err != nil {
		return p, err
	}
	for _, t := range plans {
		p.Items = append(p.Items, Item{Title: t, Kind: KindPlan, Fields: map[string]string{}})
	}

	data, err := readSource(root, LedgerPath)
	if err != nil {
		return p, err
	}
	ledger, err := ParseLedger(data)
	if err != nil {
		return p, err
	}
	dirs, err := taskDirs(root)
	if err != nil {
		return p, err
	}
	tasks := map[string]bool{}
	for id := range ledger {
		tasks[id] = true
	}
	for _, id := range dirs {
		tasks[id] = true
	}
	var ids []string
	for id := range tasks {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	titles, err := taskTitles(root, ids)
	if err != nil {
		return p, err
	}
	for _, id := range ids {
		it := Item{Title: id, Kind: KindTask, Fields: map[string]string{}}
		if title, ok := titles[id]; ok {
			it.CreateTitle = id + " \u2014 " + title
		}
		// R2: only an explicit ledger row states a status. A task registered
		// by its directory alone, or with a word the tool does not understand,
		// is left to the board's current value.
		if status := ledger[id]; status != "" {
			it.Fields[StatusField] = status
		}
		p.Items = append(p.Items, it)
	}

	data, err = readSource(root, EvalIndexPath)
	if err != nil {
		return p, err
	}
	evals, err := ParseEvalIndex(data)
	if err != nil {
		return p, err
	}
	p.Items = append(p.Items, evals...)

	sort.Slice(p.Items, func(i, j int) bool { return p.Items[i].Title < p.Items[j].Title })
	for i := 1; i < len(p.Items); i++ {
		if p.Items[i].Title == p.Items[i-1].Title {
			return p, fmt.Errorf("duplicate projected title %q", p.Items[i].Title)
		}
	}
	return p, nil
}

type projectionDoc struct {
	Schema int          `json:"schema"`
	Items  []projection `json:"items"`
}

type projection struct {
	Title  string            `json:"title"`
	Kind   Kind              `json:"kind"`
	Fields map[string]string `json:"fields"`
}

// MarshalProjection renders the projection as deterministic JSON.
func MarshalProjection(p Projection) ([]byte, error) {
	doc := projectionDoc{Schema: 1}
	for _, it := range p.Items {
		fields := it.Fields
		if fields == nil {
			fields = map[string]string{}
		}
		doc.Items = append(doc.Items, projection{Title: it.Title, Kind: it.Kind, Fields: fields})
	}
	if doc.Items == nil {
		doc.Items = []projection{}
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// FormatProjection is the human-readable offline plan view.
func FormatProjection(p Projection) string {
	var b strings.Builder
	if len(p.Items) == 0 {
		b.WriteString("0 items\n")
		return b.String()
	}
	for _, it := range p.Items {
		fmt.Fprintf(&b, "%-8s %s", it.Kind, it.Title)
		if len(it.Fields) > 0 {
			var keys []string
			for k := range it.Fields {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			b.WriteString(" [")
			for i, k := range keys {
				if i > 0 {
					b.WriteString(", ")
				}
				fmt.Fprintf(&b, "%s=%s", k, it.Fields[k])
			}
			b.WriteString("]")
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "%d items\n", len(p.Items))
	return b.String()
}
