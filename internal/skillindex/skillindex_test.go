package skillindex

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const testPin = "d7ee79f2b696fb1880ecf71e8887e7c3479734ff"

const routingTSV = `# id	tier	phases	roles	flags
alpha	C	build	im	-
bravo	M	build	im,rv	-
charlie	S	plan	pl	-
delta	S	build	im	scripts_withheld
echo	W	-	-	copyleft
golf	R	ops	ops	needs_env
hotel	S	release	rl	owner_gated
`

const readmeTable = `# Skills

| Skill | Source | License | Notes |
|---|---|---|---|
| ` + "`alpha`" + ` | upstream/alpha | MIT | |
| [bravo](bravo/) | upstream/bravo | MIT | |
| charlie | upstream/charlie | Apache-2.0 | |
| delta | upstream/delta | MIT | |
| echo | upstream/echo | CC BY-SA 4.0 | |
| golf | upstream/golf | MIT | |
| hotel | upstream/hotel | MIT | |
`

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// makeSource creates a fake untrusted AEP skills/ checkout.
func makeSource(t *testing.T) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "src")
	write(t, filepath.Join(src, "README.md"), readmeTable)
	write(t, filepath.Join(src, "alpha/SKILL.md"), "---\nname: alpha\ndescription: \"Alpha does the core thing.\"\nlicense: MIT\nunknown_key: ignored\n---\n# Alpha\n\nbody\n")
	write(t, filepath.Join(src, "alpha/references/a.md"), "# ref a\n")
	write(t, filepath.Join(src, "alpha/LICENSE"), "MIT text\n")
	write(t, filepath.Join(src, "alpha/COPYING"), "copying\n")
	write(t, filepath.Join(src, "bravo/SKILL.md"), "\n# Bravo Skill\n\nno frontmatter here\n")
	write(t, filepath.Join(src, "charlie/SKILL.md"), "---\nname: charlie\n# a comment\ndescription: >\n  one two\n  three   four\n---\nbody\n")
	write(t, filepath.Join(src, "delta/SKILL.md"), "---\nname: delta\ndescription: Delta with code\n---\nbody\n")
	write(t, filepath.Join(src, "delta/scripts/x.mjs"), "console.log('x')\n")
	write(t, filepath.Join(src, "delta/scripts/Y.MJS"), "console.log('y')\n")
	write(t, filepath.Join(src, "delta/run.sh"), "#!/bin/sh\n")
	write(t, filepath.Join(src, "delta/page.html"), "<html></html>\n")
	write(t, filepath.Join(src, "delta/data.json"), "{}\n")
	write(t, filepath.Join(src, "delta/assets/p.png"), "png")
	write(t, filepath.Join(src, "delta/license"), "lowercase license, not an allowed base name\n")
	write(t, filepath.Join(src, "delta/notes.txt"), "notes\n")
	write(t, filepath.Join(src, "echo/SKILL.md"), "---\nname: echo\ndescription: copyleft\n---\n")
	write(t, filepath.Join(src, "golf/SKILL.md"), "---\nname: golf\ndescription: reference only\n---\n")
	write(t, filepath.Join(src, "hotel/SKILL.md"), "---\nname: hotel\ndescription: merges things\n---\n")
	write(t, filepath.Join(src, "paperthin/README.md"), "# paperthin attribution\n")
	write(t, filepath.Join(src, "paperthin/tool.js"), "x\n")
	write(t, filepath.Join(src, "paperthin-attribution/NOTICE"), "notice\n")
	return src
}

type fixture struct {
	src, root, out, routing string
}

// build creates a source, optionally mutates it (and routing), and builds.
func newFixture(t *testing.T, mutate func(f *fixture)) *fixture {
	t.Helper()
	f := &fixture{src: makeSource(t), root: t.TempDir()}
	f.out = filepath.Join(f.root, "skills", "aep")
	f.routing = filepath.Join(f.out, "routing.tsv")
	write(t, f.routing, routingTSV)
	if mutate != nil {
		mutate(f)
	}
	return f
}

func (f *fixture) opts() BuildOptions {
	return BuildOptions{Src: f.src, Pin: testPin, Routing: f.routing, Out: f.out,
		Upstream: "pratik-saptarshi/autonomous-engineering-platform", Branch: "develop"}
}

func mustBuild(t *testing.T, f *fixture) {
	t.Helper()
	if err := Build(f.opts()); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
}

const masterOK = `---
name: autonomous-secure-SDLC
description: Invoke first. Routes skills for ASP builders.
---
# Master

ASP wins over every skill. Read AGENTS.md first. Index files live in skills/aep/index/.
Owner-gated, never to agent surfaces: hotel.
`

func writeNotices(t *testing.T, out string) {
	t.Helper()
	write(t, filepath.Join(out, "NOTICES/apache-2.0.LICENSE"), "                                 Apache License\n                           Version 2.0, January 2004\n")
	write(t, filepath.Join(out, "NOTICES/README.md"), "# Notices\n")
}

func writeMaster(t *testing.T, root, content string) {
	t.Helper()
	write(t, filepath.Join(root, ".claude/skills/autonomous-secure-SDLC/SKILL.md"), content)
}

// fullFixture: built library plus a valid master; source deleted afterwards
// to prove Verify never needs it.
func fullFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, nil)
	mustBuild(t, f)
	writeNotices(t, f.out)
	writeMaster(t, f.root, masterOK)
	if err := os.RemoveAll(f.src); err != nil {
		t.Fatal(err)
	}
	return f
}

func editManifest(t *testing.T, f *fixture, fn func(m map[string]any)) {
	t.Helper()
	p := filepath.Join(f.out, "MANIFEST.json")
	dec := json.NewDecoder(strings.NewReader(readFile(t, p)))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatal(err)
	}
	fn(m)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		t.Fatal(err)
	}
	write(t, p, buf.String())
}

func skillsOf(m map[string]any) []any { return m["skills"].([]any) }

func skillByID(m map[string]any, id string) map[string]any {
	for _, s := range skillsOf(m) {
		if sm := s.(map[string]any); sm["id"] == id {
			return sm
		}
	}
	return nil
}

func loadManifest(t *testing.T, f *fixture) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(f.out, "MANIFEST.json"))), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func TestParseFrontmatter(t *testing.T) {
	cases := []struct {
		name   string
		in     string
		ok     bool
		wantKV map[string]string
	}{
		{"scalar", "---\nname: a\ndescription: hello world\n---\nbody", true, map[string]string{"name": "a", "description": "hello world"}},
		{"quotes", "---\nname: \"a\"\ndescription: 'it works'\n---\n", true, map[string]string{"name": "a", "description": "it works"}},
		{"folded", "---\ndescription: >\n  one\n  two\nname: x\n---\n", true, map[string]string{"description": "one two", "name": "x"}},
		{"literal", "---\ndescription: |\n  one\n  two\n---\n", true, map[string]string{"description": "one\ntwo"}},
		{"comment", "---\n# note\nname: a\n---\n", true, map[string]string{"name": "a"}},
		{"unknown keys kept harmlessly", "---\nfoo: bar\nname: a\n---\n", true, map[string]string{"name": "a", "foo": "bar"}},
		{"crlf", "---\r\nname: a\r\n---\r\nbody", true, map[string]string{"name": "a"}},
		{"no fence", "# Title\nbody\n", false, nil},
		{"unterminated fence", "---\nname: a\nbody never closed\n", false, nil},
		{"empty", "", false, nil},
		{"fence only", "---", false, nil},
		{"leading blank line is not frontmatter", "\n---\nname: a\n---\n", false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := ParseFrontmatter([]byte(c.in))
			if ok != c.ok {
				t.Fatalf("ok = %v, want %v", ok, c.ok)
			}
			for k, v := range c.wantKV {
				if got[k] != v {
					t.Errorf("key %q = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestBuildManifestContent(t *testing.T) {
	f := newFixture(t, nil)
	mustBuild(t, f)
	m := loadManifest(t, f)

	if m["schema"].(float64) != 1 {
		t.Errorf("schema = %v", m["schema"])
	}
	src := m["source"].(map[string]any)
	if src["commit"] != testPin || src["branch"] != "develop" || src["repo"] != "pratik-saptarshi/autonomous-engineering-platform" {
		t.Errorf("source = %v", src)
	}
	var ids []string
	for _, s := range skillsOf(m) {
		ids = append(ids, s.(map[string]any)["id"].(string))
	}
	if want := []string{"alpha", "bravo", "charlie", "delta", "golf", "hotel"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("skill ids = %v, want %v", ids, want)
	}
	alpha := skillByID(m, "alpha")
	body := readFile(t, filepath.Join(f.out, "lib/alpha/SKILL.md"))
	if alpha["sha256"] != sha(body) || int(alpha["bytes"].(float64)) != len(body) ||
		int(alpha["est_tokens"].(float64)) != len(body)/4 || alpha["path"] != "lib/alpha/SKILL.md" {
		t.Errorf("alpha entry wrong: %v", alpha)
	}
	if alpha["desc"] != "Alpha does the core thing." || alpha["license"] != "MIT" || alpha["license_source"] != "readme" {
		t.Errorf("alpha desc/license wrong: %v", alpha)
	}
	if alpha["heavy"] != false {
		t.Errorf("alpha heavy = %v", alpha["heavy"])
	}
	var files []string
	for _, x := range alpha["files"].([]any) {
		files = append(files, x.(map[string]any)["path"].(string))
	}
	if want := []string{"COPYING", "LICENSE", "references/a.md"}; !reflect.DeepEqual(files, want) {
		t.Errorf("alpha files = %v, want %v", files, want)
	}
	bravo := skillByID(m, "bravo")
	if bravo["desc"] != "Bravo Skill" {
		t.Errorf("bravo desc = %q", bravo["desc"])
	}
	if !strings.Contains(strings.Join(toStrings(bravo["flags"]), ","), "no_frontmatter") {
		t.Errorf("bravo flags = %v, want no_frontmatter", bravo["flags"])
	}
	if skillByID(m, "charlie")["desc"] != "one two three four" {
		t.Errorf("charlie desc = %q", skillByID(m, "charlie")["desc"])
	}
	if skillByID(m, "charlie")["license"] != "Apache-2.0" {
		t.Errorf("charlie license")
	}

	// withheld files by reason class, case-insensitive extensions
	got := map[string]string{}
	for _, x := range skillByID(m, "delta")["withheld_files"].([]any) {
		xm := x.(map[string]any)
		got[xm["path"].(string)] = xm["reason"].(string)
	}
	want := map[string]string{"scripts/x.mjs": "script", "scripts/Y.MJS": "script", "run.sh": "script",
		"page.html": "markup", "data.json": "data", "assets/p.png": "other", "license": "other"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("delta withheld_files = %v, want %v", got, want)
	}
	for _, p := range []string{"lib/delta/scripts/x.mjs", "lib/delta/scripts/Y.MJS", "lib/delta/run.sh",
		"lib/delta/data.json", "lib/delta/license", "lib/delta/assets/p.png"} {
		if exists(filepath.Join(f.out, p)) {
			t.Errorf("%s must not be vendored", p)
		}
	}
	if !exists(filepath.Join(f.out, "lib/delta/notes.txt")) || !exists(filepath.Join(f.out, "lib/alpha/references/a.md")) {
		t.Error("md/txt companions must be vendored")
	}
	// W skill: not vendored, recorded under withheld
	if exists(filepath.Join(f.out, "lib/echo")) {
		t.Error("W skill echo vendored")
	}
	wh := m["withheld"].([]any)
	if len(wh) != 1 || wh[0].(map[string]any)["id"] != "echo" || !strings.Contains(strings.Join(toStrings(wh[0].(map[string]any)["flags"]), ","), "copyleft") {
		t.Errorf("withheld = %v", wh)
	}
	// attribution
	if !exists(filepath.Join(f.out, "lib/_attribution/paperthin/README.md")) || !exists(filepath.Join(f.out, "lib/_attribution/paperthin-attribution/NOTICE")) {
		t.Error("attribution content missing")
	}
	if exists(filepath.Join(f.out, "lib/_attribution/paperthin/tool.js")) {
		t.Error("attribution js vendored")
	}
	if len(m["attribution"].([]any)) != 2 {
		t.Errorf("attribution = %v", m["attribution"])
	}
	// no host info
	raw := readFile(t, filepath.Join(f.out, "MANIFEST.json"))
	for _, bad := range []string{f.root, f.src, os.TempDir()} {
		if strings.Contains(raw, bad) {
			t.Errorf("manifest leaks path %q", bad)
		}
	}
	if !strings.HasSuffix(raw, "}\n") || strings.HasSuffix(raw, "\n\n") {
		t.Error("manifest must end with exactly one newline")
	}
	// SOURCES.md
	srcs := readFile(t, filepath.Join(f.out, "SOURCES.md"))
	for _, s := range []string{testPin, "upstream/alpha", "Apache-2.0"} {
		if !strings.Contains(srcs, s) {
			t.Errorf("SOURCES.md missing %q", s)
		}
	}
}

func toStrings(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

func TestIndexContents(t *testing.T) {
	f := newFixture(t, nil)
	mustBuild(t, f)
	for _, ph := range []string{"intake", "spec", "plan", "build", "review", "integrate", "release", "supply", "ops", "writing"} {
		b, err := os.ReadFile(filepath.Join(f.out, "index", ph+".md"))
		if err != nil {
			t.Fatalf("index/%s.md: %v", ph, err)
		}
		if len(b) > 10000 {
			t.Errorf("index/%s.md is %d bytes", ph, len(b))
		}
	}
	b := readFile(t, filepath.Join(f.out, "index/build.md"))
	ia, ib, id := strings.Index(b, "| alpha |"), strings.Index(b, "| bravo |"), strings.Index(b, "| delta |")
	if ia < 0 || ib < 0 || id < 0 || !(ia < ib && ib < id) {
		t.Errorf("build index order wrong (C,M,S):\n%s", b)
	}
	ops := readFile(t, filepath.Join(f.out, "index/ops.md"))
	if strings.Contains(ops, "golf") {
		t.Error("R skill golf listed in ops index")
	}
	if strings.Contains(b, "echo") {
		t.Error("W skill listed")
	}
	if !strings.Contains(readFile(t, filepath.Join(f.out, "index/release.md")), "owner_gated") {
		t.Error("release index must show owner_gated flag")
	}
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		b, err := os.ReadFile(p)
		out[rel] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestBuildDeterministic(t *testing.T) {
	f := newFixture(t, nil)
	mustBuild(t, f)
	first := snapshot(t, f.out)
	// rebuild into the same dir (stale-file safety) and into a different dir
	mustBuild(t, f)
	if !reflect.DeepEqual(first, snapshot(t, f.out)) {
		t.Error("rebuild into same dir differs")
	}
	other := newFixture(t, nil)
	other.src = f.src
	mustBuild(t, other)
	if !reflect.DeepEqual(first, snapshot(t, other.out)) {
		var keys []string
		for k := range first {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		t.Errorf("build into a different directory differs (files: %v)", keys)
	}
}

// TestBuildCapCheckedBeforeReadingMore: the aggregate cap is enforced as the
// content is collected, so a tree that is already over it stops before later
// files are read into memory (bravo's NUL would otherwise be the first error).
func TestBuildCapCheckedBeforeReadingMore(t *testing.T) {
	f := newFixture(t, func(f *fixture) {
		big := strings.Repeat("a", maxFileBytes)
		write(t, filepath.Join(f.src, "alpha/big1.md"), big)
		write(t, filepath.Join(f.src, "alpha/big2.md"), big)
		write(t, filepath.Join(f.src, "bravo/SKILL.md"), "bad\x00\n")
	})
	err := Build(f.opts())
	if err == nil || !strings.Contains(err.Error(), "16 MiB") {
		t.Fatalf("error = %v, want the aggregate cap error before later files are read", err)
	}
}

// TestBuildFailureKeepsPreviousOutput: a build that fails must not destroy the
// output of the last good one (write into a staging dir, swap at the end).
func TestBuildFailureKeepsPreviousOutput(t *testing.T) {
	f := newFixture(t, nil)
	mustBuild(t, f)
	first := snapshot(t, f.out)
	if err := os.Chmod(f.out, 0o555); err != nil {
		t.Fatal(err)
	}
	err := Build(f.opts())
	if cerr := os.Chmod(f.out, 0o755); cerr != nil {
		t.Fatal(cerr)
	}
	if err == nil {
		t.Fatal("Build succeeded into a read-only output directory")
	}
	if !reflect.DeepEqual(first, snapshot(t, f.out)) {
		t.Error("a failed build destroyed the previous output")
	}
}

// TestSwapIntoRestoresOnFailure: a swap that fails after moving the old entry
// aside must put it back (the aside path is already qualified).
func TestSwapIntoRestoresOnFailure(t *testing.T) {
	out, stage := t.TempDir(), t.TempDir()
	write(t, filepath.Join(out, "lib", "SKILL.md"), "old")
	// No staged lib: the second rename fails after the old one was moved aside.
	if err := swapInto(out, stage, []string{"lib"}); err == nil {
		t.Fatal("swapInto succeeded with no staged lib")
	}
	b, err := os.ReadFile(filepath.Join(out, "lib", "SKILL.md"))
	if err != nil || string(b) != "old" {
		t.Fatalf("previous output lost after a failed swap: %q, %v", b, err)
	}
}

// TestBuildCreatesMissingOutDir: a fresh Out path (with missing parents) is
// created before staging, as the old direct writes did.
func TestBuildCreatesMissingOutDir(t *testing.T) {
	f := newFixture(t, nil)
	f.routing = filepath.Join(f.root, "routing.tsv")
	write(t, f.routing, routingTSV)
	f.out = filepath.Join(f.root, "fresh", "aep")
	mustBuild(t, f)
	if !exists(filepath.Join(f.out, "MANIFEST.json")) {
		t.Error("MANIFEST.json was not written into the fresh output directory")
	}
}

func TestBuildRemovesStaleOutput(t *testing.T) {
	f := newFixture(t, nil)
	write(t, filepath.Join(f.out, "lib/stale/SKILL.md"), "x")
	mustBuild(t, f)
	if exists(filepath.Join(f.out, "lib/stale")) {
		t.Error("stale lib dir survived rebuild")
	}
	if !exists(f.routing) {
		t.Error("routing.tsv must not be deleted by build")
	}
}

func TestBuildRejects(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(f *fixture)
		pin     string
		wantErr string
	}{
		{"gpl licence in readme", func(f *fixture) {
			write(t, filepath.Join(f.src, "README.md"), strings.Replace(readmeTable, "| delta | upstream/delta | MIT |", "| delta | upstream/delta | GPL-3.0 |", 1))
		}, testPin, "license"},
		{"missing licence everywhere", func(f *fixture) {
			write(t, filepath.Join(f.src, "README.md"), strings.Replace(readmeTable, "| delta | upstream/delta | MIT |", "| other | x | MIT |", 1))
		}, testPin, "license"},
		{"frontmatter gpl with no readme row", func(f *fixture) {
			write(t, filepath.Join(f.src, "README.md"), strings.Replace(readmeTable, "| delta | upstream/delta | MIT |", "", 1))
			write(t, filepath.Join(f.src, "delta/SKILL.md"), "---\nname: delta\nlicense: GPL-3.0\n---\n")
		}, testPin, "license"},
		{"id path traversal", func(f *fixture) {
			write(t, f.routing, routingTSV+"../evil\tS\tbuild\tim\t-\n")
		}, testPin, "invalid skill id"},
		{"id with slash", func(f *fixture) {
			write(t, f.routing, routingTSV+"a/b\tS\tbuild\tim\t-\n")
		}, testPin, "invalid skill id"},
		{"unknown tier", func(f *fixture) {
			write(t, f.routing, strings.Replace(routingTSV, "alpha\tC", "alpha\tZ", 1))
		}, testPin, "tier"},
		{"unknown phase", func(f *fixture) {
			write(t, f.routing, strings.Replace(routingTSV, "alpha\tC\tbuild", "alpha\tC\tnowhere", 1))
		}, testPin, "phase"},
		{"duplicate routing id", func(f *fixture) {
			write(t, f.routing, routingTSV+"alpha\tS\tbuild\tim\t-\n")
		}, testPin, "duplicate"},
		{"routing id missing in source", func(f *fixture) {
			write(t, f.routing, routingTSV+"ghost\tS\tbuild\tim\t-\n")
		}, testPin, "ghost"},
		{"source skill not in routing", func(f *fixture) {
			write(t, filepath.Join(f.src, "stray/SKILL.md"), "---\nname: stray\n---\n")
		}, testPin, "stray"},
		{"symlink escaping src", func(f *fixture) {
			outside := filepath.Join(t.TempDir(), "secret.md")
			write(t, outside, "secret")
			if err := os.Symlink(outside, filepath.Join(f.src, "alpha/escape.md")); err != nil {
				t.Skip("symlinks unsupported")
			}
		}, testPin, "escapes"},
		{"relative symlink escaping src", func(f *fixture) {
			if err := os.Symlink("../../../../etc/passwd", filepath.Join(f.src, "alpha/escape.md")); err != nil {
				t.Skip("symlinks unsupported")
			}
		}, testPin, "escapes"},
		{"symlinked skill dir escaping", func(f *fixture) {
			if err := os.Symlink(t.TempDir(), filepath.Join(f.src, "hotel2")); err != nil {
				t.Skip("symlinks unsupported")
			}
		}, testPin, "escapes"},
		{"short pin", nil, "abc123", "pin"},
		{"uppercase pin", nil, strings.ToUpper(testPin), "pin"},
		{"index over budget", func(f *fixture) {
			var rt strings.Builder
			rt.WriteString(routingTSV)
			for i := 0; i < 120; i++ {
				id := "bulk" + string(rune('a'+i/26)) + string(rune('a'+i%26))
				rt.WriteString(id + "\tS\tbuild\tim\t-\n")
				write(t, filepath.Join(f.src, id, "SKILL.md"), "---\nname: "+id+"\ndescription: "+strings.Repeat("word ", 40)+"\n---\n")
				write(t, filepath.Join(f.src, "README.md"), readFile(t, filepath.Join(f.src, "README.md"))+"| "+id+" | u | MIT | |\n")
			}
			write(t, f.routing, rt.String())
		}, testPin, "budget"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, c.mutate)
			o := f.opts()
			o.Pin = c.pin
			err := Build(o)
			if err == nil {
				t.Fatal("Build succeeded, want error")
			}
			if !strings.Contains(err.Error(), c.wantErr) || strings.Contains(err.Error(), "not implemented") {
				t.Fatalf("error = %q, want it to contain %q", err, c.wantErr)
			}
			if exists(filepath.Join(f.out, "lib")) || exists(filepath.Join(f.out, "MANIFEST.json")) {
				t.Error("failed build left output behind")
			}
		})
	}
}

func TestBuildNeverReadsOutsideOrExecutes(t *testing.T) {
	// A FIFO inside src must not block the build (no open on non-regular files).
	f := newFixture(t, nil)
	if err := mkfifo(filepath.Join(f.src, "alpha/pipe")); err != nil {
		t.Skip("mkfifo unavailable")
	}
	done := make(chan error, 1)
	go func() { done <- Build(f.opts()) }()
	if err := <-done; err != nil {
		t.Fatalf("Build with fifo: %v", err)
	}
	var found bool
	for _, x := range skillByID(loadManifest(t, f), "alpha")["withheld_files"].([]any) {
		if x.(map[string]any)["path"] == "pipe" {
			found = true
		}
	}
	if !found {
		t.Error("fifo should be recorded in withheld_files")
	}
}

func TestBuildMalformedFrontmatterNoPanic(t *testing.T) {
	bodies := []string{"---\nname: a\nno close", "---", "---\n---\n", "---\n: : :\n---\n", "---\ndescription: >\n", "\xef\xbb\xbf---\nname: a\n---\n"}
	for i, body := range bodies {
		f := newFixture(t, func(f *fixture) { write(t, filepath.Join(f.src, "bravo/SKILL.md"), body+"\n# Title line\n") })
		if err := Build(f.opts()); err != nil {
			t.Errorf("case %d: Build: %v", i, err)
		}
	}
}

func TestDescriptionTruncation(t *testing.T) {
	long := strings.Repeat("é", 300)
	f := newFixture(t, func(f *fixture) {
		write(t, filepath.Join(f.src, "alpha/SKILL.md"), "---\nname: alpha\ndescription: "+long+"\n---\n")
	})
	mustBuild(t, f)
	d := skillByID(loadManifest(t, f), "alpha")["desc"].(string)
	if n := len([]rune(d)); n != 200 || !strings.HasSuffix(d, "…") {
		t.Errorf("desc runes = %d, suffix ok = %v", n, strings.HasSuffix(d, "…"))
	}
	for _, line := range strings.Split(readFile(t, filepath.Join(f.out, "index/build.md")), "\n") {
		if strings.HasPrefix(line, "| alpha |") && !strings.Contains(line, strings.Repeat("é", 109)+"…") {
			t.Errorf("index desc not cut to 110 runes: %q", line)
		}
	}
}

func TestVerifyClean(t *testing.T) {
	f := fullFixture(t) // source already deleted: verify must be offline and source-free
	if got := Verify(f.root); len(got) != 0 {
		t.Fatalf("Verify on a clean tree failed: %v", got)
	}
}

func TestVerifyFailures(t *testing.T) {
	big := func(n int) string { return strings.Repeat("x", n) }
	cases := []struct {
		name   string
		mutate func(t *testing.T, f *fixture)
		want   string
	}{
		{"hash drift", func(t *testing.T, f *fixture) {
			p := filepath.Join(f.out, "lib/alpha/SKILL.md")
			write(t, p, readFile(t, p)+"x")
		}, "lib/alpha/SKILL.md: sha256 mismatch"},
		{"hash drift companion", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "lib/alpha/references/a.md"), "# ref b\n")
		}, "lib/alpha/references/a.md: sha256 mismatch"},
		{"skill dir without manifest entry", func(t *testing.T, f *fixture) {
			editManifest(t, f, func(m map[string]any) {
				var keep []any
				for _, s := range skillsOf(m) {
					if s.(map[string]any)["id"] != "charlie" {
						keep = append(keep, s)
					}
				}
				m["skills"] = keep
			})
		}, "lib/charlie: skill has no manifest entry"},
		{"manifest entry without files", func(t *testing.T, f *fixture) {
			if err := os.RemoveAll(filepath.Join(f.out, "lib/charlie")); err != nil {
				t.Fatal(err)
			}
		}, "manifest: skill charlie: lib/charlie/SKILL.md missing"},
		{"vendored file not in manifest", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "lib/alpha/extra.md"), "x")
		}, "lib/alpha/extra.md: file not in manifest"},
		{"disallowed extension", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "lib/alpha/evil.mjs"), "x")
		}, "lib/alpha/evil.mjs: disallowed file extension"},
		{"disallowed extension upper case", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "lib/alpha/EVIL.MJS"), "x")
		}, "lib/alpha/EVIL.MJS: disallowed file extension"},
		{"disallowed extension even if in manifest", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "lib/alpha/e.sh"), "x")
			editManifest(t, f, func(m map[string]any) {
				a := skillByID(m, "alpha")
				a["files"] = append(a["files"].([]any), map[string]any{"path": "e.sh", "sha256": sha("x")})
			})
		}, "lib/alpha/e.sh: disallowed file extension"},
		{"symlink in lib", func(t *testing.T, f *fixture) {
			if err := os.Symlink("SKILL.md", filepath.Join(f.out, "lib/alpha/link.md")); err != nil {
				t.Skip("symlinks unsupported")
			}
		}, "lib/alpha/link.md: symlink not allowed"},
		{"W tier present", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "lib/echo/SKILL.md"), "x")
		}, "lib/echo: W-tier skill present"},
		{"licence not allowed", func(t *testing.T, f *fixture) {
			editManifest(t, f, func(m map[string]any) { skillByID(m, "alpha")["license"] = "GPL-3.0" })
		}, "manifest: skill alpha: license \"GPL-3.0\" not allowed"},
		{"licence missing", func(t *testing.T, f *fixture) {
			editManifest(t, f, func(m map[string]any) { skillByID(m, "alpha")["license"] = "" })
		}, "manifest: skill alpha: license \"\" not allowed"},
		{"index missing", func(t *testing.T, f *fixture) {
			os.Remove(filepath.Join(f.out, "index/plan.md"))
		}, "index/plan.md: missing"},
		{"index too big", func(t *testing.T, f *fixture) {
			p := filepath.Join(f.out, "index/plan.md")
			write(t, p, readFile(t, p)+big(10001))
		}, "index/plan.md: 10"},
		{"index lists R skill", func(t *testing.T, f *fixture) {
			p := filepath.Join(f.out, "index/ops.md")
			write(t, p, readFile(t, p)+"| golf | R | ops | 5 | - | x |\n")
		}, "index/ops.md: lists R skill golf"},
		{"index lists W skill", func(t *testing.T, f *fixture) {
			p := filepath.Join(f.out, "index/ops.md")
			write(t, p, readFile(t, p)+"| echo | W | - | 5 | - | x |\n")
		}, "index/ops.md: lists W skill echo"},
		{"index differs from regenerated", func(t *testing.T, f *fixture) {
			p := filepath.Join(f.out, "index/build.md")
			write(t, p, strings.Replace(readFile(t, p), "| alpha |", "| alphb |", 1))
		}, "index/build.md: differs from regenerated"},
		{"manifest not canonical", func(t *testing.T, f *fixture) {
			p := filepath.Join(f.out, "MANIFEST.json")
			write(t, p, strings.Replace(readFile(t, p), "  \"schema\"", "    \"schema\"", 1))
		}, "MANIFEST.json: not in canonical form"},
		{"manifest compact", func(t *testing.T, f *fixture) {
			p := filepath.Join(f.out, "MANIFEST.json")
			var v any
			if err := json.Unmarshal([]byte(readFile(t, p)), &v); err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(v)
			write(t, p, string(b))
		}, "MANIFEST.json: not in canonical form"},
		{"extra auto-listed skill dir", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.root, ".claude/skills/other/SKILL.md"), "x")
		}, ".claude/skills: unexpected entry \"other\""},
		{"extra file in .claude/skills", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.root, ".claude/skills/README.md"), "x")
		}, ".claude/skills: unexpected entry \"README.md\""},
		{"master missing", func(t *testing.T, f *fixture) {
			os.RemoveAll(filepath.Join(f.root, ".claude/skills/autonomous-secure-SDLC"))
		}, "master SKILL.md: missing"},
		{"master too many lines", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, masterOK+strings.Repeat("l\n", 500))
		}, "master SKILL.md: 508 lines"},
		{"master too many tokens", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, masterOK+strings.Repeat(big(99)+"\n", 210))
		}, "master SKILL.md: est_tokens"},
		{"master wrong name", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "name: autonomous-secure-SDLC", "name: autonomous-secure-sdlc", 1))
		}, "master SKILL.md: frontmatter name"},
		{"master empty description", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "description: Invoke first. Routes skills for ASP builders.", "description:", 1))
		}, "master SKILL.md: description is empty"},
		{"master long description", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "Invoke first. Routes skills for ASP builders.", strings.Repeat("é", 1025), 1))
		}, "master SKILL.md: description has 1025 runes"},
		{"master no frontmatter", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, "# Master\nAGENTS.md skills/aep/index/ hotel\n")
		}, "master SKILL.md: frontmatter name"},
		{"master lacks AGENTS.md", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "AGENTS.md", "the guide", 1))
		}, "master SKILL.md: does not contain \"AGENTS.md\""},
		{"master lacks index path", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "skills/aep/index/", "somewhere", 1))
		}, "master SKILL.md: does not contain \"skills/aep/index/\""},
		{"master omits owner_gated skill", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "hotel", "none", 1))
		}, "master SKILL.md: does not mention owner_gated skill hotel"},
		{"master mentions owner_gated id only as substring", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "hotel", "hotelier", 1))
		}, "master SKILL.md: does not mention owner_gated skill hotel"},
		{"routing id without manifest entry", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "routing.tsv"), routingTSV+"ghost\tS\tbuild\tim\t-\n")
		}, "routing: id ghost has no manifest entry"},
		{"manifest skill not in routing", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "routing.tsv"), strings.Replace(routingTSV, "bravo\tM\tbuild\tim,rv\t-\n", "", 1))
		}, "manifest: skill bravo not in routing"},
		{"routing tier differs from manifest", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "routing.tsv"), strings.Replace(routingTSV, "alpha\tC", "alpha\tS", 1))
		}, "manifest: skill alpha: tier \"C\" differs from routing \"S\""},
		{"manifest absent", func(t *testing.T, f *fixture) {
			os.Remove(filepath.Join(f.out, "MANIFEST.json"))
		}, "MANIFEST.json: "},
		{"manifest path traversal", func(t *testing.T, f *fixture) {
			editManifest(t, f, func(m map[string]any) {
				a := skillByID(m, "alpha")
				a["files"] = append(a["files"].([]any), map[string]any{"path": "../../../../etc/passwd", "sha256": sha("x")})
			})
		}, "invalid path"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := fullFixture(t)
			c.mutate(t, f)
			got := Verify(f.root)
			joined := strings.Join(got, "\n")
			if len(got) == 0 || strings.Contains(joined, "not implemented") {
				t.Fatalf("Verify = %v, want failure containing %q", got, c.want)
			}
			if !strings.Contains(joined, c.want) {
				t.Fatalf("Verify failures:\n%s\nwant one containing %q", joined, c.want)
			}
			if again := Verify(f.root); !reflect.DeepEqual(got, again) {
				t.Errorf("Verify output not deterministic")
			}
			if !sort.StringsAreSorted(got) {
				t.Errorf("Verify output not sorted: %v", got)
			}
		})
	}
}

func TestVerifyListsEveryFailure(t *testing.T) {
	f := fullFixture(t)
	write(t, filepath.Join(f.out, "lib/alpha/evil.mjs"), "x")
	write(t, filepath.Join(f.out, "lib/echo/SKILL.md"), "x")
	write(t, filepath.Join(f.root, ".claude/skills/other/SKILL.md"), "x")
	got := strings.Join(Verify(f.root), "\n")
	for _, w := range []string{"evil.mjs: disallowed", "lib/echo: W-tier", "unexpected entry \"other\""} {
		if !strings.Contains(got, w) {
			t.Errorf("failure list missing %q:\n%s", w, got)
		}
	}
}

func TestRunCLI(t *testing.T) {
	f := newFixture(t, nil)
	var out, errb bytes.Buffer
	args := []string{"build", "-src", f.src, "-pin", testPin, "-routing", f.routing, "-out", f.out,
		"-upstream", "o/r", "-branch", "develop"}
	if code := Run(args, &out, &errb); code != 0 {
		t.Fatalf("build exit = %d, stderr = %s", code, errb.String())
	}
	writeNotices(t, f.out)
	writeMaster(t, f.root, masterOK)
	out.Reset()
	errb.Reset()
	if code := Run([]string{"verify", "-root", f.root}, &out, &errb); code != 0 {
		t.Fatalf("verify exit = %d, stderr = %s", code, errb.String())
	}
	write(t, filepath.Join(f.out, "lib/alpha/evil.mjs"), "x")
	write(t, filepath.Join(f.out, "lib/echo/SKILL.md"), "x")
	errb.Reset()
	if code := Run([]string{"verify", "-root", f.root}, &out, &errb); code != 1 {
		t.Fatalf("verify exit = %d, want 1", code)
	}
	if !strings.Contains(errb.String(), "evil.mjs") || !strings.Contains(errb.String(), "W-tier") {
		t.Errorf("stderr must list every failure:\n%s", errb.String())
	}
	for _, bad := range [][]string{nil, {"bogus"}, {"build"}, {"verify", "-nope"}, {"build", "-src", f.src}} {
		if code := Run(bad, &out, &errb); code != 2 {
			t.Errorf("Run(%v) = %d, want 2 (usage)", bad, code)
		}
	}
	// failing build exits 1
	if code := Run([]string{"build", "-src", f.src, "-pin", "bad", "-routing", f.routing, "-out", f.out}, &out, &errb); code != 1 {
		t.Errorf("failing build exit = %d, want 1", code)
	}
}
