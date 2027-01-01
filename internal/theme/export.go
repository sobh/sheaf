package theme

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed custom.css
var starter []byte

// Start makes custom.css in dir (a site's theme/ folder): a place for changes,
// with the usual ones ready in comments. It never overwrites.
func Start(dir string) error {
	return create(filepath.Join(dir, "custom.css"), starter)
}

// Export copies every built-in theme file into dir (a site's theme/ folder),
// to replace whole files, and returns their names. It never overwrites:
// if any of the files is already there, it copies nothing. If a copy fails
// part way, the files it created are removed again.
func Export(dir string) ([]string, error) {
	return export(dir, Files())
}

func export(dir string, fsys fs.FS) (names []string, err error) {
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, p)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	var existing []string
	for _, n := range names {
		if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(n))); err == nil {
			existing = append(existing, n)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	if len(existing) > 0 {
		return nil, fmt.Errorf("%s already has %s; nothing copied", dir, strings.Join(existing, ", "))
	}
	var created []string // the files this call made
	defer func() {
		if err == nil {
			return
		}
		for _, f := range slices.Backward(created) {
			os.Remove(f)
			// and the folders it made for them, if now empty
			for d := filepath.Dir(f); d != dir && d != filepath.Dir(d); d = filepath.Dir(d) {
				if os.Remove(d) != nil {
					break
				}
			}
		}
		names = nil
	}()
	for _, n := range names {
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		dst := filepath.Join(dir, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, err
		}
		// O_EXCL: a file that appeared since the check is not overwritten
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return nil, err
		}
		created = append(created, dst)
		if _, err := f.Write(data); err != nil {
			f.Close()
			return nil, err
		}
		if err := f.Close(); err != nil {
			return nil, err
		}
	}
	return names, nil
}
