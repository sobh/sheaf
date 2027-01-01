package theme

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Site returns the theme a site builds with: the files in dir (the site's
// theme/ folder) over the built-in ones, by name.
func Site(dir string) fs.FS {
	return overlay{top: os.DirFS(dir), base: Files()}
}

type overlay struct{ top, base fs.FS }

func (o overlay) Open(name string) (fs.File, error) {
	f, err := o.top.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return o.base.Open(name)
	}
	return f, err
}

// Assets lists the theme files copied into the output (everything but
// page.html, epub.css, the translations, and the styles, see StyleCSS), each with where to read it.
func Assets(dir string) (map[string]string, map[string][]byte, error) {
	fromDisk := map[string]string{} // output path → file on disk
	builtIn := map[string][]byte{}  // output path → embedded data
	err := fs.WalkDir(Files(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !isAsset(p) {
			return err
		}
		data, err := fs.ReadFile(Files(), p)
		builtIn[p] = data
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	info, err := os.Stat(dir) // follows a symlinked theme folder
	if errors.Is(err, fs.ErrNotExist) {
		return fromDisk, builtIn, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("theme: %s is not a folder", dir)
	}
	err = walkTheme(dir, "", map[string]bool{}, func(p string) {
		fromDisk[p] = filepath.Join(dir, filepath.FromSlash(p))
		delete(builtIn, p)
	})
	return fromDisk, builtIn, err
}

// isAsset reports a theme file that a site has as it is.
func isAsset(p string) bool {
	return p != "page.html" && p != "epub.css" && !isStyle(p) && !strings.HasPrefix(p, "languages/")
}

// walkTheme calls add for each regular file under dir/rel, following
// symlinks to files and folders. A link that dangles or leads to anything
// else is an error. seen holds the real paths of the folders being walked, to
// stop link loops.
func walkTheme(dir, rel string, seen map[string]bool, add func(string)) error {
	cur := filepath.Join(dir, filepath.FromSlash(rel))
	real, err := filepath.EvalSymlinks(cur)
	if err != nil {
		return err
	}
	if seen[real] {
		return fmt.Errorf("theme: %s links back into itself", path.Join("theme", rel))
	}
	seen[real] = true
	defer delete(seen, real)
	entries, err := os.ReadDir(cur)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := path.Join(rel, e.Name())
		info, err := os.Stat(filepath.Join(cur, e.Name()))
		if err != nil {
			return fmt.Errorf("theme: %s: %w", path.Join("theme", p), err)
		}
		switch {
		case info.IsDir():
			if err := walkTheme(dir, p, seen, add); err != nil {
				return err
			}
		case !info.Mode().IsRegular():
			return fmt.Errorf("theme: %s is not a regular file", path.Join("theme", p))
		case isAsset(p):
			add(p)
		}
	}
	return nil
}
