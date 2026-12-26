// Package build runs the stages in order: load, parse, links, nav, render,
// write.
package build

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/sobh/sheaf/internal/config"
	"github.com/sobh/sheaf/internal/generate"
	"github.com/sobh/sheaf/internal/links"
	"github.com/sobh/sheaf/internal/load"
	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/mermaid"
	"github.com/sobh/sheaf/internal/nav"
	"github.com/sobh/sheaf/internal/output"
	"github.com/sobh/sheaf/internal/render"
	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/sitemap"
	"github.com/sobh/sheaf/internal/tags"
	"github.com/sobh/sheaf/internal/theme"
)

// Options says what to build and whether to write it.
type Options struct {
	Root  string // the source folder
	Out   string // the output folder; may be empty when Write is false
	Write bool   // false checks only
}

// Result is what a build found.
type Result struct {
	Problems    site.Problems
	Pages       int // the site's pages: every Markdown file found, drafts apart
	FailedPages int // the pages with at least one error
}

// Run builds the site. An error means the build could not run at all;
// problems in the content are in the result.
func Run(opt Options) (*Result, error) {
	if opt.Out == "" && opt.Write {
		return nil, errors.New("no output folder given")
	}
	root, err := filepath.Abs(opt.Root)
	if err != nil {
		return nil, err
	}
	out := ""
	if opt.Out != "" {
		if out, err = filepath.Abs(opt.Out); err != nil {
			return nil, err
		}
		if opt.Write {
			if err := output.Check(root, out); err != nil {
				return nil, err
			}
		}
	}
	// A build skips its output folder. A check skips it only when it is a
	// previous build, so pages that a build would load are checked too.
	var skip []string
	if out != "" {
		_, err := os.Stat(filepath.Join(out, output.Marker))
		if opt.Write || err == nil {
			skip = []string{out}
		}
	}
	cfg, err := config.Load(root)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", config.File, err)
	}
	if err := checkURL(cfg.URL); err != nil {
		return nil, fmt.Errorf("%s: url %q: %w", config.File, cfg.URL, err)
	}
	base, rootURL := siteBase(cfg.URL)
	res := &Result{}
	ps := &res.Problems

	pages, found, err := load.Pages(root, cfg.Exclude, skip, ps)
	if err != nil {
		return nil, err
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].Src < pages[j].Src })
	res.Pages = found
	// Everything the load reported is on a page that did not load.
	isPage := map[string]bool{}
	for _, p := range ps.List {
		isPage[p.File] = true
	}
	for _, p := range pages {
		isPage[p.Src] = true
	}

	md := markdown.New()
	for _, p := range pages {
		markdown.Parse(md, p)
	}
	// A check writes nothing, not even the diagram cache, so it skips
	// rendering; diagram problems are only warnings, so it loses no errors.
	if cfg.Mermaid.Command != "" && opt.Write {
		mermaid.New(cfg.Mermaid.Command, filepath.Join(root, ".sheaf", "cache")).Pages(pages, ps)
	}
	resolver := links.New(root, pages)
	for _, p := range pages {
		resolver.Page(p, ps)
	}
	tags.Assign(pages, ps)
	tagIndex := tags.Index(pages)
	tree := nav.Build(pages, cfg.Sections)
	for _, name := range cfg.Sections {
		if !hasSection(tree, name) {
			ps.Warnf(config.File, 0, "sections entry %q names no top-level folder with pages", name)
		}
	}

	title := cfg.Title
	if title == "" && tree.Root.Page != nil {
		title = tree.Root.Page.Title
	}
	if title == "" {
		title = filepath.Base(root) // no config title and no home page
	}
	themeDir := filepath.Join(root, "theme")
	r, err := render.New(theme.Site(themeDir), tree, render.Site{Title: title, URL: base, Tags: len(tagIndex) > 0, Search: cfg.Search == "pagefind"})
	if err != nil {
		return nil, fmt.Errorf("theme: %w", err)
	}

	failed := map[string]bool{}
	files := map[string]output.File{}
	type origin struct {
		path    string // the site's own path to the source; "" when built in
		builtIn string // what sheaf made it as, e.g. "the built-in theme"
	}
	source := map[string]origin{} // output path → what made it, for clashes
	// add records f, made from the site's file at path, or by sheaf itself
	// when builtIn names what. A clash is filed under the site's path,
	// never under a label.
	add := func(f output.File, path, builtIn string) bool {
		if f.Path == output.Marker {
			ps.Errorf(path, 0, "%s is reserved for sheaf's own marker", f.Path)
			return false
		}
		if prev, ok := source[f.Path]; ok {
			switch {
			case builtIn != "":
				ps.Errorf(prev.path, 0, "%s is also made by %s", f.Path, builtIn)
			case prev.builtIn != "":
				ps.Errorf(path, 0, "%s is also made by %s", f.Path, prev.builtIn)
			default:
				ps.Errorf(path, 0, "%s is also made by %s", f.Path, prev.path)
			}
			return false
		}
		if f.From != "" {
			if err := readable(f.From); err != nil {
				ps.Errorf(path, 0, "cannot copy: %v", err)
				return false
			}
		}
		source[f.Path] = origin{path, builtIn}
		files[f.Path] = f
		return true
	}
	var outs []string // the pages written, for the sitemap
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
		if add(output.File{Path: p.Out, Data: html}, p.Src, "") {
			outs = append(outs, p.Out)
		}
	}
	generated := append([]generate.Page{generate.AZ(pages)}, generate.Tags(tagIndex)...)
	for _, g := range generated {
		html, err := r.Page(g.Page, g.Content)
		if err != nil {
			ps.Errorf("theme/page.html", 0, "%s: %v", g.Page.Out, err)
			continue
		}
		if add(output.File{Path: g.Page.Out, Data: html}, "", "sheaf's "+g.Label) {
			outs = append(outs, g.Page.Out)
		}
	}
	if base != "" {
		// the home page first, then the rest in order
		slices.SortFunc(outs, func(a, b string) int {
			if (a == "index.html") != (b == "index.html") {
				if a == "index.html" {
					return -1
				}
				return 1
			}
			return strings.Compare(a, b)
		})
		// A file of the same name in static/ replaces sheaf's own. Crawlers
		// read robots.txt only at the host root, so a site under a path
		// gets no robots.txt.
		if !inStatic(root, "sitemap.xml") {
			add(output.File{Path: "sitemap.xml", Data: sitemap.Sitemap(base, outs)}, "", "sheaf's sitemap")
		}
		if rootURL && !inStatic(root, "robots.txt") {
			add(output.File{Path: "robots.txt", Data: sitemap.Robots(base)}, "", "sheaf's robots.txt")
		}
	}
	for _, a := range slices.Sorted(maps.Keys(resolver.Assets)) {
		add(output.File{Path: a, From: filepath.Join(root, filepath.FromSlash(a))}, a, "")
	}
	fromDisk, builtIn, err := theme.Assets(themeDir)
	if err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(builtIn)) {
		add(output.File{Path: name, Data: builtIn[name]}, "", "the built-in theme")
	}
	for _, name := range slices.Sorted(maps.Keys(fromDisk)) {
		add(output.File{Path: name, From: fromDisk[name]}, "theme/"+name, "")
	}
	if err := addStatic(filepath.Join(root, "static"), func(f output.File, p, b string) { add(f, p, b) }); err != nil {
		return nil, err
	}

	for _, p := range ps.List {
		if !p.Warning && isPage[p.File] {
			failed[p.File] = true
		}
	}
	res.FailedPages = len(failed)

	if !opt.Write || ps.Errors() > 0 {
		return res, nil
	}
	list := make([]output.File, 0, len(files))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		list = append(list, files[name])
	}
	return res, output.Write(out, list)
}

// checkURL checks the site's address: an http or https URL with a host,
// and no query or fragment. "" is allowed: no sitemap is made.
func checkURL(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	switch {
	case err != nil:
		return errors.New("not a valid URL")
	case u.Scheme != "http" && u.Scheme != "https":
		return errors.New("must start with http:// or https://")
	case u.User != nil:
		return errors.New("must not have a user name or password")
	case u.Host == "" || u.Hostname() == "":
		return errors.New("has no host")
	case u.RawQuery != "" || u.ForceQuery:
		return errors.New("must not have a query")
	case u.Fragment != "" || strings.Contains(raw, "#"):
		return errors.New("must not have a fragment")
	}
	return nil
}

// siteBase is the site's address as every output uses it: scheme, host and
// escaped path, with a trailing slash. rootURL says the path is "/". Both are
// "" and false without a url. The url must have passed checkURL.
func siteBase(raw string) (base string, rootURL bool) {
	if raw == "" {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	base = u.Scheme + "://" + u.Host + u.EscapedPath()
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base, u.Path == "" || u.Path == "/"
}

// inStatic reports whether the site's static/ folder holds a file at name.
func inStatic(root, name string) bool {
	info, err := os.Stat(filepath.Join(root, "static", name))
	return err == nil && !info.IsDir()
}

// hasSection reports whether the tree has the top-level folder name.
func hasSection(tree *nav.Tree, name string) bool {
	for _, s := range tree.Sections {
		if s.Dir == strings.Trim(name, "/") {
			return true
		}
	}
	return false
}

// readable checks that from, followed through symlinks, is a regular file
// that can be opened. The error says why, without the file's full path.
func readable(from string) error {
	info, err := os.Stat(from)
	if err == nil && !info.Mode().IsRegular() {
		return errors.New("not a regular file")
	}
	if err == nil {
		var f *os.File
		if f, err = os.Open(from); err == nil {
			f.Close()
		}
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

// addStatic adds every file under dir, as it is, at the same path. A
// symlinked folder is walked into, its files added under the link's name.
func addStatic(dir string, add func(output.File, string, string)) error {
	err := walkStatic(dir, "", nil, add)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func walkStatic(dir, prefix string, chain []string, add func(output.File, string, string)) error {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	if slices.Contains(chain, real) {
		return fmt.Errorf("static/%s: symlink loop", strings.TrimSuffix(prefix, "/"))
	}
	chain = append(chain, real)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		rel := prefix + e.Name()
		isDir := e.IsDir()
		if e.Type()&fs.ModeSymlink != 0 {
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				isDir = true
			}
		}
		if isDir {
			if err := walkStatic(p, rel+"/", chain, add); err != nil {
				return err
			}
			continue
		}
		add(output.File{Path: rel, From: p}, "static/"+rel, "")
	}
	return nil
}
