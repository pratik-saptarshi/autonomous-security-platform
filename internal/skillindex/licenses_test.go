package skillindex

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// readmeWith replaces the delta row of the fixture README.
func readmeWith(deltaLicense string) string {
	return strings.Replace(readmeTable, "| delta | upstream/delta | MIT |", "| delta | upstream/delta | "+deltaLicense+" |", 1)
}

func licFixture(t *testing.T, readme, deltaFM, overrides string) *fixture {
	t.Helper()
	return newFixture(t, func(f *fixture) {
		write(t, filepath.Join(f.src, "README.md"), readme)
		fm := "---\nname: delta\ndescription: Delta with code\n" + deltaFM + "---\nbody\n"
		write(t, filepath.Join(f.src, "delta/SKILL.md"), fm)
		if overrides != "" {
			write(t, filepath.Join(f.out, "licenses.tsv"), overrides)
		}
	})
}

func TestLicensePrecedence(t *testing.T) {
	cases := []struct {
		name, readme, fm, overrides, wantLic, wantSrc string
	}{
		{"readme wins over frontmatter", readmeWith("MIT"), "license: Apache-2.0\n", "", "MIT", "readme"},
		{"em dash is missing, frontmatter used", readmeWith("—"), "license: MIT\n", "", "MIT", "frontmatter"},
		{"disallowed readme falls to frontmatter", readmeWith("GPL-3.0"), "license: MIT\n", "", "MIT", "frontmatter"},
		{"em dash and no frontmatter uses override", readmeWith("—"), "", "# c\n\ndelta\tApache-2.0\tchecked upstream repo\n", "Apache-2.0", "override:checked upstream repo"},
		{"disallowed frontmatter falls to override", readmeWith("—"), "license: GPL-3.0\n", "delta\tMIT\tupstream says MIT\n", "MIT", "override:upstream says MIT"},
		{"basis sanitized and cut to 120", readmeWith("—"), "", "delta\tMIT\t" + strings.Repeat("ab  ", 100) + "\n", "MIT", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := licFixture(t, c.readme, c.fm, c.overrides)
			mustBuild(t, f)
			d := skillByID(loadManifest(t, f), "delta")
			if d["license"] != c.wantLic {
				t.Errorf("license = %v, want %s", d["license"], c.wantLic)
			}
			src := d["license_source"].(string)
			if c.wantSrc != "" && src != c.wantSrc {
				t.Errorf("license_source = %q, want %q", src, c.wantSrc)
			}
			if c.wantSrc == "" {
				if !strings.HasPrefix(src, "override:") || len([]rune(strings.TrimPrefix(src, "override:"))) > 120 || strings.ContainsAny(src, "\t\n") {
					t.Errorf("basis not sanitized: %q", src)
				}
			}
		})
	}
}

func TestLicenseMissingEverywhereFails(t *testing.T) {
	f := licFixture(t, readmeWith("—"), "", "")
	err := Build(f.opts())
	if err == nil || !strings.Contains(err.Error(), "license") || strings.Contains(err.Error(), "not implemented") {
		t.Fatalf("err = %v, want license error", err)
	}
	if exists(filepath.Join(f.out, "lib")) {
		t.Error("output left behind")
	}
}

func TestLicenseOverrideBuildErrors(t *testing.T) {
	cases := []struct{ name, rows, want string }{
		{"unknown id", "ghost\tMIT\tb\n", "unknown skill id"},
		{"W-tier id", "echo\tMIT\tb\n", "W-tier"},
		{"duplicate", "delta\tMIT\tb\ndelta\tMIT\tc\n", "duplicate"},
		{"licence outside allowlist", "delta\tGPL-3.0\tb\n", "not allowed"},
		{"empty licence", "delta\t\tb\n", "not allowed"},
		{"empty basis", "delta\tMIT\t\n", "empty basis"},
		{"blank basis", "delta\tMIT\t   \n", "empty basis"},
		{"missing basis field", "delta\tMIT\n", "3 tab-separated"},
		{"redundant same licence", "alpha\tMIT\tb\n", "redundant override"},
		{"shadows other licence", "alpha\tApache-2.0\tb\n", "shadows"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := licFixture(t, readmeWith("—"), "license: MIT\n", c.rows)
			err := Build(f.opts())
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "licenses.tsv") {
				t.Fatalf("err = %v, want licenses.tsv error containing %q", err, c.want)
			}
			if exists(filepath.Join(f.out, "lib")) || exists(filepath.Join(f.out, "MANIFEST.json")) {
				t.Error("failed build left output behind")
			}
		})
	}
}

func TestLicenseOverrideNeverWritten(t *testing.T) {
	f := licFixture(t, readmeWith("—"), "", "delta\tMIT\tb\n")
	before := readFile(t, filepath.Join(f.out, "licenses.tsv"))
	mustBuild(t, f)
	if readFile(t, filepath.Join(f.out, "licenses.tsv")) != before {
		t.Error("build modified licenses.tsv")
	}
	// absent file is fine when nothing needs it
	g := newFixture(t, nil)
	mustBuild(t, g)
	if exists(filepath.Join(g.out, "licenses.tsv")) {
		t.Error("build created licenses.tsv")
	}
}

func TestLicenseOverrideDeterministic(t *testing.T) {
	f := licFixture(t, readmeWith("—"), "", "delta\tMIT\tb\n")
	mustBuild(t, f)
	first := snapshot(t, f.out)
	mustBuild(t, f)
	if !reflect.DeepEqual(first, snapshot(t, f.out)) {
		t.Error("rebuild differs")
	}
}

func overrideFull(t *testing.T) *fixture {
	t.Helper()
	f := licFixture(t, readmeWith("—"), "", "delta\tMIT\tupstream repo says MIT\n")
	mustBuild(t, f)
	writeMaster(t, f.root, masterOK)
	os.RemoveAll(f.src)
	return f
}

func TestVerifyLicenseOverride(t *testing.T) {
	if got := Verify(overrideFull(t).root); len(got) != 0 {
		t.Fatalf("clean override tree failed: %v", got)
	}
	cases := []struct {
		name   string
		rows   string // "" = delete file
		want   string
		absent bool
	}{
		{"stale override", "delta\tMIT\tupstream repo says MIT\nalpha\tMIT\tx\n", "licenses.tsv: stale override for skill alpha", false},
		{"licence mismatch", "delta\tApache-2.0\tupstream repo says MIT\n", "licenses.tsv: row for delta does not match manifest", false},
		{"basis mismatch", "delta\tMIT\tother basis\n", "licenses.tsv: row for delta does not match manifest", false},
		{"file missing", "", "licenses.tsv: no row for override skill delta", true},
		{"row for unknown id is stale", "delta\tMIT\tupstream repo says MIT\nghost\tMIT\tx\n", "licenses.tsv: stale override for skill ghost", false},
		{"malformed file", "delta\tMIT\n", "licenses.tsv: ", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := overrideFull(t)
			p := filepath.Join(f.out, "licenses.tsv")
			if c.absent {
				os.Remove(p)
			} else {
				write(t, p, c.rows)
			}
			got := strings.Join(Verify(f.root), "\n")
			if !strings.Contains(got, c.want) {
				t.Fatalf("Verify failures:\n%s\nwant %q", got, c.want)
			}
		})
	}
}
