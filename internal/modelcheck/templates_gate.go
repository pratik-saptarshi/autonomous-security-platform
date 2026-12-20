package modelcheck

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// BriefParams are the inputs of GenerateBrief. SpecExcerpt, SpecSource and an
// anchor are mandatory; every other field left empty is rendered as a visible
// placeholder, so the brief fails CheckBrief until it is filled in.
type BriefParams struct {
	Task          string
	Card          string
	SpecExcerpt   string
	SpecSource    string
	Internal      bool   // the task's feature is classified INTERNAL (AGENTS.md §6)
	FeatureClass  string // for a non-INTERNAL feature; default USER-FACING
	Story         string // US-<n>.<n>
	FixtureAnchor string // INTERNAL features only
	EvalID        string
	EvalPath      string
	RedReason     string
	DomainCheck   string
	Skills        string
	Budget        string
}

// GenerateBrief renders template (tokens {{TASK}}, {{CARD}}, {{SPEC_SOURCE}},
// {{SPEC_EXCERPT}}, {{ANCHOR}}, {{EVAL_ID}}, {{EVAL_PATH}}, {{RED_REASON}},
// {{DOMAIN_CHECK}}, {{SKILLS}}, {{BUDGET}}). It refuses (non-empty second
// result, empty brief) without a task id, a spec excerpt and its source, and
// an anchor: a story id, or for an INTERNAL feature a fixture anchor.
func GenerateBrief(template string, p BriefParams) (string, []string) {
	var refuse []string
	if !reTaskID.MatchString(p.Task) {
		refuse = append(refuse, fmt.Sprintf("task id %q is not of the form TASK-<4 digits>", p.Task))
	}
	if isPlaceholder(p.SpecExcerpt) {
		refuse = append(refuse, "a brief cannot be generated without a spec excerpt (verbatim text from the spec)")
	}
	if isPlaceholder(p.SpecSource) {
		refuse = append(refuse, "a brief cannot be generated without the spec source of the excerpt")
	}
	story := strings.TrimSpace(p.Story)
	fixture := strings.TrimSpace(p.FixtureAnchor)
	switch {
	case story != "" && !reStory.MatchString(story):
		refuse = append(refuse, fmt.Sprintf("story id %q is not of the form US-<n>.<n>", story))
	case story == "" && !p.Internal:
		refuse = append(refuse, "a brief cannot be generated without an anchor: give a story id (a fixture anchor substitutes only for an INTERNAL feature)")
	case story == "" && (fixture == "" || isPlaceholder(fixture)):
		refuse = append(refuse, "a brief for an INTERNAL feature needs a story anchor or a task-level fixture anchor")
	}
	if len(refuse) > 0 {
		return "", refuse
	}

	var anchor []string
	if p.Internal {
		anchor = append(anchor, "Feature class: INTERNAL")
	} else {
		class := strings.TrimSpace(p.FeatureClass)
		if class == "" {
			class = "USER-FACING"
		}
		anchor = append(anchor, "Feature class: "+class)
	}
	if story != "" {
		anchor = append(anchor, "Story: "+story)
	}
	if p.Internal && fixture != "" {
		anchor = append(anchor, "Fixture anchor: "+fixture)
	}
	vals := []struct{ tok, val string }{
		{"TASK", p.Task}, {"CARD", p.Card}, {"SPEC_SOURCE", p.SpecSource}, {"SPEC_EXCERPT", p.SpecExcerpt},
		{"ANCHOR", strings.Join(anchor, "\n")}, {"EVAL_ID", p.EvalID}, {"EVAL_PATH", p.EvalPath},
		{"RED_REASON", p.RedReason}, {"DOMAIN_CHECK", p.DomainCheck}, {"SKILLS", p.Skills}, {"BUDGET", p.Budget},
	}
	out := template
	for _, v := range vals {
		val := strings.TrimSpace(v.val)
		if val == "" {
			val = "<" + strings.ToLower(strings.ReplaceAll(v.tok, "_", " ")) + " not provided>"
		}
		out = strings.ReplaceAll(out, "{{"+v.tok+"}}", val)
	}
	return out, nil
}

// ---- ledger completion helper --------------------------------------------

var reReviewFile = regexp.MustCompile(`^review-(\d+)\.md$`)

// CompleteTask is the ledger completion helper. It refuses unless
// docs/sdd/<task>/ under root holds a conforming brief.md, a conforming
// report.md and at least one review-<n>.md, every review conforming, the
// latest review's two verdicts both not REJECT; and unless base..head is a
// real commit range (base a strict ancestor of head) that contains the
// report's RED and GREEN commits. It returns the completion line and never
// edits the ledger. The error is an execution failure (git, filesystem).
func CompleteTask(root, task, base, head string, g Git) (string, []string, error) {
	if !reTaskID.MatchString(task) {
		return "", nil, fmt.Errorf("task %q is not of the form TASK-<4 digits>", task)
	}
	dir := filepath.Join(root, "docs", "sdd", task)
	var refuse []string
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			refuse = append(refuse, fmt.Sprintf("missing artifact %s: %s has no readable %s", name, dir, name))
			return nil
		}
		return b
	}
	if b := read("brief.md"); b != nil {
		for _, f := range CheckBrief(b) {
			refuse = append(refuse, "brief.md: "+f)
		}
	}
	report := read("report.md")
	var execErr error
	if report != nil {
		fs, err := CheckReport(report, g)
		if err != nil {
			execErr = err
		}
		for _, f := range fs {
			refuse = append(refuse, "report.md: "+f)
		}
	}

	// Reviews.
	entries, err := os.ReadDir(dir)
	if err != nil {
		refuse = append(refuse, fmt.Sprintf("missing artifact directory %s", dir))
	}
	type rv struct {
		n    int
		name string
	}
	var reviews []rv
	for _, e := range entries {
		if m := reReviewFile.FindStringSubmatch(e.Name()); m != nil {
			n, _ := strconv.Atoi(m[1])
			reviews = append(reviews, rv{n, e.Name()})
		}
	}
	sort.Slice(reviews, func(i, j int) bool { return reviews[i].n < reviews[j].n })
	clean := false
	if len(reviews) == 0 {
		refuse = append(refuse, "missing artifact: no review-<n>.md file (a review round is review-1.md, review-2.md, ...)")
	}
	for i, r := range reviews {
		b, err := os.ReadFile(filepath.Join(dir, r.name))
		if err != nil {
			refuse = append(refuse, fmt.Sprintf("%s: unreadable: %v", r.name, err))
			continue
		}
		for _, f := range CheckReview(b) {
			refuse = append(refuse, r.name+": "+f)
		}
		if i == len(reviews)-1 {
			spec, qual := reviewVerdicts(b)
			for _, v := range []struct{ k, val string }{{"spec-compliance", spec}, {"code-quality", qual}} {
				if v.val == "REJECT" {
					refuse = append(refuse, fmt.Sprintf("%s: the latest %s verdict is REJECT", r.name, v.k))
				}
			}
			clean = spec == "APPROVE" && qual == "APPROVE"
		}
	}

	// Commit range.
	var baseFull, headFull string
	if execErr == nil {
		if err := g.ready(); err != nil {
			execErr = err
		}
	}
	if execErr == nil {
		if baseFull, execErr = g.resolve(base); execErr == nil {
			headFull, execErr = g.resolve(head)
		}
	}
	if execErr != nil {
		return "", refuse, execErr
	}
	switch {
	case baseFull == "" || headFull == "":
		refuse = append(refuse, fmt.Sprintf("commit range %s..%s: base or head is unknown to git", base, head))
	default:
		ok := false
		if baseFull != headFull {
			if ok, err = g.isAncestor(baseFull, headFull); err != nil {
				return "", refuse, err
			}
		}
		if !ok {
			refuse = append(refuse, fmt.Sprintf("commit range %s..%s: base is not a strict ancestor of head", base, head))
		} else if report != nil {
			secs := parseSections(report)
			redRaw, greens, _ := reportCommits(secs)
			if red, _ := g.resolve(redRaw); red != "" {
				if in, err := g.isAncestor(baseFull, red); err != nil {
					return "", refuse, err
				} else if !in || red == baseFull {
					refuse = append(refuse, fmt.Sprintf("commit range %s..%s: the report's RED commit %s is outside the range", base, head, redRaw))
				}
			}
			for _, gh := range greens {
				if full, _ := g.resolve(gh); full != "" {
					if in, err := g.isAncestor(full, headFull); err != nil {
						return "", refuse, err
					} else if !in {
						refuse = append(refuse, fmt.Sprintf("commit range %s..%s: the report's GREEN commit %s is outside the range", base, head, gh))
					}
				}
			}
		}
	}
	if len(refuse) > 0 {
		return "", refuse, nil
	}
	wording := "review approved with corrections"
	if clean {
		wording = "review clean"
	}
	return fmt.Sprintf("Task %s: complete (commits %s..%s, %s)", strings.TrimPrefix(task, "TASK-"), baseFull[:7], headFull[:7], wording), nil, nil
}

// ---- CLI ------------------------------------------------------------------

const sddgateUsage = `usage:
  sddgate brief -task TASK-NNNN (-spec-file F | -spec TEXT) -spec-source S (-story US-n.n | -internal -fixture-anchor NAME) [-root DIR] [-card-file F] [-eval-id ID] [-eval-path P] [-red-reason T] [-domain-check T] [-skills T] [-budget T]
  sddgate check-brief PATH
  sddgate check-report [-repo DIR] PATH
  sddgate check-review PATH
  sddgate complete -task TASK-NNNN -base SHA -head SHA [-root DIR] [-repo DIR]
exit codes: 0 ok, 1 refused (findings on stderr), 2 usage or execution error
`

// RunSDDGate is the cmd/sddgate entry point. Exit codes: 0 ok, 1 refused,
// 2 usage or execution error. Message text is for humans only.
func RunSDDGate(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, sddgateUsage)
		return 2
	}
	cmd, rest := args[0], args[1:]
	fset := flag.NewFlagSet("sddgate "+cmd, flag.ContinueOnError)
	fset.SetOutput(io.Discard)
	refused := func(fs []string) int {
		for _, f := range fs {
			fmt.Fprintln(stderr, "refused:", f)
		}
		return 1
	}
	fail := func(err error) int { fmt.Fprintln(stderr, "sddgate:", err); return 2 }

	switch cmd {
	case "check-brief", "check-review", "check-report":
		repo := fset.String("repo", "", "")
		if err := fset.Parse(rest); err != nil || fset.NArg() != 1 {
			fmt.Fprint(stderr, sddgateUsage)
			return 2
		}
		path := fset.Arg(0)
		b, err := os.ReadFile(path)
		if err != nil {
			return fail(err)
		}
		var fs []string
		switch cmd {
		case "check-brief":
			fs = CheckBrief(b)
		case "check-review":
			fs = CheckReview(b)
		default:
			d := *repo
			if d == "" {
				d = filepath.Dir(path)
			}
			if fs, err = CheckReport(b, Git{Dir: d}); err != nil {
				return fail(err)
			}
		}
		if len(fs) > 0 {
			return refused(fs)
		}
		fmt.Fprintf(stdout, "%s: conforms\n", path)
		return 0

	case "complete":
		root := fset.String("root", ".", "")
		repo := fset.String("repo", "", "")
		task := fset.String("task", "", "")
		base := fset.String("base", "", "")
		head := fset.String("head", "", "")
		if err := fset.Parse(rest); err != nil || fset.NArg() != 0 || *task == "" || *base == "" || *head == "" {
			fmt.Fprint(stderr, sddgateUsage)
			return 2
		}
		if *repo == "" {
			*repo = *root
		}
		line, fs, err := CompleteTask(*root, *task, *base, *head, Git{Dir: *repo})
		if err != nil {
			return fail(err)
		}
		if len(fs) > 0 {
			return refused(fs)
		}
		fmt.Fprintln(stdout, line)
		return 0

	case "brief":
		root := fset.String("root", ".", "")
		var p BriefParams
		specFile := fset.String("spec-file", "", "")
		cardFile := fset.String("card-file", "", "")
		fset.StringVar(&p.Task, "task", "", "")
		fset.StringVar(&p.SpecExcerpt, "spec", "", "")
		fset.StringVar(&p.SpecSource, "spec-source", "", "")
		fset.BoolVar(&p.Internal, "internal", false, "")
		fset.StringVar(&p.FeatureClass, "feature-class", "", "")
		fset.StringVar(&p.Story, "story", "", "")
		fset.StringVar(&p.FixtureAnchor, "fixture-anchor", "", "")
		fset.StringVar(&p.Card, "card", "", "")
		fset.StringVar(&p.EvalID, "eval-id", "", "")
		fset.StringVar(&p.EvalPath, "eval-path", "", "")
		fset.StringVar(&p.RedReason, "red-reason", "", "")
		fset.StringVar(&p.DomainCheck, "domain-check", "", "")
		fset.StringVar(&p.Skills, "skills", "", "")
		fset.StringVar(&p.Budget, "budget", "", "")
		if err := fset.Parse(rest); err != nil || fset.NArg() != 0 || p.Task == "" {
			fmt.Fprint(stderr, sddgateUsage)
			return 2
		}
		if *specFile != "" {
			b, err := os.ReadFile(*specFile)
			if err != nil {
				return fail(err)
			}
			p.SpecExcerpt = string(b)
		}
		if *cardFile != "" {
			b, err := os.ReadFile(*cardFile)
			if err != nil {
				return fail(err)
			}
			p.Card = string(b)
		}
		// Refusals first (exit 1); an unreadable template is an execution error.
		if _, fs := GenerateBrief("", p); len(fs) > 0 {
			return refused(fs)
		}
		tpl, err := os.ReadFile(filepath.Join(*root, "docs", "sdd", "templates", "brief.md"))
		if err != nil {
			return fail(fmt.Errorf("brief template: %w (no template means no brief; this is not a skip)", err))
		}
		out, fs := GenerateBrief(string(tpl), p)
		if len(fs) > 0 {
			return refused(fs)
		}
		dst := filepath.Join(*root, "docs", "sdd", p.Task, "brief.md")
		if _, err := os.Stat(dst); err == nil {
			return refused([]string{dst + " already exists; the generator never overwrites"})
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fail(err)
		}
		if err := os.WriteFile(dst, []byte(out), 0o644); err != nil {
			return fail(err)
		}
		fmt.Fprintf(stdout, "wrote %s (conforms only once every placeholder is filled: run check-brief)\n", dst)
		return 0
	}
	fmt.Fprint(stderr, sddgateUsage)
	return 2
}
