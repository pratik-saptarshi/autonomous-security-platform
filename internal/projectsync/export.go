package projectsync

// Offline export: the projection as JSON, written only outside the repository,
// with directory mode 0700 and file mode 0600.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ExportFileName is the single file Export writes inside its output directory.
const ExportFileName = "plan.json"

// Export writes the projection to out/plan.json. out must be an absolute path
// outside root, must not exist as anything but a real directory (no symlink),
// and is created with mode 0700; the file is created with mode 0600.
func Export(root, out string) error {
	if root == "" {
		return errors.New("empty root (refusing to read it as the current directory)")
	}
	if out == "" || !filepath.IsAbs(out) {
		return fmt.Errorf("output %q must be an absolute path", out)
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return fmt.Errorf("root: %w", err)
	}
	out = filepath.Clean(out)
	// Resolve the deepest existing ancestor so a symlink cannot smuggle the
	// target inside the repository.
	probe := out
	var rest []string
	for {
		if _, err := os.Lstat(probe); err == nil {
			break
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		rest = append([]string{filepath.Base(probe)}, rest...)
		parent := filepath.Dir(probe)
		if parent == probe {
			return fmt.Errorf("output %q has no existing ancestor", out)
		}
		probe = parent
	}
	real, err := filepath.EvalSymlinks(probe)
	if err != nil {
		return fmt.Errorf("output: %w", err)
	}
	real = filepath.Join(append([]string{real}, rest...)...)
	if real == realRoot || strings.HasPrefix(real, realRoot+string(filepath.Separator)) {
		return fmt.Errorf("output %q is inside the repository %q; export writes outside it", out, absRoot)
	}
	// Refuse a symlinked output before creating anything: with a
	// symlink the later checks would already have acted on its target.
	if fi, err := os.Lstat(out); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("output %q: is a symlink", out)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	p, err := LoadProjection(root)
	if err != nil {
		return err
	}
	data, err := MarshalProjection(p)
	if err != nil {
		return err
	}

	// Create the missing directories with 0700. Modes are set only on what is
	// created here: an existing directory (a home directory, /tmp) is not ours to
	// change. Mkdir fails on anything already there, symlinks included.
	cur := probe
	for _, c := range rest {
		if c == ".." || c == "." || strings.ContainsRune(c, filepath.Separator) {
			return fmt.Errorf("output %q: invalid component %q", out, c)
		}
		cur = filepath.Join(cur, c)
		if err := os.Mkdir(cur, 0o700); err != nil {
			return err
		}
	}
	fi, err := os.Lstat(out)
	switch {
	case err == nil && fi.Mode()&os.ModeSymlink != 0:
		return fmt.Errorf("output %q: is a symlink", out)
	case err == nil && !fi.IsDir():
		return fmt.Errorf("output %q: exists and is not a directory", out)
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return err
	}

	target := filepath.Join(out, ExportFileName)
	if fi, err := os.Lstat(target); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
			return fmt.Errorf("%s: refusing to overwrite a non-regular file", target)
		}
		if err := checkPreviousExport(target); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(out, ".plan-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return err
	}
	return os.Chmod(target, 0o600)
}

// checkPreviousExport accepts only a file with an export's envelope (schema 1, an
// items list, no unknown keys, at most 16 MiB), so that a re-run can replace it
// and any other plan.json is left alone. Item values are not validated.
func checkPreviousExport(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	dec := json.NewDecoder(io.LimitReader(f, 16<<20))
	dec.DisallowUnknownFields()
	var doc projectionDoc
	err = dec.Decode(&doc)
	if err == nil && doc.Schema == 1 && doc.Items != nil {
		if _, err = dec.Token(); errors.Is(err, io.EOF) {
			return nil
		}
	}
	return fmt.Errorf("%s: exists and is not a previous export of at most 16 MiB; move it or choose another -out", path)
}
