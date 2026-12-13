package evalcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Eval registration for the tasks added after the execution breakdown (T9,
// 2026-12-12).
//
// SUB-0008.2 (TASK-0008) pre-registered the breakdown's 78 evals plus the two
// fuzz targets named in the TASK-0011/0012 cards. It covered none of the tasks
// added by plan v2 (TASK-0079-0097), amendment A1 (TASK-0098-0105), A2
// (TASK-0106-0111) or A3 (TASK-0112-0114); ruling D3 in docs/sdd/progress.md
// recorded that as an OPEN GAP, and the owner extended SUB-0008.2's scope to
// those ranges ("Rulings adopted 2026-12-12", item 6a). This file is the
// meta-check for that extension: every task in the ranges is registered, or is
// exempted here with a stated reason, and every entry can be traced to either a
// document that names its eval ID, with file:line, or a derived ID whose origin
// the provenance file records.

// RegistrationFile is the provenance file: one row per entry in the ranges,
// tab-separated, columns task, path, eval_id, origin, source, note.
const RegistrationFile = "docs/sdd/eval-registration.tsv"

// RegistrationMarker ends the 'asserts' text of every entry whose eval ID no
// document names, so a reader of eval/index.json alone can tell a derived ID
// from a named one.
const RegistrationMarker = "[eval ID derived: docs/sdd/eval-registration.tsv]"

// registrationRanges are the task ranges added after the breakdown.
var registrationRanges = []struct {
	name   string
	lo, hi int
}{
	{"plan v2", 79, 97},
	{"amendment A1", 98, 105},
	{"amendment A2", 106, 111},
	{"amendment A3", 112, 114},
}

// registrationExemptions records tasks in the ranges that need no eval. A task
// belongs here only when no document gives it an eval and none can be derived
// without inventing acceptance criteria. The reason is reported, so the
// exemption is auditable rather than silent.
var registrationExemptions = map[string]string{}

type registrationRow struct {
	Task, Path, EvalID, Origin, Source, Note string
}

// registrationTasks expands the ranges into TASK-NNNN ids.
func registrationTasks() []string {
	var out []string
	for _, r := range registrationRanges {
		for n := r.lo; n <= r.hi; n++ {
			out = append(out, fmt.Sprintf("TASK-%04d", n))
		}
	}
	return out
}

// inRegistrationRanges reports whether task is TASK-NNNN inside one of the
// ranges.
func inRegistrationRanges(task string) bool {
	if !taskRe.MatchString(task) {
		return false
	}
	n, err := strconv.Atoi(task[len("TASK-"):])
	if err != nil {
		return false
	}
	for _, r := range registrationRanges {
		if n >= r.lo && n <= r.hi {
			return true
		}
	}
	return false
}

// registrationProblems reports each entry whose task is neither in the breakdown
// nor in a range, each task in the ranges that has no index entry
// and no exemption with a stated reason, and each exemption that is stale (the
// task is registered, so the exemption no longer applies).
func registrationProblems(idx *Index, exempt map[string]string) []error {
	var problems []error
	registered := map[string]bool{}
	for _, e := range idx.Entries {
		switch {
		case inRegistrationRanges(e.Task):
			registered[e.Task] = true
		case e.Task > "TASK-0078":
			// TASK-0001-0078 are held to the breakdown cards; anything else
			// outside the ranges has nothing to be checked against.
			problems = append(problems, fmt.Errorf("%s: %s is outside the breakdown and every registration range", e.Path, e.Task))
		}
	}
	for _, task := range registrationTasks() {
		reason, ok := exempt[task]
		switch {
		case registered[task] && ok:
			problems = append(problems, fmt.Errorf("%s: registered and exempted at once (stale exemption)", task))
		case !registered[task] && !ok:
			problems = append(problems, fmt.Errorf("%s: no eval/index.json entry and no recorded exemption", task))
		case !registered[task] && strings.TrimSpace(reason) == "":
			problems = append(problems, fmt.Errorf("%s: exemption has no stated reason", task))
		}
	}
	return problems
}

// loadRegistration parses the provenance file strictly: header comments start
// with '#', every data row has exactly six tab-separated columns, no field is
// padded, and no path appears twice.
func loadRegistration(root string) ([]registrationRow, error) {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(RegistrationFile)))
	if err != nil {
		return nil, err
	}
	var rows []registrationRow
	seen := map[string]bool{}
	for i, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 6 {
			return nil, fmt.Errorf("%s:%d: %d columns, want 6", RegistrationFile, i+1, len(cols))
		}
		for c, col := range cols {
			if c != 5 && strings.TrimSpace(col) != col {
				return nil, fmt.Errorf("%s:%d: column %d is padded", RegistrationFile, i+1, c+1)
			}
		}
		row := registrationRow{
			Task: cols[0], Path: cols[1], EvalID: cols[2],
			Origin: cols[3], Source: cols[4], Note: cols[5],
		}
		switch row.Origin {
		case "named", "derived":
		default:
			return nil, fmt.Errorf("%s:%d: origin %q is neither named nor derived", RegistrationFile, i+1, row.Origin)
		}
		if seen[row.Path] {
			return nil, fmt.Errorf("%s:%d: duplicate path %q", RegistrationFile, i+1, row.Path)
		}
		seen[row.Path] = true
		rows = append(rows, row)
	}
	return rows, nil
}

// provenanceProblems checks the provenance rows against the index and the
// documents they cite: every entry in the ranges has exactly one row, a named
// row's source exists and the cited line carries the eval ID verbatim, and a
// derived row says so by ending the entry's asserts text with the marker.
func provenanceProblems(root string, idx *Index, rows []registrationRow) []error {
	var problems []error
	byPath := map[string]registrationRow{}
	for _, r := range rows {
		byPath[r.Path] = r
	}
	entries := map[string]bool{}
	for _, e := range idx.Entries {
		if !inRegistrationRanges(e.Task) {
			continue
		}
		entries[e.Path] = true
		row, ok := byPath[e.Path]
		if !ok {
			problems = append(problems, fmt.Errorf("%s: entry %s has no provenance row", e.Path, e.Task))
			continue
		}
		if row.Task != e.Task {
			problems = append(problems, fmt.Errorf("%s: provenance task %s != entry task %s", e.Path, row.Task, e.Task))
		}
		if want := e.Path[strings.LastIndex(e.Path, "/")+1:]; row.EvalID != want {
			problems = append(problems, fmt.Errorf("%s: provenance eval_id %q != path name %q", e.Path, row.EvalID, want))
		}
		derived := strings.HasSuffix(e.Asserts, RegistrationMarker)
		switch row.Origin {
		case "named":
			if derived {
				problems = append(problems, fmt.Errorf("%s: named eval ID but asserts carries the derived marker", e.Path))
			}
			problems = append(problems, namedSourceProblems(root, e.Path, row)...)
		case "derived":
			if !derived {
				problems = append(problems, fmt.Errorf("%s: derived eval ID but asserts does not end with %q", e.Path, RegistrationMarker))
			}
			if row.Source != "-" {
				problems = append(problems, fmt.Errorf("%s: derived row must have '-' as source, got %q", e.Path, row.Source))
			}
			if strings.TrimSpace(row.Note) == "" {
				problems = append(problems, fmt.Errorf("%s: derived row has no note recording where the ID came from", e.Path))
			}
		}
	}
	for _, r := range rows {
		if !entries[r.Path] {
			problems = append(problems, fmt.Errorf("%s: provenance row for %q, which is not an entry in the ranges", RegistrationFile, r.Path))
		}
	}
	return problems
}

// namedSourceProblems checks a "path/to/doc:line" citation: the document is
// repo-relative, the line exists, and the line carries the eval ID.
func namedSourceProblems(root, evalPath string, row registrationRow) []error {
	file, line, ok := strings.Cut(row.Source, ":")
	if !ok || !validRepoRel(file) {
		return []error{fmt.Errorf("%s: source %q is not file:line", evalPath, row.Source)}
	}
	n, err := strconv.Atoi(line)
	if err != nil || n < 1 {
		return []error{fmt.Errorf("%s: source line %q is not a positive integer", evalPath, line)}
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return []error{fmt.Errorf("%s: source %v", evalPath, err)}
	}
	lines := strings.Split(string(b), "\n")
	if n > len(lines) {
		return []error{fmt.Errorf("%s: source %s:%d is past the end of the file (%d lines)", evalPath, file, n, len(lines))}
	}
	if !strings.Contains(lines[n-1], row.EvalID) {
		return []error{fmt.Errorf("%s: source %s:%d does not name the eval ID %q", evalPath, file, n, row.EvalID)}
	}
	return nil
}

// Every task added by plan v2 and amendments A1-A3 is registered or exempted.
func TestEvalRegistrationCoversEveryTask(t *testing.T) {
	idx, err := LoadIndex(filepath.Join(repoRoot, filepath.FromSlash(IndexFile)))
	if err != nil {
		t.Fatalf("load index: %v", err)
	}
	if tasks := registrationTasks(); len(tasks) != 36 {
		t.Fatalf("ranges expand to %d tasks, want 36", len(tasks))
	}
	if problems := registrationProblems(idx, registrationExemptions); len(problems) != 0 {
		for _, p := range problems {
			t.Errorf("%v", p)
		}
	}
}

// Every entry in the ranges traces to a named eval ID with file:line, or to a
// derived ID whose origin the provenance file records.
func TestEvalRegistrationProvenance(t *testing.T) {
	idx, err := LoadIndex(filepath.Join(repoRoot, filepath.FromSlash(IndexFile)))
	if err != nil {
		t.Fatalf("load index: %v", err)
	}
	rows, err := loadRegistration(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	if problems := provenanceProblems(repoRoot, idx, rows); len(problems) != 0 {
		for _, p := range problems {
			t.Errorf("%v", p)
		}
	}
}

func TestEvalRegistrationRanges(t *testing.T) {
	tasks := registrationTasks()
	if len(tasks) != 36 || tasks[0] != "TASK-0079" || tasks[len(tasks)-1] != "TASK-0114" {
		t.Fatalf("ranges: %d tasks, %s..%s", len(tasks), tasks[0], tasks[len(tasks)-1])
	}
	for _, task := range []string{"TASK-0079", "TASK-0097", "TASK-0098", "TASK-0105", "TASK-0106", "TASK-0111", "TASK-0112", "TASK-0114"} {
		if !inRegistrationRanges(task) {
			t.Errorf("%s should be in range", task)
		}
	}
	for _, task := range []string{"", "TASK-0078", "TASK-0115", "TASK-79", "task-0079", "TASK-0079a"} {
		if inRegistrationRanges(task) {
			t.Errorf("%q should be out of range", task)
		}
	}
}

// The exemption branch is real: a missing task fails, an exempted one passes,
// an exemption with no reason fails, and a stale exemption is reported.
func TestEvalRegistrationProblems(t *testing.T) {
	idx := mustIndex(t, []byte(`{"schema_version":1,"entries":[
		{"task":"TASK-0079","path":"eval/model/a","runner":"r","asserts":"x","release":"R0","status":"planned"},
		{"task":"TASK-0001","path":"eval/model/b","runner":"r","asserts":"x","release":"R0","status":"planned"}]}`))
	got := func(exempt map[string]string) string {
		return joinErrs(registrationProblems(idx, exempt))
	}
	if s := got(map[string]string{}); !strings.Contains(s, "TASK-0080: no eval") {
		t.Fatalf("missing task not reported: %q", s)
	}
	if s := got(map[string]string{"TASK-0080": "the card names no eval"}); strings.Contains(s, "TASK-0080") {
		t.Errorf("a reasoned exemption was reported: %q", s)
	}
	if s := got(map[string]string{"TASK-0080": "  "}); !strings.Contains(s, "no stated reason") {
		t.Errorf("an unreasoned exemption passed: %q", s)
	}
	if s := got(map[string]string{"TASK-0079": "stale"}); !strings.Contains(s, "stale exemption") {
		t.Errorf("a stale exemption was not reported: %q", s)
	}
}

// An entry for a task that neither the breakdown nor a registration range
// covers has no source of truth, so it is reported.
func TestEvalRegistrationUnknownTaskFails(t *testing.T) {
	idx := mustIndex(t, []byte(`{"schema_version":1,"entries":[
		{"task":"TASK-0200","path":"eval/model/a","runner":"r","asserts":"x","release":"R0","status":"planned"}]}`))
	if s := joinErrs(registrationProblems(idx, map[string]string{})); !strings.Contains(s, "eval/model/a: TASK-0200 is outside") {
		t.Errorf("unknown task passed: %q", s)
	}
}

func TestEvalRegistrationParseRejects(t *testing.T) {
	head := "# task\tpath\teval_id\torigin\tsource\tnote\n"
	row := "TASK-0079\teval/model/a\ta\tnamed\tdocs/x.md:1\t-\n"
	cases := []struct{ name, body, want string }{
		{"short row", head + "TASK-0079\teval/model/a\ta\tnamed\n", "want 6"},
		{"long row", head + row + "extra\n", "want 6"},
		{"bad origin", head + "TASK-0079\teval/model/a\ta\tguess\tdocs/x.md:1\t-\n", "neither named nor derived"},
		{"duplicate path", head + row + row, "duplicate path"},
		{"padded field", head + "TASK-0079\t eval/model/a\ta\tnamed\tdocs/x.md:1\t-\n", "padded"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, RegistrationFile, c.body)
			_, err := loadRegistration(root)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("loadRegistration = %v, want error containing %q", err, c.want)
			}
		})
	}
}

// The citation check bites: a right line passes, a wrong line, an absent file,
// an out-of-range line and a bare path all fail.
func TestEvalRegistrationNamedSource(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "docs/x.md", "line one\nfixture derived-ok is named here\n")
	idx := mustIndex(t, []byte(`{"schema_version":1,"entries":[
		{"task":"TASK-0079","path":"eval/model/derived-ok","runner":"r","asserts":"x","release":"R0","status":"planned"}]}`))
	row := func(source string) []registrationRow {
		return []registrationRow{{Task: "TASK-0079", Path: "eval/model/derived-ok",
			EvalID: "derived-ok", Origin: "named", Source: source, Note: "-"}}
	}
	if p := provenanceProblems(root, idx, row("docs/x.md:2")); len(p) != 0 {
		t.Fatalf("correct citation reported: %v", p)
	}
	for _, c := range []struct{ source, want string }{
		{"docs/x.md:1", "does not name the eval ID"},
		{"docs/nope.md:1", "source"},
		{"docs/x.md:9", "past the end"},
		{"docs/x.md", "not file:line"},
		{"/etc/passwd:1", "not file:line"},
		{"docs/x.md:0", "not a positive integer"},
	} {
		p := provenanceProblems(root, idx, row(c.source))
		if s := joinErrs(p); !strings.Contains(s, c.want) {
			t.Errorf("source %q: %q does not contain %q", c.source, s, c.want)
		}
	}
	// A derived row without the marker, and an orphan row, are both reported.
	derived := []registrationRow{{Task: "TASK-0079", Path: "eval/model/derived-ok",
		EvalID: "derived-ok", Origin: "derived", Source: "-", Note: "n"}}
	if s := joinErrs(provenanceProblems(root, idx, derived)); !strings.Contains(s, "does not end with") {
		t.Errorf("derived row without marker passed: %q", s)
	}
	// The marker is a suffix, so a reader can rely on it being the last thing in
	// the field: the same marker mid-text does not count.
	mid := mustIndex(t, []byte(`{"schema_version":1,"entries":[
		{"task":"TASK-0079","path":"eval/model/derived-ok","runner":"r","asserts":"x `+RegistrationMarker+` more","release":"R0","status":"planned"}]}`))
	if s := joinErrs(provenanceProblems(root, mid, derived)); !strings.Contains(s, "does not end with") {
		t.Errorf("marker that does not end the asserts text passed: %q", s)
	}
	orphan := append(row("docs/x.md:2"), registrationRow{Task: "TASK-0079", Path: "eval/model/other",
		EvalID: "other", Origin: "derived", Source: "-", Note: "n"})
	if s := joinErrs(provenanceProblems(root, idx, orphan)); !strings.Contains(s, "not an entry in the ranges") {
		t.Errorf("orphan row passed: %q", s)
	}
}

func joinErrs(errs []error) string {
	var b strings.Builder
	for _, err := range errs {
		b.WriteString(err.Error())
		b.WriteString("\n")
	}
	return b.String()
}
