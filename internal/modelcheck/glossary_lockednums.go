package modelcheck

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// TASK-0096 L1: the locked numeric values that appear in the glossaries must
// equal AGENTS.md section 3. The expected values are read from AGENTS.md on
// every run (never copied into this file); the glossary side is read from the
// rows that state them. A row that no longer states its number, an AGENTS.md
// that no longer carries a value, or a row that no glossary defines, fails
// closed.
//
// Covered, because they appear in the glossaries: the exception budget (3 and
// 15), TTL (30 and 90 days), the emergency exception (72 hours), freshness
// (4 hours for a snapshot, 15 minutes for the revocation feed, also stated in
// the canonical Revocation row of every glossary), retention (3 years) and the
// number of gate outcomes (five, derived from the exit-code list). Not
// covered, because no glossary states them: clock skew (5 minutes). The
// Policy bundle row's 90 and 180 days are not locked values in section 3.

type lockedValues struct {
	budgetCritical, budgetTotal, ttlCritical, ttlOther int
	emergencyHours, snapshotHours, revocationMinutes   int
	retentionYears, outcomes                           int
}

var (
	lockBudgetRe    = regexp.MustCompile(`exception budget ≤(\d+) active Critical/KEV and ≤(\d+) total`)
	lockTTLRe       = regexp.MustCompile(`TTL (\d+)d Critical/KEV, (\d+)d otherwise`)
	lockEmergencyRe = regexp.MustCompile(`emergency exceptions ≤(\d+)h`)
	lockFreshRe     = regexp.MustCompile(`snapshot freshness (\d+)h, revocation feed (\d+) min`)
	lockRetainRe    = regexp.MustCompile(`evidence retention (\d+) years`)
	lockOutcomeRe   = regexp.MustCompile("`([A-Z][A-Z_]+) (\\d+)`")
)

const (
	lockedMarker   = "Locked numeric values"
	outcomesMarker = "Gate outcomes and exit codes are a versioned contract:"
)

func parseLockedValues(agents []byte) (lockedValues, []error) {
	var v lockedValues
	var errs []error
	text := string(agents)
	i := strings.Index(text, lockedMarker)
	if i < 0 {
		return v, []error{fmt.Errorf("AGENTS.md: no %q paragraph (section 3): locked numbers cannot be pinned", lockedMarker)}
	}
	para := text[i:]
	if j := strings.Index(para, "\n\n"); j >= 0 {
		para = para[:j]
	}
	grab := func(re *regexp.Regexp, what string, dst ...*int) {
		m := re.FindStringSubmatch(para)
		if m == nil {
			errs = append(errs, fmt.Errorf("AGENTS.md section 3: cannot find %s in the locked numeric values", what))
			return
		}
		for k, d := range dst {
			*d, _ = strconv.Atoi(m[k+1])
		}
	}
	grab(lockBudgetRe, "the exception budget", &v.budgetCritical, &v.budgetTotal)
	grab(lockTTLRe, "the TTL values", &v.ttlCritical, &v.ttlOther)
	grab(lockEmergencyRe, "the emergency exception limit", &v.emergencyHours)
	grab(lockFreshRe, "snapshot freshness and the revocation feed", &v.snapshotHours, &v.revocationMinutes)
	grab(lockRetainRe, "evidence retention", &v.retentionYears)
	if k := strings.Index(text, outcomesMarker); k < 0 {
		errs = append(errs, fmt.Errorf("AGENTS.md section 3: cannot find the gate outcome list (%q)", outcomesMarker))
	} else {
		line := text[k:]
		if e := strings.Index(line, "\n"); e >= 0 {
			line = line[:e]
		}
		v.outcomes = len(lockOutcomeRe.FindAllString(line, -1))
		if v.outcomes == 0 {
			errs = append(errs, fmt.Errorf("AGENTS.md section 3: the gate outcome list holds no `NAME code` pairs"))
		}
	}
	return v, errs
}

var numberWords = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	"eleven": 11, "twelve": 12, "fifteen": 15, "twenty": 20, "thirty": 30, "forty": 40, "sixty": 60, "ninety": 90,
}

func parseNumber(s string) (int, bool) {
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	n, ok := numberWords[strings.ToLower(s)]
	return n, ok
}

// lockRule says where a locked number is stated in a glossary: the row (by
// term, in the named table), the pattern whose one capture is the number, and
// the expected value.
type lockRule struct {
	table, term, label string
	re                 *regexp.Regexp
	want               func(lockedValues) int
}

var lockRules = []lockRule{
	{"Context terms", "Exception budget", "the active Critical or KEV cap", regexp.MustCompile(`at most ([\w-]+) active Critical or KEV`), func(v lockedValues) int { return v.budgetCritical }},
	{"Context terms", "Exception budget", "the total active cap", regexp.MustCompile(`at most ([\w-]+) active in total`), func(v lockedValues) int { return v.budgetTotal }},
	{"Context terms", "TTL", "the Critical or KEV lifetime in days", regexp.MustCompile(`([\w-]+) days for Critical or KEV`), func(v lockedValues) int { return v.ttlCritical }},
	{"Context terms", "TTL", "the other lifetime in days", regexp.MustCompile(`([\w-]+) days for High and below`), func(v lockedValues) int { return v.ttlOther }},
	{"Context terms", "Emergency exception", "the limit in hours", regexp.MustCompile(`at most ([\w-]+) hours`), func(v lockedValues) int { return v.emergencyHours }},
	{"Context terms", "Freshness", "the snapshot bound in hours", regexp.MustCompile(`([\w-]+) hours? for a snapshot`), func(v lockedValues) int { return v.snapshotHours }},
	{"Context terms", "Freshness", "the revocation feed bound in minutes", regexp.MustCompile(`([\w-]+) minutes? for the revocation feed`), func(v lockedValues) int { return v.revocationMinutes }},
	{"Context terms", "Retention", "the retention in years", regexp.MustCompile(`([\w-]+) years`), func(v lockedValues) int { return v.retentionYears }},
	{"Context terms", "Outcome", "the number of outcomes", regexp.MustCompile(`exactly ([\w-]+)`), func(v lockedValues) int { return v.outcomes }},
	{"Canonical terms", "Revocation", "the freshness bound in minutes", regexp.MustCompile(`\(([\w-]+) minutes\)`), func(v lockedValues) int { return v.revocationMinutes }},
}

// CheckLockedNumbers compares the locked numbers stated in the glossary files
// (keyed by repository path) with AGENTS.md section 3. It returns every
// disagreement; an empty result means they agree.
func CheckLockedNumbers(files map[string][]byte, agents []byte) []error {
	vals, errs := parseLockedValues(agents)
	if len(errs) > 0 {
		return errs
	}
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, r := range lockRules {
		want := r.want(vals)
		defCol := "Definition"
		if r.table == "Canonical terms" {
			defCol = "Definition (canonical)"
		}
		found := 0
		for _, p := range paths {
			t, n := sectionTable(files[p], r.table)
			if n != 1 {
				continue
			}
			ti, di := t.Col("Term"), t.Col(defCol)
			if ti < 0 || di < 0 {
				continue
			}
			for _, row := range t.Rows {
				if !strings.EqualFold(NormalizeText(cell(row, ti)), r.term) {
					continue
				}
				found++
				m := r.re.FindStringSubmatch(NormalizeText(cell(row, di)))
				if m == nil {
					errs = append(errs, fmt.Errorf("%s: %s: no longer states %s (AGENTS.md section 3 locks %d); a locked number may not be dropped from its row", p, r.term, r.label, want))
					continue
				}
				got, ok := parseNumber(m[1])
				switch {
				case !ok:
					errs = append(errs, fmt.Errorf("%s: %s: %s is %q, which is not a number (AGENTS.md section 3 locks %d)", p, r.term, r.label, m[1], want))
				case got != want:
					errs = append(errs, fmt.Errorf("%s: %s: %s is %s but AGENTS.md section 3 locks %d", p, r.term, r.label, m[1], want))
				}
			}
		}
		if found == 0 {
			errs = append(errs, fmt.Errorf("no glossary defines %q in its %s table: %s is unpinned (AGENTS.md section 3 locks %d)", r.term, r.table, r.label, want))
		}
	}
	return errs
}
