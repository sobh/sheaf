// Package markdown parses pages with goldmark (GFM, GitHub-style heading IDs,
// GFM callouts) and renders them to HTML once their links are rewritten.
package markdown

import (
	"bytes"
	"path"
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

// New returns the goldmark setup every page uses.
func New() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			// Code is highlighted at build time into CSS classes; highlight.css
			// colours them from the theme's tokens
			highlighting.NewHighlighting(
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
				highlighting.WithGuessLanguage(false),
			),
		),
		goldmark.WithParserOptions(parser.WithASTTransformers(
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
			),
		),
	)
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
		p.Title = site.NameTitle(strings.TrimSuffix(path.Base(p.Src), ".md"))
	}
	p.Description = p.Meta.Description
	if p.Description == "" {
		p.Description = firstParagraph(p.Doc, p.Body)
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
