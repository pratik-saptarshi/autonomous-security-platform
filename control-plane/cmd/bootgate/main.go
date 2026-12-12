// Command bootgate is the fail-closed boot and scan gate for CI (TASK-0006).
//
//	bootgate boot SPEC...                 first failing check prints "FAIL: NAME: reason" and exits 1
//	    SPEC = blob:NAME=PATH             PATH must be a non-empty regular file, no symlink on the path
//	         | skip:NAME                  a check that did not run: prints SKIP, never PASS, and blocks
//	bootgate scan -name N -out FILE [-timeout D] -- CMD [ARG...]
//	                                      run a scanner; any error is a block, never a warning
//	bootgate aggregate REQUIRED... -- NAME=PASS|SKIP|FAIL...
//	                                      every required name must be PASS; SKIP and absence block
//	bootgate needs -required A,B -reported C [-env NEEDS]
//	                                      GitHub `needs` JSON from $NEEDS: required jobs must be `success`;
//	                                      reported-only jobs must be `success` but print SKIP, never PASS
//	bootgate notrun NAME PATH             prints SKIP (exit 0) while PATH is absent; FAIL if PATH exists
//
// Tokens on stdout: PASS, SKIP, FAIL (per check) and OK (whole gate passed).
// Exit codes: 0 pass, 1 blocked, 2 usage error. Nothing here ever turns missing,
// skipped or errored evidence into a pass.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const maxScanOutput = 64 << 20

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// clean makes untrusted text safe to print inside a token line: control characters
// (newline included) become visible escapes, so input can never start its own line.
func clean(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || r == ' ' || r == ' ' {
			fmt.Fprintf(&b, "\\u%04x", r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// line prints one token line; every string/error/Stringer argument is cleaned first.
func line(out io.Writer, format string, a ...any) {
	for i, v := range a {
		switch x := v.(type) {
		case string:
			a[i] = clean(x)
		case error:
			a[i] = clean(x.Error())
		case fmt.Stringer:
			a[i] = clean(x.String())
		}
	}
	fmt.Fprintf(out, format, a...)
}

func usage(errw io.Writer) int {
	fmt.Fprintln(errw, "usage: bootgate boot SPEC... | scan -name N -out FILE [-timeout D] -- CMD... | aggregate REQ... -- NAME=RESULT... | notrun NAME PATH")
	return 2
}

func run(args []string, out, errw io.Writer) int {
	if len(args) == 0 {
		return usage(errw)
	}
	switch args[0] {
	case "boot":
		return boot(args[1:], out)
	case "scan":
		return runScan(args[1:], out, errw)
	case "aggregate":
		return aggregate(args[1:], out)
	case "needs":
		return runNeeds(args[1:], out, errw)
	case "notrun":
		return notrun(args[1:], out, errw)
	}
	return usage(errw)
}

// lstatChain Lstats every component of p (from "/" or ".") and refuses a
// symlink at any position, the last included. It returns the final FileInfo.
func lstatChain(p string) (fs.FileInfo, error) {
	clean := filepath.Clean(p)
	var cur string
	rest := clean
	if filepath.IsAbs(clean) {
		cur = string(filepath.Separator)
		rest = strings.TrimPrefix(clean, cur)
	}
	var fi fs.FileInfo
	for _, c := range strings.Split(rest, string(filepath.Separator)) {
		if c == "" {
			continue
		}
		cur = filepath.Join(cur, c)
		var err error
		if fi, err = os.Lstat(cur); err != nil {
			return nil, err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("path component %s is a symlink (not allowed)", cur)
		}
	}
	if fi == nil {
		return nil, errors.New("empty path")
	}
	return fi, nil
}

func boot(specs []string, out io.Writer) int {
	if len(specs) == 0 {
		fmt.Fprintln(out, "FAIL: boot gate: no checks given (an empty gate proves nothing)")
		return 1
	}
	seen := map[string]bool{}
	skipped := 0
	for _, s := range specs {
		kind, rest, ok := strings.Cut(s, ":")
		if !ok || (kind != "blob" && kind != "skip") {
			line(out, "FAIL: %s: unknown check spec\n", s)
			return 1
		}
		name, path, hasPath := strings.Cut(rest, "=")
		if !nameRE.MatchString(name) {
			line(out, "FAIL: %s: invalid check name\n", name)
			return 1
		}
		if (kind == "blob") != hasPath {
			line(out, "FAIL: %s: malformed spec %s (want blob:NAME=PATH or skip:NAME)\n", name, quote(s))
			return 1
		}
		if seen[name] {
			line(out, "FAIL: %s: duplicate check name\n", name)
			return 1
		}
		seen[name] = true
		if kind == "skip" {
			line(out, "SKIP: %s: check did not run\n", name)
			skipped++
			continue
		}
		if err := checkBlob(path); err != nil {
			line(out, "FAIL: %s: %v\n", name, err)
			return 1
		}
		line(out, "PASS: %s\n", name)
	}
	if skipped > 0 {
		line(out, "FAIL: boot gate: %d required check(s) skipped; SKIP is not a pass\n", skipped)
		return 1
	}
	line(out, "OK: boot gate (%d checks)\n", len(specs))
	return 0
}

func checkBlob(path string) error {
	if path == "" {
		return errors.New("empty path")
	}
	fi, err := lstatChain(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return errors.New("required blob is missing: file does not exist")
	case err != nil:
		return err
	case !fi.Mode().IsRegular():
		return errors.New("not a regular file")
	case fi.Size() == 0:
		return errors.New("file is empty")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return errors.New("file is empty (whitespace only)")
	}
	return nil
}

func splitDashes(args []string) (before, after []string, found bool) {
	for i, a := range args {
		if a == "--" {
			return args[:i], args[i+1:], true
		}
	}
	return args, nil, false
}

func runScan(args []string, out, errw io.Writer) int {
	before, cmdArgs, found := splitDashes(args)
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(errw)
	name := fs.String("name", "", "check name")
	outPath := fs.String("out", "", "scanner output file (must not exist beforehand)")
	timeout := fs.Duration("timeout", 10*time.Minute, "scanner time limit")
	if err := fs.Parse(before); err != nil || fs.NArg() != 0 || !found || len(cmdArgs) == 0 || *outPath == "" || *timeout <= 0 {
		return usage(errw)
	}
	if !nameRE.MatchString(*name) {
		return usage(errw)
	}
	block := func(f string, a ...any) int {
		line(out, "FAIL: %s: %s\n", *name, fmt.Sprintf(f, a...))
		return 1
	}
	// a leftover file must never pass for fresh scanner output
	if _, err := lstatChain(*outPath); err == nil {
		return block("output path already exists (refusing stale output)")
	} else if !errors.Is(err, os.ErrNotExist) {
		return block("output path: %v", err)
	}
	if d := filepath.Dir(*outPath); d != "." {
		if _, err := lstatChain(d); err != nil {
			return block("output directory: %v", err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
	cmd.Stdout, cmd.Stderr = errw, errw
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return block("scanner did not start: %v", err)
	}
	err := cmd.Wait()
	switch {
	case ctx.Err() != nil:
		return block("scanner timed out after %s", *timeout)
	case err != nil:
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			if ee.ExitCode() < 0 {
				return block("scanner terminated by signal (%s)", ee.ProcessState)
			}
			return block("scanner exited with status %d", ee.ExitCode())
		}
		return block("scanner failed: %v", err)
	}
	fi, err := lstatChain(*outPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return block("scanner reported success but produced no output file")
	case err != nil:
		return block("output: %v", err)
	case !fi.Mode().IsRegular():
		return block("output is not a regular file")
	case fi.Size() == 0:
		return block("output is empty")
	case fi.Size() > maxScanOutput:
		return block("output too large (%d bytes)", fi.Size())
	}
	b, err := os.ReadFile(*outPath)
	if err != nil {
		return block("cannot read output: %v", err)
	}
	if !json.Valid(b) {
		return block("output is unparsable (not valid JSON)")
	}
	if t := strings.TrimSpace(string(b)); t[0] != '{' && t[0] != '[' {
		return block("output is valid JSON but not a JSON object or array")
	}
	line(out, "PASS: %s (scanner completed with parseable output; findings are not evaluated here)\n", *name)
	return 0
}

func aggregate(args []string, out io.Writer) int {
	req, results, found := splitDashes(args)
	if !found {
		fmt.Fprintln(out, `FAIL: aggregate: missing "--" separator between required names and results`)
		return 1
	}
	if len(req) == 0 {
		fmt.Fprintln(out, "FAIL: aggregate: no required checks named (an empty requirement proves nothing)")
		return 1
	}
	got := map[string][]string{}
	for _, r := range results {
		n, v, ok := strings.Cut(r, "=")
		if !ok || !nameRE.MatchString(n) {
			line(out, "FAIL: %s: malformed result (want NAME=PASS|SKIP|FAIL)\n", shorten(r))
			return 1
		}
		// every supplied value must be exactly PASS, SKIP or FAIL, required name or not
		if !validResult(v) {
			line(out, "FAIL: %s: unrecognised result %s\n", n, quote(v))
			return 1
		}
		got[n] = append(got[n], v)
	}
	bad := 0
	done := map[string]bool{}
	for _, n := range req {
		if !nameRE.MatchString(n) {
			line(out, "FAIL: %s: invalid check name\n", n)
			return 1
		}
		if done[n] {
			continue
		}
		done[n] = true
		vals := got[n]
		var why string
		switch {
		case len(vals) == 0:
			why = "no result (a check that did not report counts as failed)"
		case has(vals, "SKIP"):
			why = "skipped (SKIP never satisfies a required check)"
		case has(vals, "FAIL"):
			why = "reported FAIL"
		case !allPass(vals):
			why = "result is not PASS" // unreachable while validResult guards the input; kept so a gap still blocks
		}
		if why != "" {
			line(out, "FAIL: %s: %s\n", n, why)
			bad++
		} else {
			line(out, "PASS: %s\n", n)
		}
	}
	if bad > 0 {
		return 1
	}
	line(out, "OK: aggregate (%d required checks passed)\n", len(done))
	return 0
}

func has(vs []string, w string) bool {
	for _, v := range vs {
		if v == w {
			return true
		}
	}
	return false
}

func validResult(v string) bool { return v == "PASS" || v == "SKIP" || v == "FAIL" }

func allPass(vs []string) bool {
	for _, v := range vs {
		if v != "PASS" {
			return false
		}
	}
	return len(vs) > 0
}

// quote returns a bounded, fully escaped Go-quoted form of untrusted text.
func quote(s string) string { return strconv.Quote(shorten(s)) }

// shorten bounds untrusted text echoed into a token line.
func shorten(s string) string {
	const max = 48
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + "..."
	}
	return s
}

func parseCSV(s string) ([]string, bool) {
	if s == "" {
		return nil, true
	}
	parts := strings.Split(s, ",")
	for _, p := range parts {
		if !nameRE.MatchString(p) {
			return nil, false
		}
	}
	return parts, true
}

// firstDuplicate returns a name that appears more than once, if any.
func firstDuplicate(vs []string) (string, bool) {
	seen := map[string]bool{}
	for _, v := range vs {
		if seen[v] {
			return v, true
		}
		seen[v] = true
	}
	return "", false
}

// rejectDuplicateKeys walks every object in the document and refuses a key that
// repeats (compared case-insensitively, after unescaping). encoding/json keeps
// the last value, which would let a second "result" key overwrite the first.
func rejectDuplicateKeys(raw string) error {
	dec := json.NewDecoder(strings.NewReader(raw))
	var walk func() error
	walk = func() error {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		d, ok := tok.(json.Delim)
		if !ok {
			return nil
		}
		switch d {
		case '[':
			for dec.More() {
				if err := walk(); err != nil {
					return err
				}
			}
		case '{':
			seen := map[string]bool{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return err
				}
				k, _ := kt.(string)
				f := strings.ToLower(k)
				if seen[f] {
					return fmt.Errorf("duplicate key %s", quote(k))
				}
				seen[f] = true
				if err := walk(); err != nil {
					return err
				}
			}
		}
		_, err = dec.Token() // the closing delimiter
		return err
	}
	return walk()
}

// runNeeds judges GitHub's needs context (JSON in $NEEDS). Only "success" passes a
// required job; skipped, cancelled, failure, missing and empty results all block.
// Reported-only jobs must also be "success" but print SKIP, never PASS.
func runNeeds(args []string, out, errw io.Writer) int {
	fl := flag.NewFlagSet("needs", flag.ContinueOnError)
	fl.SetOutput(errw)
	envName := fl.String("env", "NEEDS", "environment variable holding the needs JSON")
	reqCSV := fl.String("required", "", "comma-separated required job names")
	repCSV := fl.String("reported", "", "comma-separated reported-only job names")
	if err := fl.Parse(args); err != nil || fl.NArg() != 0 {
		return usage(errw)
	}
	req, ok1 := parseCSV(*reqCSV)
	rep, ok2 := parseCSV(*repCSV)
	if !ok1 || !ok2 {
		line(out, "FAIL: needs: invalid job-name list (empty or malformed element)\n")
		return 1
	}
	if len(req) == 0 {
		line(out, "FAIL: needs: no required jobs named (an empty requirement proves nothing)\n")
		return 1
	}
	for _, l := range [][]string{req, rep} {
		if n, dup := firstDuplicate(l); dup {
			line(out, "FAIL: %s: duplicate name in the job list (name each job once)\n", n)
			return 1
		}
	}
	listed := map[string]bool{}
	for _, n := range req {
		listed[n] = true
	}
	for _, n := range rep {
		if listed[n] {
			line(out, "FAIL: %s: listed as both required and reported\n", n)
			return 1
		}
		listed[n] = true
	}
	raw := os.Getenv(*envName)
	if strings.TrimSpace(raw) == "" {
		line(out, "FAIL: needs: environment variable %s is not set or empty\n", *envName)
		return 1
	}
	type jobResult struct {
		Result    string
		HasResult bool
	}
	var top map[string]json.RawMessage
	dec := json.NewDecoder(strings.NewReader(raw))
	if err := dec.Decode(&top); err != nil || top == nil {
		line(out, "FAIL: needs: %s is not valid JSON for the needs context: %v\n", *envName, err)
		return 1
	}
	// More() is false for a closing bracket, so it cannot see `}}}`; demand EOF.
	var trailing json.RawMessage
	if err := dec.Decode(&trailing); err != io.EOF {
		line(out, "FAIL: needs: %s is not valid JSON: trailing data after the document\n", *envName)
		return 1
	}
	if err := rejectDuplicateKeys(raw); err != nil {
		line(out, "FAIL: needs: %s is not valid JSON for the needs context: %v\n", *envName, err)
		return 1
	}
	got := map[string]jobResult{}
	for k, v := range top {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(v, &fields); err != nil || fields == nil {
			line(out, "FAIL: needs: %s is not valid JSON for the needs context: job %s is not an object\n", *envName, quote(k))
			return 1
		}
		jr := jobResult{}
		if rawRes, ok := fields["result"]; ok { // exact, case-sensitive key
			var s *string
			if err := json.Unmarshal(rawRes, &s); err != nil || s == nil {
				line(out, "FAIL: needs: %s is not valid JSON for the needs context: job %s: \"result\" is not a string\n", *envName, quote(k))
				return 1
			}
			jr.Result, jr.HasResult = *s, true
		}
		got[k] = jr
	}
	var extra []string
	for k := range got {
		if !listed[k] {
			extra = append(extra, k)
		}
	}
	if len(extra) > 0 {
		sort.Strings(extra)
		line(out, "FAIL: %s: job is neither required nor reported (classify it in the workflow)\n", extra[0])
		return 1
	}
	bad := 0
	for _, n := range req {
		r, ok := got[n]
		switch {
		case !ok:
			line(out, "FAIL: %s: no result (job did not report; counts as failed)\n", n)
			bad++
		case !r.HasResult:
			line(out, "FAIL: %s: job has no \"result\" field\n", n)
			bad++
		case r.Result == "success":
			line(out, "PASS: %s\n", n)
		case r.Result == "skipped":
			line(out, "FAIL: %s: skipped (SKIP never satisfies a required check)\n", n)
			bad++
		default:
			line(out, "FAIL: %s: job result is %s (only success passes)\n", n, quote(r.Result))
			bad++
		}
	}
	for _, n := range rep {
		r, ok := got[n]
		switch {
		case !ok:
			line(out, "FAIL: %s: no result (job did not report; counts as failed)\n", n)
			bad++
		case !r.HasResult:
			line(out, "FAIL: %s: job has no \"result\" field\n", n)
			bad++
		case r.Result == "success":
			line(out, "SKIP: %s: reported only, not required (no check behind it yet; success here is not evidence)\n", n)
		default:
			line(out, "FAIL: %s: job result is %s (only success passes)\n", n, quote(r.Result))
			bad++
		}
	}
	if bad > 0 {
		return 1
	}
	line(out, "OK: needs (%d required checks passed, %d reported only)\n", len(req), len(rep))
	return 0
}

func notrun(args []string, out, errw io.Writer) int {
	if len(args) != 2 || !nameRE.MatchString(args[0]) {
		return usage(errw)
	}
	name, path := args[0], args[1]
	if path == "" || strings.TrimSpace(path) != path {
		line(out, "FAIL: %s: target path is empty or has surrounding whitespace (cannot tell absent from unspecified)\n", name)
		return 1
	}
	_, err := os.Lstat(path)
	switch {
	case err == nil:
		line(out, "FAIL: %s: the target now exists but no check for it is implemented\n", name)
		return 1
	case errors.Is(err, os.ErrNotExist):
		line(out, "SKIP: %s: this check did not run: nothing to check yet (target absent)\n", name)
		return 0
	}
	line(out, "FAIL: %s: cannot inspect target: %v\n", name, err)
	return 1
}
