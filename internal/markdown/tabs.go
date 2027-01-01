package markdown

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Node kinds of tabs.
var (
	KindTabs = ast.NewNodeKind("Tabs")
	KindTab  = ast.NewNodeKind("Tab")
)

// Tabs is a set of blocks of which one shows at a time.
type Tabs struct {
	ast.BaseBlock
	Number int // which set of the page it is
}

// Tab is a block in Tabs: code, or what became of it, such as a diagram.
type Tab struct {
	ast.BaseBlock
	Name     []byte
	language bool // the name is that of the language, which need not show twice
}

// Kind implements ast.Node.
func (*Tabs) Kind() ast.NodeKind { return KindTabs }

// Kind implements ast.Node.
func (*Tab) Kind() ast.NodeKind { return KindTab }

// Dump implements ast.Node.
func (t *Tabs) Dump(src []byte, level int) { ast.DumpHelper(t, src, level, nil, nil) }

// Dump implements ast.Node.
func (t *Tab) Dump(src []byte, level int) {
	ast.DumpHelper(t, src, level, map[string]string{"Name": string(t.Name)}, nil)
}

// tabs makes a set of the blocks of code with a tab that follow each other. A
// name that the set already has begins the next one.
type tabs struct{}

func (tabs) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	var blocks []*ast.FencedCodeBlock
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if b, ok := n.(*ast.FencedCodeBlock); ok && entering && len(textAttribute(b, "tab")) > 0 {
			blocks = append(blocks, b)
		}
		return ast.WalkContinue, nil
	})
	var set *Tabs
	var names map[string]bool
	number := 0
	for _, b := range blocks {
		name := textAttribute(b, "tab")
		if set == nil || b.PreviousSibling() != ast.Node(set) || names[string(name)] {
			number++
			set, names = &Tabs{Number: number}, map[string]bool{}
			b.Parent().InsertBefore(b.Parent(), b, set)
		}
		names[string(name)] = true
		tab := &Tab{Name: name, language: strings.EqualFold(languageName(string(b.Language(reader.Source()))), string(name))}
		tab.AppendChild(tab, b) // takes it from where it was
		set.AppendChild(set, tab)
	}
}

type tabsRenderer struct{}

func (tabsRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindTabs, func(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(`<div class="code-tabs" role="group">` + "\n")
		} else {
			_, _ = w.WriteString("</div>\n")
		}
		return ast.WalkContinue, nil
	})
	// Radio buttons open a tab without JavaScript, and with the arrows
	reg.Register(KindTab, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			_, _ = w.WriteString("</div>\n")
			return ast.WalkContinue, nil
		}
		tab := n.(*Tab)
		name, checked, class := util.EscapeHTML(tab.Name), "", ""
		if tab.PreviousSibling() == nil {
			checked = " checked"
		}
		if tab.language {
			class = " names-language"
		}
		_, _ = fmt.Fprintf(w, `<label><input type="radio" name="tabs-%d" value="%s"%s>%s</label>`+"\n"+`<div class="code-tab%s">`+"\n",
			tab.Parent().(*Tabs).Number, name, checked, name, class)
		return ast.WalkContinue, nil
	})
}
