// Package single puts a built site into one HTML file, which needs no other:
// every page is a part of it, and pictures, styles and scripts are in it.
package single

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	nethtml "golang.org/x/net/html"

	"github.com/sobh/sheaf/internal/site"
)

var (
	//go:embed single.css
	style string
	//go:embed single.js
	script string
)

// Mark is at the start of each file, to know those that sheaf made.
const Mark = "<!-- made by sheaf export -->"

// Here is where the pages go in the file around them.
const Here = "<!-- the pages -->"

// Page is a page of the site.
type Page struct {
	Out       string // its path in the site
	Title     string // of the window
	HTML      []byte // its <main> and <aside>
	Generated bool   // by sheaf, such as the tags

	// When they are not those of the site
	Language, Direction string
}

// Site is what goes into the file.
type Site struct {
	Around []byte // the HTML around the pages, with Here
	Out    string // where that would be in the site
	Pages  []Page // the first one shows first
	Index  []byte // the script with the index of the search; nil for none

	// ID is the name of the page at a path of the site, in an address in the
	// file; "" when the file does not have it
	ID func(out string) string
	// Read returns the file at a path of the site; nil when there is none
	Read func(out string) ([]byte, error)
	// URL is where the site is published, for links to pages that are not in the
	// file; "" when unknown
	URL string
}

// Make returns the file.
func Make(s Site) ([]byte, error) {
	m := maker{Site: s, data: map[string]string{}}
	var pages bytes.Buffer
	for _, p := range s.Pages {
		fmt.Fprintf(&pages, `<sheaf-page data-title="%s"`, html.EscapeString(p.Title))
		if p.Generated {
			pages.WriteString(" data-generated")
		}
		if p.Language != "" {
			fmt.Fprintf(&pages, ` lang="%s" dir="%s"`, html.EscapeString(p.Language), p.Direction)
		}
		pages.WriteString(">\n")
		m.html(&pages, p.HTML, p.Out, s.ID(p.Out))
		pages.WriteString("</sheaf-page>\n")
	}
	if s.Index != nil {
		fmt.Fprintf(&pages, "<script>%s</script>\n", s.Index) // JSON of Go has no "<"
	}
	fmt.Fprintf(&pages, "<script>%s</script>\n", script)

	var around, out bytes.Buffer
	m.html(&around, s.Around, s.Out, "")
	if m.err != nil {
		return nil, m.err
	}
	before, after, _ := bytes.Cut(around.Bytes(), []byte(Here))
	doctype, rest, ok := bytes.Cut(before, []byte("\n"))
	if !ok {
		doctype, rest = nil, before
	}
	out.Write(doctype)
	out.WriteString("\n" + Mark + "\n")
	// Last, as it changes the layout of the styles before it
	out.Write(bytes.Replace(rest, []byte("</head>"), []byte("<style>@layer sheaf {\n"+style+"}</style>\n</head>"), 1))
	out.Write(pages.Bytes())
	out.Write(after)
	return out.Bytes(), nil
}

type maker struct {
	Site
	data map[string]string // path in the site → data: URL
	err  error             // the first one
}

// names are attributes with an ID, or a list of them, of the same page.
var names = map[string]bool{
	"id": true, "for": true, "list": true, "headers": true, "popovertarget": true,
	"aria-labelledby": true, "aria-describedby": true, "aria-controls": true, "aria-owns": true,
}

// html writes src, the HTML of the page at out, so that it works in the file. id
// is the page's, which its own IDs get in front of them; "" leaves them.
func (m *maker) html(w *bytes.Buffer, src []byte, out, id string) {
	z := nethtml.NewTokenizer(bytes.NewReader(src))
	svg := 0          // how deep in <svg>, whose IDs are its own
	top := id != ""   // the page's <main> is not there yet
	inside := ""      // "style" or "script", for the text in it
	replaced := false // the script came from a file: what was in it goes
	for {
		kind := z.Next()
		if kind == nethtml.ErrorToken {
			return // the end, as src is in memory
		}
		raw := append([]byte(nil), z.Raw()...)
		switch kind {
		case nethtml.TextToken:
			switch {
			case inside == "style":
				w.WriteString(m.styles(string(raw), out))
			case !replaced:
				w.Write(raw)
			}
			continue
		case nethtml.EndTagToken:
			name, _ := z.TagName()
			if string(name) == "svg" && svg > 0 {
				svg--
			}
			inside, replaced = "", false
			w.Write(raw)
			continue
		case nethtml.StartTagToken, nethtml.SelfClosingTagToken:
		default:
			w.Write(raw)
			continue
		}
		t := z.Token()
		if t.Data == "svg" && kind == nethtml.StartTagToken {
			svg++
			if svg == 1 { // the diagram may itself have a name to jump to
				w.Write(raw)
				continue
			}
		}
		if svg > 0 {
			w.Write(raw)
			continue
		}
		if kind == nethtml.StartTagToken && (t.Data == "style" || t.Data == "script") {
			inside = t.Data
		}
		if t.Data == "link" && strings.EqualFold(attribute(t, "rel"), "stylesheet") {
			if file, ok := site.Local(attribute(t, "href"), out); ok {
				if css := m.read(file); css != nil {
					fmt.Fprintf(w, "<style>%s</style>", m.css(string(css), file))
					continue
				}
			}
		}
		if t.Data == "script" {
			if file, ok := site.Local(attribute(t, "src"), out); ok {
				if js := m.read(file); js != nil {
					t.Attr = without(t.Attr, "src", "defer", "async")
					w.WriteString(t.String())
					w.WriteString(closing.ReplaceAllString(string(js), `<\$1`))
					replaced = true
					continue
				}
			}
		}
		changed := false
		if top && t.Data == "main" {
			top, changed = false, true
			t.Attr = append(without(t.Attr, "id"), nethtml.Attribute{Key: "id", Val: id})
		} else {
			changed = m.attributes(&t, out, id)
		}
		if changed {
			w.WriteString(t.String())
		} else {
			w.Write(raw)
		}
	}
}

// attributes changes those of t that name something, and reports whether any did.
func (m *maker) attributes(t *nethtml.Token, out, id string) bool {
	changed := false
	var download string
	var kept []nethtml.Attribute
	for _, a := range t.Attr {
		old := a.Val
		group := a.Key == "name" && (t.Data == "a" || t.Data == "details" || t.Data == "input" && attribute(*t, "type") == "radio")
		switch {
		case id != "" && (names[a.Key] || group):
			ids := strings.Fields(a.Val)
			for i := range ids {
				ids[i] = id + ":" + ids[i]
			}
			a.Val = strings.Join(ids, " ")
		case a.Key == "href" && (t.Data == "a" || t.Data == "area"):
			var ok bool
			if a.Val, download, ok = m.link(a.Val, out, id); !ok {
				changed = true
				continue // a page that the file does not have
			}
		case a.Key == "src" || a.Key == "poster" || a.Key == "href" && t.Data == "link" || a.Key == "data" && t.Data == "object":
			a.Val = m.embed(a.Val, out)
		case a.Key == "srcset":
			a.Val = source.ReplaceAllStringFunc(a.Val, func(s string) string { return m.embed(s, out) })
		case a.Key == "style":
			a.Val = m.css(a.Val, out)
		}
		changed = changed || a.Val != old
		kept = append(kept, a)
	}
	t.Attr = kept
	if download != "" && attribute(*t, "download") == "" {
		t.Attr = append(without(t.Attr, "download"), nethtml.Attribute{Key: "download", Val: download})
	}
	return changed
}

// source is an address in srcset, which a space or the end follows.
var source = regexp.MustCompile(`[^\s,]\S*[^\s,]`)

// link is where href, in the page at out, leads in the file. A file that is not a
// page is in the link, for a browser to save under the name download. It is not ok
// when it leads to a page that the file does not have.
func (m *maker) link(href, out, id string) (to, download string, ok bool) {
	if strings.HasPrefix(href, "#") {
		if id == "" {
			return href, "", true
		}
		return address(id, href[1:]), "", true
	}
	file, local := site.Local(href, out)
	if !local {
		return href, "", true
	}
	_, fragment, _ := strings.Cut(href, "#")
	if page := m.ID(file); page != "" {
		return address(page, fragment), "", true
	}
	data, err := m.Read(file)
	switch {
	case err != nil:
		m.fail(err)
	case data == nil:
		return href, "", true
	case path.Ext(file) != ".html":
		return m.embed(href, out), path.Base(file), true
	case m.URL != "":
		to = m.URL + site.Escape(file)
		if fragment != "" {
			to += "#" + fragment
		}
		return to, "", true
	}
	return "", "", false
}

// Address is the link to the page id in the file.
func Address(id string) string { return address(id, "") }

// address leads to the page id, or to a heading in it. fragment is as in a URL.
func address(id, fragment string) string {
	to := "#" + (&url.URL{Fragment: id}).EscapedFragment()
	if fragment != "" {
		to += ":" + fragment
	}
	return to
}

// embed is ref with what it names in it, or ref itself when that is not a file of
// the site.
func (m *maker) embed(ref, out string) string {
	file, ok := site.Local(ref, out)
	if !ok {
		return ref
	}
	if m.data[file] == "" {
		data := m.read(file)
		if data == nil {
			return ref
		}
		if path.Ext(file) == ".css" {
			data = []byte(m.css(string(data), file))
		}
		kind := mime.TypeByExtension(path.Ext(file))
		if kind == "" {
			kind = http.DetectContentType(data)
		}
		m.data[file] = "data:" + strings.ReplaceAll(kind, " ", "") + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	if _, part, ok := strings.Cut(ref, "#"); ok {
		return m.data[file] + "#" + part // a part of an SVG
	}
	return m.data[file]
}

func (m *maker) read(file string) []byte {
	data, err := m.Read(file)
	if err != nil {
		m.fail(err)
	}
	return data
}

func (m *maker) fail(err error) {
	if m.err == nil {
		m.err = err
	}
}

var (
	// closing would end a <style> or <script> early
	closing = regexp.MustCompile(`(?i)<(/(?:style|script)|!--)`)
	// inLayer is how page.html loads a style
	inLayer = regexp.MustCompile(`^\s*@import url\("([^"]+)"\) layer\(([\w.-]+)\);\s*$`)
	// comment also finds texts, as they can have what looks like one
	comment = regexp.MustCompile(`(?s)/\*.*?\*/|"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'`)
	font    = regexp.MustCompile(`(?s)@font-face\s*\{[^}]*\}\n?`)
	family  = regexp.MustCompile(`font-family:\s*["']?([^"';]+)`)
	// address in CSS, or a text, which has none
	inCSS = regexp.MustCompile(`url\(\s*(?:"([^"]*)"|'([^']*)'|([^\s"')]*))\s*\)|@import\s+(?:"([^"]*)"|'([^']*)')|"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'`)
	// bars is what is in <sheaf-page> here; it counts as much as body does
	bars = regexp.MustCompile(`\bbody\s*>\s*(aside|main)\b`)
)

// styles is the text of a <style> in the page at out.
func (m *maker) styles(css, out string) string {
	if load := inLayer.FindStringSubmatch(css); load != nil {
		if file, ok := site.Local(html.UnescapeString(load[1]), out); ok {
			if data := m.read(file); data != nil {
				return "@layer " + load[2] + " {\n" + m.css(string(data), file) + "}"
			}
		}
	}
	return m.css(css, out)
}

// css is the stylesheet at file with what it names in it.
func (m *maker) css(css, file string) string {
	css = withoutComments(css)
	// Fonts are large, and the ones for equations are only to choose from
	rest := font.ReplaceAllString(css, "")
	css = font.ReplaceAllStringFunc(css, func(rule string) string {
		if name := family.FindStringSubmatch(rule); name != nil && !strings.Contains(rest+m.custom(), strings.TrimSpace(name[1])) {
			return ""
		}
		return rule
	})
	css = bars.ReplaceAllString(css, ":is(body, sheaf-page) > $1")
	css = inCSS.ReplaceAllStringFunc(css, func(s string) string {
		part := inCSS.FindStringSubmatch(s)
		ref := part[1] + part[2] + part[3]
		if load := part[4] + part[5]; load != "" {
			return `@import url("` + m.embed(load, file) + `")`
		}
		if ref == "" || strings.HasPrefix(ref, "data:") {
			return s
		}
		if to := m.embed(ref, file); to != ref {
			return `url("` + to + `")`
		}
		return s
	})
	return closing.ReplaceAllString(css, `<\$1`)
}

// custom is the site's own CSS, which can choose a font of sheaf.
func (m *maker) custom() string {
	data := m.read("custom.css")
	return withoutComments(string(data))
}

func withoutComments(css string) string {
	return comment.ReplaceAllStringFunc(css, func(s string) string {
		if strings.HasPrefix(s, "/*") {
			return ""
		}
		return s
	})
}

func attribute(t nethtml.Token, name string) string {
	for _, a := range t.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func without(list []nethtml.Attribute, names ...string) []nethtml.Attribute {
	var kept []nethtml.Attribute
	for _, a := range list {
		keep := true
		for _, name := range names {
			keep = keep && a.Key != name
		}
		if keep {
			kept = append(kept, a)
		}
	}
	return kept
}
