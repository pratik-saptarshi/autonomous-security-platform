package skillindex

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// BuildOptions are the inputs of Build.
type BuildOptions struct {
	Src      string // untrusted checkout of the AEP skills/ directory
	Pin      string // 40-hex upstream commit
	Routing  string // routing.tsv
	Out      string // output root (default skills/aep)
	Upstream string // OWNER/REPO (default the AEP repo)
	Branch   string // default develop
}

type vendored struct {
	rel  string
	data []byte
}

type readmeRow struct{ source, license string }

type builtSkill struct {
	entry ManifestSkill
	files []vendored // includes SKILL.md
}

// Build vendors the library from an untrusted source tree. Everything is
// computed and validated in memory first; on any error nothing is written.
func Build(o BuildOptions) error {
	// Defaults belong to the CLI flag declarations; an empty value here is a
	// caller bug, not a request for the default.
	for name, v := range map[string]string{"out": o.Out, "upstream": o.Upstream, "branch": o.Branch} {
		if v == "" {
			return fmt.Errorf("build option %s is empty", name)
		}
	}
	if !pinRe.MatchString(o.Pin) {
		return fmt.Errorf("invalid pin %q: want 40 lowercase hex characters", o.Pin)
	}
	if !repoRe.MatchString(o.Upstream) {
		return fmt.Errorf("invalid upstream %q: want OWNER/REPO", o.Upstream)
	}
	if !branchRe.MatchString(o.Branch) || strings.Contains(o.Branch, "..") {
		return fmt.Errorf("invalid branch %q", o.Branch)
	}
	rdata, err := os.ReadFile(o.Routing)
	if err != nil {
		return fmt.Errorf("read routing: %w", err)
	}
	routes, err := ParseRouting(rdata)
	if err != nil {
		return err
	}
	srcReal, err := filepath.EvalSymlinks(o.Src)
	if err != nil {
		return fmt.Errorf("source: %w", err)
	}
	if fi, err := os.Stat(srcReal); err != nil || !fi.IsDir() {
		return errors.New("source is not a directory")
	}
	if err := scanTopLevel(srcReal, routes); err != nil {
		return err
	}
	table, err := readReadme(srcReal)
	if err != nil {
		return err
	}
	overrides, err := readOverrides(o.Out)
	if err != nil {
		return err
	}
	if err := checkOverrideIDs(overrides, routes); err != nil {
		return err
	}

	m := &Manifest{Schema: SchemaVersion, Source: Source{Repo: o.Upstream, Branch: o.Branch, Commit: o.Pin}}
	// The aggregate cap is enforced as content arrives, so an oversized tree
	// stops early instead of being fully read into memory first.
	total := 0
	add := func(n int) error {
		total += n
		if total > maxVendoredTotal {
			return fmt.Errorf("vendored content is %d bytes, over the 16 MiB cap (%d)", total, maxVendoredTotal)
		}
		return nil
	}
	var built []builtSkill
	for _, r := range routes {
		if r.Tier == "W" {
			m.Withheld = append(m.Withheld, WithheldSkill{ID: r.ID, Flags: r.Flags})
			continue
		}
		bs, err := buildSkill(srcReal, r, table, overrides)
		if err != nil {
			return err
		}
		for _, f := range bs.files {
			if err := add(len(f.data)); err != nil {
				return err
			}
		}
		built = append(built, bs)
		m.Skills = append(m.Skills, bs.entry)
	}
	var attrFiles []vendored
	for _, name := range []string{"paperthin", "paperthin-attribution"} {
		dir := filepath.Join(srcReal, name)
		if _, err := os.Lstat(dir); err != nil {
			continue
		}
		files, withheld, err := collect(srcReal, dir)
		if err != nil {
			return fmt.Errorf("attribution %q: %w", name, err)
		}
		a := Attribution{Name: name, WithheldFiles: withheld}
		for _, f := range files {
			if err := add(len(f.data)); err != nil {
				return err
			}
			a.Files = append(a.Files, FileEntry{Path: f.rel, SHA256: sha256Hex(f.data)})
			attrFiles = append(attrFiles, vendored{rel: "_attribution/" + name + "/" + f.rel, data: f.data})
		}
		m.Attribution = append(m.Attribution, a)
	}
	for _, s := range m.Skills {
		m.Totals.Skills++
		m.Totals.EstTokens += s.EstTokens
		m.Totals.VendoredFiles += 1 + len(s.Files)
		m.Totals.WithheldFiles += len(s.WithheldFiles)
	}
	for _, a := range m.Attribution {
		m.Totals.VendoredFiles += len(a.Files)
		m.Totals.WithheldFiles += len(a.WithheldFiles)
	}

	mj, err := MarshalCanonical(m)
	if err != nil {
		return err
	}
	indexes := map[string]string{}
	for _, ph := range Phases {
		s, err := RenderIndex(ph, m.Skills)
		if err != nil {
			return err
		}
		indexes[ph] = s
	}
	sources := renderSources(m, table)

	for _, name := range []string{"MANIFEST.json", "SOURCES.md"} {
		if fi, err := os.Lstat(filepath.Join(o.Out, name)); err == nil && !fi.Mode().IsRegular() {
			return fmt.Errorf("refusing to write %s: existing entry is a symlink or not a regular file", name)
		}
	}
	// All checks passed: write into a staging directory inside Out (same
	// filesystem, so the final swap is a rename) and only replace the previous
	// output once every write has succeeded. A failed build leaves the last
	// good output untouched instead of deleting it first.
	if err := os.MkdirAll(o.Out, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(o.Out, ".stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	put := func(rel string, data []byte) error {
		p := filepath.Join(stage, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, data, 0o644)
	}
	for _, b := range built {
		for _, f := range b.files {
			if err := put("lib/"+b.entry.ID+"/"+f.rel, f.data); err != nil {
				return err
			}
		}
	}
	for _, f := range attrFiles {
		if err := put("lib/"+f.rel, f.data); err != nil {
			return err
		}
	}
	for _, ph := range Phases {
		if err := put("index/"+ph+".md", []byte(indexes[ph])); err != nil {
			return err
		}
	}
	if err := put("MANIFEST.json", mj); err != nil {
		return err
	}
	if err := put("SOURCES.md", []byte(sources)); err != nil {
		return err
	}
	return swapInto(o.Out, stage, []string{"lib", "index", "MANIFEST.json", "SOURCES.md"})
}

// swapInto replaces each name in out with the staged copy. An existing entry is
// moved aside first and restored if the swap fails, so a partial swap does not
// lose it.
func swapInto(out, stage string, names []string) error {
	type moved struct{ name, aside string }
	var done []moved
	restore := func() {
		for i := len(done) - 1; i >= 0; i-- {
			os.RemoveAll(filepath.Join(out, done[i].name))
			// aside is already a full path under stage.
			os.Rename(done[i].aside, filepath.Join(out, done[i].name))
		}
	}
	for _, name := range names {
		dst := filepath.Join(out, name)
		aside := filepath.Join(stage, ".old-"+name)
		if _, err := os.Lstat(dst); err == nil {
			if err := os.Rename(dst, aside); err != nil {
				restore()
				return err
			}
			done = append(done, moved{name, aside})
		} else if !errors.Is(err, fs.ErrNotExist) {
			restore()
			return err
		}
		if err := os.Rename(filepath.Join(stage, name), dst); err != nil {
			restore()
			return err
		}
	}
	return nil
}

func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// symlinkEscapes reports whether the symlink at p leads outside root. It
// resolves the link if it can and otherwise judges the literal target.
func symlinkEscapes(root, p string) bool {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return !within(root, r)
	}
	t, err := os.Readlink(p)
	if err != nil {
		return true
	}
	if !filepath.IsAbs(t) {
		t = filepath.Join(filepath.Dir(p), t)
	}
	return !within(root, filepath.Clean(t))
}

// scanTopLevel checks every top-level entry of the source against routing.
func scanTopLevel(src string, routes []RouteEntry) error {
	ids := map[string]bool{}
	for _, r := range routes {
		ids[r.ID] = true
	}
	ents, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range ents {
		p := filepath.Join(src, e.Name())
		if e.Type()&fs.ModeSymlink != 0 {
			if symlinkEscapes(src, p) {
				return fmt.Errorf("symlink %q escapes the source tree", e.Name())
			}
			if ids[e.Name()] || e.Name() == "paperthin" || e.Name() == "paperthin-attribution" {
				return fmt.Errorf("%q is a symlink; refusing to follow it", e.Name())
			}
			continue
		}
		if !e.IsDir() || ids[e.Name()] {
			continue
		}
		if fi, err := os.Lstat(filepath.Join(p, "SKILL.md")); err == nil && fi.Mode().IsRegular() {
			return fmt.Errorf("source skill %q has no routing entry", e.Name())
		}
	}
	for _, r := range routes {
		if r.Tier == "W" {
			continue
		}
		fi, err := os.Lstat(filepath.Join(src, r.ID))
		if err != nil || !fi.IsDir() {
			return fmt.Errorf("routing id %q has no directory in the source", r.ID)
		}
	}
	return nil
}

// collect walks one directory without following symlinks and splits files
// into vendored content (read into memory) and withheld files with reasons.
// Paths are relative to dir, slash-separated, sorted.
func collect(srcRoot, dir string) (files []vendored, withheld []WithheldFile, err error) {
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if p == dir {
			return nil
		}
		rel, rerr := filepath.Rel(dir, p)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if d.Type()&fs.ModeSymlink != 0 {
			if symlinkEscapes(srcRoot, p) {
				return fmt.Errorf("symlink %q escapes the source tree", rel)
			}
			withheld = append(withheld, WithheldFile{Path: rel, Reason: "other"})
			return nil
		}
		if d.IsDir() {
			return nil
		}
		fi, serr := d.Info()
		if serr != nil {
			return serr
		}
		if !fi.Mode().IsRegular() { // fifo, socket, device: never opened
			withheld = append(withheld, WithheldFile{Path: rel, Reason: "other"})
			return nil
		}
		ok, reason := classify(rel)
		if !ok {
			withheld = append(withheld, WithheldFile{Path: rel, Reason: reason})
			return nil
		}
		if fi.Size() > maxFileBytes {
			return fmt.Errorf("file %q exceeds %d bytes", rel, maxFileBytes)
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		if bytes.IndexByte(data, 0) >= 0 {
			return fmt.Errorf("file %q contains NUL", rel)
		}
		if !utf8.Valid(data) {
			return fmt.Errorf("file %q is not valid UTF-8 text", rel)
		}
		files = append(files, vendored{rel: rel, data: data})
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	sort.Slice(withheld, func(i, j int) bool { return withheld[i].Path < withheld[j].Path })
	return files, withheld, nil
}

func buildSkill(src string, r RouteEntry, table map[string]readmeRow, overrides map[string]OverrideRow) (builtSkill, error) {
	dir := filepath.Join(src, r.ID)
	files, withheld, err := collect(src, dir)
	if err != nil {
		return builtSkill{}, fmt.Errorf("skill %q: %w", r.ID, err)
	}
	var skillMD []byte
	var companions []FileEntry
	for _, f := range files {
		if f.rel == "SKILL.md" {
			skillMD = f.data
			continue
		}
		companions = append(companions, FileEntry{Path: f.rel, SHA256: sha256Hex(f.data)})
	}
	if skillMD == nil {
		return builtSkill{}, fmt.Errorf("skill %q: no SKILL.md", r.ID)
	}
	desc, fmLicense, hasFM := describe(skillMD)
	flags := append([]string{}, r.Flags...)
	if !hasFM && !contains(flags, "no_frontmatter") {
		flags = append(flags, "no_frontmatter")
	}
	sort.Strings(flags)

	license, licSrc := "", ""
	if row, ok := table[r.ID]; ok && allowedLicen[row.license] {
		license, licSrc = row.license, "readme"
	} else if allowedLicen[fmLicense] {
		license, licSrc = fmLicense, "frontmatter"
	}
	if ov, ok := overrides[r.ID]; ok {
		if license == "" {
			if d := declaredDisallowed(table[r.ID].license, fmLicense); d != "" {
				return builtSkill{}, fmt.Errorf("%s: override for %q shadows a declared disallowed licence %q", LicensesFile, r.ID, d)
			}
		}
		if license != "" {
			if ov.License == license {
				return builtSkill{}, fmt.Errorf("%s: redundant override for %q (already %s from %s)", LicensesFile, r.ID, license, licSrc)
			}
			return builtSkill{}, fmt.Errorf("%s: override for %q shadows its %s license %s", LicensesFile, r.ID, licSrc, license)
		}
		license, licSrc = ov.License, "override:"+ov.Basis
	}
	if !allowedLicen[license] {
		return builtSkill{}, fmt.Errorf("skill %q: license %q not allowed (only MIT, Apache-2.0 may be vendored)", r.ID, license)
	}
	est := estTokens(len(skillMD))
	e := ManifestSkill{
		Bytes: len(skillMD), Desc: desc, EstTokens: est, Files: companions, Flags: flags,
		Heavy: est > HeavyTokens, ID: r.ID, License: license, LicenseSource: licSrc,
		Lines: countLines(skillMD), Path: "lib/" + r.ID + "/SKILL.md", Phases: r.Phases,
		Roles: r.Roles, SHA256: sha256Hex(skillMD), Tier: r.Tier, WithheldFiles: withheld,
	}
	return builtSkill{entry: e, files: files}, nil
}

var linkRe = regexp.MustCompile(`\[([^\]]+)\]\(`)

func cellID(c string) string {
	if m := linkRe.FindStringSubmatch(c); m != nil {
		c = m[1]
	}
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(c), "`*_ "))
}

// readReadme parses the skill table (Skill | Source | License | Notes) from
// the source README.md. A missing README yields an empty table.
func readReadme(src string) (map[string]readmeRow, error) {
	p := filepath.Join(src, "README.md")
	fi, err := os.Lstat(p)
	if err != nil {
		return map[string]readmeRow{}, nil
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("source README.md is not a regular file")
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return parseReadmeTable(string(data)), nil
}

func parseReadmeTable(text string) map[string]readmeRow {
	out := map[string]readmeRow{}
	ci, cs, cl := -1, -1, -1
	for _, line := range splitLines(text) {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, "|") {
			ci, cs, cl = -1, -1, -1
			continue
		}
		cells := strings.Split(strings.Trim(t, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if strings.Trim(strings.Join(cells, ""), "-: ") == "" {
			continue // separator row
		}
		lower := make([]string, len(cells))
		for i, c := range cells {
			lower[i] = strings.ToLower(c)
		}
		if idx(lower, "skill") >= 0 && idx(lower, "license") >= 0 {
			ci, cs, cl = idx(lower, "skill"), idx(lower, "source"), idx(lower, "license")
			continue
		}
		if ci < 0 || ci >= len(cells) || cl >= len(cells) {
			continue
		}
		id := cellID(cells[ci])
		if id == "" {
			continue
		}
		row := readmeRow{license: strings.TrimSpace(strings.Trim(cells[cl], "`"))}
		if cs >= 0 && cs < len(cells) {
			row.source = cells[cs]
		}
		out[id] = row
	}
	return out
}

func idx(list []string, s string) int {
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
}

func renderSources(m *Manifest, table map[string]readmeRow) string {
	var b strings.Builder
	b.WriteString("# Sources and licences\n\n")
	fmt.Fprintf(&b, "Vendored from %s, branch %s, pinned at commit %s. Generated by skillindex build; do not edit.\n\n", m.Source.Repo, m.Source.Branch, m.Source.Commit)
	marked := false
	b.WriteString("| id | upstream source | license |\n|---|---|---|\n")
	for _, s := range m.Skills {
		src := "-"
		if row, ok := table[s.ID]; ok && row.source != "" {
			src = row.source
		}
		lic := escapeCell(s.License)
		if unverifiedOverride(s) {
			lic += " †"
			marked = true
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", s.ID, escapeCell(src), lic)
	}
	if marked {
		b.WriteString("\n" + sourcesFootnote + "\n")
	}
	if len(m.Withheld) > 0 {
		b.WriteString("\nNot vendored (withheld):\n\n| id | flags |\n|---|---|\n")
		for _, w := range m.Withheld {
			fmt.Fprintf(&b, "| %s | %s |\n", w.ID, orDash(w.Flags))
		}
	}
	return b.String()
}

// checkOverrideIDs rejects override rows naming unknown or W-tier skills.
func checkOverrideIDs(overrides map[string]OverrideRow, routes []RouteEntry) error {
	tier := map[string]string{}
	for _, r := range routes {
		tier[r.ID] = r.Tier
	}
	ids := make([]string, 0, len(overrides))
	for id := range overrides {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		t, ok := tier[id]
		if !ok {
			return fmt.Errorf("%s: unknown skill id %q", LicensesFile, id)
		}
		if t == "W" {
			return fmt.Errorf("%s: skill %q is W-tier and never vendored", LicensesFile, id)
		}
	}
	return nil
}

// declaredDisallowed returns a declared (present, non-allowed, not the em
// dash placeholder) licence from the README row or frontmatter, else "".
func declaredDisallowed(readme, fm string) string {
	for _, l := range []string{readme, fm} {
		if l != "" && l != "—" && !allowedLicen[l] {
			return l
		}
	}
	return ""
}
