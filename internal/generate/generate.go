// Package generate makes the pages sheaf writes itself: the A–Z page, the
// tag index and one page per tag. Each comes with its HTML content, ready
// for the theme like any page.
package generate

import (
	"bytes"
	"cmp"
	"html/template"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/tags"
	"github.com/sobh/sheaf/internal/words"
)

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

var azTmpl = template.Must(template.New("az").Parse(`<h1>{{.Title}}</h1>
{{range .Groups}}<h2 id="{{.ID}}">{{.Letter}}</h2>
<ul class="a-z">
{{range .Entries}}<li><a href="{{.Href}}">{{.Label}}</a>{{with .Headings}}
<ul>
{{range .}}<li><a href="{{.Href}}">{{.Label}}</a></li>
{{end}}</ul>{{end}}</li>
{{end}}</ul>
{{end}}`))

// AZ lists every page A–Z by label, grouped by first letter, each with its
// second-level headings, so a reader can find anything with Ctrl+F. dir is the
// folder in the output of a translation, or "".
func AZ(pages []*site.Page, w *words.Words, dir string) Page {
	p := &site.Page{Out: path.Join(dir, site.AZOut), Title: w.T("A–Z"), Description: w.T("Every page and heading, A–Z.")}
	byLetter := map[string]*group{}
	for _, q := range pages {
		letter := initial(q.Label())
		g := byLetter[letter]
		if g == nil {
			g = &group{Letter: letter}
			byLetter[letter] = g
		}
		e := entry{Label: q.Label(), Href: site.Rel(p.Out, q.Out)}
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
			if c := site.CompareLabels(a.Label, b.Label); c != 0 {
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
	return Page{Page: p, Content: execute(azTmpl, struct {
		Title  string
		Groups []group
	}{p.Title, groups}), Label: "A–Z page"}
}

// initial is a label's group: its first letter, upper case, or "#". An emoji in
// front does not count.
func initial(label string) string {
	r, _ := utf8.DecodeRuneInString(site.SortKey(label))
	if !unicode.IsLetter(r) {
		return "#"
	}
	if strings.ContainsRune("أإآٱ", r) { // one letter, as in a dictionary
		r = 'ا'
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

var tagIndexTmpl = template.Must(template.New("tags").Parse(`<h1>{{.Title}}</h1>
<input class="tag-filter" type="search" placeholder="{{.Filter}}" aria-label="{{.Filter}}" autocomplete="off" hidden>
<ul class="all-tags">
{{range .Tags}}<li><a href="{{.Href}}">{{.Name}} <span class="count">{{.Count}}</span></a></li>
{{end}}</ul>
<p class="no-tags" role="status" hidden>{{.None}}</p>
`))

type tagIndex struct {
	Title, Filter, None string
	Tags                []tagLink
}

type tagPage struct {
	Title string
	Pages []tagEntry
}

type tagEntry struct {
	Label, Href, Description string
}

var tagTmpl = template.Must(template.New("tag").Parse(`<h1>{{.Title}}</h1>
<ul class="tagged">
{{range .Pages}}<li><a href="{{.Href}}">{{.Label}}</a>{{with .Description}} — {{.}}{{end}}</li>
{{end}}</ul>
`))

// Tags makes the tag index and one page per tag. With no tags, it makes
// nothing.
func Tags(idx []tags.Tag, w *words.Words, dir string) []Page {
	if len(idx) == 0 {
		return nil
	}
	index := &site.Page{Out: path.Join(dir, site.TagIndexOut), Title: w.T("Tags"), Description: w.T("Every tag, with its pages.")}
	var links []tagLink
	out := []Page{{Page: index, Label: "tag index"}}
	for _, t := range idx {
		links = append(links, tagLink{Name: t.Name, Href: site.Rel(site.TagIndexOut, tags.Out(t.Name)), Count: len(t.Pages)})
		count := "{n} pages tagged {tag}."
		if len(t.Pages) == 1 {
			count = "1 page tagged {tag}."
		}
		p := &site.Page{
			Out:         path.Join(dir, tags.Out(t.Name)),
			Title:       w.T("Tagged {tag}", "tag", t.Name),
			Description: w.T(count, "n", strconv.Itoa(len(t.Pages)), "tag", t.Name),
		}
		data := tagPage{Title: p.Title}
		for _, q := range t.Pages {
			data.Pages = append(data.Pages, tagEntry{Label: q.Label(), Href: site.Rel(p.Out, q.Out), Description: q.Description})
		}
		out = append(out, Page{Page: p, Content: execute(tagTmpl, data), Label: "tag page for " + strconv.Quote(t.Name)})
	}
	out[0].Content = execute(tagIndexTmpl, tagIndex{index.Title, w.T("Filter tags"), w.T("No tag has this in its name."), links})
	return out
}

func execute(t *template.Template, data any) []byte {
	var b bytes.Buffer
	if err := t.Execute(&b, data); err != nil {
		panic(err) // the templates are fixed and their data well-formed
	}
	return b.Bytes()
}
