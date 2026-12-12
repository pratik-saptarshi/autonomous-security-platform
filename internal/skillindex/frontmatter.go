package skillindex

import "strings"

// ParseFrontmatter parses the minimal YAML subset used by SKILL.md: a ---
// fenced block at the very start of the file with top-level "key: value"
// scalars (matching quotes stripped), folded (>) and literal (|) multi-line
// values, indented continuation lines, and full-line # comments. Anything
// malformed (no fence, no closing fence) reports ok=false; it never panics.
func ParseFrontmatter(b []byte) (map[string]string, bool) {
	kv, _, ok := parseFrontmatter(b)
	return kv, ok
}

func splitLines(s string) []string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSuffix(l, "\r")
	}
	return lines
}

func parseFrontmatter(b []byte) (kv map[string]string, body string, ok bool) {
	s := strings.TrimPrefix(string(b), "\xef\xbb\xbf")
	lines := splitLines(s)
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t") != "---" {
		return nil, s, false
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return nil, s, false
	}
	kv = map[string]string{}
	block := lines[1:end]
	for i := 0; i < len(block); i++ {
		line := block[i]
		if strings.TrimSpace(line) == "" || line[0] == ' ' || line[0] == '\t' {
			continue // blank, or stray indented line with no owning key
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Index(line, ":")
		if c <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:c])
		val := strings.TrimSpace(line[c+1:])
		// gather indented continuation lines (blank lines belong to a block)
		j := i + 1
		var cont []string
		for ; j < len(block); j++ {
			l := block[j]
			if strings.TrimSpace(l) == "" || l[0] == ' ' || l[0] == '\t' {
				cont = append(cont, strings.TrimSpace(l))
				continue
			}
			break
		}
		i = j - 1
		for len(cont) > 0 && cont[len(cont)-1] == "" {
			cont = cont[:len(cont)-1]
		}
		switch {
		case strings.HasPrefix(val, "|"):
			kv[key] = strings.Join(cont, "\n")
		case strings.HasPrefix(val, ">"):
			kv[key] = strings.Join(nonEmpty(cont), " ")
		default:
			parts := nonEmpty(cont)
			if val != "" {
				parts = append([]string{val}, parts...)
			}
			kv[key] = unquote(strings.Join(parts, " "))
		}
	}
	return kv, strings.Join(lines[end+1:], "\n"), true
}

func nonEmpty(in []string) []string {
	var out []string
	for _, s := range in {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

// firstHeadingLine returns the first non-empty line with leading # and spaces
// stripped, skipping bare fence lines.
func firstHeadingLine(text string) string {
	for _, l := range splitLines(text) {
		t := strings.TrimSpace(l)
		if t == "" || t == "---" {
			continue
		}
		t = strings.TrimSpace(strings.TrimLeft(t, "#"))
		if t != "" {
			return collapse(t)
		}
	}
	return ""
}

// describe derives description, frontmatter licence and presence from a SKILL.md.
func describe(content []byte) (desc, license string, hasFM bool) {
	kv, body, ok := parseFrontmatter(content)
	if !ok {
		return truncRunes(firstHeadingLine(body), maxManifestDesc), "", false
	}
	desc = collapse(kv["description"])
	if desc == "" {
		desc = firstHeadingLine(body)
	}
	return truncRunes(desc, maxManifestDesc), strings.TrimSpace(kv["license"]), true
}
