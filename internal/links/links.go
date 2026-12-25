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
		switch l := n.(type) {
		case *ast.Link:
			l.Destination = []byte(r.resolve(p, string(l.Destination), markdown.Line(l, p.Body)+p.BodyLine-1, ps))
		case *ast.Image:
			l.Destination = []byte(r.resolve(p, string(l.Destination), markdown.Line(l, p.Body)+p.BodyLine-1, ps))
		}
		return ast.WalkContinue, nil
	})
}

// resolve returns the href for dest, written in page from, at line.
func (r *Resolver) resolve(from *site.Page, dest string, line int, ps *site.Problems) string {
	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" || dest == "" {
		return dest // external, or not a URL: leave it alone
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
	page := r.find(p, strings.HasSuffix(target, "/"))
	if page == nil {
		// A .md file that is not a page (a draft, excluded, or broken) is
		// not a file to copy either
		info, err := os.Stat(filepath.Join(r.Root, filepath.FromSlash(p)))
		if err == nil && !info.IsDir() && path.Ext(p) != ".md" {
			r.Assets[p] = true
			return relative(from.Out, p) + fragment(frag)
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
	return relative(from.Out, page.Out) + fragment(frag)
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
