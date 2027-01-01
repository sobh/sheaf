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
	Parse(New(false, false), p)
	return p
}

func render(t *testing.T, p *site.Page) string {
	t.Helper()
	html, err := Render(New(false, false), p)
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
	Parse(New(false, false), p)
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

// The box scrolls, so the table in it can be as wide as the text.
func TestTableIsInABox(t *testing.T) {
	got := render(t, parse(t, "| A | B |\n| - | -: |\n| 1 | 2 |\n"))
	if !strings.HasPrefix(got, "<div class=\"table-box\">\n<table>\n<thead>") || !strings.HasSuffix(got, "</table>\n</div>\n") {
		t.Errorf("got %s", got)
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

// The language after the fence is on the box around the code, for the theme to
// show, as it was written and by its proper name. Code without one, or plain
// text, has no box.
func TestCodeNamesItsLanguage(t *testing.T) {
	for src, want := range map[string]string{
		"```go\nreturn 1\n```\n": "<div class=\"code-box\" data-language=\"go\" data-name=\"Go\">\n<pre class=\"chroma\">",
		"```xyz\nfoo <b>\n```\n": "<div class=\"code-box\" data-language=\"xyz\" data-name=\"Xyz\">\n<pre><code class=\"language-xyz\">foo &lt;b&gt;\n</code></pre>\n</div>\n",
		"```a\"b<c\nfoo\n```\n":  `data-language="a&quot;b&lt;c" data-name="a&quot;b&lt;c"`,
		"```\nplain\n```\n":      "<pre><code>plain\n</code></pre>\n",
		"```text\nplain\n```\n":  `<pre class="chroma">`,
	} {
		got := render(t, parse(t, src))
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
		named := !strings.HasPrefix(src, "```\n") && !strings.HasPrefix(src, "```text")
		if strings.Contains(got, "code-box") != named {
			t.Errorf("%q: a box = %v, want %v", src, !named, named)
		}

	}
}

func TestLanguageNames(t *testing.T) {
	for in, want := range map[string]string{
		"python": "Python", "py": "Python", "Python": "Python", "rust": "Rust", "js": "JavaScript", "css": "CSS", "c++": "C++",
		"sh": "Shell", "shell": "Shell", "bash": "Bash", "zsh": "Zsh", "console": "Console", "md": "Markdown", "tex": "TeX", "latex": "LaTeX",
		"dockerfile": "Dockerfile", "vue": "Vue", "nginx": "Nginx", "env": "Env",
		// Not known to the highlighter
		"mermaid": "Mermaid", "crontab": "Crontab", "tmux.conf": "tmux.conf", "main.go": "main.go", "MyLang": "MyLang", "my-lang": "my-lang",
	} {
		if got := languageName(in); got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}

// Lines are numbered by the theme, so the numbers are never in the code. The
// fence can say otherwise than the site.
func TestLineNumbers(t *testing.T) {
	const numbered = `class="code-box line-numbers"`
	for _, tt := range []struct {
		site bool
		info string
		want bool
	}{
		{true, "go", true},
		{false, "go", false},
		{true, "go {linenos=false}", false},
		{false, "go {linenos=true}", true},
		{true, "text", false}, // a tree or some output
		{false, "text {linenos=true}", true},
		{true, "", false},
	} {
		p := &site.Page{Src: "a.md", Body: []byte("```" + tt.info + "\na\nb\n```\n")}
		md := New(tt.site, false)
		Parse(md, p)
		html, err := Render(md, p)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(html), numbered); got != tt.want {
			t.Errorf("site %v, %q: numbered = %v in\n%s", tt.site, tt.info, got, html)
		}
		if strings.Contains(string(html), `class="ln`) {
			t.Errorf("%q: the numbers are in the code:\n%s", tt.info, html)
		}
	}
}
