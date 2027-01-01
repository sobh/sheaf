// Package render turns a page and the nav tree into the page's HTML, with
// the theme's page.html.
package render

import (
	"bytes"
	"cmp"
	"html/template"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/sobh/sheaf/internal/nav"
	"github.com/sobh/sheaf/internal/search"
	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/sitemap"
	"github.com/sobh/sheaf/internal/tags"
	"github.com/sobh/sheaf/internal/words"
)

// Link is a labelled link, relative to the page being rendered.
type Link struct {
	Label   string
	Href    string // "" for a folder without an index page
	Current bool
}

// SiteLink is a link of the site's own in the top bar, or several behind an icon.
type SiteLink struct {
	Label  string
	Href   string
	Menu   []SiteLink // in the place of Href
	NewTab bool       // opens in a tab of its own

	// At most one of these; without, the label shows
	IconName string // one of theme.LinkIcons
	Icon     string // a picture, from the site's root until a page has it
}

// Item is one entry of the left nav.
type Item struct {
	Link
	Open      bool // holds the current page
	Separator bool // has a line above it, in a dropdown
	Children  []Item
}

// Site is what the renderer knows about the whole site.
type Site struct {
	Title  string
	Words  *words.Words // the texts of the theme
	URL    string       // the published address; "" when unknown
	AZ     bool         // the site has an A–Z page
	Tags   bool         // the site has tag pages
	Search string       // as in sheaf.toml: "built-in", "pagefind", or ""

	Style          string   // the look: a name from Styles
	Styles         []string // the looks that a page loads: Style, or all that a reader can choose
	Custom         bool     // the site has a custom.css
	Temperature    string   // of the greys; "" is the palette's own
	Light, Dark    string   // the page's background in each mode, for the browser's bars
	Temperatures   []string // those that a reader can choose
	Switches       []string // what a reader can switch: mode, temperature, style
	SettingsButton bool     // one button for those and the languages
	Icons          []string // what is at the end of the top bar, in order: each of theme.BarIcons
	Links          []SiteLink
	DropdownLevels int // how deep the sections in the top bar drop down

	Dir      string    // the folder of this language in the output; "" for the first one
	Versions []Version // the site in each of its languages, this one too; the first one first
}

// Version is the site in one of its languages.
type Version struct {
	Words *words.Words
	Dir   string          // its folder in the output; "" for the first language
	Home  string          // the output path of its home page, else of its first page
	Outs  map[string]bool // the output paths of its pages
}

// Language is a link to another language of the site.
type Language struct {
	Name string // as the language calls itself
	Code string // for HTML: "ar"
	Href string // to the same page, or else to the home page
}

// Alternate is the published address of a page in one language, for search
// engines. Code is "x-default" for readers of other languages.
type Alternate struct{ Code, URL string }

// Menu is a button for readers, and the list of what it can choose.
type Menu struct {
	Name    string // as in sheaf.toml: "mode"
	Label   string
	Choices []Choice
}

// Choice is an entry of a Menu.
type Choice struct{ Value, Label string }

// Menus are the buttons for the site's Switches, in the order of the top bar.
func (s Site) Menus() []Menu {
	var menus []Menu
	add := func(name, label string, values []string) {
		if !slices.Contains(s.Switches, name) || len(values) < 2 {
			return
		}
		m := Menu{Name: name, Label: label}
		for _, v := range values {
			c := Choice{v, v}
			if name != "style" { // those have names of their own
				c.Label = s.Words.T(v)
			}
			m.Choices = append(m.Choices, c)
		}
		menus = append(menus, m)
	}
	add("style", s.Words.T("Style"), s.Styles)
	add("temperature", s.Words.T("Temperature"), s.Temperatures)
	add("mode", s.Words.T("Mode"), []string{"system", "light", "dark"})
	return menus
}

// Data is what page.html sees.
type Data struct {
	Site        Site
	Canonical   string      // the page's published address; "" without Site.URL
	Languages   []Language  // the site's others
	Alternates  []Alternate // the page in each language, if it has more than one and Site.URL is known
	Words       string      // link to the script with the words; there when Site.Words.Script is
	SearchIndex string      // link to the index of sheaf's own search
	AZ          string      // link to the A–Z page; "" without one
	TagIndex    string      // link to the tag index; "" without tags
	Tags        []Link      // the page's tags
	Page        *site.Page
	Language    string     // the page's own, when it is not the site's
	Direction   string     // with Language: "ltr" or "rtl"
	Landing     bool       // the page has that layout
	Generated   bool       // generated pages have no Src, Body or Meta
	AZCurrent   bool       // the page is the A–Z page
	TagsCurrent bool       // the page is the tag index
	Home        string     // the brand link: the home page, else the first page
	Root        string     // the way back to the root: "", "../", "../../"
	Links       []SiteLink // the site's own, for the top bar
	TextLinks   []SiteLink // those of them without an icon
	Sections    []Item     // their Children drop down
	Menu        []Item
	Breadcrumbs []Link
	TOC         []Contents
	Prev, Next  *Link
	Backlinks   []Link
	Content     template.HTML
	Pages       template.HTML // all pages, when the site goes into one file; page.html has them in the place of "page"
}

// Renderer holds the parsed template, the tree and the site.
type Renderer struct {
	tmpl *template.Template
	tree *nav.Tree
	site Site
}

// New parses page.html from theme.
func New(theme fs.FS, tree *nav.Tree, s Site) (*Renderer, error) {
	// t is a text in the site's language
	t := func(text string) string { return s.Words.T(text) }
	tmpl, err := template.New("page.html").Funcs(template.FuncMap{"t": t}).ParseFS(theme, "page.html")
	if err != nil {
		return nil, err
	}
	return &Renderer{tmpl: tmpl, tree: tree, site: s}, nil
}

// Page renders p. content is inserted unescaped, so it must be HTML produced
// by the site's own Markdown renderer, never untrusted markup.
func (r *Renderer) Page(p *site.Page, content []byte) ([]byte, error) {
	return r.execute("page.html", r.data(p, content))
}

// Part renders only what is p's own, without the bars and menus of the site.
func (r *Renderer) Part(p *site.Page, content []byte) ([]byte, error) {
	return r.execute("page", r.data(p, content))
}

// Around renders what is around the pages when they are all in one file: pages is
// in their place. Its menu has the whole site.
func (r *Renderer) Around(pages string) ([]byte, error) {
	p := &site.Page{Out: r.in("index.html"), Title: r.site.Title}
	d := r.data(p, nil)
	d.Menu = items(p, r.tree.Root.Children)
	d.Pages = template.HTML(pages)
	return r.execute("page.html", d)
}

func (r *Renderer) execute(name string, d Data) ([]byte, error) {
	var buf bytes.Buffer
	if err := r.tmpl.ExecuteTemplate(&buf, name, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r *Renderer) data(p *site.Page, content []byte) Data {
	d := Data{
		Page:        p,
		Landing:     p.Meta.Layout == site.Landing,
		Generated:   p.Src == "",
		AZCurrent:   p.Out == r.in(site.AZOut),
		TagsCurrent: p.Out == r.in(site.TagIndexOut),
		Root:        site.Root(p.Out),
		Content:     template.HTML(content),
	}
	d.Site = r.site
	if l := p.Meta.Language; l != "" && l != r.site.Words.Language() {
		d.Language, d.Direction = l, words.Direction(l)
	}
	if r.site.URL != "" {
		d.Canonical = sitemap.URL(r.site.URL, p.Out)
	}
	r.languages(&d, p)
	d.Words = site.Rel(p.Out, r.in(words.Out))
	d.SearchIndex = site.Rel(p.Out, r.in(search.Out))
	if r.site.AZ {
		d.AZ = site.Rel(p.Out, r.in(site.AZOut))
	}
	if r.site.Tags {
		d.TagIndex = site.Rel(p.Out, r.in(site.TagIndexOut))
		for _, t := range p.Tags {
			d.Tags = append(d.Tags, Link{Label: t, Href: site.Rel(p.Out, r.in(tags.Out(t)))})
		}
	}
	d.Links = linksFrom(p, r.site.Links)
	for _, l := range d.Links {
		if l.Icon == "" && l.IconName == "" {
			d.TextLinks = append(d.TextLinks, l)
		}
	}
	if home := FirstPage(r.tree.Root); home != nil {
		d.Home = href(p, home)
	}
	section := r.tree.Section(p)
	for _, s := range r.tree.Sections {
		l := link(p, s, s == section)
		if l.Href == "" {
			if first := FirstPage(s); first != nil {
				l.Href = href(p, first)
			}
		}
		d.Sections = append(d.Sections, Item{Link: l, Children: dropdown(p, s.Children, r.site.DropdownLevels)})
	}
	d.Menu = items(p, r.tree.Menu(p).Children)
	for _, c := range r.tree.Breadcrumbs(p) {
		d.Breadcrumbs = append(d.Breadcrumbs, link(p, c, false))
	}
	d.TOC = contents(p.Headings)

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
	return d
}

// in is the output path of a page of sheaf's own in this language.
func (r *Renderer) in(out string) string { return path.Join(r.site.Dir, out) }

// languages links p to the site's other languages. Pages with the same path in
// the folders of two languages are the same page.
func (r *Renderer) languages(d *Data, p *site.Page) {
	own := strings.TrimPrefix(p.Out, r.site.Dir+"/")
	for _, v := range r.site.Versions {
		out := path.Join(v.Dir, own)
		has := v.Outs[out]
		if has && r.site.URL != "" {
			d.Alternates = append(d.Alternates, Alternate{v.Words.Language(), sitemap.URL(r.site.URL, out)})
		}
		if v.Dir == r.site.Dir {
			continue
		}
		if !has {
			out = v.Home
		}
		d.Languages = append(d.Languages, Language{v.Words.Name(), v.Words.Language(), site.Rel(p.Out, out)})
	}
	if len(d.Alternates) < 2 {
		d.Alternates = nil // in one language only
		return
	}
	d.Alternates = append(d.Alternates, Alternate{"x-default", d.Alternates[0].URL})
}

// FirstPage is the first page under n in depth-first order, the order the
// nav uses: n's own page, then its children.
func FirstPage(n *nav.Node) *site.Page {
	if n.Page != nil {
		return n.Page
	}
	for _, c := range n.Children {
		if p := FirstPage(c); p != nil {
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

// dropdown lists nodes, and what is in them, down to levels. A folder without a
// page leads to its first page where the list does not go into it.
func dropdown(from *site.Page, nodes []*nav.Node, levels int) []Item {
	if levels <= 0 {
		return nil
	}
	var out []Item
	for _, n := range nodes {
		it := Item{Link: link(from, n, n.Page == from), Children: dropdown(from, n.Children, levels-1)}
		it.Separator = n.Page != nil && n.Page.Meta.Separator
		if it.Href == "" && it.Children == nil {
			if first := FirstPage(n); first != nil {
				it.Href = href(from, first)
			}
		}
		out = append(out, it)
	}
	return out
}

// Contents is a heading in the page's contents, with those of the third level
// that are under it.
type Contents struct {
	site.Heading
	Children []site.Heading
}

// Nested reports whether a heading of the contents has others under it.
func (d Data) Nested() bool {
	return slices.ContainsFunc(d.TOC, func(c Contents) bool { return len(c.Children) > 0 })
}

// contents lists the headings of the second and third level.
func contents(hs []site.Heading) []Contents {
	var out []Contents
	for _, h := range hs {
		switch {
		case h.Level == 3 && len(out) > 0 && out[len(out)-1].Level == 2:
			last := &out[len(out)-1]
			last.Children = append(last.Children, h)
		case h.Level == 2 || h.Level == 3:
			out = append(out, Contents{Heading: h})
		}
	}
	return out
}

// href is the relative link from page from to page to.
func href(from, to *site.Page) string { return site.Rel(from.Out, to.Out) }

// linksFrom gives links with the addresses of their pictures as p needs them.
func linksFrom(p *site.Page, links []SiteLink) []SiteLink {
	var out []SiteLink
	for _, l := range links {
		if l.Icon != "" {
			l.Icon = site.Rel(p.Out, l.Icon)
		}
		l.Menu = linksFrom(p, l.Menu)
		out = append(out, l)
	}
	return out
}
