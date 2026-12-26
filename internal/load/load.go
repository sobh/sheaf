// Package load walks a site's root and reads its pages: front matter apart
// from the Markdown body.
package load

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/sobh/sheaf/internal/output"
	"github.com/sobh/sheaf/internal/site"
)

// Reserved folders at the root hold the theme and static files, not pages.
var reserved = map[string]bool{"theme": true, "static": true}

// Pages reads every page under root, skipping hidden folders, node_modules,
// the reserved folders, the folders in skip (absolute paths, such as the
// output), folders holding sheaf's output marker (a previous build), the
// exclude globs, and drafts. It also returns how many Markdown
// files it found, counting the ones that failed to read or parse but not
// drafts, so a caller can tell how many pages the site has.
func Pages(root string, exclude []string, skip []string, ps *site.Problems) ([]*site.Page, int, error) {
	for _, g := range exclude {
		if _, err := path.Match(g, ""); err != nil {
			return nil, 0, fmt.Errorf("exclude %q: %v", g, err)
		}
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, 0, err
	}
	skips := make([]string, 0, len(skip))
	for _, s := range skip {
		abs, err := filepath.Abs(s)
		if err != nil {
			return nil, 0, err
		}
		skips = append(skips, filepath.Clean(abs))
	}
	var pages []*site.Page
	found := 0
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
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
			if skipDir(p, rel, d.Name(), skips) || excluded(rel, exclude) {
				return filepath.SkipDir
			}
			return nil
		}
		if path.Ext(rel) != ".md" || strings.HasPrefix(d.Name(), ".") || excluded(rel, exclude) {
			return nil
		}
		data, err := os.ReadFile(p)
		found++
		if err != nil {
			ps.Errorf(rel, 0, "read: %v", err)
			return nil
		}
		page, ok := Parse(rel, data, ps)
		if ok && page.Meta.Draft {
			found--
		} else if ok {
			pages = append(pages, page)
		}
		return nil
	})
	return pages, found, err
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
	_, err := os.Stat(filepath.Join(abs, output.Marker))
	return err == nil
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
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	page.Body = data
	first, rest, _ := bytes.Cut(data, []byte("\n"))
	if !isFence(first) {
		return page, true
	}
	// Scan for the first closing fence; lineNo is its file line.
	var front []byte
	closed := false
	pos, lineNo := 0, 1
	for pos < len(rest) {
		line, tail, _ := bytes.Cut(rest[pos:], []byte("\n"))
		lineNo++
		if isFence(line) {
			front, page.Body, closed = rest[:pos], tail, true
			break
		}
		pos += len(line) + 1
	}
	if !closed {
		ps.Errorf(rel, 1, "front matter: no closing ---")
		return nil, false
	}
	if err := yaml.Unmarshal(front, &page.Meta); err != nil {
		line := 1
		msg := yamlLine.ReplaceAllStringFunc(err.Error(), func(m string) string {
			n, _ := strconv.Atoi(m[len("line "):])
			line = 1 + n
			return "line " + strconv.Itoa(line)
		})
		ps.Errorf(rel, line, "front matter: %s", msg)
		return nil, false
	}
	page.BodyLine = lineNo + 1
	return page, true
}

// isFence reports whether line is "---" with optional trailing spaces or tabs.
func isFence(line []byte) bool {
	return string(bytes.TrimRight(line, " \t")) == "---"
}
