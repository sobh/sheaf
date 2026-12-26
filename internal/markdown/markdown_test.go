package markdown

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"

	"github.com/sobh/sheaf/internal/site"
)

func parse(t *testing.T, src string) *site.Page {
	t.Helper()
	p := &site.Page{Src: "notes/open-bsd_install.md", Body: []byte(src)}
	Parse(New(), p)
	return p
}

func render(t *testing.T, p *site.Page) string {
	t.Helper()
	html, err := Render(New(), p)
	if err != nil {
		t.Fatal(err)
	}
	return string(html)
}

func TestSlug(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Hello World", "hello-world"},
		{"🔍 Search", "-search"},
		{"C++ & Go: notes", "c--go-notes"},
		{"Café au lait", "café-au-lait"},
		{"snake_case and-dash", "snake_case-and-dash"},
		{"7️⃣ Sync", "7️⃣-sync"},
	}
	for _, c := range cases {
		if got := Slug(c.in); got != c.want {
			t.Errorf("Slug(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHeadingIDsLikeGitHub(t *testing.T) {
	p := parse(t, "# Install `pkg` **now**\n\n## Setup\n\n## Setup\n\nSetup\n-----\n")
	var ids []string
	for _, h := range p.Headings {
		ids = append(ids, h.ID)
	}
	if got := strings.Join(ids, " "); got != "install-pkg-now setup setup-1 setup-2" {
		t.Errorf("ids = %s", got)
	}
	if !strings.Contains(render(t, p), `<h2 id="setup-1">Setup</h2>`) {
		t.Errorf("rendered ids missing: %s", render(t, p))
	}
}

func TestTitleFromFrontMatterThenH1ThenFile(t *testing.T) {
	p := &site.Page{Src: "a.md", Meta: site.Meta{Title: "From meta"}, Body: []byte("# From H1\n")}
	Parse(New(), p)
	if p.Title != "From meta" {
		t.Errorf("title = %q, want front matter", p.Title)
	}
	if p := parse(t, "Intro\n\n## Two\n\n# From H1\n"); p.Title != "From H1" {
		t.Errorf("title = %q, want first H1", p.Title)
	}
	if p := parse(t, "No headings\n"); p.Title != "Open bsd install" {
		t.Errorf("title = %q, want file name", p.Title)
	}
}

func TestDescriptionFromFirstParagraph(t *testing.T) {
	p := parse(t, "# T\n\nFirst *para*\nwraps here.\n\nSecond.\n")
	if p.Description != "First para wraps here." {
		t.Errorf("description = %q", p.Description)
	}
}

func TestLine(t *testing.T) {
	p := parse(t, "# T\n\nSome text and\na [link](x.md) here.\n")
	var line int
	_ = ast.Walk(p.Doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if l, ok := n.(*ast.Link); ok && entering {
			line = Line(l, p.Body)
		}
		return ast.WalkContinue, nil
	})
	if line != 4 {
		t.Errorf("link line = %d, want 4", line)
	}
}

func TestPlainTextDecodesEntitiesAndEscapes(t *testing.T) {
	p := parse(t, "# A &amp; B \\*x\\*\n")
	if p.Title != "A & B *x*" {
		t.Errorf("title = %q", p.Title)
	}
	if got := p.Headings[0].ID; got != "a--b-x" {
		t.Errorf("id = %q", got)
	}
	p = parse(t, "# Use `&amp;`\n")
	if p.Title != "Use &amp;" {
		t.Errorf("code span title = %q", p.Title)
	}
}

func TestPlainTextKeepsAutolinks(t *testing.T) {
	p := parse(t, "# T\n\nSee https://ex.com and <https://a.b> here\n")
	if want := "See https://ex.com and https://a.b here"; p.Description != want {
		t.Errorf("description = %q, want %q", p.Description, want)
	}
}

func TestLineOfInlinesWithoutText(t *testing.T) {
	p := parse(t, "first line\n<https://a.b>\n[](x.md)\n![](i.png)\n")
	var lines []int
	_ = ast.Walk(p.Doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		switch n.(type) {
		case *ast.AutoLink, *ast.Link, *ast.Image:
			if entering {
				lines = append(lines, Line(n, p.Body))
			}
		}
		return ast.WalkContinue, nil
	})
	if fmt.Sprint(lines) != "[2 3 4]" {
		t.Errorf("lines = %v, want [2 3 4]", lines)
	}
}

func TestRepeatedHeadingIDsNeverCollide(t *testing.T) {
	p := parse(t, "## Foo\n\n## Foo\n\n## Foo 1\n")
	var ids []string
	for _, h := range p.Headings {
		ids = append(ids, h.ID)
	}
	if got := strings.Join(ids, " "); got != "foo foo-1 foo-1-1" {
		t.Errorf("ids = %s", got)
	}
}

func TestRawHTMLPassesThrough(t *testing.T) {
	p := parse(t, "Press <kbd>Ctrl</kbd>+<kbd>C</kbd>.\n")
	if got := render(t, p); !strings.Contains(got, "<kbd>Ctrl</kbd>") {
		t.Errorf("raw HTML dropped: %s", got)
	}
}

func TestHeadingWithoutLettersGetsAnID(t *testing.T) {
	p := parse(t, "## 🔍\n\n## ✨\n")
	if len(p.Headings) != 2 || p.Headings[0].ID != "section" || p.Headings[1].ID != "section-1" {
		t.Errorf("headings = %+v", p.Headings)
	}
}

func TestUnhighlightedFencesStayPlain(t *testing.T) {
	got := render(t, parse(t, "```mermaid\ngraph TD\n```\n\n```xyz\nfoo\n```\n"))
	for _, want := range []string{`<pre><code class="language-mermaid">`, `<pre><code class="language-xyz">`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
	if strings.Contains(got, "chroma") {
		t.Errorf("unknown languages must not be highlighted:\n%s", got)
	}
}

func TestCodeIsHighlightedWithClasses(t *testing.T) {
	got := render(t, parse(t, "```go\nreturn 1\n```\n\n```\nplain <b>\n```\n"))
	for _, want := range []string{`<pre class="chroma">`, `<span class="k">return</span>`, "<pre><code>plain &lt;b&gt;\n</code></pre>"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
	if strings.Contains(got, "style=") {
		t.Error("highlighting must use classes, not inline colours")
	}
}
