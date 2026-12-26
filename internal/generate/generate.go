// Package generate makes the pages sheaf writes itself: the A–Z page, the
// tag index and one page per tag. Each comes with its HTML content, ready
// for the theme like any page.
package generate

import (
	"bytes"
	"cmp"
	"html/template"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/tags"
)

// AZOut is the output path of the A–Z page.
const AZOut = "a-z.html"

// Page is a generated page and its content.
type Page struct {
	Page    *site.Page
	Content []byte
	Label   string // what the page is, after "sheaf's": "A–Z page"
}

type entry struct {
	Label, Href string
	Headings    []entry
}

type group struct {
	Letter, ID string
	Entries    []entry
}

var azTmpl = template.Must(template.New("az").Parse(`<h1>A–Z</h1>
{{range .}}<h2 id="{{.ID}}">{{.Letter}}</h2>
<ul class="a-z">
{{range .Entries}}<li><a href="{{.Href}}">{{.Label}}</a>{{with .Headings}}
<ul>
{{range .}}<li><a href="{{.Href}}">{{.Label}}</a></li>
{{end}}</ul>{{end}}</li>
{{end}}</ul>
{{end}}`))

// AZ lists every page A–Z by label, grouped by first letter, each with its
// second-level headings, so a reader can find anything with Ctrl+F.
func AZ(pages []*site.Page) Page {
	p := &site.Page{Out: AZOut, Title: "A–Z", Description: "Every page and heading, A–Z."}
	byLetter := map[string]*group{}
	for _, q := range pages {
		letter := initial(q.Label())
		g := byLetter[letter]
		if g == nil {
			g = &group{Letter: letter}
			byLetter[letter] = g
		}
		e := entry{Label: q.Label(), Href: site.Rel(AZOut, q.Out)}
		for _, h := range q.Headings {
			if h.Level == 2 {
				e.Headings = append(e.Headings, entry{Label: h.Text, Href: e.Href + "#" + h.ID})
			}
		}
		g.Entries = append(g.Entries, e)
	}
	var groups []group
	for _, g := range byLetter {
		slices.SortFunc(g.Entries, func(a, b entry) int {
			if c := cmp.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label)); c != 0 {
				return c
			}
			return cmp.Compare(a.Href, b.Href)
		})
		groups = append(groups, *g)
	}
	// Letters A–Z first, then "#" for labels that don't start with a letter
	slices.SortFunc(groups, func(a, b group) int {
		if (a.Letter == "#") != (b.Letter == "#") {
			if a.Letter == "#" {
				return 1
			}
			return -1
		}
		return cmp.Compare(a.Letter, b.Letter)
	})
	used := map[string]bool{}
	for i := range groups {
		groups[i].ID = uniqueID(groupID(groups[i].Letter), used)
	}
	for _, g := range groups {
		p.Headings = append(p.Headings, site.Heading{Level: 2, ID: g.ID, Text: g.Letter})
	}
	return Page{Page: p, Content: execute(azTmpl, groups), Label: "A–Z page"}
}

// initial is a label's group: its first letter, upper case, or "#".
func initial(label string) string {
	r, _ := utf8.DecodeRuneInString(label)
	if !unicode.IsLetter(r) {
		return "#"
	}
	return string(unicode.ToUpper(r))
}

// groupID is the element ID of a group, from its letter.
func groupID(letter string) string {
	if letter == "#" {
		return "other"
	}
	return "letter-" + strings.ToLower(letter)
}

// uniqueID returns id, or id-2, id-3, ... if used, and marks it used.
func uniqueID(id string, used map[string]bool) string {
	got := id
	for n := 2; used[got]; n++ {
		got = id + "-" + strconv.Itoa(n)
	}
	used[got] = true
	return got
}

type tagLink struct {
	Name, Href string
	Count      int
}

var tagIndexTmpl = template.Must(template.New("tags").Parse(`<h1>Tags</h1>
<ul class="tags">
{{range .}}<li><a href="{{.Href}}">{{.Name}}</a> ({{.Count}})</li>
{{end}}</ul>
`))

type tagPage struct {
	Name  string
	Pages []tagEntry
}

type tagEntry struct {
	Label, Href, Description string
}

var tagTmpl = template.Must(template.New("tag").Parse(`<h1>Tagged {{.Name}}</h1>
<ul class="tagged">
{{range .Pages}}<li><a href="{{.Href}}">{{.Label}}</a>{{with .Description}} — {{.}}{{end}}</li>
{{end}}</ul>
`))

// Tags makes the tag index and one page per tag. With no tags, it makes
// nothing.
func Tags(idx []tags.Tag) []Page {
	if len(idx) == 0 {
		return nil
	}
	index := &site.Page{Out: tags.IndexOut, Title: "Tags", Description: "Every tag, with its pages."}
	var links []tagLink
	out := []Page{{Page: index, Label: "tag index"}}
	for _, t := range idx {
		links = append(links, tagLink{Name: t.Name, Href: site.Rel(tags.IndexOut, tags.Out(t.Name)), Count: len(t.Pages)})
		p := &site.Page{
			Out:         tags.Out(t.Name),
			Title:       "Tagged " + t.Name,
			Description: count(len(t.Pages)) + " tagged " + t.Name + ".",
		}
		data := tagPage{Name: t.Name}
		for _, q := range t.Pages {
			data.Pages = append(data.Pages, tagEntry{Label: q.Label(), Href: site.Rel(p.Out, q.Out), Description: q.Description})
		}
		out = append(out, Page{Page: p, Content: execute(tagTmpl, data), Label: "tag page for " + strconv.Quote(t.Name)})
	}
	out[0].Content = execute(tagIndexTmpl, links)
	return out
}

// count is "1 page" or "n pages".
func count(n int) string {
	if n == 1 {
		return "1 page"
	}
	return strconv.Itoa(n) + " pages"
}

func execute(t *template.Template, data any) []byte {
	var b bytes.Buffer
	if err := t.Execute(&b, data); err != nil {
		panic(err) // the templates are fixed and their data well-formed
	}
	return b.Bytes()
}
