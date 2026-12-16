package evalcorpus

// Promotion audit (SUB-0008.3).
//
// The promotion rule says an entry moves planned -> implemented -> passing
// only in the PR whose task implements that eval, and that PR must touch both
// the eval's files and eval/index.json. This is the base/head half of that
// rule, so it does not depend on review alone: given both registry versions
// and the PR's changed paths, every forward transition, or a new entry at
// implemented or passing, must be backed by eval/index.json and at least one
// of the eval's own files in the same diff. A promotion-only diff is refused.
// A new entry at planned makes no promotion claim and is allowed. A status
// that goes backwards is refused too: it is a reviewed correction, never a
// promotion.

import (
	"errors"
	"fmt"
)

// CheckPromotion audits one diff: base and head are the registry at the PR's
// merge base and at its head, and changed holds repo-relative paths
// (git diff --name-only). A nil index or a nil changed list with a promotion
// fails closed. Entries removed in head are not audited here.
func CheckPromotion(base, head *Index, changed []string) []error {
	if base == nil || head == nil {
		return []error{errors.New("promotion: nil index")}
	}
	inDiff := map[string]bool{}
	for _, c := range changed {
		inDiff[c] = true
	}
	baseByPath := map[string]IndexEntry{}
	for _, e := range base.Entries {
		baseByPath[e.Path] = e
	}
	var problems []error
	for _, h := range head.Entries {
		b, existed := baseByPath[h.Path]
		if existed && h.Status == b.Status {
			continue
		}
		if !existed && h.Status == StatusPlanned {
			continue // registering a planned eval is not a promotion
		}
		if existed && !CanPromote(b.Status, h.Status) {
			problems = append(problems, fmt.Errorf(
				"%s: status went backwards (%s -> %s); a demotion is a reviewed correction, not a promotion",
				h.Path, b.Status, h.Status))
			continue
		}
		from := Status("<new>")
		if existed {
			from = b.Status
		}
		if !inDiff[IndexFile] {
			problems = append(problems, fmt.Errorf(
				"%s: status %s -> %s without %s in the diff", h.Path, from, h.Status, IndexFile))
		}
		touched := false
		for _, f := range h.Files {
			if f == IndexFile {
				continue // the registry is not implementation evidence
			}
			if inDiff[f] {
				touched = true
				break
			}
		}
		if !touched {
			problems = append(problems, fmt.Errorf(
				"%s: status %s -> %s but no file of %s changed in this PR (listed: %v)",
				h.Path, from, h.Status, h.Path, h.Files))
		}
	}
	return problems
}
