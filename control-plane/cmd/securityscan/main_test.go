package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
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

func TestScanSpecsKeepFlagsAndGate(t *testing.T) {
	work := filepath.Join(string(filepath.Separator), "work")
	bin := filepath.Join(work, "gitleaks")
	got := scanSpecs(bin, work)
	want := []scan{
		{
			name: "gitleaks-tree",
			out:  filepath.Join(work, "gitleaks-tree.json"),
			args: []string{
				"scan", "-name", "gitleaks-tree", "-out", filepath.Join(work, "gitleaks-tree.json"), "--",
				bin, "dir", "--no-banner", "--redact", "--report-format", "json",
				"--report-path", filepath.Join(work, "gitleaks-tree.json"), ".",
			},
		},
		{
			name: "gitleaks-history",
			out:  filepath.Join(work, "gitleaks-history.json"),
			args: []string{
				"scan", "-name", "gitleaks-history", "-out", filepath.Join(work, "gitleaks-history.json"), "--",
				bin, "git", "--no-banner", "--redact", "--report-format", "json",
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
	err := runScans(context.Background(), run, "bootgate", "gitleaks-bin", "work")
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

func TestRunScansRunsBothThroughBootgate(t *testing.T) {
	var calls [][]string
	run := func(_ context.Context, name string, args ...string) error {
		calls = append(calls, append([]string{name}, args...))
		return nil
	}
	if err := runScans(context.Background(), run, "bootgate", "gitleaks-bin", "work"); err != nil {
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

func TestRunRejectsBadUsage(t *testing.T) {
	if rc := run([]string{"-bogus"}, nil, os.Stderr); rc != 2 {
		t.Fatalf("bad flag: rc = %d, want 2", rc)
	}
}
