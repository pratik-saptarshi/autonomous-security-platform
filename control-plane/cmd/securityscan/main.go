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
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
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

// newClient restores the curl limits the shell had: a 15s connect timeout and
// a 180s overall deadline, so a stalled server cannot hang the job.
func newClient() *http.Client {
	dialer := &net.Dialer{Timeout: connectTimeout, KeepAlive: 30 * time.Second}
	return &http.Client{
		Timeout: downloadTimeout,
		Transport: &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			DialContext:         dialer.DialContext,
			TLSHandshakeTimeout: connectTimeout,
		},
	}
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
	if req.URL.Scheme == "https" && resp.Request.URL.Scheme != "https" {
		return nil, false, fmt.Errorf("download %s: refused redirect to insecure %s", url, resp.Request.URL)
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

// scanSpecs keeps the scanner flags and report paths identical to the shell it
// replaces: both scans go through bootgate, which blocks on a non-zero gitleaks
// exit or an unparsable report.
func scanSpecs(gitleaks, workdir string) []scan {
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
	for _, s := range scanSpecs(gitleaks, workdir) {
		if err := run(ctx, bootgate, s.args...); err != nil {
			return fmt.Errorf("scan %s: %w", s.name, err)
		}
	}
	return nil
}

// gateResult is one bootgate invocation: combined output and exit status.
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
		out, err := cmd.CombinedOutput()
		r := gateResult{out: string(out)}
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				r.code = exit.ExitCode()
			} else {
				r.code = -1
			}
		}
		return r
	}
}

// checkGate proves the gate is not inert before trusting it: an empty gate must
// block with exit 1 and a FAIL line, and a real non-empty blob must pass. A gate
// that exits 0 on both (e.g. /usr/bin/true) is refused.
func checkGate(ctx context.Context, run gateRunner, gate string) error {
	empty := run(ctx, "boot")
	if empty.code != 1 || !strings.Contains(empty.out, "FAIL: boot gate") {
		return fmt.Errorf("bootgate self-check failed: an empty gate must block with exit 1 and a FAIL line, got exit %d: %s", empty.code, strings.TrimSpace(empty.out))
	}
	blob, err := filepath.Abs(gate)
	if err != nil {
		return fmt.Errorf("bootgate self-check: %w", err)
	}
	present := run(ctx, "boot", "blob:self-check="+blob)
	if present.code != 0 {
		return fmt.Errorf("bootgate self-check failed: a present blob must pass, got exit %d: %s", present.code, strings.TrimSpace(present.out))
	}
	return nil
}
