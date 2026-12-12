package goldentest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Fix round 3 (F8): "CI or GITHUB_ACTIONS is set to any value" includes the
// empty string. The probe runs the real flag and environment in a child process.
func TestSelfUpdateRefusedWhenCIVariableIsSetButEmpty(t *testing.T) {
	for _, v := range []string{"CI=", "GITHUB_ACTIONS="} {
		t.Run(v, func(t *testing.T) {
			dir := t.TempDir()
			golden := "x.golden.json"
			orig := "{\n  \"changed\": false\n}\n"
			if err := os.WriteFile(filepath.Join(dir, golden), []byte(orig), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestUpdateProbe$", "-test.v", "-update-golden")
			cmd.Dir = dir
			cmd.Env = append(filteredEnv(), "ASP_GOLDENTEST_PROBE="+golden, "ASP_GOLDEN_UPDATE=1", v)
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("%s: update-golden must FAIL when the variable is set but empty, passed:\n%s", v, out)
			}
			if !strings.Contains(string(out), "refused") {
				t.Fatalf("%s: failure should be the CI refusal, got:\n%s", v, out)
			}
			b, _ := os.ReadFile(filepath.Join(dir, golden))
			if string(b) != orig {
				t.Fatalf("%s: golden was modified: %q", v, b)
			}
		})
	}
}
