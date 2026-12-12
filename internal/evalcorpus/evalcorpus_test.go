package evalcorpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// corpusRoot is the real corpus (testdata/ at the repository root).
const corpusRoot = "../../testdata"

func mustLoad(t *testing.T, root string) *Manifest {
	t.Helper()
	m, err := Load(filepath.Join(root, ManifestFile))
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	return m
}

func expectProblem(t *testing.T, problems []error, substr string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p.Error(), substr) {
			return
		}
	}
	t.Fatalf("expected a problem containing %q, got %v", substr, problems)
}

// copyCorpus copies the real corpus into a temp dir so tests can mutate it.
func copyCorpus(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(corpusRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(corpusRoot, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// eval/corpus/manifest-integrity (TASK-0002)
func TestManifestIntegrity(t *testing.T) {
	m := mustLoad(t, corpusRoot)
	if problems := Check(corpusRoot, m); len(problems) != 0 {
		t.Fatalf("corpus integrity failed: %v", problems)
	}
}

func TestSeedsCoverEveryFormatWithValidAndMalformed(t *testing.T) {
	m := mustLoad(t, corpusRoot)
	got := map[string]map[string]bool{}
	for _, e := range m.Fixtures {
		if got[e.Format] == nil {
			got[e.Format] = map[string]bool{}
		}
		got[e.Format][e.Expected.Outcome] = true
	}
	for _, f := range Formats {
		if !got[f]["accept"] || !got[f]["reject"] {
			t.Errorf("format %q lacks an accept and a reject seed: %v", f, got[f])
		}
	}
}

// SUB-0002.1
func TestLoaderRejectsDuplicateFixtureID(t *testing.T) {
	doc := `{"schema_version":1,"fixtures":[
	 {"id":"a","format":"sarif","path":"sarif/a.json","sha256":"` + strings.Repeat("0", 64) + `","expected":{"outcome":"reject"},"provenance":"x"},
	 {"id":"a","format":"vex","path":"vex/a.json","sha256":"` + strings.Repeat("1", 64) + `","expected":{"outcome":"reject"},"provenance":"x"}]}`
	_, err := Parse([]byte(doc))
	if err == nil || !strings.Contains(err.Error(), "duplicate fixture id") {
		t.Fatalf("want duplicate fixture id error, got %v", err)
	}
}

func TestLoaderRejectsInvalidManifests(t *testing.T) {
	h := strings.Repeat("0", 64)
	cases := map[string]string{
		"unknown field":      `{"schema_version":1,"fixtures":[],"bogus":1}`,
		"wrong version":      `{"schema_version":2,"fixtures":[]}`,
		"bad outcome":        `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"maybe"},"provenance":"x"}]}`,
		"unknown format":     `{"schema_version":1,"fixtures":[{"id":"a","format":"pdf","path":"pdf/a","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":"x"}]}`,
		"bad sha":            `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"abc","expected":{"outcome":"reject"},"provenance":"x"}]}`,
		"empty provenance":   `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":""}]}`,
		"accept w/o pinned":  `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"accept"},"provenance":"x"}]}`,
		"reject with pinned": `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"reject","normalized":"normalized/a.json","normalized_sha256":"` + h + `"},"provenance":"x"}]}`,
		"path escape":        `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"../x","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":"x"}]}`,
		"path wrong dir":     `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"vex/a","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":"x"}]}`,
		"duplicate path":     `{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":"x"},{"id":"b","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":"x"}]}`,
		"trailing garbage":   `{"schema_version":1,"fixtures":[]} {}`,
		"not json":           `nope`,
	}
	for name, doc := range cases {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("%s: manifest accepted, want rejection", name)
		}
	}
}

// SUB-0002.2: one flipped byte in a copy fails the check.
func TestTamperedFixtureFailsCheck(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	if problems := Check(root, m); len(problems) != 0 {
		t.Fatalf("untouched copy should pass: %v", problems)
	}
	p := filepath.Join(root, "sarif", "valid.sarif.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	b[0] ^= 0x01
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, Check(root, m), "sha256 mismatch")
}

func TestTamperedNormalizedOutputFailsCheck(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	var norm string
	for _, e := range m.Fixtures {
		if e.Expected.Normalized != "" {
			norm = e.Expected.Normalized
			break
		}
	}
	if norm == "" {
		t.Fatal("no accept seed with a pinned normalized output")
	}
	p := filepath.Join(root, filepath.FromSlash(norm))
	b, _ := os.ReadFile(p)
	b[0] ^= 0x01
	_ = os.WriteFile(p, b, 0o644)
	expectProblem(t, Check(root, m), "sha256 mismatch")
}

func TestFixtureWithoutManifestEntryFails(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	if err := os.WriteFile(filepath.Join(root, "vex", "extra.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, Check(root, m), "no manifest entry")
}

func TestManifestEntryWithoutFixtureFails(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	if err := os.Remove(filepath.Join(root, "receipts", "malformed.json")); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, Check(root, m), "missing on disk")
}

func TestOutcomeDisagreementFails(t *testing.T) {
	// Entry says accept but the pinned normalized file is removed (disagreement
	// between expected outcome and what is on disk).
	root := copyCorpus(t)
	m := mustLoad(t, root)
	for _, e := range m.Fixtures {
		if e.Expected.Normalized != "" {
			if err := os.Remove(filepath.Join(root, filepath.FromSlash(e.Expected.Normalized))); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	expectProblem(t, Check(root, m), "missing on disk")
}

func TestOrphanNormalizedFileFails(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	if err := os.WriteFile(filepath.Join(root, "normalized", "orphan.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, Check(root, m), "no manifest entry")
}

func TestUnknownTopLevelDirFailsClosed(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	if err := os.MkdirAll(filepath.Join(root, "mystery"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "mystery", "x"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, Check(root, m), "unknown directory")
}

func TestExcludedDirIsExplicitInManifest(t *testing.T) {
	m := mustLoad(t, corpusRoot)
	found := false
	for _, x := range m.ExcludedDirs {
		if x.Dir == "commit-subjects" && x.Reason != "" {
			found = true
		}
	}
	if !found {
		t.Fatal("testdata/commit-subjects must be explicitly excluded, with a reason, in the manifest")
	}
	// Removing the exclusion must make the check fail (it is not silently skipped).
	m.ExcludedDirs = nil
	expectProblem(t, Check(corpusRoot, m), "unknown directory")
}

func TestSymlinkInCorpusFails(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	if err := os.Symlink("valid.sarif.json", filepath.Join(root, "sarif", "link.json")); err != nil {
		t.Skip("symlinks unsupported")
	}
	expectProblem(t, Check(root, m), "not a regular file")
}

// ---- fix loop round 1: excluded-dir bypass and cheap minors ----

func TestExcludedDirsCannotShadowCorpusDirs(t *testing.T) {
	for _, d := range append([]string{"normalized", "manifest.json", "README.md"}, Formats...) {
		doc := `{"schema_version":1,"excluded_dirs":[{"dir":"` + d + `","reason":"x"}],"fixtures":[]}`
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("excluded dir %q accepted, want rejection", d)
		}
	}
}

func TestExcludedDirBypassDoesNotHideTampering(t *testing.T) {
	root := copyCorpus(t)
	b, err := os.ReadFile(filepath.Join(root, ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.Replace(string(b), `"excluded_dirs": [`, `"excluded_dirs": [{"dir":"sarif","reason":"x"},`, 1)
	if _, err := Parse([]byte(doc)); err == nil {
		t.Fatal("manifest excluding a format dir was accepted")
	}
}

func TestExcludedDirCannotContainListedFixtureOrCollide(t *testing.T) {
	h := strings.Repeat("0", 64)
	doc := `{"schema_version":1,"excluded_dirs":[{"dir":"SARIF","reason":"x"}],"fixtures":[]}`
	if _, err := Parse([]byte(doc)); err == nil {
		t.Error("case-variant of a format dir accepted as excluded")
	}
	_ = h
}

func TestCaseInsensitiveCollisionsRejected(t *testing.T) {
	h := strings.Repeat("0", 64)
	e := func(id, p string) string {
		return `{"id":"` + id + `","format":"sarif","path":"` + p + `","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":"x"}`
	}
	cases := map[string]string{
		"id case":   `{"schema_version":1,"fixtures":[` + e("A", "sarif/a") + `,` + e("a", "sarif/b") + `]}`,
		"path case": `{"schema_version":1,"fixtures":[` + e("a", "sarif/X.json") + `,` + e("b", "sarif/x.json") + `]}`,
		"blank id":  `{"schema_version":1,"fixtures":[` + e("   ", "sarif/a") + `]}`,
		"padded id": `{"schema_version":1,"fixtures":[` + e(" a", "sarif/a") + `]}`,
	}
	for n, doc := range cases {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("%s: accepted, want rejection", n)
		}
	}
}

func TestSymlinkManifestRejected(t *testing.T) {
	root := copyCorpus(t)
	real := filepath.Join(root, "real-manifest.json")
	if err := os.Rename(filepath.Join(root, ManifestFile), real); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real-manifest.json", filepath.Join(root, ManifestFile)); err != nil {
		t.Skip("symlinks unsupported")
	}
	if _, err := Load(filepath.Join(root, ManifestFile)); err == nil {
		t.Fatal("symlinked manifest accepted")
	}
}

func TestDuplicateJSONKeysRejected(t *testing.T) {
	h := strings.Repeat("0", 64)
	docs := []string{
		`{"schema_version":1,"schema_version":1,"fixtures":[]}`,
		`{"schema_version":1,"fixtures":[{"id":"a","id":"b","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"reject"},"provenance":"x"}]}`,
		`{"schema_version":1,"fixtures":[{"id":"a","format":"sarif","path":"sarif/a","sha256":"` + h + `","expected":{"outcome":"accept","outcome":"reject"},"provenance":"x"}]}`,
	}
	for _, d := range docs {
		if _, err := Parse([]byte(d)); err == nil {
			t.Errorf("duplicate key accepted: %s", d)
		}
	}
}

func TestParseSizeCap(t *testing.T) {
	big := `{"schema_version":1,"fixtures":[],"x":"` + strings.Repeat("a", 1<<20) + `"}`
	if _, err := Parse([]byte(big)); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("want 'too large' error, got %v", err)
	}
}

// A directory occupying a manifest-listed file path must fail closed
// (Codex review on PR #6): the walk skips file validation for directories, so
// without an explicit check the path looks "present" and no problem is raised.
func TestDirectoryAtListedFixturePathFails(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	p := filepath.Join(root, "receipts", "malformed.json")
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(p, 0o755); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, Check(root, m), "not a regular file")
}

func TestDirectoryAtListedNormalizedPathFails(t *testing.T) {
	root := copyCorpus(t)
	m := mustLoad(t, root)
	var norm string
	for _, e := range m.Fixtures {
		if e.Expected.Normalized != "" {
			norm = e.Expected.Normalized
			break
		}
	}
	if norm == "" {
		t.Fatal("seed manifest must list at least one normalized output for this test")
	}
	p := filepath.Join(root, filepath.FromSlash(norm))
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(p, 0o755); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, Check(root, m), "not a regular file")
}
