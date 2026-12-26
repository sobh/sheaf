// Package render turns a page and the nav tree into the page's HTML, with
// the theme's page.html.
package render

import (
	"bytes"
	"cmp"
	"html/template"
	"io/fs"
	"slices"

	"github.com/sobh/sheaf/internal/nav"
	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/sitemap"
	"github.com/sobh/sheaf/internal/tags"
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

// Site is what the renderer knows about the whole site.
type Site struct {
	Title  string
	URL    string // the published address; "" when unknown
	Tags   bool   // the site has tag pages
	Search bool   // a Pagefind search box (search = "pagefind")
}

// Data is what page.html sees.
type Data struct {
	Site        Site
	Canonical   string // the page's published address; "" without Site.URL
	AZ          string // link to the A–Z page
	TagIndex    string // link to the tag index; "" without tags
	Tags        []Link // the page's tags
	Page        *site.Page
	Generated   bool   // generated pages have no Src, Body or Meta
	AZCurrent   bool   // the page is the A–Z page
	TagsCurrent bool   // the page is the tag index
	Home        string // the brand link: the home page, else the first page
	Root        string // the way back to the root: "", "../", "../../"
	Sections    []Link
	Menu        []Item
	Breadcrumbs []Link
	TOC         []site.Heading
	Prev, Next  *Link
	Backlinks   []Link
	Content     template.HTML
}

// Renderer holds the parsed template, the tree and the site.
type Renderer struct {
	tmpl *template.Template
	tree *nav.Tree
	site Site
}

// New parses page.html from theme.
func New(theme fs.FS, tree *nav.Tree, s Site) (*Renderer, error) {
	tmpl, err := template.ParseFS(theme, "page.html")
	if err != nil {
		return nil, err
	}
	return &Renderer{tmpl: tmpl, tree: tree, site: s}, nil
}

// Page renders p. content is inserted unescaped, so it must be HTML produced
// by the site's own Markdown renderer, never untrusted markup.
func (r *Renderer) Page(p *site.Page, content []byte) ([]byte, error) {
	d := Data{
		Page:        p,
		Generated:   p.Src == "",
		AZCurrent:   p.Out == site.AZOut,
		TagsCurrent: p.Out == site.TagIndexOut,
		Root:        site.Root(p.Out),
		Content:     template.HTML(content),
	}
	d.Site = r.site
	if r.site.URL != "" {
		d.Canonical = sitemap.URL(r.site.URL, p.Out)
	}
	d.AZ = site.Rel(p.Out, site.AZOut)
	if r.site.Tags {
		d.TagIndex = site.Rel(p.Out, site.TagIndexOut)
	}
	for _, t := range p.Tags {
		d.Tags = append(d.Tags, Link{Label: t, Href: site.Rel(p.Out, tags.Out(t))})
	}
	if home := firstPage(r.tree.Root); home != nil {
		d.Home = href(p, home)
	}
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
		if c := site.CompareLabels(a.Label, b.Label); c != 0 {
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
func href(from, to *site.Page) string { return site.Rel(from.Out, to.Out) }
