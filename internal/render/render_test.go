package render

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sobh/sheaf/internal/nav"
	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/theme"
)

func pages() []*site.Page {
	mk := func(src, title string) *site.Page {
		return &site.Page{Src: src, Out: strings.TrimSuffix(src, ".md") + ".html", Title: title}
	}
	home := mk("index.md", "Home")
	sw := mk("software/index.md", "Software")
	osIdx := mk("software/os/index.md", "Operating Systems")
	arch := mk("software/os/arch.md", "Arch")
	void := mk("software/os/void.md", "Void")
	trading := mk("trading/index.md", "Trading")
	arch.Headings = []site.Heading{{Level: 1, ID: "arch", Text: "Arch"}, {Level: 2, ID: "install", Text: "Install"}, {Level: 4, ID: "deep", Text: "Deep"}}
	arch.Backlinks = []*site.Page{void, home}
	return []*site.Page{home, sw, osIdx, arch, void, trading}
}

func renderArch(t *testing.T) string {
	t.Helper()
	ps := pages()
	r, err := New(theme.Files(), nav.Build(ps, nil), Site{Icons: theme.BarIcons, Title: "Notes", AZ: true})
	if err != nil {
		t.Fatal(err)
	}
	html, err := r.Page(ps[3], []byte("<h1 id=\"arch\">Arch</h1>\n"))
	if err != nil {
		t.Fatal(err)
	}
	return string(html)
}

func TestPageHasEveryPart(t *testing.T) {
	html := renderArch(t)
	for _, want := range []string{
		`<title>Arch – Notes</title>`,
		`@import url("../../style.css") layer(sheaf);`,
		`<a class="site-name" href="../../index.html">Notes</a>`,
		`<a href="../index.html" aria-current="true">Software</a>`,
		`<a href="../../trading/index.html">Trading</a>`,
		`<nav id="site-nav" class="menu" popover aria-label="Pages">`,
		`<details open>`,
		`<a href="arch.html" aria-current="page">Arch</a>`,
		`<a href="../../index.html">Home</a> <span class="icon breadcrumb-separator"></span> <a href="../index.html">Software</a> <span class="icon breadcrumb-separator"></span> <a href="index.html">Operating Systems</a>`,
		`<li class="toc-2"><a href="#install">Install</a></li>`,
		`<h1 id="arch">Arch</h1>`,
		`<a rel="prev" href="index.html"><span class="icon nav-previous"></span>Operating Systems</a>`,
		`<a rel="next" href="void.html">Void<span class="icon nav-next"></span></a>`,
		"<li><a href=\"../../index.html\">Home</a></li>\n<li><a href=\"void.html\">Void</a></li>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(html, "#deep") {
		t.Error("contents should hold h2 and h3 only")
	}
	// The only script is the optional sheaf.js, deferred
	if n := strings.Count(html, "<script"); n != 1 || !strings.Contains(html, `<script src="../../sheaf.js" defer></script>`) {
		t.Errorf("scripts = %d, want only sheaf.js", n)
	}
	if strings.Contains(html, `id="search"`) {
		t.Error("no search box without search = \"pagefind\"")
	}
	if strings.Contains(html, "open-search") {
		t.Error("a button for search without search")
	}
}

func TestSearchBox(t *testing.T) {
	ps := pages()
	r, err := New(theme.Files(), nav.Build(ps, nil), Site{Icons: theme.BarIcons, Title: "Notes", Search: "pagefind"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.Page(ps[3], nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<div id="search" class="search" data-pagefind="../../pagefind/"></div>`, "<article data-pagefind-body>"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %s", want)
		}
	}
}

// sheaf's own search is a button, which its script shows.
func TestSearchButton(t *testing.T) {
	ps := pages()
	r, err := New(theme.Files(), nav.Build(ps, nil), Site{Icons: theme.BarIcons, Title: "Notes", Search: "built-in"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.Page(ps[3], nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<button class="open-search" type="button" data-root="../../" data-index="../../search-index.js" aria-label="Search" title="Search" hidden>`,
		`<script src="../../search.js" defer></script>`,
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(string(out), `id="search"`) {
		t.Error("Pagefind's box is there too")
	}
}

func build(t *testing.T, ps []*site.Page) *Renderer {
	t.Helper()
	r, err := New(theme.Files(), nav.Build(ps, nil), Site{Icons: theme.BarIcons, Title: "Notes"})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSectionWithoutIndexLinksFirstPage(t *testing.T) {
	mk := func(src, title string) *site.Page {
		return &site.Page{Src: src, Out: strings.TrimSuffix(src, ".md") + ".html", Title: title}
	}
	home := mk("index.md", "Home")
	z := mk("notes/z.md", "Z")
	x := mk("notes/deep/x.md", "X")
	ps := []*site.Page{home, z, x}
	r := build(t, ps)
	out, err := r.Page(home, nil)
	if err != nil {
		t.Fatal(err)
	}
	// "Deep" sorts before "Z"; the folder has no index, so its first page
	// is x.
	if want := `<a href="notes/deep/x.html">Notes</a>`; !strings.Contains(string(out), want) {
		t.Errorf("missing %s in\n%s", want, out)
	}
	if strings.Contains(string(out), `href=""`) {
		t.Error("empty href")
	}
}

func TestBacklinksStable(t *testing.T) {
	mk := func(src, title string) *site.Page {
		return &site.Page{Src: src, Out: strings.TrimSuffix(src, ".md") + ".html", Title: title}
	}
	a := mk("a/same.md", "Same")
	b := mk("b/same.md", "same")
	target := mk("t.md", "T")
	for _, order := range [][]*site.Page{{a, b}, {b, a}} {
		target.Backlinks = order
		r := build(t, []*site.Page{a, b, target})
		out, err := r.Page(target, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := "<li><a href=\"a/same.html\">Same</a></li>\n<li><a href=\"b/same.html\">same</a></li>"
		if !strings.Contains(string(out), want) {
			t.Errorf("order %v: backlinks not sorted by href:\n%s", order[0].Src, out)
		}
	}
}

func TestHref(t *testing.T) {
	cases := []struct{ from, to, want string }{
		{"a/b.html", "a/c.html", "c.html"},
		{"a/b.html", "a/x/y/c.html", "x/y/c.html"},
		{"a/x/y/b.html", "a/c.html", "../../c.html"},
		{"a/b.html", "c/d.html", "../c/d.html"},
		{"a/x/b.html", "a/y/c.html", "../y/c.html"},
		{"a/b.html", "index.html", "../index.html"},
		{"index.html", "a/b.html", "a/b.html"},
		{"index.html", "c.html", "c.html"},
		{"a/b.html", "a/c#.html", "c%23.html"},
		{"a/b.html", "a b/c d.html", "../a%20b/c%20d.html"},
		{"a/b.html", "a/a b.html", "a%20b.html"},
	}
	for _, c := range cases {
		got := href(&site.Page{Out: c.from}, &site.Page{Out: c.to})
		if got != c.want {
			t.Errorf("href(%q, %q) = %q, want %q", c.from, c.to, got, c.want)
		}
	}
}

func TestSiteLinksTagsAndCanonical(t *testing.T) {
	ps := pages()
	arch := ps[3]
	arch.Tags = []string{"linux", "open-bsd"}
	s := Site{Icons: theme.BarIcons, Title: "Notes", AZ: true, URL: "https://x.org/notes/", Tags: true}
	r, err := New(theme.Files(), nav.Build(ps, nil), s)
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.Page(arch, nil)
	if err != nil {
		t.Fatal(err)
	}
	html := string(out)
	for _, want := range []string{
		`<link rel="canonical" href="https://x.org/notes/software/os/arch.html">`,
		`<meta property="og:title" content="Arch">`,
		`<meta property="og:site_name" content="Notes">`,
		`<a href="../../a-z.html" aria-label="A–Z" title="A–Z">`,
		`<a href="../../tags.html" aria-label="Tags" title="Tags">`,
		`<li><a href="../../tags/open-bsd.html" rel="tag">open-bsd</a></li>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestNoTagsNoURL(t *testing.T) {
	html := renderArch(t)
	for _, absent := range []string{"canonical", "og:url", "tags.html", "page-tags"} {
		if strings.Contains(html, absent) {
			t.Errorf("unexpected %s", absent)
		}
	}
	if !strings.Contains(html, `<a href="../../a-z.html" aria-label="A–Z" title="A–Z">`) {
		t.Error("the A–Z link is there without tags")
	}
}

func TestGeneratedAndCurrentSiteLinks(t *testing.T) {
	ps := pages()
	r, err := New(theme.Files(), nav.Build(ps, nil), Site{Icons: theme.BarIcons, Title: "Notes", AZ: true, Tags: true})
	if err != nil {
		t.Fatal(err)
	}
	render := func(p *site.Page) string {
		t.Helper()
		html, err := r.Page(p, nil)
		if err != nil {
			t.Fatal(err)
		}
		return string(html)
	}
	az := render(&site.Page{Out: site.AZOut, Title: "A–Z"})
	if !strings.Contains(az, `<a href="a-z.html" aria-current="page" aria-label="A–Z" title="A–Z">`) || strings.Contains(az, `tags.html" aria-current`) {
		t.Errorf("A–Z page:\n%s", az)
	}
	tg := render(&site.Page{Out: site.TagIndexOut, Title: "Tags"})
	if !strings.Contains(tg, `<a href="tags.html" aria-current="page" aria-label="Tags" title="Tags">`) || strings.Contains(tg, `a-z.html" aria-current`) {
		t.Errorf("tag index:\n%s", tg)
	}
	other := render(ps[3])
	if strings.Contains(other, `a-z.html" aria-current`) || strings.Contains(other, `tags.html" aria-current`) {
		t.Errorf("an ordinary page marks a site link current")
	}
}

func TestGeneratedFlag(t *testing.T) {
	r, err := New(fstest.MapFS{"page.html": {Data: []byte(`{{if .Generated}}generated{{else}}source {{.Page.Src}}{{end}}`)}}, nav.Build(pages(), nil), Site{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		p    *site.Page
		want string
	}{
		{&site.Page{Out: "a-z.html"}, "generated"},
		{pages()[3], "source software/os/arch.md"},
	} {
		got, err := r.Page(c.p, nil)
		if err != nil || string(got) != c.want {
			t.Errorf("got %q, %v; want %q", got, err, c.want)
		}
	}
}
