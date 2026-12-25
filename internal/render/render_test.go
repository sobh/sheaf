package render

import (
	"strings"
	"testing"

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
	os := mk("software/os/index.md", "Operating Systems")
	arch := mk("software/os/arch.md", "Arch")
	void := mk("software/os/void.md", "Void")
	trading := mk("trading/index.md", "Trading")
	arch.Headings = []site.Heading{{Level: 1, ID: "arch", Text: "Arch"}, {Level: 2, ID: "install", Text: "Install"}, {Level: 4, ID: "deep", Text: "Deep"}}
	arch.Backlinks = []*site.Page{void, home}
	return []*site.Page{home, sw, os, arch, void, trading}
}

func renderArch(t *testing.T) string {
	t.Helper()
	ps := pages()
	r, err := New(theme.Files(), nav.Build(ps, nil), "Notes")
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
		`<link rel="stylesheet" href="../../style.css">`,
		`<a class="brand" href="../../index.html">Notes</a>`,
		`<a href="../index.html" aria-current="true">Software</a>`,
		`<a href="../../trading/index.html">Trading</a>`,
		`<nav id="site-nav" class="menu" popover aria-label="Pages">`,
		`<details open>`,
		`<a href="arch.html" aria-current="page">Arch</a>`,
		`<a href="../../index.html">Home</a> › <a href="../index.html">Software</a> › <a href="index.html">Operating Systems</a>`,
		`<li class="toc-2"><a href="#install">Install</a></li>`,
		`<h1 id="arch">Arch</h1>`,
		`<a rel="prev" href="index.html">← Operating Systems</a>`,
		`<a rel="next" href="void.html">Void →</a>`,
		"<li><a href=\"../../index.html\">Home</a></li>\n<li><a href=\"void.html\">Void</a></li>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(html, "#deep") {
		t.Error("contents should hold h2 and h3 only")
	}
	if strings.Contains(html, "<script") {
		t.Error("pages need no script")
	}
}

func TestRoot(t *testing.T) {
	cases := map[string]string{"index.html": "", "a/b.html": "../", "a/b/c.html": "../../"}
	for in, want := range cases {
		if got := root(in); got != want {
			t.Errorf("root(%q) = %q, want %q", in, got, want)
		}
	}
}
