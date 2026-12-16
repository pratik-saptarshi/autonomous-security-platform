package fuzzselftest

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/pratik-saptarshi/autonomous-security-platform/internal/fuzzbudget"
)

// selfTestBody is shared by the fuzz target and its fixture test. With no
// planted mode it never fails. With mode M it fails only on the seed
// "planted-M": panic and limit escape panic, non-contract is a fatal test
// error. The markers come from fuzzbudget, so runner and fixture agree.
func selfTestBody(t *testing.T, data []byte) {
	t.Helper()
	mode := os.Getenv(fuzzbudget.SelfTestEnv)
	if mode == "" || string(data) != "planted-"+mode {
		return
	}
	switch mode {
	case fuzzbudget.ModePanic:
		panic("planted panic: " + fuzzbudget.MarkerForMode(mode))
	case fuzzbudget.ModeLimitEscape:
		panic("planted limit escape: " + fuzzbudget.MarkerForMode(mode))
	case fuzzbudget.ModeNonContract:
		t.Fatalf("planted non-contract error: %s", fuzzbudget.MarkerForMode(mode))
	}
}

// FuzzSelfTest is the planted-crasher target. The clean seed always runs; the
// planted seed exists only when a mode is set, so ordinary runs stay green.
func FuzzSelfTest(f *testing.F) {
	f.Add([]byte("clean"))
	if mode := os.Getenv(fuzzbudget.SelfTestEnv); mode != "" {
		f.Add([]byte("planted-" + mode))
	}
	f.Fuzz(selfTestBody)
}

// TestSelfTestFixture proves the planted seeds are real in-process for the
// two panic modes. The non-contract mode ends in t.Fatalf (a Goexit that
// cannot be recovered), so its detection is proven by the budget-run eval.
func TestSelfTestFixture(t *testing.T) {
	selfTestBody(t, []byte("clean"))
	for _, mode := range []string{fuzzbudget.ModePanic, fuzzbudget.ModeLimitEscape} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv(fuzzbudget.SelfTestEnv, mode)
			defer func() {
				r := recover()
				if r == nil {
					t.Errorf("mode %s: the planted seed did not panic", mode)
					return
				}
				if !strings.Contains(fmt.Sprint(r), fuzzbudget.MarkerForMode(mode)) {
					t.Errorf("mode %s: panic %v lacks its marker", mode, r)
				}
			}()
			selfTestBody(t, []byte("planted-"+mode))
		})
	}
	if fuzzbudget.MarkerForMode(fuzzbudget.ModeNonContract) == "" {
		t.Fatal("non-contract mode has no marker")
	}
}
