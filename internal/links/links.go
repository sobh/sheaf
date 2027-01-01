// Package links resolves every link and image in the pages: it rewrites page
// links to relative .html links, checks targets and anchors, records
// backlinks, and collects the files that pages link to.
package links

import (
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark/ast"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

// Resolver resolves links between the pages under one root.
type Resolver struct {
	Root   string                // the pages' folder on disk
	Static string                // the static folder on disk; its files are copied anyway
	Pages  map[string]*site.Page // by Src
	Assets map[string]bool       // linked files, slash paths from the root

	index map[folder]*site.Page // its own page
	place map[folder]*site.Page // the page at a place in a language
	first string                // the folder of the first language, with "/"; "" when it has none
}

// folder is a folder, or the place of a page, in one language.
type folder struct{ language, path string }

// New indexes pages for resolving.
func New(root string, pages []*site.Page) *Resolver {
	r := &Resolver{Root: root, Pages: map[string]*site.Page{}, Assets: map[string]bool{}, index: map[folder]*site.Page{}, place: map[folder]*site.Page{}}
	for _, p := range pages {
		r.Pages[p.Src] = p
		if p.IsIndex() {
			r.index[folder{p.Language, path.Dir(p.Place())}] = p
		}
		r.place[folder{p.Language, p.Place()}] = p
		if p.Language == "" && languageFolder(p) != "" {
			r.first = languageFolder(p)
		}
	}
	return r
}

// languageFolder is the folder that p's language has, with "/", as in "ar/" for
// ar/os/arch.md. It is "" for os/arch.md and os/arch.ar.md.
func languageFolder(p *site.Page) string {
	if l, ok := strings.CutSuffix(p.Src, "/"+p.Place()); ok {
		return l + "/"
	}
	return ""
}

// Page rewrites the links and images of one page.
func (r *Resolver) Page(p *site.Page, ps *site.Problems) {
	_ = ast.Walk(p.Doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		var dest *[]byte
		line := 0
		switch l := n.(type) {
		case *ast.Link:
			dest = &l.Destination
		case *ast.Image:
			dest = &l.Destination
		case *markdown.Button: // from the front matter
			dest, line = &l.Destination, l.Line
		default:
			return ast.WalkContinue, nil
		}
		if line == 0 {
			line = markdown.Line(n, p.Body) + p.BodyLine - 1
		}
		*dest = []byte(r.resolve(p, string(*dest), line, ps))
		return ast.WalkContinue, nil
	})
}

// resolve returns the href for dest, written in page from, at line.
func (r *Resolver) resolve(from *site.Page, dest string, line int, ps *site.Problems) string {
	if dest == "" {
		return dest
	}
	u, err := url.Parse(dest)
	if err != nil {
		ps.Errorf(from.Src, line, "link to %s: invalid URL: %v", dest, err)
		return dest
	}
	if u.Scheme != "" || u.Host != "" {
		return dest // external: leave it alone
	}
	query := ""
	if u.RawQuery != "" {
		query = "?" + u.RawQuery
	}
	target, frag := u.Path, u.Fragment
	if target == "" { // "#anchor" on this page
		if frag != "" && !from.HasHeading(frag) {
			ps.Errorf(from.Src, line, "link to #%s: no heading with that ID", frag)
		}
		return dest
	}
	var p string
	if strings.HasPrefix(target, "/") {
		p = path.Clean(strings.TrimPrefix(target, "/"))
	} else {
		p = path.Join(path.Dir(from.Src), target)
	}
	if p == ".." || strings.HasPrefix(p, "../") {
		ps.Warnf(from.Src, line, "link to %s: outside the root, left as written", dest)
		return dest
	}
	dir := strings.HasSuffix(target, "/")
	page := r.find(from, p, dir)
	if page == nil {
		full := filepath.Join(r.Root, filepath.FromSlash(p))
		info, err := os.Stat(full)
		switch {
		case err != nil:
		case info.IsDir():
			ps.Errorf(from.Src, line, "link to %s: folder has no index.md or README.md", dest)
			return dest
		case !dir && !strings.EqualFold(path.Ext(p), ".md"):
			// A .md file that is not a page (a draft, excluded, or broken)
			// is not a file to copy either
			if !r.publishable(p, full) {
				ps.Warnf(from.Src, line, "link to %s: not copied (outside the root or hidden), left as written", dest)
				return dest
			}
			r.Assets[p] = true
			return site.Rel(from.Out, p) + query + fragment(frag)
		}
		// static/ is copied to the top of the site, so its files have the
		// same paths there as the pages do
		place := strings.TrimPrefix(p, languageFolder(from))
		if !dir && r.Static != "" {
			for _, c := range []string{p, place} {
				if regular(filepath.Join(r.Static, filepath.FromSlash(c))) {
					return site.Rel(from.Out, c) + query + fragment(frag)
				}
			}
		}
		// A language in a folder of its own shares the files of the first one
		if !dir && place != p && !strings.EqualFold(path.Ext(p), ".md") {
			for _, c := range []string{place, r.first + place} {
				full := filepath.Join(r.Root, filepath.FromSlash(c))
				if regular(full) && r.publishable(c, full) {
					r.Assets[c] = true
					return site.Rel(from.Out, c) + query + fragment(frag)
				}
			}
		}
		what := "page"
		// A trailing slash means a folder, whatever the name looks like
		if ext := path.Ext(p); !dir && ext != "" && !strings.EqualFold(ext, ".md") {
			what = "file"
		}
		ps.Errorf(from.Src, line, "link to %s: no such %s", dest, what)
		return dest
	}
	if frag != "" && !page.HasHeading(frag) {
		ps.Errorf(from.Src, line, "link to %s: no heading #%s in %s", dest, frag, page.Src)
	}
	if page != from && !contains(page.Backlinks, from) {
		page.Backlinks = append(page.Backlinks, from)
	}
	return site.Rel(from.Out, page.Out) + query + fragment(frag)
}

func regular(file string) bool {
	info, err := os.Stat(file)
	return err == nil && info.Mode().IsRegular()
}

// publishable reports whether the file at slash path p (on disk at full) may
// be copied to the site: no hidden path component, and still inside the root
// once symlinks are resolved.
func (r *Resolver) publishable(p, full string) bool {
	for _, part := range strings.Split(p, "/") {
		if strings.HasPrefix(part, ".") {
			return false
		}
	}
	root, err := filepath.EvalSymlinks(r.Root)
	if err != nil {
		return false
	}
	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(root, real)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// find returns the page that a link in from leads to, where p is the path from
// the root: p itself, p.md, or the page of the folder p. A path written with a
// trailing slash means only the folder. The page in from's own language comes
// first, then the one that p names, then the one in the first language.
func (r *Resolver) find(from *site.Page, p string, dir bool) *site.Page {
	in := func(language, place string) *site.Page {
		if !dir {
			for _, c := range []string{place, place + ".md"} {
				if page := r.place[folder{language, c}]; page != nil {
					return page
				}
			}
		}
		return r.index[folder{language, place}]
	}
	place := strings.TrimPrefix(p, languageFolder(from))
	if p+"/" == languageFolder(from) {
		place = "." // the top of the language
	}
	if from.Language != "" {
		if page := in(from.Language, place); page != nil {
			return page
		}
	}
	if !dir {
		for _, c := range []string{p, p + ".md"} {
			if page := r.Pages[c]; page != nil {
				return page
			}
		}
	}
	for _, page := range r.index { // ar/os/, from another language
		if languageFolder(page) != "" && path.Dir(page.Src) == p {
			return page
		}
	}
	return in("", place)
}

func fragment(frag string) string {
	if frag == "" {
		return ""
	}
	return "#" + frag
}

func contains(pages []*site.Page, p *site.Page) bool {
	for _, q := range pages {
		if q == p {
			return true
		}
	}
	return false
}
