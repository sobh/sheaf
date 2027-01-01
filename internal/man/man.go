// Package man has the manual pages.
package man

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed sheaf.1 sheaf.toml.5
var pages embed.FS

// mark is in each page, to know those of an older sheaf by.
const mark = `.\" A manual page of sheaf`

// Install writes the pages to man1 and man5 in dir, over those of an older sheaf,
// and returns their paths. It leaves a page of something else alone.
func Install(dir string) ([]string, error) {
	var paths []string
	data := map[string][]byte{}
	for _, name := range []string{"sheaf.1", "sheaf.toml.5"} {
		page, err := pages.ReadFile(name)
		if err != nil {
			return nil, err
		}
		file := filepath.Join(dir, "man"+filepath.Ext(name)[1:], name)
		old, err := os.ReadFile(file)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if err == nil && !bytes.HasPrefix(old, []byte(mark)) {
			return nil, fmt.Errorf("%s is there already and was not made by sheaf", file)
		}
		paths = append(paths, file)
		data[file] = page
	}
	for _, file := range paths {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(file, data[file], 0o644); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

// Dir is where the pages go for one user: the folder of the XDG rules, where
// man-db looks without being told.
func Dir() (string, error) {
	if data := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(data) {
		return filepath.Join(data, "man"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "man"), nil
}
