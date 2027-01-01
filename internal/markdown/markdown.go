// Package markdown parses pages with goldmark (GFM, GitHub-style heading IDs,
// GFM callouts) and renders them to HTML once their links are rewritten.
package markdown

import (
	"bytes"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/sobh/sheaf/internal/site"
)

// New returns the goldmark setup every page uses. With lineNumbers, the lines of
// code are numbered where the fence does not say otherwise. With equations,
// $x$ is mathematics.
func New(lineNumbers, equations bool) goldmark.Markdown {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			// Code is highlighted at build time into CSS classes; highlight.css
			// colours them from the theme's tokens
			highlighting.NewHighlighting(
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
				highlighting.WithGuessLanguage(false),
				highlighting.WithWrapperRenderer(codeBox(lineNumbers)),
				highlighting.WithCodeBlockOptions(noNumbers),
			),
		),
		goldmark.WithParserOptions(parser.WithASTTransformers(
			util.Prioritized(fences{}, 50), // before what looks for a language
			util.Prioritized(tabs{}, 60),
			util.Prioritized(headingIDs{}, 100),
			util.Prioritized(callouts{}, 200),
		)),
		goldmark.WithRendererOptions(
			// Raw HTML (<kbd>, <br>) passes through: the content is the site
			// owner's own writing, as on GitHub and Docusaurus
			html.WithUnsafe(),
			renderer.WithNodeRenderers(
				util.Prioritized(calloutRenderer{}, 100),
				util.Prioritized(diagramRenderer{}, 100),
				util.Prioritized(tableRenderer{}, 100),
				util.Prioritized(tabsRenderer{}, 100),
				util.Prioritized(heroRenderer{}, 100),
			),
		),
	)
	if equations {
		math{}.Extend(md)
	}
	return md
}

// codeBox puts a block of code in a box that names its language and its file,
// and says whether its lines are numbered, for the theme to show. Code without a
// language, or plain text, has neither, unless its fence asks for numbers. Code
// that is not highlighted has no <pre> yet.
func codeBox(lineNumbers bool) highlighting.WrapperRenderer {
	return func(w util.BufWriter, c highlighting.CodeBlockContext, entering bool) {
		language, _ := c.Language()
		name := string(util.EscapeHTML(language))
		shown := name
		switch name {
		case "text", "txt", "plain", "plaintext":
			shown = ""
		}
		numbered := lineNumbers && shown != ""
		var file []byte
		if attrs := c.Attributes(); attrs != nil {
			if v, ok := attrs.Get([]byte("filename")); ok {
				file, _ = v.([]byte)
				file = util.EscapeHTML(file)
			}
			if v, ok := attrs.Get([]byte("linenos")); ok {
				numbered = v != false
			}
		}
		numbered = numbered && c.Highlighted() // the rest is not in lines
		boxed := shown != "" || numbered || len(file) > 0
		if !entering {
			if !c.Highlighted() {
				_, _ = w.WriteString("</code></pre>\n")
			}
			if boxed {
				_, _ = w.WriteString("</div>\n")
			}
			return
		}
		if boxed {
			_, _ = w.WriteString(`<div class="code-box`)
			if numbered {
				_, _ = w.WriteString(" line-numbers")
			}
			_ = w.WriteByte('"')
			if shown != "" {
				_, _ = w.WriteString(` data-language="` + shown + `" data-name="`)
				_, _ = w.Write(util.EscapeHTML([]byte(languageName(string(language)))))
				_ = w.WriteByte('"')
			}
			_, _ = w.WriteString(">\n")
			if len(file) > 0 {
				_, _ = w.WriteString(`<div class="code-file" title="` + string(file) + `">` + string(file) + "</div>\n")
			}
		}
		if !c.Highlighted() {
			_, _ = w.WriteString("<pre><code")
			if name != "" {
				_, _ = w.WriteString(` class="language-` + name + `"`)
			}
			_ = w.WriteByte('>')
		}
	}
}

// noNumbers keeps Chroma's own line numbers, which are text in the code, off.
func noNumbers(highlighting.CodeBlockContext) []chromahtml.Option {
	return []chromahtml.Option{chromahtml.WithLineNumbers(false)}
}

// Parse parses the page's body and fills its title, description and
// headings.
func Parse(md goldmark.Markdown, p *site.Page) {
	p.Doc = md.Parser().Parse(text.NewReader(p.Body))
	p.Headings = headings(p.Doc, p.Body)
	p.Title = p.Meta.Title
	if p.Title == "" {
		for _, h := range p.Headings {
			if h.Level == 1 {
				p.Title = h.Text
				break
			}
		}
	}
	if p.Title == "" {
		p.Title = site.NameTitle(p.Name())
	}
	p.Description = p.Meta.Description
	if p.Description == "" {
		p.Description = firstParagraph(p.Doc, p.Body)
	}
	if p.Meta.Layout == site.Landing {
		addHero(p)
	}
}

// Render writes the page's HTML.
func Render(md goldmark.Markdown, p *site.Page) ([]byte, error) {
	var buf bytes.Buffer
	err := md.Renderer().Render(&buf, p.Body, p.Doc)
	return buf.Bytes(), err
}

func headings(doc ast.Node, src []byte) []site.Heading {
	var hs []site.Heading
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		id, _ := h.AttributeString("id")
		idStr, _ := id.([]byte)
		hs = append(hs, site.Heading{Level: h.Level, ID: string(idStr), Text: PlainText(h, src)})
		return ast.WalkSkipChildren, nil
	})
	return hs
}

func firstParagraph(doc ast.Node, src []byte) string {
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if para, ok := n.(*ast.Paragraph); ok {
			return strings.Join(strings.Fields(PlainText(para, src)), " ")
		}
	}
	return ""
}

// PlainText is the text of n and its children, without markup.
func PlainText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := c.(type) {
		case *ast.Text:
			seg := t.Segment.Value(src)
			if !inCodeSpan(t) {
				seg = util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(seg)))
			}
			b.Write(seg)
			if t.SoftLineBreak() || t.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(t.Value)
		case *ast.AutoLink:
			b.Write(t.Label(src))
		case *Math:
			b.Write(t.TeX)
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

// inCodeSpan reports whether n is inside a code span, whose text is literal.
func inCodeSpan(n ast.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if _, ok := p.(*ast.CodeSpan); ok {
			return true
		}
	}
	return false
}

// Line is the 1-based line of n within src, from its first text. Inline
// nodes without text (autolinks, empty links and images) are located from
// their neighbouring text.
func Line(n ast.Node, src []byte) int {
	start := -1
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			start = t.Segment.Start
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	if start < 0 {
		start = neighbourStart(n, src)
	}
	for p := n; start < 0 && p != nil; p = p.Parent() {
		if p.Type() == ast.TypeBlock && p.Lines().Len() > 0 {
			start = p.Lines().At(0).Start
		}
	}
	if start < 0 {
		return 1
	}
	return 1 + bytes.Count(src[:start], []byte("\n"))
}

// neighbourStart finds the source offset of a text-less inline node: it
// searches for the node's destination or label after the previous text, or
// else uses the start of the next text. It returns -1 when it cannot tell.
func neighbourStart(n ast.Node, src []byte) int {
	var needle []byte
	switch t := n.(type) {
	case *ast.AutoLink:
		needle = t.Label(src)
	case *ast.Link:
		needle = t.Destination
	case *ast.Image:
		needle = t.Destination
	}
	for p := n.PreviousSibling(); p != nil; p = p.PreviousSibling() {
		if stop := lastTextStop(p); stop >= 0 {
			if i := bytes.Index(src[stop:], needle); len(needle) > 0 && i >= 0 {
				return stop + i
			}
			break
		}
	}
	for p := n.NextSibling(); p != nil; p = p.NextSibling() {
		if start := firstTextStart(p); start >= 0 {
			return start
		}
	}
	return -1
}

func lastTextStop(n ast.Node) int {
	stop := -1
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			stop = t.Segment.Stop
		}
		return ast.WalkContinue, nil
	})
	return stop
}

func firstTextStart(n ast.Node) int {
	start := -1
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			start = t.Segment.Start
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	return start
}
