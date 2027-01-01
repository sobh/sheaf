package markdown

import (
	"bytes"
	"regexp"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Node kinds of equations.
var (
	KindMath      = ast.NewNodeKind("Math")
	KindMathBlock = ast.NewNodeKind("MathBlock")
)

// Equation is what both kinds of equation have.
type Equation struct {
	Source  []byte // as written, for readers to copy
	TeX     []byte // what is converted: without \tag
	Display bool   // large, on a line of its own
	Number  []byte // from \tag, shown beside it
	Start   int    // where it starts in the source
	MathML  []byte // trusted: made by the site's own command; nil is shown as code
}

// Math is an equation in a sentence: $x$, $`x`$, or $$x$$.
type Math struct {
	ast.BaseInline
	Equation
}

// MathBlock is an equation between lines with $$, or in a ```math block.
type MathBlock struct {
	ast.BaseBlock
	Equation
	closed bool
}

// Kind implements ast.Node.
func (*Math) Kind() ast.NodeKind { return KindMath }

// Kind implements ast.Node.
func (*MathBlock) Kind() ast.NodeKind { return KindMathBlock }

// Dump implements ast.Node.
func (m *Math) Dump(src []byte, level int) { ast.DumpHelper(m, src, level, nil, nil) }

// Dump implements ast.Node.
func (m *MathBlock) Dump(src []byte, level int) { ast.DumpHelper(m, src, level, nil, nil) }

// Equations are the equations in a document, in order.
func Equations(doc ast.Node) []*Equation {
	var es []*Equation
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch m := n.(type) {
			case *Math:
				es = append(es, &m.Equation)
			case *MathBlock:
				es = append(es, &m.Equation)
			}
		}
		return ast.WalkContinue, nil
	})
	return es
}

// math is the goldmark extension for equations.
type math struct{}

func (math) Extend(md goldmark.Markdown) {
	md.Parser().AddOptions(
		parser.WithInlineParsers(util.Prioritized(mathParser{}, 150)),
		parser.WithBlockParsers(util.Prioritized(mathBlockParser{}, 690)), // beside fenced code
		parser.WithASTTransformers(util.Prioritized(mathFences{}, 70)),    // after the tabs
	)
	md.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(mathRenderer{}, 100)))
}

// mathParser reads equations in a sentence. So that prices and shell variables
// stay text, $x$ has no space inside its dollars, and no letter or digit
// outside them.
type mathParser struct{}

func (mathParser) Trigger() []byte { return []byte{'$'} }

func (mathParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	if isWord(block.PrecendingCharacter()) {
		return nil
	}
	first, seg := block.PeekLine()
	startLine, startPos := block.Position()
	open, end := "$", "$"
	switch {
	case bytes.HasPrefix(first, []byte("$$")):
		open, end = "$$", "$$"
	case bytes.HasPrefix(first, []byte("$`")):
		open, end = "$`", "`$"
	case len(first) < 2 || util.IsSpace(first[1]):
		return nil
	}
	fail := func() ast.Node {
		block.SetPosition(startLine, startPos)
		return nil
	}
	var tex []byte
	block.Advance(len(open))
	for {
		line, _ := block.PeekLine()
		if line == nil {
			return fail()
		}
		for i := 0; i < len(line); i++ {
			switch {
			case line[i] == '\\':
				i++
			case bytes.HasPrefix(line[i:], []byte(end)):
				after := line[i+len(end):]
				tex = append(tex, line[:i]...)
				if len(bytes.TrimSpace(tex)) == 0 {
					return fail()
				}
				if open == "$" && (util.IsSpace(tex[len(tex)-1]) || len(after) > 0 && (after[0] == '$' || isWord(rune(after[0])))) {
					return fail()
				}
				block.Advance(i + len(end))
				return &Math{Equation: newEquation(tex, open == "$$", seg.Start)}
			case line[i] == '`' && open != "$`": // code goes before mathematics
				return fail()
			}
		}
		tex = append(tex, line...)
		block.AdvanceLine()
	}
}

func isWord(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

// mathBlockParser reads $$ … $$ that begins a line and ends one.
type mathBlockParser struct{}

func (mathBlockParser) Trigger() []byte { return []byte{'$'} }

func (mathBlockParser) Open(_ ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, seg := reader.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 || !bytes.HasPrefix(line[pos:], []byte("$$")) {
		return nil, parser.NoChildren
	}
	rest := bytes.TrimSpace(line[pos+2:])
	m := &MathBlock{}
	start := seg.Start + pos
	if tex, ok := bytes.CutSuffix(rest, []byte("$$")); ok {
		if len(bytes.TrimSpace(tex)) == 0 || bytes.Contains(tex, []byte("$$")) {
			return nil, parser.NoChildren
		}
		rest, m.closed = tex, true
	} else if bytes.Contains(rest, []byte("$$")) || !bytes.Contains(reader.Source()[seg.Stop:], []byte("$$")) {
		return nil, parser.NoChildren // in a sentence, or never closed
	}
	m.Equation = Equation{TeX: append([]byte(nil), rest...), Start: start}
	return m, parser.NoChildren
}

func (mathBlockParser) Continue(n ast.Node, reader text.Reader, _ parser.Context) parser.State {
	m := n.(*MathBlock)
	if m.closed {
		return parser.Close
	}
	line, _ := reader.PeekLine()
	tex, last := bytes.CutSuffix(bytes.TrimSpace(line), []byte("$$"))
	if len(bytes.TrimSpace(tex)) > 0 { // TeX has no empty lines in an equation
		m.TeX = append(append(m.TeX, '\n'), bytes.TrimRight(tex, " \t")...)
	}
	reader.AdvanceToEOL()
	if last {
		return parser.Close
	}
	return parser.Continue | parser.NoChildren
}

func (mathBlockParser) Close(n ast.Node, _ text.Reader, _ parser.Context) {
	m := n.(*MathBlock)
	m.Equation = newEquation(m.TeX, true, m.Start)
}

func (mathBlockParser) CanInterruptParagraph() bool { return true }
func (mathBlockParser) CanAcceptIndentedLine() bool { return false }

// mathFences makes equations of ```math blocks.
type mathFences struct{}

func (mathFences) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var fences []*ast.FencedCodeBlock
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if b, ok := n.(*ast.FencedCodeBlock); ok && entering && string(b.Language(src)) == "math" {
			fences = append(fences, b)
		}
		return ast.WalkContinue, nil
	})
	for _, b := range fences {
		tex := b.Lines().Value(src)
		if len(bytes.TrimSpace(tex)) == 0 {
			continue
		}
		b.Parent().ReplaceChild(b.Parent(), b, &MathBlock{Equation: newEquation(tex, true, b.Info.Segment.Start)})
	}
}

// tag is the number of an equation. MathML has no place for it.
var tag = regexp.MustCompile(`\s*\\tag\{([^{}\\$]*)\}`)

func newEquation(tex []byte, display bool, pos int) Equation {
	e := Equation{Source: bytes.TrimSpace(tex), TeX: bytes.TrimSpace(tex), Display: display, Start: pos}
	if tags := tag.FindAllSubmatch(e.TeX, 2); display && len(tags) == 1 {
		e.Number = tags[0][1]
		e.TeX = tag.ReplaceAll(e.TeX, nil)
	}
	return e
}

// mathRenderer writes equations as MathML, or as code when there is none.
type mathRenderer struct{}

func (mathRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindMath, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if e := n.(*Math); entering {
			if e.MathML != nil {
				_, _ = w.Write(e.MathML)
				writeNumber(w, e.Number)
			} else {
				_, _ = w.WriteString(`<code class="math">`)
				_, _ = w.Write(util.EscapeHTML(e.TeX))
				_, _ = w.WriteString("</code>")
			}
		}
		return ast.WalkSkipChildren, nil
	})
	reg.Register(KindMathBlock, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if e := n.(*MathBlock); entering {
			if e.MathML != nil {
				_, _ = w.WriteString(`<div class="math-block" data-tex="`)
				_, _ = w.Write(util.EscapeHTML(e.Source))
				_, _ = w.WriteString(`">`)
				_, _ = w.Write(e.MathML)
				writeNumber(w, e.Number)
				_, _ = w.WriteString("</div>\n")
			} else {
				_, _ = w.WriteString(`<pre class="math"><code>`)
				_, _ = w.Write(util.EscapeHTML(e.Source))
				_, _ = w.WriteString("</code></pre>\n")
			}
		}
		return ast.WalkSkipChildren, nil
	})
}

func writeNumber(w util.BufWriter, number []byte) {
	if len(number) > 0 {
		_, _ = w.WriteString(`<span class="math-number">(`)
		_, _ = w.Write(util.EscapeHTML(number))
		_, _ = w.WriteString(")</span>")
	}
}
