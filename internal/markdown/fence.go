package markdown

import (
	"bytes"
	"regexp"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// fences reads the line after the fence of a block of code, in each way that
// people write it:
//
//	```ini filename="/etc/passwd"
//	```ini {filename="/etc/passwd"}
//	```{.ini filename="/etc/passwd"}
//
// It leaves only the language there, and the rest as attributes of the block.
type fences struct{}

var (
	// title is what MkDocs and Docusaurus have, filename what Quarto has
	fileAttribute = fenceAttribute("filename|title")
	tabAttribute  = fenceAttribute("tab")
	fenceLanguage = regexp.MustCompile(`^(?:\{\s*\.)?([^\s{}]+)`)
	fenceClass    = regexp.MustCompile(`(^|[\s{])\.[^\s{}]+`)
)

func fenceAttribute(names string) *regexp.Regexp {
	return regexp.MustCompile(`(^|[\s{])(?:` + names + `)=(?:"([^"]*)"|'([^']*)'|([^\s"'{}]+))`)
}

func (fences) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if b, ok := n.(*ast.FencedCodeBlock); ok && entering && b.Info != nil {
			readFence(b, src)
		}
		return ast.WalkContinue, nil
	})
}

func readFence(b *ast.FencedCodeBlock, src []byte) {
	start := b.Info.Segment.Start
	info := b.Info.Segment.Value(src)
	rest := info
	if m := fenceLanguage.FindSubmatchIndex(info); m != nil {
		b.Info = ast.NewTextSegment(text.NewSegment(start+m[2], start+m[3]))
		if info[0] != '{' {
			rest = info[m[3]:]
		}
	} else {
		b.Info = nil // only attributes
	}
	for name, attribute := range map[string]*regexp.Regexp{"filename": fileAttribute, "tab": tabAttribute} {
		if m := attribute.FindSubmatch(rest); m != nil {
			if value := bytes.Join(m[2:], nil); len(value) > 0 {
				b.SetAttributeString(name, value)
			}
			rest = attribute.ReplaceAll(rest, []byte("$1"))
		}
	}
	// The others are for the highlighter
	if i := bytes.IndexByte(rest, '{'); i >= 0 {
		attrs, _ := parser.ParseAttributes(text.NewReader(fenceClass.ReplaceAll(rest[i:], []byte("$1"))))
		for _, a := range attrs {
			b.SetAttribute(a.Name, a.Value)
		}
	}
}

// FileName is the name of the file that a block of code says it is, or nil.
func FileName(n ast.Node) []byte { return textAttribute(n, "filename") }

func textAttribute(n ast.Node, name string) []byte {
	v, _ := n.AttributeString(name)
	value, _ := v.([]byte)
	return value
}
