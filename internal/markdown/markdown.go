// Package markdown parses pages with goldmark (GFM, GitHub-style heading IDs,
// GFM callouts) and renders them to HTML once their links are rewritten.
package markdown

import (
	"bytes"
	"path"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/sobh/sheaf/internal/site"
)

// New returns the goldmark setup every page uses.
func New() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithASTTransformers(
			util.Prioritized(headingIDs{}, 100),
			util.Prioritized(callouts{}, 200),
		)),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(
			util.Prioritized(calloutRenderer{}, 100),
		)),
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
		p.Title = fileTitle(p.Src)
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

// fileTitle turns "open-bsd_notes.md" into "open bsd notes".
func fileTitle(src string) string {
	name := strings.TrimSuffix(path.Base(src), ".md")
	return strings.NewReplacer("-", " ", "_", " ").Replace(name)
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
			b.Write(t.Segment.Value(src))
			if t.SoftLineBreak() || t.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

// Line is the 1-based line of n within src, from its first text.
func Line(n ast.Node, src []byte) int {
	start := -1
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			start = t.Segment.Start
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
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
