package markdown

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// KindCallout is the node kind of a GFM callout.
var KindCallout = ast.NewNodeKind("Callout")

// Callout is a GFM alert, "> [!NOTE]" and friends, in place of its
// blockquote. Alert is note, tip, important, warning or caution.
type Callout struct {
	ast.BaseBlock
	Alert string
}

// Kind implements ast.Node.
func (*Callout) Kind() ast.NodeKind { return KindCallout }

// Dump implements ast.Node.
func (c *Callout) Dump(src []byte, level int) {
	ast.DumpHelper(c, src, level, map[string]string{"Alert": c.Alert}, nil)
}

var calloutMarker = regexp.MustCompile(`(?i)^\[!(note|tip|important|warning|caution)\]$`)

// callouts turns blockquotes that start with a marker line into Callouts.
type callouts struct{}

func (callouts) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var quotes []*ast.Blockquote
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if q, ok := n.(*ast.Blockquote); ok && entering && q.Parent() == ast.Node(doc) {
			quotes = append(quotes, q)
		}
		return ast.WalkContinue, nil
	})
	for _, q := range quotes {
		para, ok := q.FirstChild().(*ast.Paragraph)
		if !ok || para.Lines().Len() == 0 {
			continue
		}
		first := para.Lines().At(0)
		m := calloutMarker.FindStringSubmatch(strings.TrimSpace(string(first.Value(src))))
		if m == nil {
			continue
		}
		// Drop the marker's text from the paragraph, and the paragraph if
		// nothing else is in it
		// (the marker may be a link too, when it is also a link reference)
		for c := para.FirstChild(); c != nil; {
			next := c.NextSibling()
			t, isText := c.(*ast.Text)
			if !isText && firstTextStart(c) >= first.Stop {
				break
			}
			para.RemoveChild(para, c)
			if isText && (t.SoftLineBreak() || t.HardLineBreak() || t.Segment.Stop >= first.Stop) {
				break
			}
			c = next
		}
		if para.ChildCount() == 0 {
			q.RemoveChild(q, para)
		}
		callout := &Callout{Alert: strings.ToLower(m[1])}
		for c := q.FirstChild(); c != nil; {
			next := c.NextSibling()
			callout.AppendChild(callout, c)
			c = next
		}
		q.Parent().ReplaceChild(q.Parent(), q, callout)
	}
}

var calloutTitles = map[string]string{
	"note": "Note", "tip": "Tip", "important": "Important",
	"warning": "Warning", "caution": "Caution",
}

// calloutRenderer writes a Callout as an <aside> with a title line.
type calloutRenderer struct{}

func (calloutRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindCallout, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		c := n.(*Callout)
		if entering {
			_, _ = w.WriteString(`<aside class="callout ` + c.Alert + `">` + "\n")
			_, _ = w.WriteString(`<p class="callout-title">` + calloutTitles[c.Alert] + "</p>\n")
		} else {
			_, _ = w.WriteString("</aside>\n")
		}
		return ast.WalkContinue, nil
	})
}
