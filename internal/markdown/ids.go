package markdown

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// headingIDs gives every heading the ID GitHub gives it, so links written
// for GitHub work on the site: the plain text lower-cased, spaces turned
// into "-", letters, numbers and marks kept (keycaps like 7️⃣ keep their
// combining marks), other punctuation and symbols (emoji too) dropped, and
// "-1", "-2" … added to repeats.
type headingIDs struct{}

func (headingIDs) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	issued := map[string]bool{}
	next := map[string]int{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		base := Slug(PlainText(h, src))
		if base == "" {
			base = "section" // a heading of emoji or symbols only
		}
		id := base
		for issued[id] {
			next[base]++
			id = base + "-" + strconv.Itoa(next[base])
		}
		issued[id] = true
		h.SetAttributeString("id", []byte(id))
		return ast.WalkSkipChildren, nil
	})
}

// Slug turns heading text into a GitHub-style ID.
func Slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r), unicode.IsMark(r), r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}
