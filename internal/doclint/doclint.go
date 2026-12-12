// Package doclint checks that relative links and heading anchors in
// README.md, AGENTS.md (both required) and docs/**/*.md resolve. It is deliberately small:
// inline links, images and reference definitions outside code are checked;
// external schemes are not fetched; Setext headings and raw HTML anchors are
// not understood (a link to one reports "anchor not found").
package doclint

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// MaxFileBytes caps every Markdown file read.
const MaxFileBytes = 4 << 20

var (
	inlineLink = regexp.MustCompile(`!?\[[^\]]*\]\(([^)]*)\)`)
	refDef     = regexp.MustCompile(`^ {0,3}\[([^\]]+)\]:\s+(\S+)`)
	atxHeading = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)[ \t]*#*[ \t]*$`)
	fence      = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	scheme     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	mdLink     = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	htmlTag    = regexp.MustCompile(`<[^>]*>`)
)

type checker struct {
	root  string
	fails []string
	slugs map[string]map[string]bool // repo-relative md path -> set of anchors
}

func (c *checker) fail(f string, a ...any) { c.fails = append(c.fails, fmt.Sprintf(f, a...)) }

// chain Lstats rel (slash-separated, below root) one component at a time and
// refuses a symlink anywhere on it, the last component included.
func (c *checker) chain(rel string) (fs.FileInfo, error) {
	cur := c.root
	var fi fs.FileInfo
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		cur = filepath.Join(cur, p)
		var err error
		if fi, err = os.Lstat(cur); err != nil {
			return nil, err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("path component %s is a symlink (not allowed)", strings.Join(parts[:i+1], "/"))
		}
		if i < len(parts)-1 && !fi.IsDir() {
			return nil, fmt.Errorf("path component %s is not a directory", strings.Join(parts[:i+1], "/"))
		}
	}
	return fi, nil
}

func (c *checker) read(rel string) ([]byte, error) {
	fi, err := c.chain(rel)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file")
	}
	if fi.Size() > MaxFileBytes {
		return nil, fmt.Errorf("too large (%d bytes, max %d)", fi.Size(), MaxFileBytes)
	}
	return os.ReadFile(filepath.Join(c.root, filepath.FromSlash(rel)))
}

// slugOf follows GitHub's heading-anchor rule closely enough for this repo.
func slugOf(h string) string {
	h = mdLink.ReplaceAllString(h, "$1")
	h = htmlTag.ReplaceAllString(h, "")
	h = strings.ReplaceAll(h, "`", "")
	var b strings.Builder
	for _, r := range strings.ToLower(h) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

type line struct {
	n    int
	text string
}

// prose returns the lines of a document outside fenced code.
func prose(data []byte) []line {
	var out []line
	var open string
	for i, l := range strings.Split(string(data), "\n") {
		l = strings.TrimSuffix(l, "\r")
		if m := fence.FindStringSubmatch(l); m != nil {
			if open == "" {
				open = m[1]
				continue
			}
			if m[1][0] == open[0] && len(m[1]) >= len(open) {
				open = ""
				continue
			}
		}
		if open == "" {
			out = append(out, line{i + 1, l})
		}
	}
	return out
}

func (c *checker) anchors(rel string) (map[string]bool, error) {
	if s, ok := c.slugs[rel]; ok {
		return s, nil
	}
	data, err := c.read(rel)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	seen := map[string]int{}
	for _, l := range prose(data) {
		m := atxHeading.FindStringSubmatch(l.text)
		if m == nil {
			continue
		}
		s := slugOf(m[1])
		n := seen[s]
		seen[s]++
		if n > 0 {
			s = fmt.Sprintf("%s-%d", s, n)
		}
		set[s] = true
	}
	c.slugs[rel] = set
	return set, nil
}

// stripCodeSpans removes inline code spans: a run of n backticks up to the next
// run of exactly n. An unclosed run is left as text.
func stripCodeSpans(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '`' {
			b.WriteByte(s[i])
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] == '`' {
			j++
		}
		n := j - i
		end := -1
		for k := j; k < len(s); {
			if s[k] != '`' {
				k++
				continue
			}
			m := k
			for m < len(s) && s[m] == '`' {
				m++
			}
			if m-k == n {
				end = m
				break
			}
			k = m
		}
		if end < 0 {
			b.WriteString(s[i:j])
			i = j
			continue
		}
		i = end
	}
	return b.String()
}

// destination extracts the link destination from the text inside (...).
func destination(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "<") {
		if i := strings.Index(s, ">"); i > 0 {
			return s[1:i]
		}
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}

func (c *checker) checkLink(file string, n int, raw string) {
	at := fmt.Sprintf("%s:%d: %s", file, n, raw)
	if raw == "" {
		c.fail("%s:%d: empty link destination", file, n)
		return
	}
	if scheme.MatchString(raw) {
		return
	}
	if strings.HasPrefix(raw, "/") {
		c.fail("%s: absolute path link not allowed (use a path relative to this file)", at)
		return
	}
	p, frag, _ := strings.Cut(raw, "#")
	p, _, _ = strings.Cut(p, "?")
	dp, err := url.PathUnescape(p)
	if err == nil {
		frag, err = url.PathUnescape(frag)
	}
	if err != nil {
		c.fail("%s: invalid percent-encoding", at)
		return
	}
	target := file
	if dp != "" {
		target = path.Join(path.Dir(file), dp)
	}
	if target == ".." || strings.HasPrefix(target, "../") {
		c.fail("%s: link escapes the repository root", at)
		return
	}
	if target == "." {
		return // the repository root itself
	}
	fi, err := c.chain(target)
	if err != nil {
		if os.IsNotExist(err) {
			c.fail("%s: link target does not exist", at)
		} else {
			c.fail("%s: %v", at, err)
		}
		return
	}
	if frag == "" || fi.IsDir() || !strings.HasSuffix(strings.ToLower(target), ".md") {
		return
	}
	set, err := c.anchors(target)
	if err != nil {
		c.fail("%s: cannot read %s: %v", at, target, err)
		return
	}
	if !set[frag] {
		c.fail("%s: anchor not found in %s", at, target)
	}
}

func (c *checker) checkFile(rel string) {
	data, err := c.read(rel)
	if err != nil {
		c.fail("%s: %v", rel, err)
		return
	}
	for _, l := range prose(data) {
		if m := refDef.FindStringSubmatch(l.text); m != nil && !strings.HasPrefix(m[1], "^") {
			c.checkLink(rel, l.n, destination(m[2]))
			continue
		}
		text := stripCodeSpans(l.text)
		for _, m := range inlineLink.FindAllStringSubmatch(text, -1) {
			c.checkLink(rel, l.n, destination(m[1]))
		}
	}
}

// Check lints README.md, AGENTS.md and docs/**/*.md below root and returns the
// failures. Anything unreadable, symlinked or missing is a failure, never a skip.
func Check(root string) []string {
	if root == "" {
		return []string{"empty root (refusing to read it as the current directory)"}
	}
	c := &checker{root: root, slugs: map[string]map[string]bool{}}
	var files []string
	for _, f := range []string{"README.md", "AGENTS.md"} {
		if _, err := os.Lstat(filepath.Join(root, f)); err != nil {
			c.fail("%s: required file is missing or unreadable: %v", f, err)
			continue
		}
		files = append(files, f)
	}
	if fi, err := c.chain("docs"); err != nil {
		if os.IsNotExist(err) {
			c.fail("docs: directory does not exist")
		} else {
			c.fail("docs: %v", err)
		}
	} else if !fi.IsDir() {
		c.fail("docs: not a directory")
	} else {
		err := filepath.WalkDir(filepath.Join(root, "docs"), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				c.fail("%s: %v", p, err)
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if d.Type()&fs.ModeSymlink != 0 {
				c.fail("%s: symlink not allowed", rel)
				return nil
			}
			if d.Type().IsRegular() && strings.HasSuffix(strings.ToLower(rel), ".md") {
				files = append(files, rel)
			}
			return nil
		})
		if err != nil {
			c.fail("docs: %v", err)
		}
	}
	if len(files) == 0 {
		c.fail("no markdown files found to check")
	}
	sort.Strings(files)
	for _, f := range files {
		c.checkFile(f)
	}
	return c.fails
}

// Run is the CLI entry point: 0 ok, 1 failures, 2 usage.
func Run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("doclint", flag.ContinueOnError)
	fl.SetOutput(stderr)
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil || fl.NArg() != 0 || *root == "" {
		fmt.Fprintln(stderr, "usage: doclint [-root DIR]")
		return 2
	}
	fails := Check(*root)
	if len(fails) == 0 {
		fmt.Fprintln(stdout, "doclint: ok")
		return 0
	}
	for _, f := range fails {
		fmt.Fprintf(stderr, "FAIL: %s\n", f)
	}
	fmt.Fprintf(stderr, "doclint: %d failure(s)\n", len(fails))
	return 1
}
