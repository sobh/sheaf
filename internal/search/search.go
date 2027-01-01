// Package search makes the index for sheaf's own search: the text of every page,
// cut at its headings. The theme's search.js reads it in the browser.
package search

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

// Out is the index's path in the output. It is a script and not JSON, as a page
// that is opened as a file can load nothing else.
const Out = "search-index.js"

type page struct {
	URL      string    `json:"u"` // from the top of the site, or "#…" in a site in one file
	Title    string    `json:"t"`
	Tags     []string  `json:"g,omitempty"`
	Sections []section `json:"s"`
}

// section is the text from one heading to the next. The first has neither an ID
// nor a heading: it is the text below the page's title.
type section struct {
	ID, Heading, Text string
}

// MarshalJSON writes a list, as the names would be a large part of the index.
func (s section) MarshalJSON() ([]byte, error) {
	return json.Marshal([3]string{s.ID, s.Heading, s.Text})
}

func (s *section) UnmarshalJSON(data []byte) error {
	var list [3]string
	err := json.Unmarshal(data, &list)
	s.ID, s.Heading, s.Text = list[0], list[1], list[2]
	return err
}

// Index is the script with the text of pages.
func Index(pages []*site.Page) []byte {
	return IndexAt(pages, func(p *site.Page) string { return site.Rel("index.html", p.Out) })
}

// IndexAt is Index for pages at other addresses.
func IndexAt(pages []*site.Page, address func(*site.Page) string) []byte {
	list := make([]page, 0, len(pages))
	for _, p := range pages {
		list = append(list, page{URL: address(p), Title: p.Title, Tags: p.Tags, Sections: sections(p)})
	}
	data, err := json.Marshal(list)
	if err != nil {
		panic(err) // only strings
	}
	return []byte("sheafIndex = " + string(data) + ";\n")
}

func sections(p *site.Page) []section {
	list := []section{{}}
	var words []string
	end := func() {
		list[len(list)-1].Text = strings.Join(strings.Fields(strings.Join(words, " ")), " ")
		words = nil
	}
	titled := false
	_ = ast.Walk(p.Doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			text := markdown.PlainText(n, p.Body)
			if n.Level == 1 && !titled && text == p.Title {
				titled = true // the text goes on in the first section
				return ast.WalkSkipChildren, nil
			}
			end()
			id, _ := n.AttributeString("id")
			idText, _ := id.([]byte)
			list = append(list, section{ID: string(idText), Heading: text})
		case *ast.Paragraph, *ast.TextBlock, *markdown.Tagline, *extast.TableCell:
			words = append(words, markdown.PlainText(n, p.Body))
		case *ast.FencedCodeBlock, *ast.CodeBlock:
			words = append(words, string(markdown.FileName(n)), lines(n, p.Body))
		case *ast.HTMLBlock:
			text := lines(n, p.Body)
			if n.HasClosure() {
				text += string(n.ClosureLine.Value(p.Body))
			}
			words = append(words, withoutTags(text))
		case *markdown.Tab:
			words = append(words, string(n.Name))
			return ast.WalkContinue, nil
		case *markdown.MathBlock:
			words = append(words, string(n.TeX))
		default:
			return ast.WalkContinue, nil // a list, a quote, a table: what is in it
		}
		return ast.WalkSkipChildren, nil
	})
	end()
	return list
}

func lines(n ast.Node, src []byte) string {
	var b strings.Builder
	for i := range n.Lines().Len() {
		line := n.Lines().At(i)
		b.Write(line.Value(src))
	}
	return b.String()
}

// unseen is what a page has but does not show; tag is the rest of its markup.
var (
	unseen = regexp.MustCompile(`(?is)<!--.*?-->|<(?:style|script)\b.*?</(?:style|script)>`)
	tag    = regexp.MustCompile(`<[^>]*>`)
)

func withoutTags(s string) string {
	return html.UnescapeString(tag.ReplaceAllString(unseen.ReplaceAllString(s, " "), " "))
}
