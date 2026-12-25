// Package load walks a site's root and reads its pages: front matter apart
// from the Markdown body.
package load

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/sobh/sheaf/internal/site"
)

// Reserved folders at the root hold the theme and static files, not pages.
var reserved = map[string]bool{"theme": true, "static": true}

// Pages reads every page under root, skipping hidden folders, node_modules,
// the reserved folders, the folders in skip (absolute paths, such as the
// output), the exclude globs, and drafts.
func Pages(root string, exclude []string, skip []string, ps *site.Problems) ([]*site.Page, error) {
	var pages []*site.Page
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if skipDir(p, rel, d.Name(), skip) || excluded(rel, exclude) {
				return filepath.SkipDir
			}
			return nil
		}
		if path.Ext(rel) != ".md" || strings.HasPrefix(d.Name(), ".") || excluded(rel, exclude) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		page, ok := Parse(rel, data, ps)
		if ok && !page.Meta.Draft {
			pages = append(pages, page)
		}
		return nil
	})
	return pages, err
}

func skipDir(abs, rel, name string, skip []string) bool {
	if strings.HasPrefix(name, ".") || name == "node_modules" {
		return true
	}
	if !strings.Contains(rel, "/") && reserved[name] {
		return true
	}
	for _, s := range skip {
		if abs == s {
			return true
		}
	}
	return false
}

// excluded reports whether rel, or a folder above it, matches a glob.
func excluded(rel string, globs []string) bool {
	for _, g := range globs {
		g = strings.TrimSuffix(g, "/")
		for p := rel; p != "."; p = path.Dir(p) {
			if ok, _ := path.Match(g, p); ok {
				return true
			}
		}
	}
	return false
}

var yamlLine = regexp.MustCompile(`line (\d+)`)

// Parse splits one file into front matter and body. It reports bad front
// matter as a problem and returns false.
func Parse(rel string, data []byte, ps *site.Problems) (*site.Page, bool) {
	page := &site.Page{
		Src:      rel,
		Out:      strings.TrimSuffix(rel, ".md") + ".html",
		BodyLine: 1,
	}
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	page.Body = data
	if !bytes.HasPrefix(data, []byte("---\n")) {
		return page, true
	}
	rest := data[len("---\n"):]
	end := bytes.Index(rest, []byte("\n---\n"))
	bodyStart := end + len("\n---\n")
	if end < 0 {
		if !bytes.HasSuffix(rest, []byte("\n---")) {
			ps.Errorf(rel, 1, "front matter: no closing ---")
			return nil, false
		}
		end = len(rest) - len("\n---")
		bodyStart = len(rest)
	}
	front := rest[:end]
	if err := yaml.Unmarshal(front, &page.Meta); err != nil {
		line := 1
		if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
			n, _ := strconv.Atoi(m[1])
			line = 1 + n
		}
		ps.Errorf(rel, line, "front matter: %v", err)
		return nil, false
	}
	page.Body = rest[bodyStart:]
	page.BodyLine = 1 + bytes.Count(data[:len("---\n")+bodyStart], []byte("\n"))
	return page, true
}
