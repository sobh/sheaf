package markdown

import (
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/site"
)

func landing(t *testing.T, meta site.Meta, body string) (*site.Page, string) {
	t.Helper()
	meta.Layout = site.Landing
	p := &site.Page{Src: "index.md", Meta: meta, Body: []byte(body), BodyLine: 1}
	Parse(New(false, false), p)
	return p, render(t, p)
}

// The heading of the page goes into the hero, as it is written, with what the
// front matter says below it.
func TestHero(t *testing.T) {
	p, got := landing(t, site.Meta{
		Description: `Notes & <b>, \* and &amp;`,
		Buttons:     []site.Button{{Title: "Start <here>", URL: "a b.md?x=1&y"}, {Title: "Code", URL: "https://example.org/"}},
	}, "# My *garden*\n\nText.\n\n## More\n")
	want := `<header class="hero">
<h1 id="my-garden">My <em>garden</em></h1>
<p class="tagline">Notes &amp; &lt;b&gt;, \* and &amp;amp;</p>
<p class="buttons">
<a href="a%20b.md?x=1&amp;y">Start &lt;here&gt;</a>
<a href="https://example.org/">Code</a>
</p>
</header>
<p>Text.</p>
<h2 id="more">More</h2>
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if p.Title != "My garden" || len(p.Headings) != 2 {
		t.Errorf("title %q, headings %v", p.Title, p.Headings)
	}
}

func TestHeroOfATitle(t *testing.T) {
	p, got := landing(t, site.Meta{Title: "A & B"}, "Text.\n\n## A & B\n")
	if want := "<header class=\"hero\">\n<h1>A &amp; B</h1>\n</header>\n<p>Text.</p>\n"; !strings.HasPrefix(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if p.Description != "Text." {
		t.Errorf("description = %q", p.Description)
	}
}
