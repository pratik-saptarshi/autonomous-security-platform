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

const maxMemberBytes = 64 << 20

// maxDownloadBytes is a variable so a test can lower it without serving a
// multi-megabyte body.
var maxDownloadBytes int64 = 32 << 20

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("securityscan", flag.ContinueOnError)
	fs.SetOutput(errw)
	workdir := fs.String("workdir", "", "directory for the gitleaks binary and scan reports (default: a fresh temp dir)")
	bootgate := fs.String("bootgate", "bin/bootgate", "path to the bootgate scan gate binary")
	url := fs.String("url", gitleaksURL, "gitleaks archive URL")
	wantSHA := fs.String("sha256", gitleaksSHA256, "expected SHA-256 of the archive")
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
	client := &http.Client{Timeout: 180 * time.Second}
	bin, err := install(context.Background(), client, *url, *wantSHA, *workdir)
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

// install downloads url, requires HTTP 200, a complete and bounded body, and
// the pinned SHA-256, then extracts the gitleaks member into destDir.
func install(ctx context.Context, client *http.Client, url, wantSHA, destDir string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", url, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: HTTP %d (want 200)", url, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownloadBytes+1))
	if err != nil {
		return "", fmt.Errorf("download %s: %w", url, err)
	}
	if int64(len(data)) > maxDownloadBytes {
		return "", fmt.Errorf("download %s: archive too large (limit %d bytes)", url, maxDownloadBytes)
	}
	if resp.ContentLength >= 0 && int64(len(data)) != resp.ContentLength {
		return "", fmt.Errorf("download %s: truncated (%d of %d bytes)", url, len(data), resp.ContentLength)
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
		if path.Base(clean) != archiveMember {
			continue
		}
		if found {
			return "", fmt.Errorf("duplicate archive member %q", archiveMember)
		}
		found = true
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			return "", fmt.Errorf("archive member %q is not a regular file", h.Name)
		}
		if h.Size < 0 || h.Size > maxMemberBytes {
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
