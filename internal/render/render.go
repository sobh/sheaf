// Package render turns a page and the nav tree into the page's HTML, with
// the theme's page.html.
package render

import (
	"bytes"
	"html/template"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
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

// Page renders p, whose Markdown is already rendered as content.
func (r *Renderer) Page(p *site.Page, content []byte) ([]byte, error) {
	d := Data{Page: p, Root: root(p.Out), Content: template.HTML(content)}
	d.Site.Title = r.title
	section := r.tree.Section(p)
	for _, s := range r.tree.Sections {
		d.Sections = append(d.Sections, r.link(p, s, s == section))
	}
	d.Menu = r.items(p, r.tree.Menu(p).Children)
	for _, c := range r.tree.Breadcrumbs(p) {
		if c.Page != nil || c.Dir != "." {
			d.Breadcrumbs = append(d.Breadcrumbs, r.link(p, c, false))
		}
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
	sort.Slice(d.Backlinks, func(i, j int) bool {
		return strings.ToLower(d.Backlinks[i].Label) < strings.ToLower(d.Backlinks[j].Label)
	})
	var buf bytes.Buffer
	if err := r.tmpl.Execute(&buf, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r *Renderer) link(from *site.Page, n *nav.Node, current bool) Link {
	l := Link{Label: n.Label(), Current: current}
	if n.Page != nil {
		l.Href = href(from, n.Page)
	}
	return l
}

func (r *Renderer) items(from *site.Page, nodes []*nav.Node) []Item {
	var items []Item
	for _, n := range nodes {
		it := Item{Link: r.link(from, n, n.Page == from)}
		it.Children = r.items(from, n.Children)
		it.Open = holds(n, from)
		items = append(items, it)
	}
	return items
}

// holds reports whether p is n's page or under it.
func holds(n *nav.Node, p *site.Page) bool {
	if n.Page == p {
		return true
	}
	for _, c := range n.Children {
		if holds(c, p) {
			return true
		}
	}
	return false
}

// href is the relative link from page from to page to.
func href(from, to *site.Page) string {
	rel, err := filepath.Rel(path.Dir(from.Out), to.Out)
	if err != nil {
		return to.Out
	}
	return filepath.ToSlash(rel)
}

// root is the way from output file out back to the root.
func root(out string) string {
	return strings.Repeat("../", strings.Count(out, "/"))
}
