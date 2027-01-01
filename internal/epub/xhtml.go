package epub

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/sobh/sheaf/internal/site"
)

type maker struct {
	Book
	pages map[string]string // path in the site → file in the book
	files map[string]string // the same, for pictures; or the data: URL of one
	added []file
	err   error // the first one

	// Of the page at hand
	out        string
	properties []string
}

type file struct {
	name, kind string
	data       []byte
}

// kinds are the files that a book can have in a page.
var kinds = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".svg": "image/svg+xml", ".webp": "image/webp",
	".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".mp4": "video/mp4", ".webm": "video/webm",
}

// page is the page's HTML as XML, and what the book must say that it has.
func (m *maker) page(p Page) (body []byte, properties string, err error) {
	m.out, m.properties = p.Out, nil
	nodes, err := nethtml.ParseFragment(bytes.NewReader(p.HTML), &nethtml.Node{Type: nethtml.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return nil, "", err
	}
	var w bytes.Buffer
	for _, n := range nodes {
		m.node(&w, n)
	}
	slices.Sort(m.properties)
	return w.Bytes(), strings.Join(slices.Compact(m.properties), " "), m.err
}

var (
	// unwanted are the elements that go with all that is in them
	unwanted = map[string]bool{
		"script": true, "style": true, "template": true, "noscript": true, "link": true, "meta": true, "title": true,
		"base": true, "button": true, "select": true, "textarea": true, "dialog": true, "source": true, "track": true,
	}
	void = map[string]bool{"area": true, "br": true, "col": true, "hr": true, "img": true, "wbr": true}
	// old elements and attributes, which a book cannot have
	renamed  = map[string]string{"center": "div", "font": "span", "tt": "code", "strike": "s", "big": "span", "form": "div", "label": "span"}
	obsolete = map[string]bool{
		"align": true, "valign": true, "bgcolor": true, "border": true, "cellpadding": true, "cellspacing": true, "clear": true,
		"color": true, "face": true, "size": true, "srcset": true, "sizes": true, "loading": true, "decoding": true, "fetchpriority": true,
		"name": true, "popover": true, "popovertarget": true, "contenteditable": true, "nowrap": true, "download": true,
	}
	xmlName = regexp.MustCompile(`^[A-Za-z_][\w.-]*$`)
)

// node writes n as XML.
func (m *maker) node(w *bytes.Buffer, n *nethtml.Node) {
	switch n.Type {
	case nethtml.TextNode:
		w.WriteString(text(n.Data))
		return
	case nethtml.ElementNode:
	default:
		return // a comment
	}
	name := n.Data
	if n.Namespace != "" {
		m.foreign(w, n)
		return
	}
	if unwanted[name] || !xmlName.MatchString(name) {
		return
	}
	if n.DataAtom == 0 { // no element of HTML, such as <Tabs> of another generator
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			m.node(w, c)
		}
		return
	}
	var attrs []nethtml.Attribute
	set := func(key, value string) {
		for i := range attrs {
			if attrs[i].Key == key {
				attrs[i].Val = value
				return
			}
		}
		attrs = append(attrs, nethtml.Attribute{Key: key, Val: value})
	}
	for _, a := range n.Attr {
		switch {
		case obsolete[a.Key], strings.HasPrefix(a.Key, "data-"), strings.HasPrefix(a.Key, "on"), !xmlName.MatchString(a.Key):
		default:
			set(a.Key, a.Val)
		}
	}
	style := func(css string) { set("style", strings.TrimSuffix(css+"; "+value(n, "style"), "; ")) }
	if align := value(n, "align"); align == "center" || align == "left" || align == "right" {
		if name == "img" || name == "table" {
			align = "" // they only float there
		} else {
			style("text-align: " + align)
		}
	}

	switch name {
	case "pre":
		if !has(n, "dir") {
			set("dir", "ltr") // also in an Arabic page; the CSS of a book may not say it
		}
	case "center":
		style("text-align: center")
	case "input":
		if value(n, "type") == "checkbox" {
			mark := "☐"
			if has(n, "checked") {
				mark = "☑"
			}
			w.WriteString(mark)
		}
		return
	case "details":
		set("open", "open") // not every device can open it
	case "iframe", "embed", "object":
		from := value(n, "src") + value(n, "data")
		if to := m.link(from); to != "" {
			fmt.Fprintf(w, `<p><a href="%s">%s</a></p>`, attribute(to), text(from))
		}
		return
	case "a":
		if to, ok := find(attrs, "href"); ok {
			if to = m.link(to); to != "" {
				set("href", to)
			} else {
				attrs = slices.DeleteFunc(attrs, func(a nethtml.Attribute) bool { return a.Key == "href" || a.Key == "target" || a.Key == "rel" })
			}
		}
		if id := value(n, "name"); id != "" && !has(n, "id") {
			set("id", id)
		}
	case "img":
		src, alt := value(n, "src"), value(n, "alt")
		file := m.add(src)
		switch {
		case file != "":
			set("src", file)
			if alt == "" && n.Parent != nil && strings.Contains(value(n.Parent, "class"), "diagram") {
				alt = m.Diagram
			}
			set("alt", alt)
		case m.link(src) != "": // on another site, which a book may not ask
			fmt.Fprintf(w, `<a href="%s">%s</a>`, attribute(m.link(src)), text(either(alt, src)))
			return
		default:
			w.WriteString(text(alt))
			return
		}
	case "audio", "video":
		from := value(n, "src")
		for c := n.FirstChild; c != nil && from == ""; c = c.NextSibling {
			if c.Data == "source" {
				from = value(c, "src")
			}
		}
		file := m.add(from)
		if file == "" {
			if to := m.link(from); to != "" {
				fmt.Fprintf(w, `<a href="%s">%s</a>`, attribute(to), text(from))
			}
			return
		}
		set("src", file)
		set("controls", "controls")
		attrs = slices.DeleteFunc(attrs, func(a nethtml.Attribute) bool { return a.Key == "poster" })
	case "label":
		if n.Parent != nil && value(n.Parent, "class") == "code-tabs" {
			fmt.Fprintf(w, `<p class="tab-name">%s</p>`, text(strings.TrimSpace(content(n))))
			return
		}
		attrs = slices.DeleteFunc(attrs, func(a nethtml.Attribute) bool { return a.Key == "for" })
	}
	if to := renamed[name]; to != "" {
		name = to
	}
	w.WriteString("<" + name)
	for _, a := range attrs {
		fmt.Fprintf(w, ` %s="%s"`, a.Key, attribute(a.Val))
	}
	if void[name] {
		w.WriteString("/>")
		return
	}
	w.WriteString(">")
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		m.node(w, c)
	}
	w.WriteString("</" + name + ">")
}

// foreign writes an element of MathML or SVG.
func (m *maker) foreign(w *bytes.Buffer, n *nethtml.Node) {
	if n.Data == "script" {
		return
	}
	w.WriteString("<" + n.Data)
	if n.Parent == nil || n.Parent.Namespace != n.Namespace {
		switch n.Namespace {
		case "math":
			m.properties = append(m.properties, "mathml")
			w.WriteString(` xmlns="http://www.w3.org/1998/Math/MathML"`)
			if tex := annotation(n); tex != "" && !has(n, "alttext") {
				fmt.Fprintf(w, ` alttext="%s"`, attribute(tex))
			}
		case "svg":
			m.properties = append(m.properties, "svg")
			w.WriteString(` xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"`)
		}
	}
	for _, a := range n.Attr {
		if a.Key == "xmlns" || a.Namespace == "xmlns" || strings.HasPrefix(a.Key, "on") || !xmlName.MatchString(a.Key) {
			continue
		}
		key := a.Key
		if a.Namespace == "xlink" || a.Namespace == "xml" {
			key = a.Namespace + ":" + key
		}
		fmt.Fprintf(w, ` %s="%s"`, key, attribute(a.Val))
	}
	w.WriteString(">")
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Namespace == "" && c.Type == nethtml.ElementNode && c.Data != "style" {
			w.WriteString(text(content(c))) // HTML in a picture: only its text
			continue
		}
		m.node(w, c)
	}
	w.WriteString("</" + n.Data + ">")
}

// link is where href leads from the page at hand; "" when it leads to what the
// book does not have.
func (m *maker) link(href string) string {
	if strings.HasPrefix(href, "#") {
		if href == "#" {
			return ""
		}
		return href
	}
	local, ok := site.Local(href, m.out)
	if !ok {
		if strings.HasPrefix(href, "data:") || strings.HasPrefix(href, "javascript:") || strings.HasPrefix(href, "file:") {
			return ""
		}
		return strings.TrimSpace(href)
	}
	_, fragment, found := strings.Cut(href, "#")
	if found {
		fragment = "#" + fragment
	}
	if page := m.pages[m.Page(local)]; page != "" {
		return page + fragment
	}
	if m.URL != "" {
		return m.URL + site.Escape(local) + fragment
	}
	return ""
}

// add puts the file that src names into the book, and returns its name there; ""
// when it cannot be in it.
func (m *maker) add(src string) string {
	key := src
	var data []byte
	var kind string
	if rest, ok := strings.CutPrefix(src, "data:"); ok {
		head, encoded, _ := strings.Cut(rest, ",")
		var base64ed bool
		if kind, base64ed = strings.CutSuffix(head, ";base64"); !base64ed {
			return ""
		}
		var err error
		if data, err = base64.StdEncoding.DecodeString(encoded); err != nil {
			return ""
		}
	} else {
		local, ok := site.Local(src, m.out)
		if !ok {
			return ""
		}
		key = local
		if m.files[key] == "" {
			var err error
			if data, err = m.Read(local); err != nil && m.err == nil {
				m.err = err
			}
		}
		kind = kinds[extension(local)]
		if kind == "" {
			kind, _, _ = strings.Cut(http.DetectContentType(data), ";")
		}
	}
	if name := m.files[key]; name != "" {
		return name
	}
	end := ""
	for e, k := range kinds {
		if k == kind && (end == "" || e < end) {
			end = e
		}
	}
	if data == nil || end == "" {
		return ""
	}
	if end == ".svg" {
		data = plainSVG(data)
	}
	name := fmt.Sprintf("f%d%s", len(m.added)+1, end)
	m.added = append(m.added, file{name, kind, data})
	m.files[key] = name
	return name
}

var (
	variable = regexp.MustCompile(`(--[\w-]+)\s*:\s*([^;}]+)`)
	use      = regexp.MustCompile(`var\(\s*(--[\w-]+)\s*\)`)
	dark     = regexp.MustCompile(`@media\s*\(prefers-color-scheme:\s*dark\)\s*\{(?:[^{}]|\{[^{}]*\})*\}`)
)

// plainSVG puts the values of a picture's CSS variables, in light mode, in their
// places: many devices know no variables and would paint those parts black.
func plainSVG(data []byte) []byte {
	if !bytes.Contains(data, []byte("var(--")) {
		return data
	}
	data = dark.ReplaceAll(data, nil)
	values := map[string][]byte{}
	for _, v := range variable.FindAllSubmatch(data, -1) {
		if values[string(v[1])] == nil {
			values[string(v[1])] = bytes.TrimSpace(v[2])
		}
	}
	return use.ReplaceAllFunc(data, func(s []byte) []byte {
		if v := values[string(use.FindSubmatch(s)[1])]; v != nil {
			return v
		}
		return s
	})
}

func value(n *nethtml.Node, key string) string {
	v, _ := find(n.Attr, key)
	return v
}

func has(n *nethtml.Node, key string) bool {
	_, ok := find(n.Attr, key)
	return ok
}

func find(attrs []nethtml.Attribute, key string) (string, bool) {
	for _, a := range attrs {
		if a.Key == key && a.Namespace == "" {
			return a.Val, true
		}
	}
	return "", false
}

func either(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func content(n *nethtml.Node) string {
	if n.Type == nethtml.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(content(c))
	}
	return b.String()
}

// annotation is the TeX that pandoc keeps in its MathML.
func annotation(n *nethtml.Node) string {
	if n.Data == "annotation" && value(n, "encoding") == "application/x-tex" {
		return content(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if tex := annotation(c); tex != "" {
			return tex
		}
	}
	return ""
}
