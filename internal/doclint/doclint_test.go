package doclint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func base(t *testing.T) string {
	root := t.TempDir()
	put(t, root, "AGENTS.md", "# Agents\n")
	put(t, root, "README.md", "# Title\n\nSee [arch](docs/ARCH.md#overview) and [self](#title).\n")
	put(t, root, "docs/ARCH.md", "# Arch\n\n## Overview\n\nBack to [readme](../README.md).\n")
	return root
}

func has(t *testing.T, fails []string, subs ...string) {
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
	t.Fatalf("no failure containing all of %q; got %q", subs, fails)
}

func TestCleanTreePasses(t *testing.T) {
	if f := Check(base(t)); len(f) != 0 {
		t.Fatalf("clean tree failed: %q", f)
	}
}

func TestBrokenFileLink(t *testing.T) {
	r := base(t)
	put(t, r, "docs/ARCH.md", "# Arch\n\n[gone](./missing.md)\n")
	has(t, Check(r), "docs/ARCH.md:3", "missing.md", "does not exist")
}

func TestBrokenAnchorSameFileAndOtherFile(t *testing.T) {
	r := base(t)
	put(t, r, "README.md", "# Title\n\n[a](#nope) [b](docs/ARCH.md#absent)\n")
	f := Check(r)
	has(t, f, "README.md:3", "#nope", "anchor not found")
	has(t, f, "README.md:3", "docs/ARCH.md#absent", "anchor not found")
}

func TestAnchorSlugRules(t *testing.T) {
	r := base(t)
	put(t, r, "docs/ARCH.md", "# Arch\n\n## What `asp scan` does (v1)\n\n## Dup\n\n## Dup\n\n## A_b-c\n")
	put(t, r, "README.md", "# T\n\n[a](docs/ARCH.md#what-asp-scan-does-v1) [b](docs/ARCH.md#dup) [c](docs/ARCH.md#dup-1) [d](docs/ARCH.md#a_b-c)\n")
	if f := Check(r); len(f) != 0 {
		t.Fatalf("valid slugs rejected: %q", f)
	}
	put(t, r, "README.md", "# T\n\n[c](docs/ARCH.md#dup-2)\n")
	has(t, Check(r), "dup-2", "anchor not found")
}

func TestAnchorIsCaseSensitiveLowercase(t *testing.T) {
	r := base(t)
	put(t, r, "README.md", "# T\n\n[a](docs/ARCH.md#Overview)\n")
	has(t, Check(r), "#Overview", "anchor not found")
}

func TestExternalLinksIgnoredAndCodeIgnored(t *testing.T) {
	r := base(t)
	put(t, r, "README.md", "# T\n\n[x](https://example.invalid/a) [m](mailto:a@b.invalid)\n\n```\n[bad](./nope.md)\n```\n\nInline `[bad](./nope.md)` is code.\n")
	if f := Check(r); len(f) != 0 {
		t.Fatalf("external/code links must be ignored: %q", f)
	}
}

func TestReferenceDefinitionsAndTitlesAndAngleBrackets(t *testing.T) {
	r := base(t)
	put(t, r, "README.md", "# T\n\n[a][ref] [b](docs/ARCH.md \"title\") [c](<docs/ARCH.md#overview>)\n\n[ref]: docs/gone.md\n")
	has(t, Check(r), "README.md:5", "docs/gone.md", "does not exist")
	put(t, r, "README.md", "# T\n\n[a][ref] [b](docs/ARCH.md \"title\") [c](<docs/ARCH.md#overview>)\n\n[ref]: docs/ARCH.md\n")
	if f := Check(r); len(f) != 0 {
		t.Fatalf("%q", f)
	}
}

func TestPercentEncodedPath(t *testing.T) {
	r := base(t)
	put(t, r, "docs/with space.md", "# S\n")
	put(t, r, "README.md", "# T\n\n[a](docs/with%20space.md)\n")
	if f := Check(r); len(f) != 0 {
		t.Fatalf("%q", f)
	}
	put(t, r, "README.md", "# T\n\n[a](docs/with%2.md)\n")
	has(t, Check(r), "invalid percent-encoding")
}

func TestLinkEscapingRootRejected(t *testing.T) {
	r := base(t)
	put(t, r, "docs/ARCH.md", "# Arch\n\n[x](../../outside.md)\n")
	has(t, Check(r), "docs/ARCH.md:3", "escapes the repository root")
}

func TestAbsolutePathLinkRejected(t *testing.T) {
	r := base(t)
	put(t, r, "README.md", "# T\n\n[x](/etc/passwd)\n")
	has(t, Check(r), "absolute path")
}

func TestSymlinkInTargetChainRejected(t *testing.T) {
	r := base(t)
	put(t, r, "real/x.md", "# X\n")
	if err := os.Symlink(filepath.Join(r, "real"), filepath.Join(r, "linkdir")); err != nil {
		t.Skip(err)
	}
	put(t, r, "README.md", "# T\n\n[x](linkdir/x.md)\n")
	has(t, Check(r), "linkdir", "symlink")
	// symlinked final component
	if err := os.Symlink(filepath.Join(r, "real", "x.md"), filepath.Join(r, "docs", "ln.md")); err != nil {
		t.Skip(err)
	}
	put(t, r, "README.md", "# T\n\n[x](docs/ln.md)\n")
	has(t, Check(r), "docs/ln.md", "symlink")
}

func TestSymlinkedMarkdownFileAndDocsDirRejected(t *testing.T) {
	r := base(t)
	put(t, r, "elsewhere.md", "# E\n[x](./nope.md)\n")
	if err := os.Symlink(filepath.Join(r, "elsewhere.md"), filepath.Join(r, "docs", "ln.md")); err != nil {
		t.Skip(err)
	}
	has(t, Check(r), "docs/ln.md", "symlink")

	r2 := t.TempDir()
	put(t, r2, "README.md", "# T\n")
	put(t, r2, "realdocs/a.md", "# A\n")
	os.Symlink(filepath.Join(r2, "realdocs"), filepath.Join(r2, "docs"))
	has(t, Check(r2), "docs", "symlink")
}

func TestLinkToDirectoryAllowedAndAnchorOnNonMarkdownIgnoredForFileOnly(t *testing.T) {
	r := base(t)
	put(t, r, "scripts/x.sh", "#!/bin/sh\n")
	put(t, r, "README.md", "# T\n\n[d](docs/) [s](scripts/x.sh#L3)\n")
	if f := Check(r); len(f) != 0 {
		t.Fatalf("%q", f)
	}
}

func TestNoMarkdownFailsClosed(t *testing.T) {
	has(t, Check(t.TempDir()), "no markdown files")
}

func TestMissingDocsDirFailsClosed(t *testing.T) {
	r := t.TempDir()
	put(t, r, "README.md", "# T\n")
	has(t, Check(r), "docs", "does not exist")
}

func TestOversizeMarkdownRejected(t *testing.T) {
	r := base(t)
	put(t, r, "docs/big.md", strings.Repeat("a", MaxFileBytes+1))
	has(t, Check(r), "docs/big.md", "too large")
}

func TestOnlyScopedFilesAreScanned(t *testing.T) {
	r := base(t)
	put(t, r, "other/x.md", "[bad](./nope.md)\n") // outside README/AGENTS/docs scope
	if f := Check(r); len(f) != 0 {
		t.Fatalf("out-of-scope file scanned: %q", f)
	}
	put(t, r, "AGENTS.md", "# A\n\n[bad](./nope.md)\n")
	has(t, Check(r), "AGENTS.md:3")
}

func TestRealRepositoryDocsResolve(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if f := Check(root); len(f) != 0 {
		t.Fatalf("real docs have broken links:\n  %s", strings.Join(f, "\n  "))
	}
}

func TestRunExitCodes(t *testing.T) {
	r := base(t)
	var o, e strings.Builder
	if c := Run([]string{"-root", r}, &o, &e); c != 0 || !strings.Contains(o.String(), "doclint: ok") {
		t.Fatalf("clean: %d %q %q", c, o.String(), e.String())
	}
	put(t, r, "README.md", "# T\n\n[x](./nope.md)\n")
	o.Reset()
	e.Reset()
	if c := Run([]string{"-root", r}, &o, &e); c != 1 || !strings.Contains(e.String(), "FAIL: README.md:3") || strings.Contains(o.String(), "ok") {
		t.Fatalf("broken: %d %q %q", c, o.String(), e.String())
	}
	if c := Run([]string{"-bogus"}, &o, &e); c != 2 {
		t.Fatalf("bad flag: %d", c)
	}
	if c := Run([]string{"extra"}, &o, &e); c != 2 {
		t.Fatalf("positional arg: %d", c)
	}
}

func TestReadmeAndAgentsAreRequired(t *testing.T) {
	r := base(t)
	os.Remove(filepath.Join(r, "README.md"))
	has(t, Check(r), "README.md", "required file is missing")
	r = base(t)
	os.Remove(filepath.Join(r, "AGENTS.md"))
	has(t, Check(r), "AGENTS.md", "required file is missing")
}

func TestRequiredFileThatIsASymlinkFails(t *testing.T) {
	r := base(t)
	put(t, r, "real.md", "# R\n")
	os.Remove(filepath.Join(r, "README.md"))
	if err := os.Symlink(filepath.Join(r, "real.md"), filepath.Join(r, "README.md")); err != nil {
		t.Skip(err)
	}
	has(t, Check(r), "README.md", "symlink")
}

// ---- fix round 2: an empty string must never mean "fine" ----

func TestEmptyLinkDestinationFails(t *testing.T) {
	r := base(t)
	for _, l := range []string{"[x]()", "[x]( )", "[x](<>)", "![img]()"} {
		put(t, r, "README.md", "# T\n\n"+l+"\n")
		has(t, Check(r), "README.md:3", "empty link destination")
	}
}

func TestEmptyRootIsAUsageError(t *testing.T) {
	var o, e strings.Builder
	if c := Run([]string{"-root", ""}, &o, &e); c != 2 || strings.Contains(o.String(), "ok") {
		t.Fatalf("empty -root must be a usage error (it would silently mean the current directory): %d %q %q", c, o.String(), e.String())
	}
	t.Chdir(base(t))
	if f := Check(""); len(f) == 0 {
		t.Fatal("Check(\"\") passed by treating the empty root as the current directory")
	}
}
