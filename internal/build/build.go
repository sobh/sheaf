// Package build runs the stages in order: load, parse, links, nav, render,
// write.
package build

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/sobh/sheaf/internal/config"
	"github.com/sobh/sheaf/internal/links"
	"github.com/sobh/sheaf/internal/load"
	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/nav"
	"github.com/sobh/sheaf/internal/output"
	"github.com/sobh/sheaf/internal/render"
	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/theme"
)

// Options says what to build and whether to write it.
type Options struct {
	Root  string // the source folder
	Out   string // the output folder
	Write bool   // false checks only
}

// Result is what a build found.
type Result struct {
	Problems site.Problems
	Pages    int
}

// Run builds the site. An error means the build could not run at all;
// problems in the content are in the result.
func Run(opt Options) (*Result, error) {
	if opt.Out == "" {
		return nil, errors.New("no output folder given")
	}
	root, err := filepath.Abs(opt.Root)
	if err != nil {
		return nil, err
	}
	out, err := filepath.Abs(opt.Out)
	if err != nil {
		return nil, err
	}
	if opt.Write {
		if err := output.Check(root, out); err != nil {
			return nil, err
		}
	}
	cfg, err := config.Load(root)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", config.File, err)
	}
	res := &Result{}
	ps := &res.Problems

	pages, err := load.Pages(root, cfg.Exclude, []string{out}, ps)
	if err != nil {
		return nil, err
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].Src < pages[j].Src })
	res.Pages = len(pages)

	md := markdown.New()
	for _, p := range pages {
		markdown.Parse(md, p)
	}
	resolver := links.New(root, pages)
	for _, p := range pages {
		resolver.Page(p, ps)
	}
	tree := nav.Build(pages, cfg.Sections)

	title := cfg.Title
	if title == "" && tree.Root.Page != nil {
		title = tree.Root.Page.Title
	}
	themeDir := filepath.Join(root, "theme")
	r, err := render.New(theme.Site(themeDir), tree, title)
	if err != nil {
		return nil, fmt.Errorf("theme: %w", err)
	}

	files := map[string]output.File{}
	source := map[string]string{} // output path → what made it, for clashes
	add := func(f output.File, from string) {
		if f.Path == output.Marker {
			ps.Errorf(from, 0, "%s is reserved for sheaf's own marker", f.Path)
			return
		}
		if prev, ok := source[f.Path]; ok {
			ps.Errorf(from, 0, "%s is also made by %s", f.Path, prev)
			return
		}
		source[f.Path] = from
		files[f.Path] = f
	}
	for _, p := range pages {
		content, err := markdown.Render(md, p)
		if err != nil {
			ps.Errorf(p.Src, 0, "markdown: %v", err)
			continue
		}
		html, err := r.Page(p, content)
		if err != nil {
			ps.Errorf(p.Src, 0, "template: %v", err)
			continue
		}
		add(output.File{Path: p.Out, Data: html}, p.Src)
	}
	for _, a := range slices.Sorted(maps.Keys(resolver.Assets)) {
		add(output.File{Path: a, From: filepath.Join(root, filepath.FromSlash(a))}, a)
	}
	fromDisk, builtIn, err := theme.Assets(themeDir)
	if err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(builtIn)) {
		add(output.File{Path: name, Data: builtIn[name]}, "built-in theme "+name)
	}
	for _, name := range slices.Sorted(maps.Keys(fromDisk)) {
		add(output.File{Path: name, From: fromDisk[name]}, "theme/"+name)
	}
	if err := addStatic(filepath.Join(root, "static"), add); err != nil {
		return nil, err
	}

	if !opt.Write || ps.Errors() > 0 {
		return res, nil
	}
	list := make([]output.File, 0, len(files))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		list = append(list, files[name])
	}
	return res, output.Write(out, list)
}

// addStatic adds every file under dir, as it is, at the same path.
func addStatic(dir string, add func(output.File, string)) error {
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		add(output.File{Path: rel, From: p}, "static/"+rel)
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
