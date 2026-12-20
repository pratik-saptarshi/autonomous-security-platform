package modelcheck

import "io"

// RED-commit stub (TASK-0097): compiles, accepts everything. The template
// validators, the brief generator and the ledger completion helper are
// implemented in the GREEN commits.

// Git is a handle on the repository whose history the validators consult.
type Git struct{ Dir, Bin string }

// BriefParams are the inputs of GenerateBrief.
type BriefParams struct {
	Task          string
	Card          string
	SpecExcerpt   string
	SpecSource    string
	Internal      bool
	FeatureClass  string
	Story         string
	FixtureAnchor string
	EvalID        string
	EvalPath      string
	RedReason     string
	DomainCheck   string
	Skills        string
	Budget        string
}

// GenerateBrief renders a brief from template; it returns refusals when a
// mandatory input is missing.
func GenerateBrief(template string, p BriefParams) (string, []string) { return template, nil }

// CheckBrief returns the problems found in a brief (nil = conforming).
func CheckBrief(src []byte) []string { return nil }

// CheckReport returns the problems found in a report; the error reports an
// execution failure (git missing, shallow repository).
func CheckReport(src []byte, g Git) ([]string, error) { return nil, nil }

// CheckReview returns the problems found in a review file.
func CheckReview(src []byte) []string { return nil }

// CompleteTask is the ledger completion helper: it returns the completion
// line, or refusals, or an execution error.
func CompleteTask(root, task, base, head string, g Git) (string, []string, error) {
	return "", nil, nil
}

// RunSDDGate is the cmd/sddgate entry point.
func RunSDDGate(args []string, stdout, stderr io.Writer) int { return 0 }
