// Package render turns a page and the nav tree into the page's HTML, with
// the theme's page.html.
package render

import (
	"bytes"
	"cmp"
	"html/template"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/sobh/sheaf/internal/nav"
	"github.com/sobh/sheaf/internal/site"
)

// Link is a labelled link, relative to the page being rendered.
type Link struct {
	Label   string
	Href    string // "" for a folder without an index page
	Current bool
}

// Item is one entry of the left nav.
type Item struct {
	Link
	Open     bool // holds the current page
	Children []Item
}

// Data is what page.html sees.
type Data struct {
	Site        struct{ Title string }
	Page        *site.Page
	Root        string // the way back to the root: "", "../", "../../"
	Sections    []Link
	Menu        []Item
	Breadcrumbs []Link
	TOC         []site.Heading
	Prev, Next  *Link
	Backlinks   []Link
	Content     template.HTML
}

// Renderer holds the parsed template and the tree.
type Renderer struct {
	tmpl  *template.Template
	tree  *nav.Tree
	title string
}

// New parses page.html from theme.
func New(theme fs.FS, tree *nav.Tree, title string) (*Renderer, error) {
	tmpl, err := template.ParseFS(theme, "page.html")
	if err != nil {
		return nil, err
	}
	return &Renderer{tmpl: tmpl, tree: tree, title: title}, nil
}

// Page renders p. content is inserted unescaped, so it must be HTML produced
// by the site's own Markdown renderer, never untrusted markup.
func (r *Renderer) Page(p *site.Page, content []byte) ([]byte, error) {
	d := Data{Page: p, Root: root(p.Out), Content: template.HTML(content)}
	d.Site.Title = r.title
	section := r.tree.Section(p)
	for _, s := range r.tree.Sections {
		l := link(p, s, s == section)
		if l.Href == "" {
			if first := firstPage(s); first != nil {
				l.Href = href(p, first)
			}
		}
		d.Sections = append(d.Sections, l)
	}
	d.Menu = items(p, r.tree.Menu(p).Children)
	for _, c := range r.tree.Breadcrumbs(p) {
		d.Breadcrumbs = append(d.Breadcrumbs, link(p, c, false))
	}
	for _, h := range p.Headings {
		if h.Level == 2 || h.Level == 3 {
			d.TOC = append(d.TOC, h)
		}
	}
	prev, next := r.tree.PrevNext(p)
	if prev != nil {
		d.Prev = &Link{Label: prev.Label(), Href: href(p, prev)}
	}
	if next != nil {
		d.Next = &Link{Label: next.Label(), Href: href(p, next)}
	}
	for _, b := range p.Backlinks {
		d.Backlinks = append(d.Backlinks, Link{Label: b.Label(), Href: href(p, b)})
	}
	slices.SortFunc(d.Backlinks, func(a, b Link) int {
		if c := cmp.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label)); c != 0 {
			return c
		}
		return cmp.Compare(a.Href, b.Href)
	})
	var buf bytes.Buffer
	if err := r.tmpl.Execute(&buf, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// firstPage is the first page under n in depth-first order, the order the
// nav uses: n's own page, then its children.
func firstPage(n *nav.Node) *site.Page {
	if n.Page != nil {
		return n.Page
	}
	for _, c := range n.Children {
		if p := firstPage(c); p != nil {
			return p
		}
	}
	return nil
}

func link(from *site.Page, n *nav.Node, current bool) Link {
	l := Link{Label: n.Label(), Current: current}
	if n.Page != nil {
		l.Href = href(from, n.Page)
	}
	return l
}

func items(from *site.Page, nodes []*nav.Node) []Item {
	var out []Item
	for _, n := range nodes {
		it := Item{Link: link(from, n, n.Page == from)}
		it.Children = items(from, n.Children)
		it.Open = n.Page == from
		for _, c := range it.Children {
			it.Open = it.Open || c.Open
		}
		out = append(out, it)
	}
	return out
}

// href is the relative link from page from to page to.
func href(from, to *site.Page) string { return rel(from.Out, to.Out) }

// rel is the relative link from output file from to output file to, on slash
// paths, with each segment escaped.
func rel(from, to string) string {
	var fd []string
	if d := path.Dir(from); d != "." {
		fd = strings.Split(d, "/")
	}
	ts := strings.Split(to, "/")
	i := 0
	for i < len(fd) && i < len(ts)-1 && fd[i] == ts[i] {
		i++
	}
	segs := make([]string, 0, len(fd)-i+len(ts)-i)
	for range fd[i:] {
		segs = append(segs, "..")
	}
	for _, s := range ts[i:] {
		segs = append(segs, url.PathEscape(s))
	}
	return strings.Join(segs, "/")
}

// root is the way from output file out back to the root.
func root(out string) string {
	return strings.TrimSuffix(rel(out, "index.html"), "index.html")
}
