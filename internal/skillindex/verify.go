package skillindex

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

type verifier struct {
	root, aep string
	fails     map[string]bool
	bad       map[string]bool // root-relative paths that are not what they must be
}

func (v *verifier) fail(format string, a ...any) { v.fails[fmt.Sprintf(format, a...)] = true }

// Verify checks a committed repository tree (root = repo root, library at
// root/skills/aep, master at root/.claude/skills). It is offline, never reads
// the AEP source, and returns every failure, sorted and de-duplicated.
func Verify(root string) []string {
	if root == "" {
		return []string{"root is empty: refusing to treat it as the current directory"}
	}
	v := &verifier{root: root, aep: filepath.Join(root, "skills", "aep"), fails: map[string]bool{}, bad: map[string]bool{}}
	v.checkTree()
	m := v.loadManifest()
	routes := v.loadRouting()
	rmap := map[string]RouteEntry{}
	for _, r := range routes {
		rmap[r.ID] = r
	}
	if m != nil {
		v.checkManifest(m, rmap, routes)
		v.checkLib(m, rmap)
		v.checkIndexes(m, rmap)
		v.checkLicenseOverrides(m)
		v.checkFlags(m, rmap)
		v.checkRecompute(m)
		v.checkSources(m)
		v.checkNotices(m)
	}
	v.checkClaudeSkills()
	v.checkMaster(m)
	v.checkMasterDir()
	out := make([]string, 0, len(v.fails))
	for f := range v.fails {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

func (v *verifier) loadManifest() *Manifest {
	b, err := v.readSafe("skills/aep/MANIFEST.json")
	if err != nil {
		if os.IsNotExist(err) {
			v.fail("MANIFEST.json: missing")
		} else {
			v.fail("MANIFEST.json: unreadable")
		}
		return nil
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		v.fail("MANIFEST.json: invalid JSON: %v", err)
		return nil
	}
	if canon, err := MarshalCanonical(&m); err != nil || !bytes.Equal(canon, b) {
		v.fail("MANIFEST.json: not in canonical form")
	}
	if m.Schema != SchemaVersion {
		v.fail("MANIFEST.json: schema %d unsupported (want %d)", m.Schema, SchemaVersion)
	}
	return &m
}

func (v *verifier) loadRouting() []RouteEntry {
	b, err := v.readSafe("skills/aep/routing.tsv")
	if err != nil {
		v.fail("routing.tsv: missing or unreadable")
		return nil
	}
	r, err := ParseRouting(b)
	if err != nil {
		v.fail("routing.tsv: %v", err)
	}
	return r
}

func strsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (v *verifier) checkManifest(m *Manifest, rmap map[string]RouteEntry, routes []RouteEntry) {
	seen := map[string]bool{}
	for _, s := range m.Skills {
		if !validID(s.ID) {
			v.fail("manifest: invalid skill id %q", s.ID)
			continue
		}
		if seen[s.ID] {
			v.fail("manifest: duplicate skill %s", s.ID)
		}
		seen[s.ID] = true
		if !allowedLicen[s.License] {
			v.fail("manifest: skill %s: license %q not allowed", s.ID, s.License)
		}
		if s.Path != "lib/"+s.ID+"/SKILL.md" {
			v.fail("manifest: skill %s: path %q is not lib/%s/SKILL.md", s.ID, s.Path, s.ID)
		}
		if s.Tier == "W" {
			v.fail("manifest: skill %s: W-tier skill must not be vendored", s.ID)
		}
		if r, ok := rmap[s.ID]; !ok || r.Tier == "W" {
			v.fail("manifest: skill %s not in routing", s.ID)
		} else {
			if r.Tier != s.Tier {
				v.fail("manifest: skill %s: tier %q differs from routing %q", s.ID, s.Tier, r.Tier)
			}
			if !strsEqual(r.Phases, s.Phases) {
				v.fail("manifest: skill %s: phases differ from routing", s.ID)
			}
			if !strsEqual(r.Roles, s.Roles) {
				v.fail("manifest: skill %s: roles differ from routing", s.ID)
			}
		}
		for _, f := range s.Files {
			if !safeRel(f.Path) {
				v.fail("manifest: skill %s: invalid path %q", s.ID, f.Path)
			}
		}
	}
	for _, r := range routes {
		if r.Tier != "W" && !seen[r.ID] {
			v.fail("routing: id %s has no manifest entry", r.ID)
		}
	}
	for _, a := range m.Attribution {
		if !validID(a.Name) {
			v.fail("manifest: invalid attribution name %q", a.Name)
		}
		for _, f := range a.Files {
			if !safeRel(f.Path) {
				v.fail("manifest: attribution %s: invalid path %q", a.Name, f.Path)
			}
		}
	}
}

func (v *verifier) checkLib(m *Manifest, rmap map[string]RouteEntry) {
	// expected[key] = inner path -> sha256; key is "<id>" or "_attribution/<name>"
	expected := map[string]map[string]string{}
	label := map[string]string{}
	add := func(key, lbl string, files []FileEntry, withSkillMD *ManifestSkill) {
		set := map[string]string{}
		if withSkillMD != nil {
			set["SKILL.md"] = withSkillMD.SHA256
		}
		for _, f := range files {
			if safeRel(f.Path) {
				set[f.Path] = f.SHA256
			}
		}
		expected[key], label[key] = set, lbl
	}
	for i := range m.Skills {
		s := &m.Skills[i]
		if validID(s.ID) {
			add(s.ID, "skill "+s.ID, s.Files, s)
		}
	}
	for _, a := range m.Attribution {
		if validID(a.Name) {
			add("_attribution/"+a.Name, "attribution "+a.Name, a.Files, nil)
		}
	}
	lib := filepath.Join(v.aep, "lib")
	if v.underBad("skills/aep/lib") {
		return
	}
	// manifest entries must have their files on disk
	for key, set := range expected {
		for inner := range set {
			fi, err := os.Lstat(filepath.Join(lib, filepath.FromSlash(key+"/"+inner)))
			if err != nil || !fi.Mode().IsRegular() {
				if err == nil && fi.Mode()&fs.ModeSymlink != 0 {
					continue // reported as a symlink by the walk
				}
				v.fail("manifest: %s: lib/%s/%s missing", label[key], key, inner)
			}
		}
	}
	// W-tier skills must not be present
	wset := map[string]bool{}
	for id, r := range rmap {
		if r.Tier == "W" {
			wset[id] = true
		}
	}
	for _, w := range m.Withheld {
		wset[w.ID] = true
	}
	for id := range wset {
		if validID(id) {
			if _, err := os.Lstat(filepath.Join(lib, id)); err == nil {
				v.fail("lib/%s: W-tier skill present under lib/", id)
			}
		}
	}
	noEntryReported := map[string]bool{}
	_ = filepath.WalkDir(lib, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == lib {
			return nil
		}
		rel, _ := filepath.Rel(lib, p)
		rel = filepath.ToSlash(rel)
		if d.Type()&fs.ModeSymlink != 0 {
			v.fail("lib/%s: symlink not allowed", rel)
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			v.fail("lib/%s: not a regular file", rel)
			return nil
		}
		if ok, _ := classify(rel); !ok {
			v.fail("lib/%s: disallowed file extension", rel)
		}
		parts := strings.Split(rel, "/")
		key, innerAt := parts[0], 1
		if key == "_attribution" && len(parts) > 2 {
			key, innerAt = "_attribution/"+parts[1], 2
		}
		if len(parts) <= innerAt {
			v.fail("lib/%s: file not in manifest", rel)
			return nil
		}
		set, known := expected[key]
		if !known {
			if !wset[key] && !noEntryReported[key] {
				noEntryReported[key] = true
				if strings.HasPrefix(key, "_attribution/") {
					v.fail("lib/%s: attribution has no manifest entry", key)
				} else {
					v.fail("lib/%s: skill has no manifest entry", key)
				}
			}
			return nil
		}
		want, inManifest := set[strings.Join(parts[innerAt:], "/")]
		if !inManifest {
			v.fail("lib/%s: file not in manifest", rel)
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil || sha256Hex(data) != want {
			v.fail("lib/%s: sha256 mismatch (hash drift)", rel)
		}
		return nil
	})
}

func (v *verifier) checkIndexes(m *Manifest, rmap map[string]RouteEntry) {
	tier := map[string]string{}
	for id, r := range rmap {
		tier[id] = r.Tier
	}
	for _, s := range m.Skills {
		tier[s.ID] = s.Tier
	}
	for _, w := range m.Withheld {
		tier[w.ID] = "W"
	}
	known := map[string]bool{}
	for _, ph := range Phases {
		name := "index/" + ph + ".md"
		known[ph+".md"] = true
		b, err := v.readSafe("skills/aep/index/" + ph + ".md")
		if err != nil {
			v.fail("%s: missing", name)
			continue
		}
		if len(b) > MaxIndexBytes {
			v.fail("%s: %d bytes exceeds budget of %d bytes", name, len(b), MaxIndexBytes)
		}
		for _, line := range splitLines(string(b)) {
			if !strings.HasPrefix(line, "| ") {
				continue
			}
			cells := strings.SplitN(line[2:], " |", 2)
			if t := tier[strings.TrimSpace(cells[0])]; t == "R" || t == "W" {
				v.fail("%s: lists %s skill %s", name, t, strings.TrimSpace(cells[0]))
			}
		}
		want, rerr := RenderIndex(ph, m.Skills)
		if rerr != nil {
			v.fail("%s: cannot regenerate: %v", name, rerr)
		} else if want != string(b) {
			v.fail("%s: differs from regenerated", name)
		}
	}
	if ents, err := os.ReadDir(filepath.Join(v.aep, "index")); err == nil && !v.underBad("skills/aep/index") {
		for _, e := range ents {
			if !known[e.Name()] {
				v.fail("index/%s: unexpected file", e.Name())
			}
		}
	}
}

func (v *verifier) checkClaudeSkills() {
	if v.underBad(".claude/skills") {
		return
	}
	ents, err := os.ReadDir(filepath.Join(v.root, ".claude", "skills"))
	if err != nil {
		return // reported by the master check
	}
	for _, e := range ents {
		if e.Name() != MasterName || !e.IsDir() {
			v.fail(".claude/skills: unexpected entry %q", e.Name())
		}
	}
}

func mentionsID(text, id string) bool {
	isID := func(c byte) bool {
		return c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	for i := 0; ; {
		j := strings.Index(text[i:], id)
		if j < 0 {
			return false
		}
		s, e := i+j, i+j+len(id)
		if (s == 0 || !isID(text[s-1])) && (e == len(text) || !isID(text[e])) {
			return true
		}
		i = s + 1
	}
}

func (v *verifier) checkMaster(m *Manifest) {
	b, err := v.readSafe(".claude/skills/" + MasterName + "/SKILL.md")
	if err != nil {
		v.fail("master SKILL.md: missing")
		return
	}
	if n := countLines(b); n > MaxMasterLines {
		v.fail("master SKILL.md: %d lines exceeds %d", n, MaxMasterLines)
	}
	if n := estTokens(len(b)); n > MaxMasterTokens {
		v.fail("master SKILL.md: est_tokens %d exceeds %d", n, MaxMasterTokens)
	}
	kv, _ := ParseFrontmatter(b)
	if kv["name"] != MasterName {
		v.fail("master SKILL.md: frontmatter name %q != %q", kv["name"], MasterName)
	}
	switch n := utf8.RuneCountInString(strings.TrimSpace(kv["description"])); {
	case n == 0:
		v.fail("master SKILL.md: description is empty")
	case n > MaxMasterDesc:
		v.fail("master SKILL.md: description has %d runes (max %d)", n, MaxMasterDesc)
	}
	text := string(b)
	head := strings.Join(splitLines(text), "\n")
	if ls := splitLines(text); len(ls) > 40 {
		head = strings.Join(ls[:40], "\n")
	}
	for _, need := range []string{"ASP wins", "Owner-gated"} {
		if !strings.Contains(head, need) {
			v.fail("master SKILL.md: first 40 lines do not contain %q", need)
		}
	}
	for _, need := range []string{"AGENTS.md", "skills/aep/index/"} {
		if !strings.Contains(text, need) {
			v.fail("master SKILL.md: does not contain %q", need)
		}
	}
	if m != nil {
		for _, s := range m.Skills {
			if contains(s.Flags, "owner_gated") && !mentionsID(text, s.ID) {
				v.fail("master SKILL.md: does not mention owner_gated skill %s", s.ID)
			}
		}
	}
}

// checkLicenseOverrides ties licenses.tsv and the manifest together: every
// override-sourced licence needs a matching row, and no row may be unused.
func (v *verifier) checkLicenseOverrides(m *Manifest) {
	rows, err := readOverrides(v.aep)
	if err != nil {
		v.fail("licenses.tsv: invalid (%v)", err)
		return
	}
	used := map[string]bool{}
	for _, s := range m.Skills {
		basis, isOv := strings.CutPrefix(s.LicenseSource, "override:")
		if !isOv {
			continue
		}
		used[s.ID] = true
		r, ok := rows[s.ID]
		switch {
		case !ok:
			v.fail("licenses.tsv: no row for override skill %s", s.ID)
		case r.License != s.License || r.Basis != basis:
			v.fail("licenses.tsv: row for %s does not match manifest", s.ID)
		}
	}
	for id := range rows {
		if !used[id] {
			v.fail("licenses.tsv: stale override for skill %s", id)
		}
	}
}

var allowedFlags = map[string]bool{"owner_gated": true, "defer_asp": true, "needs_env": true, "scripts_withheld": true,
	"no_frontmatter": true, "heavy": true, "copyleft": true, "python": true}

var wOnlyFlags = map[string]bool{"copyleft": true, "python": true}

func (v *verifier) checkFlagNames(where, id, tier string, flags []string) {
	for _, f := range flags {
		switch {
		case !allowedFlags[f]:
			v.fail("%s: skill %s: unknown flag %q", where, id, f)
		case wOnlyFlags[f] && tier != "W":
			v.fail("%s: skill %s: flag %q is only allowed on W-tier skills", where, id, f)
		}
	}
}

func flagSet(flags []string) []string {
	m := map[string]bool{}
	for _, f := range flags {
		if f != "no_frontmatter" {
			m[f] = true
		}
	}
	out := make([]string, 0, len(m))
	for f := range m {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// checkFlags compares routing and manifest flags (set equality; the
// build-added no_frontmatter is ignored) and validates flag names.
func (v *verifier) checkFlags(m *Manifest, rmap map[string]RouteEntry) {
	for _, r := range rmap {
		v.checkFlagNames("routing", r.ID, r.Tier, r.Flags)
	}
	for _, s := range m.Skills {
		v.checkFlagNames("manifest", s.ID, s.Tier, s.Flags)
		if r, ok := rmap[s.ID]; ok && r.Tier != "W" {
			if a, b := flagSet(s.Flags), flagSet(r.Flags); !strsEqual(a, b) {
				v.fail("manifest: skill %s: flags %v differ from routing %v", s.ID, a, b)
			}
		}
	}
}

// checkRecompute recomputes per-skill sizes from the vendored SKILL.md and the
// totals from the manifest's own entries.
func (v *verifier) checkRecompute(m *Manifest) {
	if !pinRe.MatchString(m.Source.Commit) {
		v.fail("manifest: source.commit %q is not 40 lowercase hex", m.Source.Commit)
	}
	var tot Totals
	for _, s := range m.Skills {
		if validID(s.ID) {
			{
				if b, err := v.readSafe("skills/aep/lib/" + s.ID + "/SKILL.md"); err == nil {
					est := estTokens(len(b))
					if s.Bytes != len(b) {
						v.fail("manifest: skill %s: bytes %d != actual %d", s.ID, s.Bytes, len(b))
					}
					if n := countLines(b); s.Lines != n {
						v.fail("manifest: skill %s: lines %d != actual %d", s.ID, s.Lines, n)
					}
					if s.EstTokens != est {
						v.fail("manifest: skill %s: est_tokens %d != actual %d", s.ID, s.EstTokens, est)
					}
					if s.Heavy != (est > HeavyTokens) {
						v.fail("manifest: skill %s: heavy %v != actual %v", s.ID, s.Heavy, est > HeavyTokens)
					}
				}
			}
		}
		src := s.LicenseSource
		if basis, ok := strings.CutPrefix(src, "override:"); !(src == "readme" || src == "frontmatter" || ok && strings.TrimSpace(basis) != "") {
			v.fail("manifest: skill %s: license_source %q is not readme, frontmatter or override:<basis>", s.ID, src)
		}
		tot.Skills++
		tot.EstTokens += s.EstTokens
		tot.VendoredFiles += 1 + len(s.Files)
		tot.WithheldFiles += len(s.WithheldFiles)
	}
	for _, a := range m.Attribution {
		tot.VendoredFiles += len(a.Files)
		tot.WithheldFiles += len(a.WithheldFiles)
	}
	for _, c := range []struct {
		name      string
		got, want int
	}{{"skills", m.Totals.Skills, tot.Skills}, {"est_tokens", m.Totals.EstTokens, tot.EstTokens},
		{"vendored_files", m.Totals.VendoredFiles, tot.VendoredFiles}, {"withheld_files", m.Totals.WithheldFiles, tot.WithheldFiles}} {
		if c.got != c.want {
			v.fail("manifest: totals.%s %d != computed %d", c.name, c.got, c.want)
		}
	}
}

// checkSources compares SOURCES.md with the manifest. The upstream-source
// column cannot be regenerated offline (it comes from the AEP README), so
// ids, licence cells (with the unverified marker), the pin and the footnote
// are checked.
func (v *verifier) checkSources(m *Manifest) {
	b, err := v.readSafe("skills/aep/SOURCES.md")
	if err != nil {
		v.fail("SOURCES.md: missing")
		return
	}
	text := string(b)
	if !strings.Contains(text, m.Source.Commit) {
		v.fail("SOURCES.md: does not contain the manifest source commit")
	}
	rows := map[string]string{}
	for _, line := range splitLines(text) {
		if !strings.HasPrefix(line, "| ") || !strings.HasSuffix(line, " |") || strings.Count(line, " | ") < 2 {
			continue
		}
		inner := line[2 : len(line)-2]
		id := inner[:strings.Index(inner, " | ")]
		if id == "id" {
			continue
		}
		rows[id] = inner[strings.LastIndex(inner, " | ")+3:]
	}
	marked := false
	for _, s := range m.Skills {
		want := escapeCell(s.License)
		if unverifiedOverride(s) {
			want += " †"
			marked = true
		}
		got, ok := rows[s.ID]
		switch {
		case !ok:
			v.fail("SOURCES.md: skill %s: row missing", s.ID)
		case got != want:
			v.fail("SOURCES.md: skill %s: license cell %q != %q", s.ID, got, want)
		}
		delete(rows, s.ID)
	}
	for id := range rows {
		v.fail("SOURCES.md: row for %s is not in the manifest", id)
	}
	if marked && !strings.Contains(text, sourcesFootnote) {
		v.fail("SOURCES.md: footnote for unverified overrides missing")
	}
}

func (v *verifier) checkNotices(m *Manifest) {
	var apache, mit bool
	for _, s := range m.Skills {
		apache = apache || s.License == "Apache-2.0"
		mit = mit || s.License == "MIT"
	}
	if apache {
		b, err := v.readSafe("skills/aep/NOTICES/apache-2.0.LICENSE")
		switch {
		case err != nil:
			v.fail("NOTICES/apache-2.0.LICENSE: missing")
		case len(b) == 0:
			v.fail("NOTICES/apache-2.0.LICENSE: empty")
		default:
			for _, need := range []string{"Apache License", "Version 2.0"} {
				if !strings.Contains(string(b), need) {
					v.fail("NOTICES/apache-2.0.LICENSE: does not contain %q", need)
				}
			}
		}
	}
	if mit {
		if _, err := v.readSafe("skills/aep/NOTICES/README.md"); err != nil {
			v.fail("NOTICES/README.md: missing")
		}
	}
}

// checkMasterDir requires the master directory to hold exactly SKILL.md.
func (v *verifier) checkMasterDir() {
	if v.underBad(".claude/skills/" + MasterName) {
		return
	}
	dir := filepath.Join(v.root, ".claude", "skills", MasterName)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range ents {
		if e.Name() == "SKILL.md" && e.Type().IsRegular() {
			continue
		}
		if e.Name() == "SKILL.md" {
			continue // missing/not regular is reported by the master check
		}
		v.fail("master SKILL.md: unexpected entry %q in the master directory", e.Name())
	}
}

var errUnsafePath = errors.New("path is not a plain file under plain directories")

// underBad reports whether rel, or any ancestor of it, failed checkTree.
func (v *verifier) underBad(rel string) bool {
	for p := rel; p != "." && p != "" && p != "/"; p = path.Dir(p) {
		if v.bad[p] {
			return true
		}
	}
	return false
}

// readSafe reads a root-relative file only if no ancestor failed the tree
// check and the file itself is a regular file (Lstat, never following links).
func (v *verifier) readSafe(rel string) ([]byte, error) {
	if v.underBad(rel) {
		return nil, errUnsafePath
	}
	p := filepath.Join(v.root, filepath.FromSlash(rel))
	fi, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, errUnsafePath
	}
	return os.ReadFile(p)
}

// checkTree enforces that every fixed directory verify reads or walks is a
// real directory and every fixed file is a regular file, judged by Lstat, so
// a symlink can never stand in for a checked tree. Failed entries are
// recorded in v.bad and nothing beneath them is read.
func (v *verifier) checkTree() {
	master := ".claude/skills/" + MasterName
	dirs := []string{"skills", "skills/aep", "skills/aep/lib", "skills/aep/index", "skills/aep/NOTICES",
		".claude", ".claude/skills", master}
	files := []string{"skills/aep/MANIFEST.json", "skills/aep/routing.tsv", "skills/aep/licenses.tsv",
		"skills/aep/SOURCES.md", "skills/aep/NOTICES/apache-2.0.LICENSE", "skills/aep/NOTICES/README.md",
		master + "/SKILL.md"}
	for _, ph := range Phases {
		files = append(files, "skills/aep/index/"+ph+".md")
	}
	check := func(rel string, wantDir bool) {
		if v.underBad(rel) {
			return
		}
		fi, err := os.Lstat(filepath.Join(v.root, filepath.FromSlash(rel)))
		if err != nil {
			return // absence is reported by the check that needs the entry
		}
		if wantDir && !fi.IsDir() {
			v.bad[rel] = true
			v.fail("%s: not a real directory (symlink or not a directory)", rel)
		} else if !wantDir && !fi.Mode().IsRegular() {
			v.bad[rel] = true
			v.fail("%s: not a regular file (symlink or special)", rel)
		}
	}
	for _, d := range dirs {
		check(d, true)
	}
	for _, f := range files {
		check(f, false)
	}
}
