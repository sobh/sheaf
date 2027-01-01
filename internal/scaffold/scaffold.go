// Package scaffold makes the first files of a site.
package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/sobh/sheaf/internal/config"
)

const (
	content = "content"
	ignore  = ".gitignore"
)

// ignored are the folders that sheaf writes, for .gitignore.
var ignored = []string{"/public/", "/.sheaf/"}

// ignoreTitle stands above those lines.
const ignoreTitle = "# The website that sheaf makes\n"

// Made is what Site did, with paths from the root.
type Made struct {
	Files   []string // new ones
	Ignored []string // lines that a .gitignore which was there lacked
}

// Site makes root a site: sheaf.toml, a home page in content/ when there are no
// pages yet, and .gitignore. It changes no file that is there, except that it
// adds to .gitignore what that lacks. With a sheaf.toml, it does nothing.
func Site(root string) (Made, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Made{}, err
	}
	settings := filepath.Join(root, config.File)
	if _, err := os.Lstat(settings); err == nil {
		return Made{}, fmt.Errorf("%s is there already; nothing made", settings)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return Made{}, err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return Made{}, err
	}

	var made Made
	add := func(name, text string) error {
		if err := create(filepath.Join(root, filepath.FromSlash(name)), text); err != nil {
			return err
		}
		made.Files = append(made.Files, name)
		return nil
	}

	name := filepath.Base(abs)
	set := map[string]string{}
	home := false // whether it needs a home page
	if info, err := os.Stat(filepath.Join(root, content)); err == nil && info.IsDir() {
		set["content"] = content
		pages, err := hasPages(filepath.Join(root, content), false)
		if err != nil {
			return Made{}, err
		}
		home = !pages
	} else {
		pages, err := hasPages(root, true)
		if err != nil {
			return Made{}, err
		}
		if !pages {
			set["content"] = content
			home = true
		}
	}
	if home {
		set["title"] = name
	}
	if err := add(config.File, config.Full(set)); err != nil {
		return made, err
	}
	if home {
		if err := add(content+"/index.md", homePage(name)); err != nil {
			return made, err
		}
	}

	data, err := os.ReadFile(filepath.Join(root, ignore))
	if errors.Is(err, fs.ErrNotExist) {
		return made, add(ignore, ignoreTitle+strings.Join(ignored, "\n")+"\n")
	}
	if err != nil {
		return made, err
	}
	lines := lacks(string(data))
	if len(lines) == 0 {
		return made, nil
	}
	// with an empty line before it and after it
	text := ignoreTitle + strings.Join(lines, "\n") + "\n\n"
	before := strings.ReplaceAll(string(data), "\r\n", "\n")
	switch {
	case before == "" || strings.HasSuffix(before, "\n\n"):
	case strings.HasSuffix(before, "\n"):
		text = "\n" + text
	default:
		text = "\n\n" + text
	}
	if err := write(filepath.Join(root, ignore), text, os.O_APPEND); err != nil {
		return made, err
	}
	made.Ignored = lines
	return made, nil
}

func homePage(name string) string {
	return "# " + name + "\n\n" +
		"This is the home page, `content/index.md`. Each Markdown file next to it is a\n" +
		"page too, and each folder is a section of the site.\n"
}

// lacks is what of ignored a .gitignore does not have, in any way to write it.
func lacks(text string) []string {
	has := map[string]bool{}
	for line := range strings.Lines(text) {
		has[strings.Trim(strings.TrimSpace(line), "/")] = true
	}
	var lines []string
	for _, l := range ignored {
		if !has[strings.Trim(l, "/")] {
			lines = append(lines, l)
		}
	}
	return lines
}

// hasPages reports whether there is Markdown in dir, in the folders that a build
// looks at. The README.md of a project is not one of its pages.
func hasPages(dir string, project bool) (bool, error) {
	found := false
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case p == dir:
			return nil
		case d.IsDir() && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules"):
			return filepath.SkipDir
		case d.IsDir() || filepath.Ext(p) != ".md" || strings.HasPrefix(d.Name(), "."):
			return nil
		case project && p == filepath.Join(dir, "README.md"):
			return nil
		}
		found = true
		return filepath.SkipAll
	})
	return found, err
}

// create writes a file that is not there yet, and the folders above it.
func create(file, text string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return write(file, text, os.O_CREATE|os.O_EXCL)
}

func write(file, text string, flag int) error {
	f, err := os.OpenFile(file, os.O_WRONLY|flag, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
