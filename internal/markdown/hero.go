package markdown

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"

	"github.com/sobh/sheaf/internal/site"
)

// The node kinds of the top of a landing page.
var (
	KindHero    = ast.NewNodeKind("Hero")
	KindTagline = ast.NewNodeKind("Tagline")
	KindButtons = ast.NewNodeKind("Buttons")
	KindButton  = ast.NewNodeKind("Button")
)

// Hero is the top of a landing page: its heading, and what the front matter says
// about it. It is in the document, so links in it are checked as all others, and
// an export has it too.
type Hero struct{ ast.BaseBlock }

// Tagline is the description, below the heading.
type Tagline struct{ ast.BaseBlock }

// Buttons holds each Button.
type Buttons struct{ ast.BaseBlock }

// Button is a link that stands out.
type Button struct {
	ast.BaseBlock
	Title       string
	Destination []byte
	Line        int // in the file
}

// Kind implements ast.Node.
func (*Hero) Kind() ast.NodeKind { return KindHero }

// Kind implements ast.Node.
func (*Tagline) Kind() ast.NodeKind { return KindTagline }

// Kind implements ast.Node.
func (*Buttons) Kind() ast.NodeKind { return KindButtons }

// Kind implements ast.Node.
func (*Button) Kind() ast.NodeKind { return KindButton }

// Dump implements ast.Node.
func (h *Hero) Dump(src []byte, level int) { ast.DumpHelper(h, src, level, nil, nil) }

// Dump implements ast.Node.
func (l *Tagline) Dump(src []byte, level int) { ast.DumpHelper(l, src, level, nil, nil) }

// Dump implements ast.Node.
func (b *Buttons) Dump(src []byte, level int) { ast.DumpHelper(b, src, level, nil, nil) }

// Dump implements ast.Node.
func (b *Button) Dump(src []byte, level int) {
	ast.DumpHelper(b, src, level, map[string]string{"Title": b.Title, "Destination": string(b.Destination)}, nil)
}

// addHero puts the hero of p at the top. The first # heading of the page moves
// into it; without one, it has the title.
func addHero(p *site.Page) {
	var heading ast.Node
	for n := p.Doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level == 1 {
			heading = h
			break
		}
	}
	if heading == nil {
		heading = ast.NewHeading(1)
		heading.AppendChild(heading, plain(p.Title))
	} else {
		p.Doc.RemoveChild(p.Doc, heading)
	}
	hero := &Hero{}
	hero.AppendChild(hero, heading)
	if p.Meta.Description != "" {
		line := &Tagline{}
		line.AppendChild(line, plain(p.Meta.Description))
		hero.AppendChild(hero, line)
	}
	if len(p.Meta.Buttons) > 0 {
		buttons := &Buttons{}
		for _, b := range p.Meta.Buttons {
			buttons.AppendChild(buttons, &Button{Title: b.Title, Destination: []byte(b.URL), Line: b.Line})
		}
		hero.AppendChild(hero, buttons)
	}
	if first := p.Doc.FirstChild(); first != nil {
		p.Doc.InsertBefore(p.Doc, first, hero)
	} else {
		p.Doc.AppendChild(p.Doc, hero)
	}
}

// plain is text that is not Markdown.
func plain(text string) ast.Node {
	s := ast.NewString([]byte(text))
	s.SetRaw(true)
	return s
}

// heroRenderer writes them as a <header>.
type heroRenderer struct{}

func (heroRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	around := func(before, after string) renderer.NodeRendererFunc {
		return func(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
			if entering {
				_, _ = w.WriteString(before)
			} else {
				_, _ = w.WriteString(after)
			}
			return ast.WalkContinue, nil
		}
	}
	reg.Register(KindHero, around(`<header class="hero">`+"\n", "</header>\n"))
	reg.Register(KindTagline, around(`<p class="tagline">`, "</p>\n"))
	reg.Register(KindButtons, around(`<p class="buttons">`+"\n", "</p>\n"))
	reg.Register(KindButton, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			b := n.(*Button)
			_, _ = w.WriteString(`<a href="`)
			_, _ = w.Write(util.EscapeHTML(util.URLEscape(b.Destination, false)))
			_, _ = w.WriteString(`">`)
			_, _ = w.Write(util.EscapeHTML([]byte(b.Title)))
			_, _ = w.WriteString("</a>\n")
		}
		return ast.WalkSkipChildren, nil
	})
}
