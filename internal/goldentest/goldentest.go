package goldentest

// STUB (RED stage): compiles, but every comparison reports "equal" and update
// mode is never refused. The self-test must fail its mismatch assertions
// against this naive variant. Replaced by the real implementation in GREEN.

// T is the subset of testing.TB the harness needs.
type T interface {
	Helper()
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// VolatileFields lists the keys stripped in canonicalizing mode.
var VolatileFields = []string{"timestamp", "generated_at", "created_at", "updated_at"}

func Canonicalize(data []byte, strip []string) ([]byte, error) { return data, nil }

func DiffCanonical(want, got []byte, strip []string) (string, error) { return "", nil }

func DiffExact(name string, want, got []byte) string { return "" }

func CheckUpdate(flagSet bool, getenv func(string) string) (bool, error) { return false, nil }

func CompareCanonical(t T, goldenPath string, got []byte) {}

func CompareByteExact(t T, goldenPath string, got []byte) {}
