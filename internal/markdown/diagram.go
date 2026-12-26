package markdown

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// KindDiagram is the node kind of a rendered diagram.
var KindDiagram = ast.NewNodeKind("Diagram")

// Diagram is a code block rendered to an image at build time, such as a
// Mermaid diagram as SVG. It replaces the code block in the document.
type Diagram struct {
	ast.BaseBlock
	SVG []byte // trusted: made by the site's own diagram command
}

// Kind implements ast.Node.
func (*Diagram) Kind() ast.NodeKind { return KindDiagram }

// Dump implements ast.Node.
func (d *Diagram) Dump(src []byte, level int) {
	ast.DumpHelper(d, src, level, nil, nil)
}

// diagramRenderer writes a Diagram as a <figure> holding the SVG.
type diagramRenderer struct{}

func (diagramRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindDiagram, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(`<figure class="diagram">` + "\n")
			_, _ = w.Write(n.(*Diagram).SVG)
			_, _ = w.WriteString("\n</figure>\n")
		}
		return ast.WalkSkipChildren, nil
	})
}
