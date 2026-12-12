//go:build unix

package vendorpin

import (
	"syscall"
	"testing"
)

func TestFifoInsideTreeIsNotARegularFile(t *testing.T) {
	f := newFx(t)
	if err := syscall.Mkfifo(f.p(demoTree+"/pipe"), 0o644); err != nil {
		t.Skip(err)
	}
	only(t, f.verify(), "pipe", "not a regular file")
}
