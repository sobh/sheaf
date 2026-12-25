package theme

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Site returns the theme a site builds with: the files in dir (the site's
// theme/ folder) over the built-in ones, by name.
func Site(dir string) fs.FS {
	return overlay{top: os.DirFS(dir), base: Files()}
}

type overlay struct{ top, base fs.FS }

func (o overlay) Open(name string) (fs.File, error) {
	f, err := o.top.Open(name)
	if err == nil {
		return f, nil
	}
	return o.base.Open(name)
}

// Assets lists the theme files copied into the output (everything but
// page.html), each with where to read it.
func Assets(dir string) (map[string]string, map[string][]byte, error) {
	fromDisk := map[string]string{} // output path → file on disk
	builtIn := map[string][]byte{}  // output path → embedded data
	err := fs.WalkDir(Files(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == "page.html" {
			return err
		}
		data, err := fs.ReadFile(Files(), p)
		builtIn[p] = data
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && p == dir {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel != "page.html" {
			fromDisk[rel] = p
			delete(builtIn, rel)
		}
		return nil
	})
	return fromDisk, builtIn, err
}

// Names returns the keys of m, sorted.
func Names[V any](m map[string]V) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
