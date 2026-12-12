package skillindex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func verifyContains(t *testing.T, root, want string) {
	t.Helper()
	got := Verify(root)
	joined := strings.Join(got, "\n")
	if len(got) == 0 || strings.Contains(joined, "not implemented") || !strings.Contains(joined, want) {
		t.Fatalf("Verify failures:\n%s\nwant one containing %q", joined, want)
	}
}

func setFlags(m map[string]any, id string, flags ...any) { skillByID(m, id)["flags"] = flags }

func TestVerifyFlags(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, f *fixture)
		want   string
	}{
		{"owner_gated dropped from manifest", func(t *testing.T, f *fixture) {
			editManifest(t, f, func(m map[string]any) { setFlags(m, "hotel") })
		}, "manifest: skill hotel: flags"},
		{"R-tier flag dropped from manifest", func(t *testing.T, f *fixture) {
			editManifest(t, f, func(m map[string]any) { setFlags(m, "golf") })
		}, "manifest: skill golf: flags"},
		{"flag added to manifest only", func(t *testing.T, f *fixture) {
			editManifest(t, f, func(m map[string]any) { setFlags(m, "alpha", "needs_env") })
		}, "manifest: skill alpha: flags"},
		{"flag dropped from routing only", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "routing.tsv"), strings.Replace(routingTSV, "hotel\tS\trelease\trl\towner_gated", "hotel\tS\trelease\trl\t-", 1))
		}, "manifest: skill hotel: flags"},
		{"unknown flag in manifest and routing", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "routing.tsv"), strings.Replace(routingTSV, "alpha\tC\tbuild\tim\t-", "alpha\tC\tbuild\tim\tbogus", 1))
			editManifest(t, f, func(m map[string]any) { setFlags(m, "alpha", "bogus") })
		}, "unknown flag \"bogus\""},
		{"copyleft on non-W", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "routing.tsv"), strings.Replace(routingTSV, "alpha\tC\tbuild\tim\t-", "alpha\tC\tbuild\tim\tcopyleft", 1))
			editManifest(t, f, func(m map[string]any) { setFlags(m, "alpha", "copyleft") })
		}, "flag \"copyleft\" is only allowed on W-tier"},
		{"flag order is irrelevant", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "routing.tsv"), strings.Replace(routingTSV, "hotel\tS\trelease\trl\towner_gated", "hotel\tS\trelease\trl\towner_gated,needs_env", 1))
			editManifest(t, f, func(m map[string]any) { setFlags(m, "hotel", "needs_env", "owner_gated") })
		}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := fullFixture(t)
			c.mutate(t, f)
			if c.want == "" {
				if got := Verify(f.root); len(got) != 0 {
					t.Fatalf("want clean, got %v", got)
				}
				return
			}
			verifyContains(t, f.root, c.want)
		})
	}
}

func TestBuildOverrideShadowsDisallowed(t *testing.T) {
	cases := []struct{ name, readme, fm string }{
		{"readme GPL", readmeWith("GPL-3.0"), ""},
		{"frontmatter GPL, readme dash", readmeWith("—"), "license: GPL-3.0\n"},
		{"frontmatter GPL, no readme row", strings.Replace(readmeTable, "| delta | upstream/delta | MIT |", "", 1), "license: GPL-3.0\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := licFixture(t, c.readme, c.fm, "delta\tMIT\towner says so\n")
			err := Build(f.opts())
			if err == nil || !strings.Contains(err.Error(), "shadows a declared disallowed licence") {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestBuildRejectsBadContent(t *testing.T) {
	cases := []struct {
		name, file, content, want string
	}{
		{"invalid utf8 SKILL.md", "alpha/SKILL.md", "---\nname: alpha\n---\n\xff\xfe\n", "not valid UTF-8"},
		{"NUL in SKILL.md", "alpha/SKILL.md", "---\nname: alpha\n---\nx\x00y\n", "NUL"},
		{"invalid utf8 companion md", "alpha/references/a.md", "\xc3\x28", "not valid UTF-8"},
		{"invalid utf8 txt", "delta/notes.txt", "\xff", "not valid UTF-8"},
		{"NUL in LICENSE", "alpha/LICENSE", "a\x00", "NUL"},
		{"invalid utf8 attribution", "paperthin/README.md", "\xff", "not valid UTF-8"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, func(f *fixture) { write(t, filepath.Join(f.src, c.file), c.content) })
			err := Build(f.opts())
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), filepath.Base(c.file)) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
			if exists(filepath.Join(f.out, "lib")) {
				t.Error("output left behind")
			}
		})
	}
	t.Run("aggregate size cap", func(t *testing.T) {
		f := newFixture(t, func(f *fixture) {
			big := strings.Repeat("a", 6<<20)
			for _, n := range []string{"a1", "a2", "a3"} {
				write(t, filepath.Join(f.src, "alpha/references/"+n+".md"), big)
			}
		})
		err := Build(f.opts())
		if err == nil || !strings.Contains(err.Error(), "16 MiB") {
			t.Fatalf("err = %v", err)
		}
		if exists(filepath.Join(f.out, "lib")) {
			t.Error("output left behind")
		}
	})
}

func TestVerifyMasterHardening(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, f *fixture)
		want   string
	}{
		{"extra file in master dir", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.root, ".claude/skills/autonomous-secure-SDLC/extra.md"), "x")
		}, "master SKILL.md: unexpected entry \"extra.md\""},
		{"subdirectory in master dir", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.root, ".claude/skills/autonomous-secure-SDLC/sub/x.md"), "x")
		}, "master SKILL.md: unexpected entry \"sub\""},
		{"symlink in master dir", func(t *testing.T, f *fixture) {
			if err := os.Symlink("SKILL.md", filepath.Join(f.root, ".claude/skills/autonomous-secure-SDLC/ln")); err != nil {
				t.Skip("symlinks unsupported")
			}
		}, "master SKILL.md: unexpected entry \"ln\""},
		{"master SKILL.md is a symlink", func(t *testing.T, f *fixture) {
			d := filepath.Join(f.root, ".claude/skills/autonomous-secure-SDLC")
			os.Rename(filepath.Join(d, "SKILL.md"), filepath.Join(f.root, "real.md"))
			if err := os.Symlink("../../../real.md", filepath.Join(d, "SKILL.md")); err != nil {
				t.Skip("symlinks unsupported")
			}
		}, "master SKILL.md: missing"},
		{"lacks ASP wins", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "ASP wins", "asp wins", 1))
		}, "master SKILL.md: first 40 lines do not contain \"ASP wins\""},
		{"lacks Owner-gated", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "Owner-gated", "owner-gated", 1))
		}, "master SKILL.md: first 40 lines do not contain \"Owner-gated\""},
		{"phrases only after line 40", func(t *testing.T, f *fixture) {
			writeMaster(t, f.root, strings.Replace(masterOK, "ASP wins over every skill. ", "", 1)+strings.Repeat("filler\n", 45)+"ASP wins\n")
		}, "master SKILL.md: first 40 lines do not contain \"ASP wins\""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := fullFixture(t)
			c.mutate(t, f)
			verifyContains(t, f.root, c.want)
		})
	}
}

func TestVerifyRecompute(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(m map[string]any)
		want   string
	}{
		{"bytes", func(m map[string]any) { skillByID(m, "alpha")["bytes"] = float64(1) }, "manifest: skill alpha: bytes"},
		{"lines", func(m map[string]any) { skillByID(m, "alpha")["lines"] = float64(99) }, "manifest: skill alpha: lines"},
		{"est_tokens", func(m map[string]any) { skillByID(m, "alpha")["est_tokens"] = float64(99) }, "manifest: skill alpha: est_tokens"},
		{"heavy", func(m map[string]any) { skillByID(m, "alpha")["heavy"] = true }, "manifest: skill alpha: heavy"},
		{"totals skills", func(m map[string]any) { m["totals"].(map[string]any)["skills"] = float64(1) }, "manifest: totals.skills"},
		{"totals est_tokens", func(m map[string]any) { m["totals"].(map[string]any)["est_tokens"] = float64(1) }, "manifest: totals.est_tokens"},
		{"totals vendored_files", func(m map[string]any) { m["totals"].(map[string]any)["vendored_files"] = float64(1) }, "manifest: totals.vendored_files"},
		{"totals withheld_files", func(m map[string]any) { m["totals"].(map[string]any)["withheld_files"] = float64(1) }, "manifest: totals.withheld_files"},
		{"commit short", func(m map[string]any) { m["source"].(map[string]any)["commit"] = "abc" }, "manifest: source.commit"},
		{"commit uppercase", func(m map[string]any) {
			m["source"].(map[string]any)["commit"] = strings.ToUpper(testPin)
		}, "manifest: source.commit"},
		{"license_source empty", func(m map[string]any) { skillByID(m, "alpha")["license_source"] = "" }, "manifest: skill alpha: license_source"},
		{"license_source bogus", func(m map[string]any) { skillByID(m, "alpha")["license_source"] = "guess" }, "manifest: skill alpha: license_source"},
		{"license_source empty basis", func(m map[string]any) { skillByID(m, "alpha")["license_source"] = "override:" }, "manifest: skill alpha: license_source"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := fullFixture(t)
			editManifest(t, f, c.mutate)
			verifyContains(t, f.root, c.want)
		})
	}
}

func unverifiedFixture(t *testing.T) *fixture {
	t.Helper()
	f := licFixture(t, readmeWith("—"), "", "delta\tMIT\tunverified upstream: owner confirmed\n")
	mustBuild(t, f)
	writeNotices(t, f.out)
	writeMaster(t, f.root, masterOK)
	os.RemoveAll(f.src)
	return f
}

func TestSourcesMarkerAndDrift(t *testing.T) {
	f := unverifiedFixture(t)
	s := readFile(t, filepath.Join(f.out, "SOURCES.md"))
	if !strings.Contains(s, "| delta | upstream/delta | MIT † |") || !strings.Contains(s, "upstream licence not verified") {
		t.Fatalf("SOURCES.md lacks marker/footnote:\n%s", s)
	}
	if strings.Contains(s, "| alpha | upstream/alpha | MIT † |") {
		t.Error("marker on a verified skill")
	}
	if got := Verify(f.root); len(got) != 0 {
		t.Fatalf("clean tree failed: %v", got)
	}
	// override without the phrase gets no marker
	g := licFixture(t, readmeWith("—"), "", "delta\tMIT\tchecked by owner\n")
	mustBuild(t, g)
	if strings.Contains(readFile(t, filepath.Join(g.out, "SOURCES.md")), "†") {
		t.Error("marker without the phrase")
	}
	p := filepath.Join(f.out, "SOURCES.md")
	cases := []struct {
		name string
		edit func(s string) string
		want string
	}{
		{"marker removed", func(s string) string { return strings.Replace(s, "MIT †", "MIT", 1) }, "SOURCES.md: skill delta: license cell"},
		{"licence changed", func(s string) string {
			return strings.Replace(s, "| alpha | upstream/alpha | MIT |", "| alpha | upstream/alpha | Apache-2.0 |", 1)
		}, "SOURCES.md: skill alpha: license cell"},
		{"row removed", func(s string) string { return strings.Replace(s, "| bravo | upstream/bravo | MIT |\n", "", 1) }, "SOURCES.md: skill bravo: row missing"},
		{"extra row", func(s string) string { return strings.Replace(s, "| bravo |", "| zulu | x | MIT |\n| bravo |", 1) }, "SOURCES.md: row for zulu is not in the manifest"},
		{"footnote removed", func(s string) string { return strings.Replace(s, "upstream licence not verified", "ok", 1) }, "SOURCES.md: footnote"},
		{"commit missing", func(s string) string { return strings.Replace(s, testPin, "0000", 1) }, "SOURCES.md: does not contain the manifest source commit"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			write(t, p, c.edit(s))
			verifyContains(t, f.root, c.want)
			write(t, p, s)
		})
	}
	t.Run("missing", func(t *testing.T) {
		os.Remove(p)
		verifyContains(t, f.root, "SOURCES.md: missing")
		write(t, p, s)
	})
}

func TestVerifyNotices(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, f *fixture)
		want   string
	}{
		{"apache file missing", func(t *testing.T, f *fixture) { os.Remove(filepath.Join(f.out, "NOTICES/apache-2.0.LICENSE")) }, "NOTICES/apache-2.0.LICENSE: missing"},
		{"apache file empty", func(t *testing.T, f *fixture) { write(t, filepath.Join(f.out, "NOTICES/apache-2.0.LICENSE"), "") }, "NOTICES/apache-2.0.LICENSE: empty"},
		{"apache file wrong text", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "NOTICES/apache-2.0.LICENSE"), "Apache License only\n")
		}, "NOTICES/apache-2.0.LICENSE: does not contain \"Version 2.0\""},
		{"apache file lacks title", func(t *testing.T, f *fixture) {
			write(t, filepath.Join(f.out, "NOTICES/apache-2.0.LICENSE"), "Version 2.0 only\n")
		}, "NOTICES/apache-2.0.LICENSE: does not contain \"Apache License\""},
		{"mit readme missing", func(t *testing.T, f *fixture) { os.Remove(filepath.Join(f.out, "NOTICES/README.md")) }, "NOTICES/README.md: missing"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := fullFixture(t)
			c.mutate(t, f)
			verifyContains(t, f.root, c.want)
		})
	}
	t.Run("apache not required without an apache skill", func(t *testing.T) {
		f := fullFixture(t)
		editManifest(t, f, func(m map[string]any) { skillByID(m, "charlie")["license"] = "MIT" })
		os.Remove(filepath.Join(f.out, "NOTICES/apache-2.0.LICENSE"))
		if joined := strings.Join(Verify(f.root), "\n"); strings.Contains(joined, "NOTICES") {
			t.Fatalf("unexpected NOTICES failure: %s", joined)
		}
	})
}
