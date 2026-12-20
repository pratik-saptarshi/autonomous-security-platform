package modelcheck

import (
	"fmt"
	"regexp"
	"strings"
)

var reHashSep = regexp.MustCompile(`[\s,;]+`)

// reportCommits extracts the RED hash and the GREEN hashes from a report's
// Commits section.
func reportCommits(secs []section) (red string, greens []string, s *section) {
	s = find(secs, "commits")
	if s == nil {
		return "", nil, nil
	}
	red, _ = s.key("RED commit:")
	if g, ok := s.key("GREEN commits:"); ok {
		for _, h := range reHashSep.Split(strings.TrimSpace(g), -1) {
			if h != "" {
				greens = append(greens, h)
			}
		}
	}
	return strings.TrimSpace(red), greens, s
}

// CheckReport returns the problems found in a task report. Required: the
// domain-model check answer; the RED record (command, the failing output in a
// fenced block, and a reason-match verdict MATCH); the GREEN record (command,
// full-suite command and result, output); the commit list with RED and GREEN
// hashes, which must exist in git with RED a strict ancestor of every GREEN;
// and the not-verified list. The error is an execution failure (git missing,
// not a repository, shallow clone); the checks then fail closed.
func CheckReport(src []byte, g Git) ([]string, error) {
	var fs []string
	secs := parseSections(src)
	need(&fs, "report", secs, "Domain-model check", "domain-model check", "domain model check")

	if s := need(&fs, "report", secs, "RED record", "red record"); s != nil {
		needKey(&fs, "report", "RED record", s, "Command:")
		if v, ok := needKey(&fs, "report", "RED record", s, "Reason-match verdict:"); ok {
			u := strings.ToUpper(v)
			switch {
			case strings.HasPrefix(u, "MISMATCH"):
				fs = append(fs, `report: section "RED record": the reason-match verdict is MISMATCH: the RED run did not fail for the stated reason`)
			case !strings.HasPrefix(u, "MATCH"):
				fs = append(fs, `report: section "RED record": field "Reason-match verdict:" must start with MATCH`)
			}
		}
		requireOutput(&fs, "RED record", s)
	}

	if s := need(&fs, "report", secs, "GREEN record", "green record"); s != nil {
		needKey(&fs, "report", "GREEN record", s, "GREEN command:")
		needKey(&fs, "report", "GREEN record", s, "Full-suite command:")
		needKey(&fs, "report", "GREEN record", s, "Full-suite result:")
		requireOutput(&fs, "GREEN record", s)
	}

	redRaw, greenRaw, cs := reportCommits(secs)
	if need(&fs, "report", secs, "Commits", "commits") != nil {
		needKey(&fs, "report", "Commits", cs, "RED commit:")
		needKey(&fs, "report", "Commits", cs, "GREEN commits:")
		list := 0
		for _, l := range cs.textLines() {
			if _, k := keyOf(l, "RED commit:"); k {
				continue
			}
			if _, k := keyOf(l, "GREEN commits:"); k {
				continue
			}
			list++
		}
		if list == 0 {
			fs = append(fs, `report: section "Commits": no commit list after the RED and GREEN lines`)
		}
	}
	need(&fs, "report", secs, "Not verified", "not verified")

	// Hash form, then git.
	valid := true
	if redRaw != "" && !isPlaceholder(redRaw) && !reHash.MatchString(redRaw) {
		fs = append(fs, fmt.Sprintf(`report: section "Commits": field "RED commit:" is not a commit hash: %q`, redRaw))
		valid = false
	}
	for _, h := range greenRaw {
		if !isPlaceholder(h) && !reHash.MatchString(h) {
			fs = append(fs, fmt.Sprintf(`report: section "Commits": field "GREEN commits:" holds a non-hash: %q`, h))
			valid = false
		}
	}
	if !valid || !reHash.MatchString(redRaw) || len(greenRaw) == 0 {
		return fs, nil
	}
	if err := g.ready(); err != nil {
		return fs, err
	}
	red, err := g.resolve(redRaw)
	if err != nil {
		return fs, err
	}
	if red == "" {
		fs = append(fs, fmt.Sprintf(`report: section "Commits": RED commit %s is unknown to git`, redRaw))
	}
	for _, gh := range greenRaw {
		green, err := g.resolve(gh)
		if err != nil {
			return fs, err
		}
		if green == "" {
			fs = append(fs, fmt.Sprintf(`report: section "Commits": GREEN commit %s is unknown to git`, gh))
			continue
		}
		if red == "" {
			continue
		}
		anc := false
		if red != green {
			if anc, err = g.isAncestor(red, green); err != nil {
				return fs, err
			}
		}
		if !anc {
			fs = append(fs, fmt.Sprintf(`report: section "Commits": RED commit %s is not a strict ancestor of GREEN commit %s (the failing run must precede the implementation)`, redRaw, gh))
		}
	}
	return fs, nil
}

func requireOutput(fs *[]string, name string, s *section) {
	ok := false
	for _, b := range s.fenceBodies() {
		if b != "" {
			ok = true
		}
	}
	if !ok {
		*fs = append(*fs, fmt.Sprintf(`report: section %q: no recorded output (a fenced block with the run's output is required)`, name))
	}
}
