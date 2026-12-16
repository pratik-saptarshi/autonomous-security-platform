package evalcorpus

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitCmd runs git in dir with a local identity so tests do not depend on the
// host configuration.
func gitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir,
		"-c", "user.name=test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false"},
		args...)
	cmd := exec.Command("git", full...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, errOut.String())
	}
	return strings.TrimSpace(out.String())
}

func newGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitCmd(t, dir, "init", "-q")
	return dir
}

func writeRepoFile(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitAll(t *testing.T, dir, msg string) string {
	t.Helper()
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-q", "-m", msg)
	return gitCmd(t, dir, "rev-parse", "HEAD")
}

func promoJSON(t *testing.T, entries ...IndexEntry) string {
	t.Helper()
	b, err := json.Marshal(Index{SchemaVersion: 1, Entries: entries})
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + "\n"
}

func runPromote(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// TestRunAudit: `evalpromote audit` reads the merge-base diff through git and
// fails closed on a promotion-only diff or a backwards status.
func TestRunAudit(t *testing.T) {
	t.Run("promotion with its file changed passes", func(t *testing.T) {
		dir := newGitRepo(t)
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPlanned)))
		base := commitAll(t, dir, "base")
		writeRepoFile(t, dir, "impl/x.go", "package impl\n")
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPassing, "impl/x.go")))
		head := commitAll(t, dir, "promote")

		code, out, errOut := runPromote(t, "audit", "-root", dir, base, head)
		if code != 0 {
			t.Fatalf("exit = %d, stderr = %s", code, errOut)
		}
		if !strings.Contains(out, "evalpromote: ok") {
			t.Fatalf("stdout = %q, want an ok line", out)
		}
		if errOut != "" {
			t.Fatalf("stderr = %q, want empty", errOut)
		}
	})

	t.Run("promotion-only diff is refused", func(t *testing.T) {
		dir := newGitRepo(t)
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPlanned)))
		base := commitAll(t, dir, "base")
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPassing, "impl/x.go")))
		head := commitAll(t, dir, "promote only")

		code, _, errOut := runPromote(t, "audit", "-root", dir, base, head)
		if code != 1 {
			t.Fatalf("exit = %d, want 1; stderr = %s", code, errOut)
		}
		if !strings.Contains(errOut, "no file of eval/a/b changed") {
			t.Fatalf("stderr = %q, want the promotion-only refusal", errOut)
		}
	})

	t.Run("backwards status is refused", func(t *testing.T) {
		dir := newGitRepo(t)
		writeRepoFile(t, dir, "impl/x.go", "package impl\n")
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPassing, "impl/x.go")))
		base := commitAll(t, dir, "base")
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPlanned)))
		head := commitAll(t, dir, "demote")

		code, _, errOut := runPromote(t, "audit", "-root", dir, base, head)
		if code != 1 || !strings.Contains(errOut, "backwards") {
			t.Fatalf("exit = %d, stderr = %q; want 1 and a backwards-status refusal", code, errOut)
		}
	})

	t.Run("compares the merge base, not the base branch tip", func(t *testing.T) {
		dir := newGitRepo(t)
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPlanned)))
		commitAll(t, dir, "merge base")
		gitCmd(t, dir, "branch", "base")
		gitCmd(t, dir, "checkout", "-q", "-b", "pr")
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPassing, "impl/x.go")))
		head := commitAll(t, dir, "head promotion only")
		gitCmd(t, dir, "checkout", "-q", "base")
		// The base branch advanced independently. A base-tip diff would see
		// impl/x.go as changed (deleted); the PR's merge-base diff does not.
		writeRepoFile(t, dir, "impl/x.go", "package impl\n")
		base := commitAll(t, dir, "base advanced")

		code, _, errOut := runPromote(t, "audit", "-root", dir, base, head)
		if code != 1 || !strings.Contains(errOut, "no file of eval/a/b changed") {
			t.Fatalf("exit = %d, stderr = %q; want the promotion-only refusal against the merge base", code, errOut)
		}
	})
}

func TestRunAuditUsageAndErrors(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
	}{
		{"no args", nil},
		{"unknown command", []string{"bogus"}},
		{"audit without revisions", []string{"audit"}},
		{"audit with one revision", []string{"audit", "HEAD"}},
		{"audit with three revisions", []string{"audit", "a", "b", "c"}},
		{"empty root", []string{"audit", "-root", "", "HEAD", "HEAD"}},
		{"revision that looks like a flag", []string{"audit", "--upload-pack=x", "HEAD"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, _, errOut := runPromote(t, c.args...)
			if code != 2 {
				t.Fatalf("exit = %d, want 2 (stderr %q)", code, errOut)
			}
			if strings.TrimSpace(errOut) == "" {
				t.Fatal("usage error printed nothing to stderr")
			}
		})
	}

	t.Run("unknown revision fails closed", func(t *testing.T) {
		dir := newGitRepo(t)
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPlanned)))
		head := commitAll(t, dir, "base")
		code, _, errOut := runPromote(t, "audit", "-root", dir, "no-such-rev", head)
		if code != 2 || strings.TrimSpace(errOut) == "" {
			t.Fatalf("exit = %d, stderr = %q; want 2 with an error", code, errOut)
		}
	})

	t.Run("unparsable head index fails closed", func(t *testing.T) {
		dir := newGitRepo(t)
		writeRepoFile(t, dir, "eval/index.json", promoJSON(t, promoEntry("eval/a/b", StatusPlanned)))
		base := commitAll(t, dir, "base")
		writeRepoFile(t, dir, "eval/index.json", `{"schema_version":1,"entries":[`)
		head := commitAll(t, dir, "bad index")
		code, _, errOut := runPromote(t, "audit", "-root", dir, base, head)
		if code != 2 || strings.TrimSpace(errOut) == "" {
			t.Fatalf("exit = %d, stderr = %q; want 2 with a parse error", code, errOut)
		}
	})
}
