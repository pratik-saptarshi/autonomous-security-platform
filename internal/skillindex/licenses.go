package skillindex

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LicensesFile is the hand-authored override file next to routing.tsv. Build
// and verify read it; nothing ever writes it.
const LicensesFile = "licenses.tsv"

const maxBasisRunes = 120

// OverrideRow is one licenses.tsv row: id, license, basis.
type OverrideRow struct {
	ID, License, Basis string
}

func sanitizeBasis(s string) string {
	return truncRunes(collapse(s), maxBasisRunes)
}

// ParseLicenseOverrides parses licenses.tsv: tab-separated id, license,
// basis; '#' comments and blank lines ignored. Licences must be allowlisted,
// bases non-empty, ids valid and unique. Bases are sanitized (whitespace
// collapsed, at most 120 runes).
func ParseLicenseOverrides(data []byte) ([]OverrideRow, error) {
	seen := map[string]bool{}
	var out []OverrideRow
	for n, line := range splitLines(string(data)) {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			return nil, fmt.Errorf("%s line %d: want 3 tab-separated fields (id, license, basis), got %d", LicensesFile, n+1, len(f))
		}
		r := OverrideRow{ID: strings.TrimSpace(f[0]), License: strings.TrimSpace(f[1]), Basis: sanitizeBasis(f[2])}
		switch {
		case !validID(r.ID):
			return nil, fmt.Errorf("%s line %d: invalid skill id %q", LicensesFile, n+1, r.ID)
		case seen[r.ID]:
			return nil, fmt.Errorf("%s line %d: duplicate id %q", LicensesFile, n+1, r.ID)
		case !allowedLicen[r.License]:
			return nil, fmt.Errorf("%s line %d: skill %q: license %q not allowed (only MIT, Apache-2.0)", LicensesFile, n+1, r.ID, r.License)
		case r.Basis == "":
			return nil, fmt.Errorf("%s line %d: skill %q: empty basis", LicensesFile, n+1, r.ID)
		}
		seen[r.ID] = true
		out = append(out, r)
	}
	return out, nil
}

// readOverrides reads dir/licenses.tsv; a missing file means no overrides.
func readOverrides(dir string) (map[string]OverrideRow, error) {
	p := filepath.Join(dir, LicensesFile)
	if fi, err := os.Lstat(p); err == nil && !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: not a regular file (symlink or special); refusing to read it", LicensesFile)
	}
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return map[string]OverrideRow{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: unreadable", LicensesFile)
	}
	rows, err := ParseLicenseOverrides(b)
	if err != nil {
		return nil, err
	}
	m := map[string]OverrideRow{}
	for _, r := range rows {
		m[r.ID] = r
	}
	return m, nil
}
