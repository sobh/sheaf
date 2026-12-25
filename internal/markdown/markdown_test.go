package markdown

import (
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
	cases := map[string]string{
		"Hello World":         "hello-world",
		"🔍 Search":            "-search",
		"C++ & Go: notes":     "c--go-notes",
		"Café au lait":        "café-au-lait",
		"snake_case and-dash": "snake_case-and-dash",
		"7️⃣ Sync":            "7️⃣-sync",
	}
	for in, want := range cases {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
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
	if p := parse(t, "No headings\n"); p.Title != "open bsd install" {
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
