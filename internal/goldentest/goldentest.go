package goldentest

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

var updateGolden = flag.Bool("update-golden", false,
	"rewrite golden files instead of comparing (also requires ASP_GOLDEN_UPDATE=1; refused when CI is set)")

// T is the subset of testing.TB the harness needs.
type T interface {
	Helper()
	Logf(format string, args ...any)
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// VolatileFields lists the keys stripped (at any depth) in canonicalizing mode.
var VolatileFields = []string{"timestamp", "generated_at", "created_at", "updated_at"}

const maxDepth = 256

// CheckUpdate reports whether update mode is active. Update needs the flag AND
// ASP_GOLDEN_UPDATE=1, and is refused if CI or GITHUB_ACTIONS is set to any
// value, the empty string included (existence, not content, is what counts).
func CheckUpdate(flagSet bool, lookup func(string) (string, bool)) (bool, error) {
	if !flagSet {
		return false, nil
	}
	for _, name := range []string{"CI", "GITHUB_ACTIONS"} {
		if _, set := lookup(name); set {
			return false, errors.New("golden update refused: CI environment detected (CI/GITHUB_ACTIONS is set); update goldens locally and commit the result")
		}
	}
	if v, ok := lookup("ASP_GOLDEN_UPDATE"); !ok || v != "1" {
		return false, errors.New("golden update refused: -update-golden also requires ASP_GOLDEN_UPDATE=1")
	}
	return true, nil
}

// parse decodes exactly one JSON value, rejecting duplicate keys and trailing data.
func parse(data []byte) (any, error) {
	if err := checkStrings(data); err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := parseValue(dec, 0)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("trailing data after JSON value")
	}
	return v, nil
}

func parseValue(dec *json.Decoder, depth int) (any, error) {
	if depth >= maxDepth {
		return nil, errors.New("JSON nesting too deep")
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	d, ok := tok.(json.Delim)
	if !ok {
		return tok, nil
	}
	switch d {
	case '{':
		m := map[string]any{}
		for dec.More() {
			kt, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key := kt.(string)
			if _, dup := m[key]; dup {
				return nil, fmt.Errorf("duplicate key %q", key)
			}
			if m[key], err = parseValue(dec, depth+1); err != nil {
				return nil, err
			}
		}
		_, err := dec.Token()
		return m, err
	case '[':
		s := []any{}
		for dec.More() {
			e, err := parseValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			s = append(s, e)
		}
		_, err := dec.Token()
		return s, err
	}
	return nil, fmt.Errorf("unexpected delimiter %q", d)
}

func strip(v any, set map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if set[k] {
				delete(x, k)
			} else {
				strip(e, set)
			}
		}
	case []any:
		for _, e := range x {
			strip(e, set)
		}
	}
}

func parseStripped(data []byte, stripKeys []string) (any, error) {
	v, err := parse(data)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, k := range stripKeys {
		set[k] = true
	}
	strip(v, set)
	return v, nil
}

// Canonicalize returns data in canonical form: volatile keys removed, keys
// sorted, two-space indent, trailing newline.
func Canonicalize(data []byte, stripKeys []string) ([]byte, error) {
	v, err := parseStripped(data, stripKeys)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf) // map keys are emitted sorted
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DiffCanonical compares two JSON documents canonically. It returns "" when
// equal, otherwise the differing field paths followed by a unified diff of the
// canonical forms. An error means an input is not valid canonicalizable JSON.
func DiffCanonical(want, got []byte, stripKeys []string) (string, error) {
	wv, err := parseStripped(want, stripKeys)
	if err != nil {
		return "", fmt.Errorf("golden: %w", err)
	}
	gv, err := parseStripped(got, stripKeys)
	if err != nil {
		return "", fmt.Errorf("got: %w", err)
	}
	var paths []string
	diffValues("$", wv, gv, &paths)
	wc, _ := Canonicalize(want, stripKeys)
	gc, _ := Canonicalize(got, stripKeys)
	if len(paths) == 0 {
		if bytes.Equal(wc, gc) {
			return "", nil
		}
		paths = []string{"$: canonical forms differ"} // safety net: never report equal when canonical bytes differ
	}
	return "differing fields:\n  " + strings.Join(paths, "\n  ") + "\n" +
		unifiedDiff("golden (canonical)", "got (canonical)", wc, gc), nil
}

func show(v any) string {
	b, _ := json.Marshal(v)
	if len(b) > 80 {
		return string(b[:77]) + "..."
	}
	return string(b)
}

func diffValues(path string, w, g any, out *[]string) {
	switch wv := w.(type) {
	case map[string]any:
		gv, ok := g.(map[string]any)
		if !ok {
			break
		}
		keys := map[string]bool{}
		for k := range wv {
			keys[k] = true
		}
		for k := range gv {
			keys[k] = true
		}
		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		for _, k := range sorted {
			p := path + "." + k
			we, wok := wv[k]
			ge, gok := gv[k]
			switch {
			case !wok:
				*out = append(*out, p+": unexpected in got: "+show(ge))
			case !gok:
				*out = append(*out, p+": missing in got (golden has "+show(we)+")")
			default:
				diffValues(p, we, ge, out)
			}
		}
		return
	case []any:
		gv, ok := g.([]any)
		if !ok {
			break
		}
		if len(wv) != len(gv) {
			*out = append(*out, fmt.Sprintf("%s: length want %d, got %d", path, len(wv), len(gv)))
		}
		for i := 0; i < len(wv) && i < len(gv); i++ {
			diffValues(fmt.Sprintf("%s[%d]", path, i), wv[i], gv[i], out)
		}
		return
	default:
		if fmt.Sprintf("%T:%v", w, w) == fmt.Sprintf("%T:%v", g, g) {
			return
		}
	}
	*out = append(*out, fmt.Sprintf("%s: want %s, got %s", path, show(w), show(g)))
}

// DiffExact compares raw bytes. It returns "" when identical, otherwise the
// first differing byte offset and a unified diff.
func DiffExact(name string, want, got []byte) string {
	if bytes.Equal(want, got) {
		return ""
	}
	off := 0
	for off < len(want) && off < len(got) && want[off] == got[off] {
		off++
	}
	return fmt.Sprintf("first difference at byte %d (golden %d bytes, got %d bytes)\n", off, len(want), len(got)) +
		unifiedDiff(name, "got", want, got)
}

// splitLines splits after each \n, keeping the terminator on the line.
func splitLines(b []byte) []string {
	var lines []string
	for len(b) > 0 {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			lines = append(lines, string(b))
			break
		}
		lines = append(lines, string(b[:i+1]))
		b = b[i+1:]
	}
	return lines
}

type op struct {
	kind byte // ' ', '-', '+'
	text string
}

func diffOps(a, b []string) []op {
	n, m := len(a), len(b)
	if n*m > maxLCSCells { // too large for the LCS table: report a whole replacement
		ops := make([]op, 0, n+m)
		for _, l := range a {
			ops = append(ops, op{'-', l})
		}
		for _, l := range b {
			ops = append(ops, op{'+', l})
		}
		return ops
	}
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var ops []op
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			ops = append(ops, op{' ', a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			ops = append(ops, op{'-', a[i]})
			i++
		default:
			ops = append(ops, op{'+', b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, op{'-', a[i]})
	}
	for ; j < m; j++ {
		ops = append(ops, op{'+', b[j]})
	}
	return ops
}

const ctxLines = 3

// maxLCSCells bounds the LCS table (~32 MiB of ints).
const maxLCSCells = 4_000_000

func unifiedDiff(wantName, gotName string, want, got []byte) string {
	ops := diffOps(splitLines(want), splitLines(got))
	var sb strings.Builder
	fmt.Fprintf(&sb, "--- %s\n+++ %s\n", wantName, gotName)
	// oldBefore[i], newBefore[i]: lines consumed from each side before ops[i]
	oldBefore := make([]int, len(ops)+1)
	newBefore := make([]int, len(ops)+1)
	for i, o := range ops {
		oldBefore[i+1], newBefore[i+1] = oldBefore[i], newBefore[i]
		if o.kind != '+' {
			oldBefore[i+1]++
		}
		if o.kind != '-' {
			newBefore[i+1]++
		}
	}
	i := 0
	for i < len(ops) {
		if ops[i].kind == ' ' {
			i++
			continue
		}
		start := max(0, i-ctxLines)
		last, j := i, i
		for j < len(ops) && j-last <= 2*ctxLines {
			if ops[j].kind != ' ' {
				last = j
			}
			j++
		}
		end := min(len(ops), last+ctxLines+1)
		oc, nc := oldBefore[end]-oldBefore[start], newBefore[end]-newBefore[start]
		os_, ns := oldBefore[start]+1, newBefore[start]+1
		if oc == 0 {
			os_--
		}
		if nc == 0 {
			ns--
		}
		fmt.Fprintf(&sb, "@@ -%d,%d +%d,%d @@\n", os_, oc, ns, nc)
		for _, o := range ops[start:end] {
			sb.WriteByte(o.kind)
			sb.WriteString(o.text)
			if !strings.HasSuffix(o.text, "\n") {
				sb.WriteString("\n\\ No newline at end of file\n")
			}
		}
		i = end
	}
	return sb.String()
}

// CompareCanonical compares got against the golden file in canonicalizing mode.
func CompareCanonical(t T, goldenPath string, got []byte) {
	t.Helper()
	compare(t, goldenPath, got, false, *updateGolden, os.LookupEnv)
}

// CompareByteExact compares got against the golden file as raw bytes.
func CompareByteExact(t T, goldenPath string, got []byte) {
	t.Helper()
	compare(t, goldenPath, got, true, *updateGolden, os.LookupEnv)
}

func compare(t T, goldenPath string, got []byte, exact, update bool, lookup func(string) (string, bool)) {
	t.Helper()
	if err := checkPath(goldenPath); err != nil {
		t.Fatalf("%v", err)
		return
	}
	upd, err := CheckUpdate(update, lookup)
	if err != nil {
		t.Fatalf("%s: %v", goldenPath, err)
		return
	}
	if upd {
		out := got
		if !exact {
			if out, err = Canonicalize(got, VolatileFields); err != nil {
				t.Fatalf("%s: cannot canonicalize output for update: %v", goldenPath, err)
				return
			}
		}
		if err := writeAtomic(goldenPath, out); err != nil {
			t.Fatalf("%s: update failed: %v", goldenPath, err)
			return
		}
		t.Logf("golden updated: %s (%d bytes)", goldenPath, len(out))
		return
	}
	want, err := readGolden(goldenPath)
	if err != nil {
		t.Fatalf("cannot read golden %s: %v (run with -update-golden and ASP_GOLDEN_UPDATE=1 locally to create it)", goldenPath, err)
		return
	}
	if exact {
		if d := DiffExact(goldenPath, want, got); d != "" {
			t.Errorf("byte-exact golden mismatch for %s:\n%s", goldenPath, d)
		}
		return
	}
	d, err := DiffCanonical(want, got, VolatileFields)
	if err != nil {
		t.Errorf("golden %s: %v", goldenPath, err)
		return
	}
	if d != "" {
		t.Errorf("golden mismatch for %s:\n%s", goldenPath, d)
	}
}

// checkStrings rejects input that encoding/json would silently repair: invalid
// UTF-8 and lone or misordered surrogate escapes (both become U+FFFD there, so
// distinct inputs could compare equal).
func checkStrings(data []byte) error {
	if !utf8.Valid(data) {
		return errors.New("invalid UTF-8 in input")
	}
	inStr := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if !inStr {
			inStr = c == '"'
			continue
		}
		switch c {
		case '"':
			inStr = false
		case '\\':
			i++
			if i < len(data) && data[i] == 'u' {
				r, ok := hex4(data, i+1)
				if !ok {
					return nil // malformed escape: the JSON decoder reports it
				}
				i += 4
				switch {
				case r >= 0xD800 && r < 0xDC00:
					r2, ok2 := uint32(0), false
					if i+2 < len(data) && data[i+1] == '\\' && data[i+2] == 'u' {
						r2, ok2 = hex4(data, i+3)
					}
					if !ok2 || r2 < 0xDC00 || r2 > 0xDFFF {
						return errors.New("lone surrogate escape in input")
					}
					i += 6
				case r >= 0xDC00 && r <= 0xDFFF:
					return errors.New("lone surrogate escape in input")
				}
			}
		}
	}
	return nil
}

func hex4(b []byte, i int) (uint32, bool) {
	if i+4 > len(b) {
		return 0, false
	}
	var r uint32
	for _, c := range b[i : i+4] {
		switch {
		case c >= '0' && c <= '9':
			r = r<<4 | uint32(c-'0')
		case c >= 'a' && c <= 'f':
			r = r<<4 | uint32(c-'a'+10)
		case c >= 'A' && c <= 'F':
			r = r<<4 | uint32(c-'A'+10)
		default:
			return 0, false
		}
	}
	return r, true
}

// checkPath confines a golden path to the working tree: relative, no ".."
// escape after Clean, and no symlink in any existing component. Applied to
// both reads and updates.
func checkPath(p string) error {
	if p == "" || filepath.IsAbs(p) {
		return fmt.Errorf("golden path %q refused: must be a non-empty relative path", p)
	}
	c := filepath.Clean(p)
	if c == ".." || strings.HasPrefix(c, ".."+string(filepath.Separator)) {
		return fmt.Errorf("golden path %q refused: escapes the working directory", p)
	}
	if c != p {
		// The kernel would resolve an unclean path (e.g. link/../x) through symlinks
		// that the cleaned form never visits, so only already-clean paths are allowed.
		return fmt.Errorf("golden path %q refused: not in clean form (want %q)", p, c)
	}
	cur := ""
	for _, part := range strings.Split(c, string(filepath.Separator)) {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return nil // remaining components do not exist yet
			}
			return fmt.Errorf("golden path %q refused: %v", p, err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("golden path %q refused: %q is a symlink", p, cur)
		}
	}
	return nil
}

// readGolden reads a validated path through an os.Root on ".", so the kernel
// refuses any resolution that leaves the working directory.
func readGolden(path string) ([]byte, error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// renameFile is swapped by tests to simulate a failed final step of an update.
var renameFile = os.Rename

// writeAtomic writes data to a temp file beside path and renames it into
// place, so a failure leaves the original golden untouched. It never creates
// directories: a missing parent is an error. The result keeps the original
// golden's permission bits, or 0644 for a new golden. Temp-file creation goes
// through an os.Root on "."; the final rename (os.Root has no Rename in Go
// 1.24) is path-based, which is the residual TOCTOU window.
func writeAtomic(path string, data []byte) (err error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer root.Close()
	mode := os.FileMode(0o644)
	if fi, lerr := root.Lstat(path); lerr == nil {
		mode = fi.Mode().Perm()
	} else if !os.IsNotExist(lerr) {
		return lerr
	}
	var f *os.File
	var tmp string
	for i := 0; ; i++ {
		var rb [8]byte
		if _, err = rand.Read(rb[:]); err != nil {
			return err
		}
		tmp = filepath.Join(filepath.Dir(path), ".golden-"+hex.EncodeToString(rb[:])+".tmp")
		f, err = root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			break
		}
		if !os.IsExist(err) || i > 8 {
			return err
		}
	}
	defer func() {
		if err != nil {
			f.Close()
			root.Remove(tmp)
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Chmod(mode); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return renameFile(tmp, path)
}
