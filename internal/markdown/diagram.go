package markdown

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"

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
	PNG []byte // instead of SVG, at twice its size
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
			d := n.(*Diagram)
			_, _ = w.Write(d.SVG)
			if d.PNG != nil {
				_, _ = w.WriteString(picture(d.PNG))
			}
			_, _ = w.WriteString("\n</figure>\n")
		}
		return ast.WalkSkipChildren, nil
	})
}

// picture is a PNG in the HTML itself.
func picture(data []byte) string {
	width := ""
	if c, err := png.DecodeConfig(bytes.NewReader(data)); err == nil {
		width = fmt.Sprintf(` width="%d"`, c.Width/2)
	}
	return `<img src="data:image/png;base64,` + base64.StdEncoding.EncodeToString(data) + `"` + width + ` alt="">`
}
