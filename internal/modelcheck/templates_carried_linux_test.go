//go:build linux

package modelcheck

import (
	"os"
	"strings"
	"testing"
)

// TASK-0096 Part A (F3): the read-length cap of readRegular. The Lstat size
// check cannot be what refuses this file: files under /proc report size 0
// while holding more content, which is the case the read cap (a LimitReader
// plus a length check) exists for. The test needs such a file; on a host
// without /proc/kallsyms of at least 1 MiB it is skipped and the report says so.
func TestTemplateConformanceReadLengthCap(t *testing.T) {
	const p = "/proc/kallsyms"
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() != 0 {
		t.Skipf("%s is not a zero-size regular file on this host: the read-length cap cannot be exercised here", p)
	}
	if b, err := os.ReadFile(p); err != nil || len(b) <= maxInputBytes {
		t.Skipf("%s holds %d bytes (err %v), not more than the cap: the read-length cap cannot be exercised here", p, len(b), err)
	}
	b, err := readRegular(p)
	r, ok := asRefusal(err)
	if !ok || b != nil || r == nil {
		t.Fatalf("readRegular(%s) = %d bytes, err %v; want a refusal for exceeding the cap", p, len(b), err)
	}
	if want := "exceeds the 1 MiB input limit"; !strings.Contains(r.msg, want) {
		t.Fatalf("refusal %q does not say %q", r.msg, want)
	}
}
