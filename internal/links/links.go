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
	Root   string                // the root folder on disk
	Pages  map[string]*site.Page // by Src
	Assets map[string]bool       // linked files, slash paths from the root
}

// New indexes pages for resolving.
func New(root string, pages []*site.Page) *Resolver {
	r := &Resolver{Root: root, Pages: map[string]*site.Page{}, Assets: map[string]bool{}}
	for _, p := range pages {
		r.Pages[p.Src] = p
	}
	return r
}

// Page rewrites the links and images of one page.
func (r *Resolver) Page(p *site.Page, ps *site.Problems) {
	_ = ast.Walk(p.Doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		var dest *[]byte
		switch l := n.(type) {
		case *ast.Link:
			dest = &l.Destination
		case *ast.Image:
			dest = &l.Destination
		default:
			return ast.WalkContinue, nil
		}
		line := markdown.Line(n, p.Body) + p.BodyLine - 1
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
	page := r.find(p, dir)
	if page == nil {
		full := filepath.Join(r.Root, filepath.FromSlash(p))
		info, err := os.Stat(full)
		switch {
		case err != nil:
		case info.IsDir():
			ps.Errorf(from.Src, line, "link to %s: folder has no index.md", dest)
			return dest
		case !dir && !strings.EqualFold(path.Ext(p), ".md"):
			// A .md file that is not a page (a draft, excluded, or broken)
			// is not a file to copy either
			if !r.publishable(p, full) {
				ps.Warnf(from.Src, line, "link to %s: not copied (outside the root or hidden), left as written", dest)
				return dest
			}
			r.Assets[p] = true
			return relative(from.Out, p) + query + fragment(frag)
		}
		ps.Errorf(from.Src, line, "link to %s: no such page", dest)
		return dest
	}
	if frag != "" && !page.HasHeading(frag) {
		ps.Errorf(from.Src, line, "link to %s: no heading #%s in %s", dest, frag, page.Src)
	}
	if page != from && !contains(page.Backlinks, from) {
		page.Backlinks = append(page.Backlinks, from)
	}
	return relative(from.Out, page.Out) + query + fragment(frag)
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

// find returns the page at slash path p: p itself, p.md, or p/index.md. A
// path written with a trailing slash means only the folder's index.
func (r *Resolver) find(p string, dir bool) *site.Page {
	if p == "." {
		return r.Pages["index.md"]
	}
	if dir {
		return r.Pages[p+"/index.md"]
	}
	for _, c := range []string{p, p + ".md", p + "/index.md"} {
		if page, ok := r.Pages[c]; ok {
			return page
		}
	}
	return nil
}

// relative is the link from output file from to output path to.
func relative(from, to string) string {
	rel, err := filepath.Rel(path.Dir(from), to)
	if err != nil {
		return to
	}
	return filepath.ToSlash(rel)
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
