// Command securityscan installs the pinned gitleaks archive, verifies its
// SHA-256, extracts it safely, and runs the working-tree and full-history scans
// through the scan gate (bootgate).
//
// It replaces the inline shell that used to live in the CI `security` job, so
// the workflow step is a thin call and every failure mode is code with tests:
//
//	securityscan -workdir DIR -bootgate PATH
//
// Fail closed: a non-200 response, a truncated or oversized download, a
// checksum mismatch, an unsafe or missing archive member, and a scanner
// failure all exit non-zero. Nothing unverified is ever extracted or executed.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// The pins moved here from .github/workflows/ci.yml unchanged.
const (
	gitleaksVersion = "8.28.0"
	gitleaksURL     = "https://github.com/gitleaks/gitleaks/releases/download/v8.28.0/gitleaks_8.28.0_linux_x64.tar.gz"
	gitleaksSHA256  = "a65b5253807a68ac0cafa4414031fd740aeb55f54fb7e55f386acb52e6a840eb"

	archiveMember = "gitleaks"
)

const (
	maxMemberBytes = 64 << 20

	// The shell this command replaces used curl --connect-timeout 15
	// --max-time 180 --retry 3; these restore those limits.
	connectTimeout   = 15 * time.Second
	downloadTimeout  = 180 * time.Second
	downloadAttempts = 4 // one try plus 3 retries
)

// maxDownloadBytes is a variable so a test can lower it without serving a
// multi-megabyte body.
var maxDownloadBytes int64 = 32 << 20

// retryBackoff is a variable so the retry tests do not sleep.
var retryBackoff = 500 * time.Millisecond

// The gate's self-probe contract, checked exactly on stdout: what
// control-plane/cmd/bootgate prints for an empty gate and for a present blob,
// with the exit codes it documents (0 pass, 1 blocked). A test in
// cmd/securityscan compiles the real bootgate and fails if these drift.
const (
	negativeProbeLine = "FAIL: boot gate: no checks given (an empty gate proves nothing)"
	negativeProbeExit = 1
	probeName         = "self-check"
	positiveProbeExit = 0
)

// positiveProbeLines is the exact stdout of a successful positive probe.
func positiveProbeLines() []string {
	return []string{
		"PASS: " + probeName,
		fmt.Sprintf("OK: boot gate (%d checks)", 1),
	}
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("securityscan", flag.ContinueOnError)
	fs.SetOutput(errw)
	workdir := fs.String("workdir", "", "directory for the gitleaks binary and scan reports (default: a fresh temp dir)")
	bootgate := fs.String("bootgate", "bin/bootgate", "path to the bootgate scan gate binary")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return 2
	}
	if *workdir == "" {
		d, err := os.MkdirTemp("", "securityscan-")
		if err != nil {
			fmt.Fprintf(errw, "FAIL: securityscan: %v\n", err)
			return 1
		}
		defer os.RemoveAll(d)
		*workdir = d
	}
	// Prove the gate is live before trusting it with a scan: an inert gate
	// (e.g. /usr/bin/true) would otherwise report PASS with nothing scanned.
	if err := checkGate(context.Background(), execGate(*bootgate), *bootgate); err != nil {
		fmt.Fprintf(errw, "FAIL: securityscan: %v\n", err)
		return 1
	}
	bin, err := install(context.Background(), newClient(), gitleaksURL, gitleaksSHA256, *workdir)
	if err != nil {
		fmt.Fprintf(errw, "FAIL: securityscan: install: %v\n", err)
		return 1
	}
	if err := runScans(context.Background(), execRunner, *bootgate, bin, *workdir); err != nil {
		fmt.Fprintf(errw, "FAIL: securityscan: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "PASS: securityscan: gitleaks %s installed and both scans passed the gate\n", gitleaksVersion)
	return 0
}

// newDialer builds the connect dialer with curl's --connect-timeout limit. It
// is a variable only so a test can substitute a dialer and prove the client
// dials through the one it constructs (a bound method value cannot be compared
// by receiver).
var newDialer = func() *net.Dialer {
	return &net.Dialer{Timeout: connectTimeout, KeepAlive: 30 * time.Second}
}

// newTransport is the only place the HTTP transport is built, so the dialer's
// DialContext cannot be dropped while the rest of the client still works.
func newTransport(d *net.Dialer) *http.Transport {
	return &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         d.DialContext,
		TLSHandshakeTimeout: connectTimeout,
	}
}

// newClient restores the curl limits the shell had: a 15s connect timeout and
// a 180s overall deadline, so a stalled server cannot hang the job.
func newClient() *http.Client {
	return &http.Client{Timeout: downloadTimeout, Transport: newTransport(newDialer())}
}

// install downloads url, requires HTTP 200, a complete and bounded body, and
// the pinned SHA-256, then extracts the gitleaks member into destDir.
func install(ctx context.Context, client *http.Client, url, wantSHA, destDir string) (string, error) {
	data, err := download(ctx, client, url)
	if err != nil {
		return "", err
	}
	want, err := hex.DecodeString(wantSHA)
	if err != nil || len(want) != sha256.Size {
		return "", fmt.Errorf("pinned checksum %q is not a SHA-256 hex digest", wantSHA)
	}
	got := sha256.Sum256(data)
	if subtle.ConstantTimeCompare(got[:], want) != 1 {
		return "", fmt.Errorf("checksum mismatch: got %s want %s", hex.EncodeToString(got[:]), wantSHA)
	}
	return extract(data, destDir)
}

// download fetches url with a bounded number of attempts. Only transient
// failures (transport errors, 408, 429 and 5xx) are retried; a 4xx, a redirect
// downgrade or a malformed body is not, because a retry cannot fix it.
func download(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	var last error
	for attempt := 1; attempt <= downloadAttempts; attempt++ {
		data, retry, err := downloadOnce(ctx, client, url)
		if err == nil {
			return data, nil
		}
		last = err
		if !retry || attempt == downloadAttempts || ctx.Err() != nil {
			break
		}
		if retryBackoff > 0 {
			select {
			case <-ctx.Done():
				return nil, last
			case <-time.After(retryBackoff):
			}
		}
	}
	return nil, last
}

func downloadOnce(ctx context.Context, client *http.Client, url string) (data []byte, retry bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, fmt.Errorf("download %s: %w", url, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, true, fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if hop := downgradeHop(resp.Request); hop != nil {
		return nil, false, fmt.Errorf("download %s: refused redirect to insecure %s", url, hop)
	}
	if resp.StatusCode != http.StatusOK {
		transient := resp.StatusCode == http.StatusRequestTimeout ||
			resp.StatusCode == http.StatusTooManyRequests ||
			resp.StatusCode >= 500
		return nil, transient, fmt.Errorf("download %s: HTTP %d (want 200)", url, resp.StatusCode)
	}
	data, err = io.ReadAll(io.LimitReader(resp.Body, maxDownloadBytes+1))
	if err != nil {
		return nil, true, fmt.Errorf("download %s: %w", url, err)
	}
	if int64(len(data)) > maxDownloadBytes {
		return nil, false, fmt.Errorf("download %s: archive too large (limit %d bytes)", url, maxDownloadBytes)
	}
	if resp.ContentLength >= 0 && int64(len(data)) != resp.ContentLength {
		return nil, false, fmt.Errorf("download %s: truncated (%d of %d bytes)", url, len(data), resp.ContentLength)
	}
	return data, false, nil
}

// downgradeHop returns the first URL in a redirect chain that drops https for
// plain http, or nil. It checks every hop, not only the final URL: an
// https -> http -> https chain ends on https but carried the archive over
// plain http in the middle. During client redirects each request records the
// response that created it, so the chain is walked backwards from the final
// request and checked oldest first.
func downgradeHop(final *http.Request) *url.URL {
	if final == nil {
		return nil
	}
	var chain []*http.Request
	for r := final; r != nil; r = redirectSource(r) {
		chain = append(chain, r)
	}
	for i := len(chain) - 1; i > 0; i-- {
		prev, next := chain[i], chain[i-1]
		if prev.URL.Scheme == "https" && next.URL.Scheme != "https" {
			return next.URL
		}
	}
	return nil
}

// redirectSource is the request that the redirect response from r was
// following, or nil for the first request.
func redirectSource(r *http.Request) *http.Request {
	if r.Response == nil {
		return nil
	}
	return r.Response.Request
}

// extract reads the first gitleaks regular-file member, refusing absolute or
// traversal paths, duplicates, symlinks, directories and oversized members.
// Nothing is written until the whole archive has been validated.
func extract(data []byte, destDir string) (string, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("archive is not gzip: %w", err)
	}
	defer gz.Close()
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	tr := tar.NewReader(gz)
	var content []byte
	found := false
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("read archive: %w", err)
		}
		clean := path.Clean(h.Name)
		if h.Name == "" || path.IsAbs(h.Name) || clean == ".." || strings.HasPrefix(clean, "../") {
			return "", fmt.Errorf("unsafe archive member %q", h.Name)
		}
		if path.Base(clean) == archiveMember && clean != archiveMember {
			return "", fmt.Errorf("archive member %q is not exactly %q", h.Name, archiveMember)
		}
		if clean != archiveMember {
			continue
		}
		if found {
			return "", fmt.Errorf("duplicate archive member %q", archiveMember)
		}
		found = true
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			return "", fmt.Errorf("archive member %q is not a regular file", h.Name)
		}
		if h.Size <= 0 {
			return "", fmt.Errorf("archive member %q is empty", h.Name)
		}
		if h.Size > maxMemberBytes {
			return "", fmt.Errorf("archive member %q is too large (%d bytes)", h.Name, h.Size)
		}
		buf := make([]byte, h.Size)
		if _, err := io.ReadFull(tr, buf); err != nil {
			return "", fmt.Errorf("read archive member %q: %w", h.Name, err)
		}
		content = buf
	}
	if !found {
		return "", fmt.Errorf("archive member %q is missing", archiveMember)
	}
	target := filepath.Join(destDir, archiveMember)
	tmp, err := os.CreateTemp(destDir, ".gitleaks-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return "", err
	}
	return target, nil
}

// scan is one bootgate invocation: identity for messages, the report path the
// gate requires to be fresh, and the exact argument vector.
type scan struct {
	name string
	out  string
	args []string
}

// scanSpecs sends both scans through the gate using an independent policy.
func scanSpecs(gitleaks, workdir, policyDir string) []scan {
	var specs []scan
	for _, s := range []struct{ name, mode string }{
		{"gitleaks-tree", "dir"},
		{"gitleaks-history", "git"},
	} {
		out := filepath.Join(workdir, s.name+".json")
		specs = append(specs, scan{
			name: s.name,
			out:  out,
			args: []string{
				"scan", "-name", s.name, "-out", out, "--",
				gitleaks, s.mode, "--no-banner", "--redact", "--report-format", "json",
				"--config", filepath.Join(policyDir, "policy.toml"), "--gitleaks-ignore-path", filepath.Join(policyDir, ".gitleaksignore"), "--ignore-gitleaks-allow",
				"--report-path", out, ".",
			},
		})
	}
	return specs
}

type cmdRunner func(ctx context.Context, name string, args ...string) error

func execRunner(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// runScans runs both scans in order and stops at the first failure, so a
// blocked tree scan never lets the history scan look successful.
func runScans(ctx context.Context, run cmdRunner, bootgate, gitleaks, workdir string) error {
	tree, err := os.Getwd()
	if err != nil {
		return err
	}
	tree, err = filepath.Abs(tree)
	if err != nil {
		return err
	}
	tree, err = filepath.EvalSymlinks(tree)
	if err != nil {
		return err
	}
	dir, err := filepath.Abs(workdir)
	if err != nil {
		return fmt.Errorf("policy workdir: %w", err)
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("policy workdir: %w", err)
	}
	rel, err := filepath.Rel(tree, dir)
	if err != nil || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return fmt.Errorf("policy workdir must be outside the scanned tree")
	}
	policyDir, err := os.MkdirTemp(dir, "gitleaks-policy-")
	if err != nil {
		return fmt.Errorf("create policy directory: %w", err)
	}
	defer os.RemoveAll(policyDir)
	if err := os.WriteFile(filepath.Join(policyDir, "policy.toml"), []byte("[extend]\nuseDefault = true\n"), 0o600); err != nil {
		return fmt.Errorf("write policy: %w", err)
	}
	if err := os.WriteFile(filepath.Join(policyDir, ".gitleaksignore"), nil, 0o600); err != nil {
		return fmt.Errorf("write ignore file: %w", err)
	}
	for _, s := range scanSpecs(gitleaks, workdir, policyDir) {
		if err := run(ctx, bootgate, s.args...); err != nil {
			return fmt.Errorf("scan %s: %w", s.name, err)
		}
		// The gate proves the report parses, not that it is empty. gitleaks'
		// JSON report is an array of findings, so a non-empty one is a leak
		// even when the scanner exited 0.
		if err := noFindings(s.out); err != nil {
			return fmt.Errorf("scan %s: %w", s.name, err)
		}
	}
	return nil
}

// noFindings reads a gitleaks JSON report and refuses a non-empty findings
// array. An unreadable or non-array report fails closed too.
func noFindings(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read the report: %v", err)
	}
	var findings []json.RawMessage
	if err := json.Unmarshal(b, &findings); err != nil {
		return fmt.Errorf("the report is not a gitleaks JSON array: %v", err)
	}
	if len(findings) != 0 {
		return fmt.Errorf("gitleaks reported %d finding(s); a successful exit does not clear them", len(findings))
	}
	return nil
}

// gateResult is one bootgate invocation: stdout and exit status. Only stdout
// is kept: the gate prints its token lines there, and a FAIL line on stderr is
// not the contract.
type gateResult struct {
	out  string
	code int
}

type gateRunner func(ctx context.Context, args ...string) gateResult

// execGate runs the gate binary, mapping its exit status into gateResult. A
// gate that cannot be started reports code -1.
func execGate(gate string) gateRunner {
	return func(ctx context.Context, args ...string) gateResult {
		cmd := exec.CommandContext(ctx, gate, args...)
		var out bytes.Buffer
		cmd.Stdout = &out
		r := gateResult{}
		if err := cmd.Run(); err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				r.code = exit.ExitCode()
			} else {
				r.code = -1
			}
		}
		r.out = out.String()
		return r
	}
}

// checkGate proves the gate is not inert before trusting it with a scan. It
// requires the gate's own contract exactly, on stdout, for both probes: an
// empty gate blocks with exit 1 and the exact FAIL line, and a present blob
// passes with exit 0, the exact PASS line for that blob and the OK line. A gate
// that exits 0 on both (e.g. /usr/bin/true), or that only imitates one line,
// is refused. This cannot prove the gate is honest: a hostile binary that
// prints exactly these lines and then does nothing would pass. It only rules
// out a gate that is silent or inert on these two inputs.
func checkGate(ctx context.Context, run gateRunner, gate string) error {
	empty := run(ctx, "boot")
	if empty.code != negativeProbeExit || strings.TrimRight(empty.out, "\n") != negativeProbeLine {
		return fmt.Errorf("bootgate self-check failed: an empty gate must block with exit %d and the line %q on stdout, got exit %d: %q",
			negativeProbeExit, negativeProbeLine, empty.code, strings.TrimSpace(empty.out))
	}
	blob, err := filepath.Abs(gate)
	if err != nil {
		return fmt.Errorf("bootgate self-check: %w", err)
	}
	present := run(ctx, "boot", "blob:"+probeName+"="+blob)
	want := strings.Join(positiveProbeLines(), "\n")
	if present.code != positiveProbeExit || strings.TrimRight(present.out, "\n") != want {
		return fmt.Errorf("bootgate self-check failed: a present blob must pass with exit %d and stdout %q, got exit %d: %q",
			positiveProbeExit, want, present.code, strings.TrimSpace(present.out))
	}
	return nil
}
