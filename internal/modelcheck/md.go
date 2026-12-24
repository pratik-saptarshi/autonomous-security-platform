package modelcheck

import (
	"strings"
)

// Table is one GitHub-style pipe table together with the text of the nearest
// preceding heading. These readers are shared by the model evals (TASK-0079
// context coverage, TASK-0080 glossary completeness).
type Table struct {
	Heading string
	Header  []string
	Rows    [][]string
	// SepCells is the cell count of the separator row under the header.
	SepCells int
	// first and last are the zero-based line indexes of the header line and
	// of the last row (or the separator when there are no rows), in the text
	// split on "\n" after CRLF normalisation. checkStructure uses them to tell
	// pipe lines inside a recognised table from stray ones.
	first, last int
}

// Col returns the index of the named header column, or -1.
func (t Table) Col(name string) int {
	for i, h := range t.Header {
		if h == name {
			return i
		}
	}
	return -1
}

func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	cells := strings.Split(line, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

func isSeparator(line string) bool {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return false
	}
	for _, c := range splitRow(line) {
		c = strings.Trim(c, ":")
		if len(c) < 3 || strings.Trim(c, "-") != "" {
			return false
		}
	}
	return true
}

func isFence(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "```")
}

// ParseTables returns every pipe table outside fenced code blocks. Rows are
// padded or cut to the header width; a row of the wrong width is kept as-is
// so the caller can reject it.
func ParseTables(src []byte) []Table {
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	var out []Table
	heading := ""
	inFence := false
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if isFence(l) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(l, "#") {
			heading = strings.TrimSpace(strings.TrimLeft(l, "#"))
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(l), "|") && i+1 < len(lines) && isSeparator(lines[i+1]) {
			t := Table{Heading: heading, Header: splitRow(l), SepCells: len(splitRow(lines[i+1])), first: i}
			i += 2
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
				t.Rows = append(t.Rows, splitRow(lines[i]))
			}
			i--
			t.last = i
			out = append(out, t)
		}
	}
	return out
}

// TableUnder returns the first table whose nearest heading is exactly heading.
func TableUnder(src []byte, heading string) (Table, bool) {
	for _, t := range ParseTables(src) {
		if t.Heading == heading {
			return t, true
		}
	}
	return Table{}, false
}

// CodeBlocks returns the bodies of fenced blocks whose info string is lang,
// restricted to blocks that appear under the given heading (empty = anywhere).
func CodeBlocks(src []byte, lang, heading string) []string {
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	var out []string
	cur := ""
	inFence := false
	match := false
	var body []string
	for _, l := range lines {
		if isFence(l) {
			if !inFence {
				inFence = true
				info := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "```"))
				match = info == lang && (heading == "" || cur == heading)
				body = nil
			} else {
				if match {
					out = append(out, strings.Join(body, "\n"))
				}
				inFence, match = false, false
			}
			continue
		}
		if inFence {
			body = append(body, l)
			continue
		}
		if strings.HasPrefix(l, "#") {
			cur = strings.TrimSpace(strings.TrimLeft(l, "#"))
		}
	}
	return out
}
