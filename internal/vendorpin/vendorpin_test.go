package vendorpin

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const goodProv = "# Provenance\n\nUpstream: https://example.invalid/demo\nPinned: 0123456789abcdef0123456789abcdef01234567\nLicense: MIT\nExclusions: none\n"

const (
	demoTree     = "third_party/demo"
	demoManifest = ".github/vendor/third_party__demo.sha256"
)

type fx struct {
	t    *testing.T
	root string
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// independentManifest builds a sha256sum-format manifest without using the
// package under test.
func independentManifest(t *testing.T, root, tree string) string {
	t.Helper()
	base := filepath.Join(root, filepath.FromSlash(tree))
	var lines []string
	err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(base, p)
			h := sha256.Sum256(b)
			lines = append(lines, hex.EncodeToString(h[:])+"  "+filepath.ToSlash(rel)+"\n")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i][66:] < lines[j][66:] })
	return strings.Join(lines, "")
}

func newFx(t *testing.T) *fx {
	t.Helper()
	root := t.TempDir()
	write(t, root, demoTree+"/PROVENANCE.md", goodProv)
	write(t, root, demoTree+"/a.txt", "alpha\n")
	write(t, root, demoTree+"/sub/b.txt", "bravo\n")
	write(t, root, demoManifest, independentManifest(t, root, demoTree))
	return &fx{t, root}
}

func (f *fx) verify() []string { return Verify(f.root, demoTree, demoManifest) }
func (f *fx) p(rel string) string {
	return filepath.Join(f.root, filepath.FromSlash(rel))
}

// only asserts exactly one failure and that it contains every substring.
func only(t *testing.T, fails []string, subs ...string) {
	t.Helper()
	if len(fails) != 1 {
		t.Fatalf("want exactly 1 failure, got %d: %q", len(fails), fails)
	}
	for _, s := range subs {
		if !strings.Contains(fails[0], s) {
			t.Fatalf("failure %q lacks %q", fails[0], s)
		}
	}
}

func anyHas(t *testing.T, fails []string, subs ...string) {
	t.Helper()
	for _, f := range fails {
		ok := true
		for _, s := range subs {
			ok = ok && strings.Contains(f, s)
		}
		if ok {
			return
		}
	}
	t.Fatalf("no failure contains all of %q; got %q", subs, fails)
}

func TestCleanTreePasses(t *testing.T) {
	f := newFx(t)
	if fails := f.verify(); len(fails) != 0 {
		t.Fatalf("clean tree failed: %q", fails)
	}
}

func TestOneByteEditFailsWithContentMismatch(t *testing.T) {
	f := newFx(t)
	write(t, f.root, demoTree+"/sub/b.txt", "bravp\n") // one byte
	only(t, f.verify(), "sub/b.txt", "content mismatch")
}

func TestEditToProvenanceIsDetected(t *testing.T) {
	f := newFx(t)
	write(t, f.root, demoTree+"/PROVENANCE.md", strings.Replace(goodProv, "MIT", "GPL", 1))
	only(t, f.verify(), "PROVENANCE.md", "content mismatch")
}

func TestAddedFile(t *testing.T) {
	f := newFx(t)
	write(t, f.root, demoTree+"/extra.txt", "x")
	only(t, f.verify(), "extra.txt", "added: not in manifest")
}

func TestRemovedFile(t *testing.T) {
	f := newFx(t)
	os.Remove(f.p(demoTree + "/a.txt"))
	only(t, f.verify(), "a.txt", "missing: in manifest but absent from tree")
}

func TestRenamedFile(t *testing.T) {
	f := newFx(t)
	if err := os.Rename(f.p(demoTree+"/a.txt"), f.p(demoTree+"/c.txt")); err != nil {
		t.Fatal(err)
	}
	fails := f.verify()
	if len(fails) != 2 {
		t.Fatalf("want 2 failures, got %q", fails)
	}
	anyHas(t, fails, "a.txt", "missing")
	anyHas(t, fails, "c.txt", "added")
}

func TestEmptyDirectoryFails(t *testing.T) {
	f := newFx(t)
	os.Mkdir(f.p(demoTree+"/hollow"), 0o755)
	only(t, f.verify(), "hollow", "empty directory")
}

func TestSymlinkInsteadOfFileFailsEvenWithSameBytes(t *testing.T) {
	f := newFx(t)
	write(t, f.root, "outside/a.txt", "alpha\n") // identical content
	os.Remove(f.p(demoTree + "/a.txt"))
	if err := os.Symlink(f.p("outside/a.txt"), f.p(demoTree+"/a.txt")); err != nil {
		t.Skip(err)
	}
	only(t, f.verify(), "a.txt", "symlink not allowed")
}

func TestSymlinkedDirectoryInsideTree(t *testing.T) {
	f := newFx(t)
	write(t, f.root, "outside/b.txt", "bravo\n")
	os.RemoveAll(f.p(demoTree + "/sub"))
	if err := os.Symlink(f.p("outside"), f.p(demoTree+"/sub")); err != nil {
		t.Skip(err)
	}
	anyHas(t, f.verify(), "sub", "symlink not allowed")
}

func TestSymlinkedTreeRoot(t *testing.T) {
	f := newFx(t)
	if err := os.Rename(f.p(demoTree), f.p("realtree")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(f.p("realtree"), f.p(demoTree)); err != nil {
		t.Skip(err)
	}
	only(t, f.verify(), demoTree, "symlink")
}

func TestSymlinkedParentComponent(t *testing.T) {
	f := newFx(t)
	if err := os.Rename(f.p("third_party"), f.p("realparent")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(f.p("realparent"), f.p("third_party")); err != nil {
		t.Skip(err)
	}
	only(t, f.verify(), "third_party", "path component is a symlink")
}

func TestSymlinkedManifestFile(t *testing.T) {
	f := newFx(t)
	b, _ := os.ReadFile(f.p(demoManifest))
	write(t, f.root, "elsewhere.sha256", string(b))
	os.Remove(f.p(demoManifest))
	if err := os.Symlink(f.p("elsewhere.sha256"), f.p(demoManifest)); err != nil {
		t.Skip(err)
	}
	only(t, f.verify(), "manifest", "symlink")
}

func TestSymlinkedManifestParent(t *testing.T) {
	f := newFx(t)
	if err := os.Rename(f.p(".github"), f.p("realgithub")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(f.p("realgithub"), f.p(".github")); err != nil {
		t.Skip(err)
	}
	only(t, f.verify(), "manifest", ".github", "symlink")
}

func TestMissingManifestIsNotReportedAsMismatch(t *testing.T) {
	f := newFx(t)
	os.Remove(f.p(demoManifest))
	write(t, f.root, demoTree+"/a.txt", "alphb\n")
	fails := f.verify()
	only(t, fails, "cannot read manifest")
	if strings.Contains(fails[0], "content mismatch") {
		t.Fatal("missing manifest must be its own failure")
	}
}

func TestManifestInsideTreeRejected(t *testing.T) {
	f := newFx(t)
	b, _ := os.ReadFile(f.p(demoManifest))
	write(t, f.root, demoTree+"/m.sha256", string(b))
	fails := Verify(f.root, demoTree, demoTree+"/m.sha256")
	anyHas(t, fails, "manifest is inside the tree")
}

func TestMissingTree(t *testing.T) {
	f := newFx(t)
	os.RemoveAll(f.p(demoTree))
	anyHas(t, f.verify(), "tree", "does not exist")
}

func TestTreeIsAFileNotDirectory(t *testing.T) {
	f := newFx(t)
	os.RemoveAll(f.p(demoTree))
	write(t, f.root, demoTree, "x")
	anyHas(t, f.verify(), "not a directory")
}

func TestNewlineInFileNameUnrepresentable(t *testing.T) {
	f := newFx(t)
	write(t, f.root, demoTree+"/bad\nname", "x")
	anyHas(t, f.verify(), "unrepresentable path")
}

func TestNonUTF8FileNameUnrepresentable(t *testing.T) {
	f := newFx(t)
	if err := os.WriteFile(f.p(demoTree)+"/bad\xffname", []byte("x"), 0o644); err != nil {
		t.Skip(err)
	}
	anyHas(t, f.verify(), "unrepresentable path")
}

func TestInvalidTreeArgs(t *testing.T) {
	f := newFx(t)
	for _, tree := range []string{"", "..", "../x", "/abs", "a/../b", "a//b", "./a", `a\b`, "a/", "a\nb"} {
		fails := Verify(f.root, tree, demoManifest)
		anyHas(t, fails, "invalid tree path")
	}
}

func TestVerifyIsReadOnly(t *testing.T) {
	f := newFx(t)
	write(t, f.root, demoTree+"/a.txt", "alphb\n") // failing tree
	snap := func() string {
		var sb strings.Builder
		filepath.WalkDir(f.root, func(p string, d fs.DirEntry, err error) error {
			info, _ := d.Info()
			b, _ := os.ReadFile(p)
			fmt.Fprintf(&sb, "%s %v %d %x\n", p, d.Type(), info.ModTime().UnixNano(), sha256.Sum256(b))
			return nil
		})
		return sb.String()
	}
	before := snap()
	f.verify()
	if snap() != before {
		t.Fatal("Verify modified the filesystem")
	}
}

func TestProvenanceRequiredInTree(t *testing.T) {
	f := newFx(t)
	os.Remove(f.p(demoTree + "/PROVENANCE.md"))
	write(t, f.root, demoManifest, independentManifest(t, f.root, demoTree)) // manifest consistent with the tree
	only(t, f.verify(), "PROVENANCE.md", "missing")
}

func TestProvenanceFieldsEnforcedByVerify(t *testing.T) {
	f := newFx(t)
	write(t, f.root, demoTree+"/PROVENANCE.md", strings.Replace(goodProv, "License: MIT\n", "", 1))
	write(t, f.root, demoManifest, independentManifest(t, f.root, demoTree))
	only(t, f.verify(), "PROVENANCE.md", "License")
}

func TestCheckProvenance(t *testing.T) {
	cases := []struct {
		name, in, want string // want empty = valid
	}{
		{"valid", goodProv, ""},
		{"no upstream", strings.Replace(goodProv, "Upstream: https://example.invalid/demo\n", "", 1), "Upstream"},
		{"no pinned", strings.Replace(goodProv, "Pinned: 0123456789abcdef0123456789abcdef01234567\n", "", 1), "Pinned"},
		{"no license", strings.Replace(goodProv, "License: MIT\n", "", 1), "License"},
		{"no exclusions", strings.Replace(goodProv, "Exclusions: none\n", "", 1), "Exclusions"},
		{"empty value", strings.Replace(goodProv, "License: MIT", "License:   ", 1), "License"},
		{"placeholder", strings.Replace(goodProv, "License: MIT", "License: <SPDX id>", 1), "placeholder"},
		{"duplicate field", goodProv + "License: GPL\n", "duplicate"},
		{"wrong case key", strings.Replace(goodProv, "License:", "license:", 1), "License"},
		{"indented key not counted", strings.Replace(goodProv, "\nLicense: MIT", "\n  License: MIT", 1), "License"},
		{"empty file", "", "Upstream"},
		{"not utf8", goodProv + "\xff\n", "UTF-8"},
		{"too large", goodProv + strings.Repeat("x", MaxProvenanceBytes), "too large"},
		{"NUL byte", goodProv + "\x00", "control"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := CheckProvenance([]byte(c.in))
			switch {
			case c.want == "" && err != nil:
				t.Fatalf("unexpected: %v", err)
			case c.want != "" && err == nil:
				t.Fatal("expected failure, got nil")
			case c.want != "" && !strings.Contains(err.Error(), c.want):
				t.Fatalf("error %q lacks %q", err, c.want)
			}
		})
	}
}

const h1 = "21ba0a1d81cd1f5bd210211722cf41af36defe1bddefd1590611daca2a5eee3e"
const h2 = "b6a98d9ce9a2d9149288fa3df42d377c3e42737afdcdaf714e33c0a100b51060"

func TestParseManifest(t *testing.T) {
	ok := h1 + "  PROVENANCE.md\n" + h2 + "  a.txt\n"
	if es, err := ParseManifest([]byte(ok)); err != nil || len(es) != 2 || es[0].Path != "PROVENANCE.md" || es[1].Sum != h2 {
		t.Fatalf("valid manifest: %v %v", es, err)
	}
	cases := []struct{ name, in, want string }{
		{"empty", "", "empty"},
		{"no trailing newline", h1 + "  a.txt", "newline"},
		{"trailing blank line", ok + "\n", "blank"},
		{"trailing junk", ok + "junk\n", "malformed"},
		{"CRLF", h1 + "  a.txt\r\n", "malformed"},
		{"duplicate path", h1 + "  a.txt\n" + h2 + "  a.txt\n", "duplicate"},
		{"unsorted", h2 + "  b.txt\n" + h1 + "  a.txt\n", "not sorted"},
		{"uppercase hex", strings.ToUpper(h1) + "  a.txt\n", "malformed"},
		{"short hash", h1[:62] + "  a.txt\n", "malformed"},
		{"one space", h1 + " a.txt\n", "malformed"},
		{"binary marker", h1 + " *a.txt\n", "malformed"},
		{"three spaces (leading space path)", h1 + "   a.txt\n", "invalid path"},
		{"traversal", h1 + "  ../a.txt\n", "invalid path"},
		{"inner traversal", h1 + "  x/../a.txt\n", "invalid path"},
		{"absolute", h1 + "  /etc/passwd\n", "invalid path"},
		{"backslash", h1 + `  a\b` + "\n", "invalid path"},
		{"dot prefix", h1 + "  ./a.txt\n", "invalid path"},
		{"double slash", h1 + "  a//b\n", "invalid path"},
		{"control char", h1 + "  a\x01b\n", "invalid path"},
		{"tab", h1 + "  a\tb\n", "invalid path"},
		{"not utf8", h1 + "  a\xffb\n", "UTF-8"},
		{"NUL", h1 + "  a\x00b\n", "invalid path"},
		{"too large", strings.Repeat(h1+"  a.txt\n", MaxManifestBytes/70+2), "too large"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseManifest([]byte(c.in))
			if err == nil {
				t.Fatal("expected failure")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q lacks %q", err, c.want)
			}
		})
	}
}

func TestVerifyRejectsMalformedManifestOnDisk(t *testing.T) {
	f := newFx(t)
	b, _ := os.ReadFile(f.p(demoManifest))
	write(t, f.root, demoManifest, string(b)+"trailing junk\n")
	only(t, f.verify(), "manifest", "malformed")
}

func TestVerifyRejectsOversizedManifestBeforeReading(t *testing.T) {
	f := newFx(t)
	write(t, f.root, demoManifest, strings.Repeat("x", MaxManifestBytes+1))
	only(t, f.verify(), "manifest", "too large")
}

func TestVerifyRejectsManifestThatIsADirectory(t *testing.T) {
	f := newFx(t)
	os.Remove(f.p(demoManifest))
	os.Mkdir(f.p(demoManifest), 0o755)
	only(t, f.verify(), "manifest", "not a regular file")
}

func TestGenerateMatchesIndependentManifestAndRoundTrips(t *testing.T) {
	f := newFx(t)
	got, err := Generate(f.root, demoTree)
	if err != nil {
		t.Fatal(err)
	}
	want := independentManifest(t, f.root, demoTree)
	if string(got) != want {
		t.Fatalf("manifest mismatch:\n%s\nwant\n%s", got, want)
	}
	again, _ := Generate(f.root, demoTree)
	if !bytes.Equal(got, again) {
		t.Fatal("Generate is not deterministic")
	}
}

func TestGenerateRefusesBadTrees(t *testing.T) {
	f := newFx(t)
	os.Remove(f.p(demoTree + "/PROVENANCE.md"))
	if _, err := Generate(f.root, demoTree); err == nil || !strings.Contains(err.Error(), "PROVENANCE.md") {
		t.Fatalf("want PROVENANCE.md error, got %v", err)
	}
	f = newFx(t)
	write(t, f.root, "outside/z.txt", "z")
	if err := os.Symlink(f.p("outside/z.txt"), f.p(demoTree+"/z.txt")); err != nil {
		t.Skip(err)
	}
	if _, err := Generate(f.root, demoTree); err == nil || !strings.Contains(err.Error(), "symlink not allowed") {
		t.Fatalf("want symlink error, got %v", err)
	}
}

func TestManifestPathFor(t *testing.T) {
	if p, err := ManifestPathFor("skills/aep"); err != nil || p != ".github/vendor/skills__aep.sha256" {
		t.Fatalf("got %q %v", p, err)
	}
	for _, bad := range []string{"", "a__b", "../x", "/x", "a/../b"} {
		if _, err := ManifestPathFor(bad); err == nil {
			t.Errorf("ManifestPathFor(%q) should fail", bad)
		}
	}
	if tr, err := TreeForManifest("skills__aep.sha256"); err != nil || tr != "skills/aep" {
		t.Fatalf("TreeForManifest: %q %v", tr, err)
	}
	for _, bad := range []string{"skills.sha256x", "__a.sha256", "a____b.sha256", "a__.sha256", ".sha256", "a/b.sha256"} {
		if _, err := TreeForManifest(bad); err == nil {
			t.Errorf("TreeForManifest(%q) should fail", bad)
		}
	}
}

func TestVerifyAll(t *testing.T) {
	f := newFx(t)
	if fails := VerifyAll(f.root); len(fails) != 0 {
		t.Fatalf("clean: %q", fails)
	}
	write(t, f.root, demoTree+"/a.txt", "alphb\n")
	anyHas(t, VerifyAll(f.root), "a.txt", "content mismatch")

	// no manifests at all must fail closed
	empty := t.TempDir()
	anyHas(t, VerifyAll(empty), "no manifests")
	os.MkdirAll(filepath.Join(empty, ".github", "vendor"), 0o755)
	anyHas(t, VerifyAll(empty), "no manifests")

	// stray entry in the registry directory
	g := newFx(t)
	write(t, g.root, ".github/vendor/README.txt", "x")
	anyHas(t, VerifyAll(g.root), "README.txt", "unexpected")

	// symlinked registry directory
	h := newFx(t)
	os.Rename(h.p(".github/vendor"), h.p("realvendor"))
	if err := os.Symlink(h.p("realvendor"), h.p(".github/vendor")); err != nil {
		t.Skip(err)
	}
	anyHas(t, VerifyAll(h.root), "symlink")

	// manifest naming a tree that is absent
	k := newFx(t)
	os.RemoveAll(k.p(demoTree))
	anyHas(t, VerifyAll(k.root), "does not exist")
}

// The one real vendored tree today. Runs against the working tree.
func TestRealTreeSkillsAep(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if fails := Verify(root, "skills/aep", ".github/vendor/skills__aep.sha256"); len(fails) != 0 {
		t.Fatalf("skills/aep does not verify: %q", fails)
	}
	if fails := VerifyAll(root); len(fails) != 0 {
		t.Fatalf("VerifyAll: %q", fails)
	}
}

func TestFreshnessRecord(t *testing.T) {
	f := newFx(t)
	out := f.p("run/record.json")
	if err := WriteFreshness(f.root, "2026-12-12T00:00:00Z", out); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	var rec struct {
		SchemaVersion   int    `json:"schema_version"`
		Lane            string `json:"lane"`
		Mode            string `json:"mode"`
		At              string `json:"at"`
		UpstreamChecked bool   `json:"upstream_checked"`
		AutoUpdate      bool   `json:"auto_update"`
		Trees           []struct {
			Tree      string `json:"tree"`
			Pinned    string `json:"pinned"`
			Integrity string `json:"integrity"`
		} `json:"trees"`
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		t.Fatal(err)
	}
	if rec.SchemaVersion != 1 || rec.Lane != "vendor-freshness" || rec.Mode != "record-only" || rec.At != "2026-12-12T00:00:00Z" ||
		rec.UpstreamChecked || rec.AutoUpdate || len(rec.Trees) != 1 ||
		rec.Trees[0].Tree != demoTree || rec.Trees[0].Pinned != "0123456789abcdef0123456789abcdef01234567" || rec.Trees[0].Integrity != "ok" {
		t.Fatalf("unexpected record: %s", b)
	}
	if !bytes.HasSuffix(b, []byte("\n")) {
		t.Fatal("record must end with a newline")
	}

	// existing output is never overwritten
	if err := WriteFreshness(f.root, "2026-12-12T00:00:00Z", out); err == nil {
		t.Fatal("must refuse to overwrite an existing record")
	}
	// bad timestamp
	if err := WriteFreshness(f.root, "yesterday", f.p("run/r2.json")); err == nil || !strings.Contains(err.Error(), "RFC 3339") {
		t.Fatalf("want RFC 3339 error, got %v", err)
	}
	// failing tree is recorded as fail, not skipped
	write(t, f.root, demoTree+"/a.txt", "alphb\n")
	if err := WriteFreshness(f.root, "2026-12-12T00:00:00Z", f.p("run/r3.json")); err != nil {
		t.Fatal(err)
	}
	b3, _ := os.ReadFile(f.p("run/r3.json"))
	if !strings.Contains(string(b3), `"integrity": "fail"`) {
		t.Fatalf("failing tree not recorded as fail: %s", b3)
	}
}

func TestFreshnessRefusesSymlinkedOutputParent(t *testing.T) {
	f := newFx(t)
	os.Mkdir(f.p("real"), 0o755)
	if err := os.Symlink(f.p("real"), f.p("link")); err != nil {
		t.Skip(err)
	}
	err := WriteFreshness(f.root, "2026-12-12T00:00:00Z", f.p("link/rec.json"))
	if err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("want symlink refusal, got %v", err)
	}
	if _, e := os.Stat(f.p("real/rec.json")); e == nil {
		t.Fatal("record was written through a symlink")
	}
}

func TestFreshnessWithNoManifestsFailsClosed(t *testing.T) {
	root := t.TempDir()
	err := WriteFreshness(root, "2026-12-12T00:00:00Z", filepath.Join(root, "r.json"))
	if err == nil || !strings.Contains(err.Error(), "no manifests") {
		t.Fatalf("want no manifests error, got %v", err)
	}
}

// SUB-0007.3 / T10: the freshness lane records its run in the cron register.
// The register is append-only JSONL: a second run adds a line and never
// rewrites the first.
func TestFreshnessRegisterRecordsRuns(t *testing.T) {
	f := newFx(t)
	clearEnv(t, "CI")
	clearEnv(t, "GITHUB_ACTIONS")
	reg := f.p("run/cron-register.jsonl")
	run := func(at string) (int, string, string) {
		var o, e bytes.Buffer
		c := Run([]string{"freshness", "-root", f.root, "-at", at, "-register", reg}, &o, &e)
		return c, o.String(), e.String()
	}
	if c, o, e := run("2026-12-12T00:00:00Z"); c != 0 {
		t.Fatalf("first run: exit %d, want 0 (stdout %q stderr %q)", c, o, e)
	}
	first, err := os.ReadFile(reg)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(first), "\n"), "\n")
	if len(lines) != 1 {
		t.Fatalf("register has %d lines after one run, want 1: %q", len(lines), first)
	}
	var rec struct {
		SchemaVersion   int    `json:"schema_version"`
		Lane            string `json:"lane"`
		Mode            string `json:"mode"`
		At              string `json:"at"`
		UpstreamChecked bool   `json:"upstream_checked"`
		AutoUpdate      bool   `json:"auto_update"`
		Trees           []struct {
			Tree      string `json:"tree"`
			Pinned    string `json:"pinned"`
			Integrity string `json:"integrity"`
		} `json:"trees"`
	}
	dec := json.NewDecoder(strings.NewReader(lines[0]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		t.Fatalf("register line is not a record: %v (%q)", err, lines[0])
	}
	if rec.SchemaVersion != 1 || rec.Lane != "vendor-freshness" || rec.Mode != "record-only" ||
		rec.At != "2026-12-12T00:00:00Z" || rec.UpstreamChecked || rec.AutoUpdate || len(rec.Trees) != 1 {
		t.Fatalf("unexpected register record: %s", lines[0])
	}
	// a second run appends; the first line is untouched
	if c, _, e := run("2026-12-13T00:00:00Z"); c != 0 {
		t.Fatalf("second run: exit %d (%q)", c, e)
	}
	second, _ := os.ReadFile(reg)
	if !strings.HasPrefix(string(second), string(first)) {
		t.Fatalf("second run rewrote the register:\n%s", second)
	}
	if got := strings.Count(string(second), "\n"); got != 2 {
		t.Fatalf("register has %d lines after two runs, want 2", got)
	}
}

// The register is a log: a bad input or an unsafe path is refused and the
// existing content is left byte-identical.
func TestFreshnessRegisterFailsClosed(t *testing.T) {
	f := newFx(t)
	at := "2026-12-12T00:00:00Z"
	if err := AppendRegister(f.root, "yesterday", f.p("r1.jsonl")); err == nil || !strings.Contains(err.Error(), "RFC 3339") {
		t.Fatalf("want RFC 3339 error, got %v", err)
	}
	if err := AppendRegister(f.root, at, filepath.Join(t.TempDir(), "r.jsonl")); err == nil || !strings.Contains(err.Error(), "inside -root") {
		t.Fatalf("want inside-root error, got %v", err)
	}
	write(t, f.root, "reg.jsonl", `{"partial":`)
	if err := AppendRegister(f.root, at, f.p("reg.jsonl")); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("want incomplete-line refusal, got %v", err)
	}
	if v, _ := os.ReadFile(f.p("reg.jsonl")); string(v) != `{"partial":` {
		t.Fatalf("register was modified: %q", v)
	}
	os.Mkdir(f.p("dir.jsonl"), 0o755)
	if err := AppendRegister(f.root, at, f.p("dir.jsonl")); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("want not-a-regular-file error, got %v", err)
	}
	if err := os.Symlink(f.p("reg.jsonl"), f.p("link.jsonl")); err != nil {
		t.Skip(err)
	}
	if err := AppendRegister(f.root, at, f.p("link.jsonl")); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("want symlink refusal, got %v", err)
	}
}

// TestAppendRegisterChecksTheOpenedFile: if the register is replaced between
// the path check and the append, the last-byte check must apply to the file
// actually opened, and nothing may be written to an unvalidated file.
func TestAppendRegisterChecksTheOpenedFile(t *testing.T) {
	f := newFx(t)
	at := "2026-12-12T00:00:00Z"
	write(t, f.root, "reg.jsonl", "{\"ok\":1}\n")
	write(t, f.root, "other.jsonl", `{"partial":`)
	old := openRegister
	openRegister = func(name string, flag int, perm os.FileMode) (*os.File, error) {
		return os.OpenFile(f.p("other.jsonl"), flag, perm)
	}
	defer func() { openRegister = old }()
	err := AppendRegister(f.root, at, f.p("reg.jsonl"))
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("want the incomplete-line refusal on the opened file, got %v", err)
	}
	if v, _ := os.ReadFile(f.p("other.jsonl")); string(v) != `{"partial":` {
		t.Fatalf("an unvalidated file was written: %q", v)
	}
}

func TestRunExitCodes(t *testing.T) {
	f := newFx(t)
	clearEnv(t, "CI")
	clearEnv(t, "GITHUB_ACTIONS")
	run := func(args ...string) (int, string, string) {
		var o, e bytes.Buffer
		c := Run(args, &o, &e)
		return c, o.String(), e.String()
	}
	if c, o, _ := run("verify", "-root", f.root, "-tree", demoTree, "-manifest", demoManifest); c != 0 || !strings.Contains(o, "ok") {
		t.Fatalf("clean: %d %q", c, o)
	}
	if c, o, _ := run("verify", "-root", f.root, "-all"); c != 0 || !strings.Contains(o, "ok") {
		t.Fatalf("clean -all: %d %q", c, o)
	}
	write(t, f.root, demoTree+"/a.txt", "alphb\n")
	c, _, e := run("verify", "-root", f.root, "-tree", demoTree, "-manifest", demoManifest)
	if c != 1 || !strings.Contains(e, "FAIL:") || !strings.Contains(e, "content mismatch") {
		t.Fatalf("edited: %d %q", c, e)
	}
	for _, bad := range [][]string{{}, {"nope"}, {"verify"}, {"verify", "-root", f.root}, {"verify", "-root", f.root, "-all", "-tree", demoTree},
		{"verify", "-root", f.root, "-tree", demoTree, "extra"}, {"generate", "-root", f.root}, {"freshness"},
		{"freshness", "-root", f.root, "-at", "2026-12-12T00:00:00Z"},
		{"freshness", "-root", f.root, "-at", "2026-12-12T00:00:00Z", "-out", "x.json", "-register", "r.jsonl"},
		{"freshness", "-root", f.root, "-register", "r.jsonl"}} {
		if c, _, _ := run(bad...); c != 2 {
			t.Errorf("args %q: want exit 2, got %d", bad, c)
		}
	}
}

func TestRunGenerateIsDeliberateAndRefusedInCI(t *testing.T) {
	f := newFx(t)
	os.Remove(f.p(demoManifest))
	var o, e bytes.Buffer
	t.Setenv("CI", "true")
	if c := Run([]string{"generate", "-root", f.root, "-tree", demoTree, "-manifest", demoManifest}, &o, &e); c != 1 || !strings.Contains(e.String(), "CI") {
		t.Fatalf("CI generate: %d %q", c, e.String())
	}
	if _, err := os.Lstat(f.p(demoManifest)); err == nil {
		t.Fatal("manifest was written under CI=true")
	}
	clearEnv(t, "CI")
	clearEnv(t, "GITHUB_ACTIONS")
	o.Reset()
	e.Reset()
	if c := Run([]string{"generate", "-root", f.root, "-tree", demoTree, "-manifest", demoManifest}, &o, &e); c != 0 {
		t.Fatalf("generate: %d %q", c, e.String())
	}
	b, _ := os.ReadFile(f.p(demoManifest))
	if string(b) != independentManifest(t, f.root, demoTree) {
		t.Fatalf("generated manifest differs:\n%s", b)
	}
	// and the generated manifest verifies
	if fails := f.verify(); len(fails) != 0 {
		t.Fatalf("generated manifest does not verify: %q", fails)
	}
}

func TestRunGenerateRefusesSymlinkedManifestTarget(t *testing.T) {
	f := newFx(t)
	clearEnv(t, "CI")
	clearEnv(t, "GITHUB_ACTIONS")
	b, _ := os.ReadFile(f.p(demoManifest))
	write(t, f.root, "victim.txt", "precious")
	os.Remove(f.p(demoManifest))
	if err := os.Symlink(f.p("victim.txt"), f.p(demoManifest)); err != nil {
		t.Skip(err)
	}
	_ = b
	var o, e bytes.Buffer
	if c := Run([]string{"generate", "-root", f.root, "-tree", demoTree, "-manifest", demoManifest}, &o, &e); c != 1 || !strings.Contains(e.String(), "symlink") {
		t.Fatalf("want refusal, got %d %q", c, e.String())
	}
	if v, _ := os.ReadFile(f.p("victim.txt")); string(v) != "precious" {
		t.Fatal("generate wrote through a symlink")
	}
}

// TASK-0006 carried from TASK-0007: every PROVENANCE.md must sit in a registered tree.

func TestVerifyAllRejectsUnregisteredProvenance(t *testing.T) {
	f := newFx(t)
	write(t, f.root, "third_party/other/PROVENANCE.md", goodProv)
	write(t, f.root, "third_party/other/x.txt", "x\n")
	anyHas(t, VerifyAll(f.root), "third_party/other/PROVENANCE.md", "unregistered")
}

func TestVerifyAllRejectsUnregisteredProvenanceCaseVariant(t *testing.T) {
	f := newFx(t)
	write(t, f.root, "third_party/other/Provenance.MD", goodProv)
	anyHas(t, VerifyAll(f.root), "third_party/other/Provenance.MD", "unregistered")
}

func TestVerifyAllRejectsSymlinkNamedProvenance(t *testing.T) {
	f := newFx(t)
	write(t, f.root, "elsewhere.txt", "x")
	if err := os.MkdirAll(f.p("third_party/other"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(f.p("elsewhere.txt"), f.p("third_party/other/PROVENANCE.md")); err != nil {
		t.Skip(err)
	}
	anyHas(t, VerifyAll(f.root), "third_party/other/PROVENANCE.md", "unregistered")
}

// A manifest deleted while its tree stays: the surviving PROVENANCE.md exposes it
// even though another tree keeps the registry non-empty.
func TestVerifyAllRejectsTreeWhoseManifestWasDeleted(t *testing.T) {
	f := newFx(t)
	write(t, f.root, "third_party/second/PROVENANCE.md", goodProv)
	write(t, f.root, "third_party/second/b.txt", "b\n")
	write(t, f.root, ".github/vendor/third_party__second.sha256", independentManifest(t, f.root, "third_party/second"))
	if fails := VerifyAll(f.root); len(fails) != 0 {
		t.Fatalf("two registered trees must pass: %q", fails)
	}
	if err := os.Remove(f.p(".github/vendor/third_party__second.sha256")); err != nil {
		t.Fatal(err)
	}
	anyHas(t, VerifyAll(f.root), "third_party/second/PROVENANCE.md", "unregistered")
}

func TestVerifyAllProvenanceScanScope(t *testing.T) {
	f := newFx(t)
	// the one deliberate broken fixture is exempt, by exact path only
	write(t, f.root, "eval/vendor/broken-pin/tree/PROVENANCE.md", goodProv)
	// .git content is not repository content
	write(t, f.root, ".git/PROVENANCE.md", goodProv)
	if fails := VerifyAll(f.root); len(fails) != 0 {
		t.Fatalf("exempt paths must not fail: %q", fails)
	}
	// a sibling under eval/vendor/ is NOT exempt
	write(t, f.root, "eval/vendor/other/PROVENANCE.md", goodProv)
	anyHas(t, VerifyAll(f.root), "eval/vendor/other/PROVENANCE.md", "unregistered")
	// nor is a nested directory of the exempt fixture
	g := newFx(t)
	write(t, g.root, "eval/vendor/broken-pin/tree/deeper/PROVENANCE.md", goodProv)
	anyHas(t, VerifyAll(g.root), "eval/vendor/broken-pin/tree/deeper/PROVENANCE.md", "unregistered")
}

func TestVerifyAllRealTreeHasNoUnregisteredProvenance(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range VerifyAll(root) {
		if strings.Contains(f, "unregistered") {
			t.Fatalf("real tree: %s", f)
		}
	}
}

// TASK-0007 Minor (a): generate refuses under GITHUB_ACTIONS as well as CI.
func TestRunGenerateRefusedUnderGithubActions(t *testing.T) {
	f := newFx(t)
	os.Remove(f.p(demoManifest))
	clearEnv(t, "CI")
	t.Setenv("GITHUB_ACTIONS", "true")
	var o, e bytes.Buffer
	if c := Run([]string{"generate", "-root", f.root, "-tree", demoTree, "-manifest", demoManifest}, &o, &e); c != 1 || !strings.Contains(e.String(), "GITHUB_ACTIONS") {
		t.Fatalf("GITHUB_ACTIONS generate: %d %q", c, e.String())
	}
	if _, err := os.Lstat(f.p(demoManifest)); err == nil {
		t.Fatal("manifest was written under GITHUB_ACTIONS")
	}
}

// Prefix matching must be on whole path components: registered third_party/demo must not
// cover an unregistered sibling third_party/demox.
func TestVerifyAllSiblingPrefixIsNotRegistered(t *testing.T) {
	f := newFx(t)
	write(t, f.root, "third_party/demox/PROVENANCE.md", goodProv)
	write(t, f.root, "third_party/demo-two/PROVENANCE.md", goodProv)
	fails := VerifyAll(f.root)
	anyHas(t, fails, "third_party/demox/PROVENANCE.md", "unregistered")
	anyHas(t, fails, "third_party/demo-two/PROVENANCE.md", "unregistered")
}

// ---- fix round 2: an empty -root must not silently mean the current directory ----

func TestRunEmptyRootIsAUsageError(t *testing.T) {
	for _, args := range [][]string{
		{"verify", "-root", "", "-all"},
		{"verify", "-root", "", "-tree", demoTree},
		{"generate", "-root", "", "-tree", demoTree},
		{"freshness", "-root", "", "-at", "2026-01-01T00:00:00Z", "-out", "x.json"},
	} {
		var o, e bytes.Buffer
		if c := Run(args, &o, &e); c != 2 || strings.Contains(o.String(), "ok") {
			t.Errorf("%q: want exit 2, got %d (%q)", args, c, o.String())
		}
	}
	// from inside a CLEAN registered tree, an empty root must still be refused (not read as ".")
	g := newFx(t)
	t.Chdir(g.root)
	if f := VerifyAll(""); len(f) == 0 {
		t.Error(`VerifyAll("") passed by treating the empty root as the current directory`)
	}
	if f := Verify("", demoTree, demoManifest); len(f) == 0 {
		t.Error(`Verify with an empty root passed`)
	}
}

// clearEnv makes name genuinely absent for the test (t.Setenv(name, "") would
// leave it set-but-empty, which the CI guard now treats as set), and restores it.
func clearEnv(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "")
	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
}

// Fix round 3 (F8): the documented rule is "CI or GITHUB_ACTIONS set to any value".
// An empty value is still set, so generate must refuse.
func TestRunGenerateRefusedWhenCIVariableIsSetButEmpty(t *testing.T) {
	for _, name := range []string{"CI", "GITHUB_ACTIONS"} {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			os.Remove(f.p(demoManifest))
			clearEnv(t, "CI")
			clearEnv(t, "GITHUB_ACTIONS")
			t.Setenv(name, "")
			var o, e bytes.Buffer
			c := Run([]string{"generate", "-root", f.root, "-tree", demoTree, "-manifest", demoManifest}, &o, &e)
			if c != 1 || !strings.Contains(e.String(), "refused") || !strings.Contains(e.String(), name) {
				t.Fatalf("%s set but empty: want refusal naming it, got %d %q", name, c, e.String())
			}
			if _, err := os.Lstat(f.p(demoManifest)); err == nil {
				t.Fatalf("manifest was written with %s set to empty", name)
			}
		})
	}
	// control: both genuinely absent still generates
	f := newFx(t)
	os.Remove(f.p(demoManifest))
	clearEnv(t, "CI")
	clearEnv(t, "GITHUB_ACTIONS")
	var o, e bytes.Buffer
	if c := Run([]string{"generate", "-root", f.root, "-tree", demoTree, "-manifest", demoManifest}, &o, &e); c != 0 {
		t.Fatalf("generate with both unset: %d %q", c, e.String())
	}
}
