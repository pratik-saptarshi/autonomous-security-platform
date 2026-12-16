package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// These tests never touch the network: every download is served by a local
// httptest server, and every archive is built in memory.

const (
	wantVersion = "8.28.0"
	wantURL     = "https://github.com/gitleaks/gitleaks/releases/download/v8.28.0/gitleaks_8.28.0_linux_x64.tar.gz"
	wantSHA256  = "a65b5253807a68ac0cafa4414031fd740aeb55f54fb7e55f386acb52e6a840eb"
)

func TestPinsAreUnchanged(t *testing.T) {
	if gitleaksVersion != wantVersion {
		t.Errorf("version = %q, want %q", gitleaksVersion, wantVersion)
	}
	if gitleaksURL != wantURL {
		t.Errorf("url = %q, want %q", gitleaksURL, wantURL)
	}
	if gitleaksSHA256 != wantSHA256 {
		t.Errorf("sha256 = %q, want %q", gitleaksSHA256, wantSHA256)
	}
	if !strings.Contains(gitleaksURL, "/v"+gitleaksVersion+"/") {
		t.Errorf("url %q does not carry version %q", gitleaksURL, gitleaksVersion)
	}
}

type entry struct {
	name string
	body []byte
	typ  byte
	mode int64
}

func archive(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		mode := e.mode
		if mode == 0 {
			mode = 0o755
		}
		h := &tar.Header{Name: e.name, Mode: mode, Size: int64(len(e.body)), Typeflag: typ}
		if typ == tar.TypeSymlink {
			h.Linkname = "elsewhere"
			h.Size = 0
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if len(e.body) > 0 {
			if _, err := tw.Write(e.body); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func goodArchive(t *testing.T) []byte {
	return archive(t, entry{name: "gitleaks", body: []byte("#!/bin/sh\necho fake gitleaks\n")})
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// serve starts a local server. status 0 means 200. contentLength < 0 lets the
// server choose; otherwise the header is set before the body is written, which
// is how a truncated response is simulated.
func serve(t *testing.T, status int, body []byte, contentLength int) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if contentLength >= 0 {
			w.Header().Set("Content-Length", strconv.Itoa(contentLength))
		}
		if status != 0 {
			w.WriteHeader(status)
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(s.Close)
	return s
}

func installFrom(t *testing.T, s *httptest.Server, want string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	return install(context.Background(), s.Client(), s.URL, want, dir)
}

func TestInstallDownloadsVerifiesAndExtracts(t *testing.T) {
	blob := goodArchive(t)
	s := serve(t, 0, blob, -1)
	dir := t.TempDir()
	got, err := install(context.Background(), s.Client(), s.URL, sum(blob), dir)
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if got != filepath.Join(dir, "gitleaks") {
		t.Fatalf("binary path = %q", got)
	}
	fi, err := os.Stat(got)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&0o111 == 0 {
		t.Fatalf("extracted binary is not executable: %v", fi.Mode())
	}
	b, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "fake gitleaks") {
		t.Fatalf("unexpected content %q", b)
	}
}

// Mutation-style check: if the sha256 comparison is removed, this test starts
// passing install and fails. The archive is valid and extractable; only the
// pinned digest disagrees.
func TestInstallRejectsChecksumMismatch(t *testing.T) {
	blob := goodArchive(t)
	s := serve(t, 0, blob, -1)
	dir := t.TempDir()
	_, err := install(context.Background(), s.Client(), s.URL, strings.Repeat("0", 64), dir)
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("want a checksum error, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "gitleaks")); statErr == nil {
		t.Fatal("an unverified archive was extracted")
	}
}

func TestInstallRejectsNon200(t *testing.T) {
	s := serve(t, http.StatusNotFound, []byte("missing"), -1)
	if _, err := installFrom(t, s, strings.Repeat("0", 64)); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("want an HTTP status error, got %v", err)
	}
}

func TestInstallRejectsTruncatedDownload(t *testing.T) {
	blob := goodArchive(t)
	s := serve(t, 0, blob, len(blob)+10)
	if _, err := installFrom(t, s, sum(blob)); err == nil {
		t.Fatal("a truncated download was accepted")
	}
}

func TestInstallRejectsOversizedDownload(t *testing.T) {
	old := maxDownloadBytes
	maxDownloadBytes = 64
	t.Cleanup(func() { maxDownloadBytes = old })
	blob := goodArchive(t)
	s := serve(t, 0, blob, -1)
	if _, err := installFrom(t, s, sum(blob)); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("want a size error, got %v", err)
	}
}

func TestInstallRejectsMissingArchiveMember(t *testing.T) {
	blob := archive(t, entry{name: "not-gitleaks", body: []byte("x")})
	s := serve(t, 0, blob, -1)
	if _, err := installFrom(t, s, sum(blob)); err == nil || !strings.Contains(err.Error(), "gitleaks") {
		t.Fatalf("want a missing-member error, got %v", err)
	}
}

func TestInstallRejectsUnsafeArchiveMembers(t *testing.T) {
	for _, c := range []struct {
		name string
		e    entry
	}{
		{"parent traversal", entry{name: "../gitleaks", body: []byte("x")}},
		{"absolute path", entry{name: "/tmp/gitleaks", body: []byte("x")}},
		{"symlink", entry{name: "gitleaks", typ: tar.TypeSymlink}},
		{"directory", entry{name: "gitleaks", typ: tar.TypeDir}},
	} {
		t.Run(c.name, func(t *testing.T) {
			blob := archive(t, c.e)
			s := serve(t, 0, blob, -1)
			if _, err := installFrom(t, s, sum(blob)); err == nil {
				t.Fatalf("unsafe member %q was accepted", c.e.name)
			}
		})
	}
}

func TestInstallRejectsDuplicateMember(t *testing.T) {
	blob := archive(t,
		entry{name: "gitleaks", body: []byte("first")},
		entry{name: "gitleaks", body: []byte("second")},
	)
	s := serve(t, 0, blob, -1)
	if _, err := installFrom(t, s, sum(blob)); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("want a duplicate-member error, got %v", err)
	}
}

func TestScanSpecsUseIndependentPolicy(t *testing.T) {
	work := filepath.Join(string(filepath.Separator), "outside-scan")
	for _, s := range scanSpecs("gitleaks", work, work) {
		for _, flag := range []string{"--config", "--gitleaks-ignore-path", "--ignore-gitleaks-allow"} {
			found := false
			for i, arg := range s.args {
				if arg == flag {
					found = true
					if flag != "--ignore-gitleaks-allow" && (i+1 == len(s.args) || !strings.HasPrefix(s.args[i+1], work+string(filepath.Separator))) {
						t.Errorf("%s: %s must use an external workdir path", s.name, flag)
					}
				}
			}
			if !found {
				t.Errorf("%s: missing %s", s.name, flag)
			}
		}
	}
}

func TestScanSpecsKeepFlagsAndGate(t *testing.T) {
	work := filepath.Join(string(filepath.Separator), "work")
	bin := filepath.Join(work, "gitleaks")
	got := scanSpecs(bin, work, work)
	want := []scan{
		{
			name: "gitleaks-tree",
			out:  filepath.Join(work, "gitleaks-tree.json"),
			args: []string{
				"scan", "-name", "gitleaks-tree", "-out", filepath.Join(work, "gitleaks-tree.json"), "--",
				bin, "dir", "--no-banner", "--redact", "--report-format", "json",
				"--config", filepath.Join(work, "policy.toml"), "--gitleaks-ignore-path", filepath.Join(work, ".gitleaksignore"), "--ignore-gitleaks-allow",
				"--report-path", filepath.Join(work, "gitleaks-tree.json"), ".",
			},
		},
		{
			name: "gitleaks-history",
			out:  filepath.Join(work, "gitleaks-history.json"),
			args: []string{
				"scan", "-name", "gitleaks-history", "-out", filepath.Join(work, "gitleaks-history.json"), "--",
				bin, "git", "--no-banner", "--redact", "--report-format", "json",
				"--config", filepath.Join(work, "policy.toml"), "--gitleaks-ignore-path", filepath.Join(work, ".gitleaksignore"), "--ignore-gitleaks-allow",
				"--report-path", filepath.Join(work, "gitleaks-history.json"), ".",
			},
		},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d scans, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].name != want[i].name || got[i].out != want[i].out {
			t.Errorf("scan %d identity: got %+v want %+v", i, got[i], want[i])
		}
		if strings.Join(got[i].args, "\x00") != strings.Join(want[i].args, "\x00") {
			t.Errorf("scan %d args:\n got %q\nwant %q", i, got[i].args, want[i].args)
		}
	}
}

func TestRunScansStopsAtFirstFailure(t *testing.T) {
	var calls [][]string
	boom := errors.New("scanner blocked")
	run := func(_ context.Context, name string, args ...string) error {
		calls = append(calls, append([]string{name}, args...))
		return boom
	}
	err := runScans(context.Background(), run, "bootgate", "gitleaks-bin", t.TempDir())
	if !errors.Is(err, boom) {
		t.Fatalf("want the scanner error, got %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("kept scanning after a failure: %d calls", len(calls))
	}
	if calls[0][0] != "bootgate" || calls[0][1] != "scan" {
		t.Fatalf("first call = %q", calls[0])
	}
}

// reportAfter is the -out value the gate was given.
func reportAfter(t *testing.T, args []string) string {
	t.Helper()
	for i, a := range args {
		if a == "-out" && i+1 < len(args) {
			return args[i+1]
		}
	}
	t.Fatalf("no -out in %q", args)
	return ""
}

// TestRunScansRefusesFindings: the gate checks that the report parses, not that
// it is empty, so a gitleaks JSON report that contains findings must still fail.
func TestRunScansRefusesFindings(t *testing.T) {
	run := func(_ context.Context, name string, args ...string) error {
		return os.WriteFile(reportAfter(t, args), []byte(`[{"RuleID":"generic-api-key","File":"a"}]`), 0o644)
	}
	err := runScans(context.Background(), run, "bootgate", "gitleaks-bin", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "finding") {
		t.Fatalf("error = %v, want a findings refusal", err)
	}
}

func TestRunScansRunsBothThroughBootgate(t *testing.T) {
	var calls [][]string
	run := func(_ context.Context, name string, args ...string) error {
		calls = append(calls, append([]string{name}, args...))
		return os.WriteFile(reportAfter(t, args), []byte(`[]`), 0o644)
	}
	if err := runScans(context.Background(), run, "bootgate", "gitleaks-bin", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 {
		t.Fatalf("got %d calls, want 2", len(calls))
	}
	for i, c := range calls {
		if c[0] != "bootgate" || c[1] != "scan" {
			t.Fatalf("call %d did not go through bootgate scan: %q", i, c)
		}
	}
}

func TestRunScansWritesDefaultPolicy(t *testing.T) {
	run := func(_ context.Context, _ string, args ...string) error {
		for i, a := range args {
			if a == "--config" {
				b, err := os.ReadFile(args[i+1])
				if err != nil || string(b) != "[extend]\nuseDefault = true\n" {
					t.Fatalf("config = %q, error %v", b, err)
				}
			}
			if a == "--gitleaks-ignore-path" {
				b, err := os.ReadFile(args[i+1])
				if err != nil || len(b) != 0 {
					t.Fatalf("ignore = %q, error %v", b, err)
				}
			}
		}
		return os.WriteFile(reportAfter(t, args), []byte(`[]`), 0o644)
	}
	if err := runScans(context.Background(), run, "gate", "gitleaks", t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestRunScansRejectsPolicyInsideTree(t *testing.T) {
	called := false
	run := func(_ context.Context, _ string, _ ...string) error { called = true; return nil }
	if err := runScans(context.Background(), run, "gate", "gitleaks", "."); err == nil || called {
		t.Fatal("accepted a workdir inside the scanned tree")
	}
}

// A checkout under a symlinked temp path (macOS /var -> /private/var) leaves
// os.Getwd returning the logical PWD while EvalSymlinks resolves the tree to
// the physical path. A relative workdir must still be resolved through the
// same chain and rejected as inside the tree.
func TestRunScansRejectsPolicyInsideSymlinkedTree(t *testing.T) {
	real := t.TempDir()
	linkParent := t.TempDir()
	link := filepath.Join(linkParent, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })
	if err := os.Chdir(link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PWD", link)

	called := false
	run := func(_ context.Context, _ string, _ ...string) error { called = true; return nil }
	if err := runScans(context.Background(), run, "gate", "gitleaks", "."); err == nil || called {
		t.Fatal("accepted a workdir inside a symlinked scanned tree")
	}
}

func TestRunRejectsBadUsage(t *testing.T) {
	if rc := run([]string{"-bogus"}, nil, os.Stderr); rc != 2 {
		t.Fatalf("bad flag: rc = %d, want 2", rc)
	}
}

// The download URL and digest are pins, not inputs: a workflow-only edit must
// not be able to redirect the download or change the expected checksum.
func TestRunRejectsRemovedDownloadOverrides(t *testing.T) {
	for _, args := range [][]string{
		{"-url", "https://example.invalid/gitleaks.tar.gz"},
		{"-sha256", strings.Repeat("0", 64)},
	} {
		if rc := run(args, &bytes.Buffer{}, &bytes.Buffer{}); rc != 2 {
			t.Errorf("run(%q) = %d, want 2 (the override flag is removed)", args, rc)
		}
	}
}

func TestNewClientRestoresCurlLimits(t *testing.T) {
	c := newClient()
	if c.Timeout != 180*time.Second {
		t.Errorf("client timeout = %v, want 180s (curl --max-time 180)", c.Timeout)
	}
	tr, ok := c.Transport.(*http.Transport)
	if !ok || tr.DialContext == nil {
		t.Fatalf("transport = %T, want *http.Transport with a connect timeout", c.Transport)
	}
	if tr.TLSHandshakeTimeout != 15*time.Second {
		t.Errorf("TLS handshake timeout = %v, want 15s", tr.TLSHandshakeTimeout)
	}
}

// The connect timeout lives on the dialer, not in a constant the test compares
// with itself: a dialer whose Timeout is dropped has no connect limit at all,
// however well DialContext stays wired.
func TestNewDialerKeepsTheConnectTimeout(t *testing.T) {
	if d := newDialer(); d.Timeout != 15*time.Second {
		t.Errorf("dialer timeout = %v, want 15s (curl --connect-timeout 15)", d.Timeout)
	}
}

// TestNewClientDialsThroughTheConstructedDialer proves newClient builds its
// transport from the dialer newDialer returns. A bound method value cannot be
// compared by receiver, so the substituted dialer records a real connect
// through its Control hook: a second, timeout-less dialer constructed inside
// newClient would never fire it.
func TestNewClientDialsThroughTheConstructedDialer(t *testing.T) {
	old := newDialer
	t.Cleanup(func() { newDialer = old })
	var dialed bool
	newDialer = func() *net.Dialer {
		d := &net.Dialer{Timeout: 15 * time.Second}
		d.Control = func(_, _ string, _ syscall.RawConn) error {
			dialed = true
			return nil
		}
		return d
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	c := newClient()
	tr, ok := c.Transport.(*http.Transport)
	if !ok || tr.DialContext == nil {
		t.Fatalf("transport = %T, want *http.Transport with the dialer's DialContext", c.Transport)
	}
	conn, err := tr.DialContext(context.Background(), "tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial through the client transport: %v", err)
	}
	conn.Close()
	if !dialed {
		t.Fatal("newClient did not dial through the dialer newDialer constructed")
	}
}

// noRetryBackoff keeps the retry tests fast without changing the production delay.
func noRetryBackoff(t *testing.T) {
	t.Helper()
	old := retryBackoff
	retryBackoff = 0
	t.Cleanup(func() { retryBackoff = old })
}

func TestInstallRetriesTransientDownload(t *testing.T) {
	noRetryBackoff(t)
	blob := goodArchive(t)
	var attempts int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write(blob)
	}))
	t.Cleanup(s.Close)
	if _, err := install(context.Background(), s.Client(), s.URL, sum(blob), t.TempDir()); err != nil {
		t.Fatalf("install after transient failures: %v", err)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
}

func TestInstallStopsAfterBoundedRetries(t *testing.T) {
	noRetryBackoff(t)
	var attempts int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(s.Close)
	_, err := install(context.Background(), s.Client(), s.URL, strings.Repeat("0", 64), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("want the HTTP error after the retries, got %v", err)
	}
	if attempts != 4 {
		t.Fatalf("attempts = %d, want 4 (one try plus 3 retries, like curl --retry 3)", attempts)
	}
}

func TestInstallDoesNotRetryPermanentFailure(t *testing.T) {
	noRetryBackoff(t)
	var attempts int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(s.Close)
	if _, err := install(context.Background(), s.Client(), s.URL, strings.Repeat("0", 64), t.TempDir()); err == nil {
		t.Fatal("a 404 was accepted")
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1 (a 404 is not transient)", attempts)
	}
}

// A redirect from the pinned https URL to plain http would silently drop
// transport integrity for the archive, so it is refused.
func TestInstallRefusesHTTPSDowngrade(t *testing.T) {
	blob := goodArchive(t)
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(blob)
	}))
	t.Cleanup(plain.Close)
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	}))
	t.Cleanup(tls.Close)
	_, err := install(context.Background(), tls.Client(), tls.URL, sum(blob), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "insecure") {
		t.Fatalf("want a refused-downgrade error, got %v", err)
	}
}

// The final URL is not enough: an https -> http hop in the middle of a chain,
// followed by an http -> https hop, ends back on https. The whole chain is
// checked, so the middle hop is refused too.
func TestInstallRefusesDowngradeAnywhereInTheChain(t *testing.T) {
	blob := goodArchive(t)
	back := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(blob)
	}))
	t.Cleanup(back.Close)
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, back.URL, http.StatusFound)
	}))
	t.Cleanup(plain.Close)
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	}))
	t.Cleanup(tls.Close)
	_, err := install(context.Background(), tls.Client(), tls.URL, sum(blob), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "insecure") {
		t.Fatalf("want the mid-chain http hop refused, got %v", err)
	}
}

func TestInstallRejectsEmptyMember(t *testing.T) {
	blob := archive(t, entry{name: "gitleaks"})
	s := serve(t, 0, blob, -1)
	if _, err := installFrom(t, s, sum(blob)); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("want an empty-member error, got %v", err)
	}
}

func TestInstallRejectsMemberWithNonExactName(t *testing.T) {
	blob := archive(t, entry{name: "nested/gitleaks", body: []byte("x")})
	s := serve(t, 0, blob, -1)
	if _, err := installFrom(t, s, sum(blob)); err == nil || !strings.Contains(err.Error(), "not exactly") {
		t.Fatalf("want a non-exact-member error, got %v", err)
	}
}

// writeGate writes an executable bootgate stand-in for the self-check tests.
func writeGate(t *testing.T, body string) string {
	t.Helper()
	// The gate refuses a symlink on its own path, and on macOS t.TempDir()
	// lives under /var, itself a symlink: resolve it for the same reason
	// bootgate's own tests do.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "bootgate")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// honestGate is a shell stand-in that prints exactly what bootgate prints for
// the two probes. The exact strings are asserted against the real gate by
// TestGateContractMatchesBootgate; here they only drive the unit tests.
func honestGate(t *testing.T) string {
	t.Helper()
	return writeGate(t, `
if [ "$#" -eq 1 ]; then
  echo "FAIL: boot gate: no checks given (an empty gate proves nothing)"
  exit 1
fi
echo "PASS: self-check"
echo "OK: boot gate (1 checks)"
`)
}

func TestCheckGateAcceptsLiveGate(t *testing.T) {
	gate := honestGate(t)
	if err := checkGate(context.Background(), execGate(gate), gate); err != nil {
		t.Fatalf("live gate refused: %v", err)
	}
}

func TestCheckGateRefusesInertGate(t *testing.T) {
	for name, body := range map[string]string{
		"zero exit on both": "exit 0\n",
		// The two-line fake the review reproduced: a FAIL line on stderr and
		// exit 1 for the empty probe, exit 0 otherwise, and nothing scanned.
		"two-line fake": `
if [ "$#" -eq 1 ]; then
  echo "FAIL: boot gate: no checks given" >&2
  exit 1
fi
exit 0
`,
	} {
		t.Run(name, func(t *testing.T) {
			gate := writeGate(t, body)
			err := checkGate(context.Background(), execGate(gate), gate)
			if err == nil || !strings.Contains(err.Error(), "must block") {
				t.Fatalf("want a must-block error for an inert gate, got %v", err)
			}
		})
	}
}

func TestCheckGateRefusesGateWithoutFailLine(t *testing.T) {
	gate := writeGate(t, "echo PASS: nothing\nexit 1\n")
	err := checkGate(context.Background(), execGate(gate), gate)
	if err == nil || !strings.Contains(err.Error(), "FAIL") {
		t.Fatalf("want a missing-FAIL-line error, got %v", err)
	}
}

// A FAIL line that is not the gate's exact one, on the wrong stream, or with the
// wrong exit code is not the contract.
func TestCheckGateRequiresTheExactNegativeContract(t *testing.T) {
	for name, body := range map[string]string{
		"unanchored prefix only": "echo 'FAIL: boot gate: something else'\nexit 1\n",
		"right text, exit 0":     "echo 'FAIL: boot gate: no checks given (an empty gate proves nothing)'\nexit 0\n",
		"right text, exit 2":     "echo 'FAIL: boot gate: no checks given (an empty gate proves nothing)'\nexit 2\n",
		// The contract is stdout: an honest positive probe with the FAIL line on
		// stderr is still refused.
		"right text on stderr": `
if [ "$#" -eq 1 ]; then
  echo "FAIL: boot gate: no checks given (an empty gate proves nothing)" >&2
  exit 1
fi
echo "PASS: self-check"
echo "OK: boot gate (1 checks)"
`,
	} {
		t.Run(name, func(t *testing.T) {
			gate := writeGate(t, body)
			if err := checkGate(context.Background(), execGate(gate), gate); err == nil {
				t.Fatal("a gate without the exact negative contract was accepted")
			}
		})
	}
}

func TestCheckGateRefusesGateThatFailsPositiveProbe(t *testing.T) {
	gate := writeGate(t, `
if [ "$#" -eq 1 ]; then
  echo "FAIL: boot gate: no checks given (an empty gate proves nothing)"
  exit 1
fi
echo "FAIL: self-check: missing"
exit 1
`)
	err := checkGate(context.Background(), execGate(gate), gate)
	if err == nil || !strings.Contains(err.Error(), "present blob") {
		t.Fatalf("want a positive-probe error, got %v", err)
	}
}

// The positive probe must see the gate's exact PASS line for the blob it was
// given and then the OK line; a bare exit 0 is not enough.
func TestCheckGateRequiresTheExactPositiveContract(t *testing.T) {
	for name, body := range map[string]string{
		"silent success": `
if [ "$#" -eq 1 ]; then
  echo "FAIL: boot gate: no checks given (an empty gate proves nothing)"
  exit 1
fi
exit 0
`,
		"wrong check name": `
if [ "$#" -eq 1 ]; then
  echo "FAIL: boot gate: no checks given (an empty gate proves nothing)"
  exit 1
fi
echo "PASS: other"
echo "OK: boot gate (1 checks)"
`,
		"no OK line": `
if [ "$#" -eq 1 ]; then
  echo "FAIL: boot gate: no checks given (an empty gate proves nothing)"
  exit 1
fi
echo "PASS: self-check"
`,
		"OK line but exit 1": `
if [ "$#" -eq 1 ]; then
  echo "FAIL: boot gate: no checks given (an empty gate proves nothing)"
  exit 1
fi
echo "PASS: self-check"
echo "OK: boot gate (1 checks)"
exit 1
`,
	} {
		t.Run(name, func(t *testing.T) {
			gate := writeGate(t, body)
			if err := checkGate(context.Background(), execGate(gate), gate); err == nil {
				t.Fatal("a gate without the exact positive contract was accepted")
			}
		})
	}
}

// TestGateContractMatchesBootgate compiles the real bootgate and compares its
// two probe lines with the constants checkGate requires, so a change in
// bootgate's wording fails here instead of silently weakening the probe.
func TestGateContractMatchesBootgate(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the bootgate binary")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "bootgate")
	build := exec.Command("go", "build", "-o", bin, "./../bootgate")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build bootgate: %v\n%s", err, out)
	}
	gate := execGate(bin)

	// run() hands the -bootgate flag value to checkGate, which resolves it
	// with filepath.Abs before probing. Exercise that exact path on the real
	// gate, then pin the lines it compares.
	if err := checkGate(context.Background(), gate, bin); err != nil {
		t.Errorf("checkGate refuses the real bootgate: %v", err)
	}
	abs, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}

	empty := gate(context.Background(), "boot")
	if empty.code != negativeProbeExit || empty.out != negativeProbeLine+"\n" {
		t.Errorf("empty gate: exit %d, output %q; want exit %d, output %q",
			empty.code, empty.out, negativeProbeExit, negativeProbeLine+"\n")
	}

	present := gate(context.Background(), "boot", "blob:"+probeName+"="+abs)
	wantPresent := "PASS: " + probeName + "\nOK: boot gate (1 checks)\n"
	if present.code != positiveProbeExit || present.out != wantPresent {
		t.Errorf("present blob: exit %d, output %q; want exit %d, output %q",
			present.code, present.out, positiveProbeExit, wantPresent)
	}
}

// The gate probe must actually be wired into run(), and must run before the
// download: an inert gate (non-zero exit, no PASS line) stops the run with no
// network attempt at all. The proxy is a tripwire, not a download source: any
// request run() makes would go through it and be counted.
func TestRunProbesTheGateBeforeInstalling(t *testing.T) {
	noRetryBackoff(t)
	var attempts int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(s.Close)
	t.Setenv("HTTPS_PROXY", s.URL)
	t.Setenv("HTTP_PROXY", s.URL)

	workdir := t.TempDir()
	gate := writeGate(t, "echo 'FAIL: boot gate: not the contract' >&2\nexit 1\n")
	var out, errw bytes.Buffer
	rc := run([]string{"-bootgate", gate, "-workdir", workdir}, &out, &errw)
	if rc != 1 {
		t.Fatalf("rc = %d, want 1; stdout=%q stderr=%q", rc, out.String(), errw.String())
	}
	if !strings.Contains(errw.String(), "self-check") {
		t.Fatalf("the gate probe error is missing: %q", errw.String())
	}
	if strings.Contains(out.String(), "PASS: securityscan") {
		t.Fatalf("an inert gate produced a PASS: %q", out.String())
	}
	if attempts != 0 {
		t.Fatalf("%d download attempts after the gate probe failed; the probe must run first", attempts)
	}
	if _, err := os.Stat(filepath.Join(workdir, "gitleaks")); err == nil {
		t.Fatal("an inert gate still installed the scanner")
	}
}
