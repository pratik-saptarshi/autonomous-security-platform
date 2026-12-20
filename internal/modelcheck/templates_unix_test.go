//go:build unix

package modelcheck

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// mkfifo creates a named pipe, a non-regular file that blocks a naive open.
func mkfifo(t *testing.T, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Fatal(err)
	}
}

// bounded runs f and fails (instead of hanging the suite) if it blocks; the
// FIFOs are opened read-write afterwards to release a blocked reader.
func bounded(t *testing.T, fifos []string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		for _, p := range fifos {
			if fh, err := os.OpenFile(p, os.O_RDWR, 0); err == nil {
				fh.Close()
			}
		}
		<-done
		t.Fatalf("blocked opening a non-regular file (FIFO)")
	}
}
