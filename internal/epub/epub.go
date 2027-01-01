// Package epub puts a site into a book for devices that show EPUB 3, such as a
// Kindle.
package epub

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"html"
	"io"
	"path"
	"strings"
	"time"
)

// Page is a page of the site.
type Page struct {
	Out   string // its path in the site
	Title string
	HTML  []byte // what the writer wrote, without the bars of the site

	// When they are not those of the book
	Language, Direction string
}

// Entry is a line of the contents.
type Entry struct {
	Title    string
	Out      string // the page's path in the site; "" for a folder without one
	Children []Entry
}

// Book is what goes into the file.
type Book struct {
	Title, Language, Direction string
	Pages                      []Page
	Contents                   []Entry
	Style                      []byte // CSS

	ContentsTitle string // "Contents", in the book's language
	Diagram       string // what a diagram is called, for readers who cannot see it

	// Page is the path of the page that a link to out leads to; "" when the book
	// does not have it
	Page func(out string) string
	// Read returns the file at a path of the site; nil when there is none
	Read func(out string) ([]byte, error)
	// URL is where the site is published, for links to what is not in the book; ""
	// when unknown
	URL string
}

const (
	generator = `<meta name="generator" content="sheaf export"/>`
	opf       = "book/book.opf"
)

// Made reports whether data is a book that sheaf made.
func Made(data []byte) bool {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	f, err := r.Open(opf)
	if err != nil {
		return false
	}
	defer f.Close()
	text, err := io.ReadAll(f)
	return err == nil && bytes.Contains(text, []byte(generator))
}

// Make returns the file. Its names are short and plain, whatever those of the
// site are, as some devices know no others.
func Make(b Book) ([]byte, error) {
	m := &maker{Book: b, pages: map[string]string{}, files: map[string]string{}}
	for i, p := range b.Pages {
		m.pages[p.Out] = fmt.Sprintf("p%d.xhtml", i+1)
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	// First and not compressed, so that it is at a fixed place
	if w, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store}); err != nil {
		return nil, err
	} else if _, err := io.WriteString(w, "application/epub+zip"); err != nil {
		return nil, err
	}
	add := func(name string, data []byte) error {
		w, err := z.Create(name)
		if err == nil {
			_, err = w.Write(data)
		}
		return err
	}
	if err := add("META-INF/container.xml", []byte(`<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
<rootfiles><rootfile full-path="`+opf+`" media-type="application/oebps-package+xml"/></rootfiles>
</container>
`)); err != nil {
		return nil, err
	}

	var manifest, spine strings.Builder
	for i, p := range b.Pages {
		body, properties, err := m.page(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Out, err)
		}
		language, direction := p.Language, p.Direction
		if language == "" {
			language, direction = b.Language, b.Direction
		}
		name := m.pages[p.Out]
		if err := add("book/"+name, document(p.Title, language, direction, body)); err != nil {
			return nil, err
		}
		if properties != "" {
			properties = ` properties="` + properties + `"`
		}
		fmt.Fprintf(&manifest, `<item id="p%d" href="%s" media-type="application/xhtml+xml"%s/>`+"\n", i+1, name, properties)
		fmt.Fprintf(&spine, `<itemref idref="p%d"/>`+"\n", i+1)
	}
	for i, f := range m.added {
		if err := add("book/"+f.name, f.data); err != nil {
			return nil, err
		}
		fmt.Fprintf(&manifest, `<item id="f%d" href="%s" media-type="%s"/>`+"\n", i+1, f.name, f.kind)
	}

	var contents strings.Builder
	m.list(&contents, b.Contents)
	nav := `<nav epub:type="toc" id="toc">` + "\n<h1>" + text(b.ContentsTitle) + "</h1>\n" + contents.String() + "</nav>\n"
	direction := ""
	if b.Direction == "rtl" {
		direction = ` page-progression-direction="rtl"`
	}
	id := identifier(b)
	for _, f := range []struct{ name, data string }{
		{"book/style.css", string(b.Style)},
		{"book/nav.xhtml", string(document(b.ContentsTitle, b.Language, b.Direction, []byte(nav)))},
		{"book/toc.ncx", m.ncx(id)}, // the contents for old devices
		{opf, `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id" xml:lang="` + attribute(b.Language) + `">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:identifier id="id">` + id + `</dc:identifier>
<dc:title>` + text(b.Title) + `</dc:title>
<dc:language>` + text(b.Language) + `</dc:language>
<meta property="dcterms:modified">` + time.Now().UTC().Format("2006-01-02T15:04:05Z") + `</meta>
` + generator + `
</metadata>
<manifest>
<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
<item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>
<item id="style" href="style.css" media-type="text/css"/>
` + manifest.String() + `</manifest>
<spine toc="ncx"` + direction + `>
<itemref idref="nav"/>
` + spine.String() + `</spine>
</package>
`},
	} {
		if err := add(f.name, []byte(f.data)); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// identifier is the same each time, so that a device replaces the book.
func identifier(b Book) string {
	name := b.URL
	if name == "" {
		name = b.Title
	}
	h := sha256.Sum256([]byte("sheaf\n" + name + "\n" + b.Language))
	h[6], h[8] = h[6]&0x0f|0x80, h[8]&0x3f|0x80 // a UUID of its own kind
	return fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", h[:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

func document(title, language, direction string, body []byte) []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" lang="` + attribute(language) + `" xml:lang="` + attribute(language) + `" dir="` + direction + `">
<head>
<title>` + text(title) + `</title>
<link rel="stylesheet" type="text/css" href="style.css"/>
</head>
<body>
` + string(body) + `</body>
</html>
`)
}

func (m *maker) list(w *strings.Builder, entries []Entry) {
	w.WriteString("<ol>\n")
	for _, e := range entries {
		if name := m.pages[e.Out]; name != "" {
			fmt.Fprintf(w, `<li><a href="%s">%s</a>`, name, text(e.Title))
		} else {
			fmt.Fprintf(w, `<li><span>%s</span>`, text(e.Title))
		}
		if len(e.Children) > 0 {
			w.WriteString("\n")
			m.list(w, e.Children)
		}
		w.WriteString("</li>\n")
	}
	w.WriteString("</ol>\n")
}

func (m *maker) ncx(id string) string {
	var points strings.Builder
	n, deepest := 0, 1
	var first func(e Entry) string
	first = func(e Entry) string {
		name := m.pages[e.Out]
		for i := 0; name == "" && i < len(e.Children); i++ {
			name = first(e.Children[i])
		}
		return name
	}
	var walk func(entries []Entry, depth int)
	walk = func(entries []Entry, depth int) {
		deepest = max(deepest, depth)
		for _, e := range entries {
			n++
			fmt.Fprintf(&points, `<navPoint id="n%d"><navLabel><text>%s</text></navLabel><content src="%s"/>`+"\n", n, text(e.Title), first(e))
			if len(e.Children) > 0 {
				walk(e.Children, depth+1)
			}
			points.WriteString("</navPoint>\n")
		}
	}
	walk(m.Contents, 1)
	return `<?xml version="1.0" encoding="UTF-8"?>
<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1" xml:lang="` + attribute(m.Language) + `">
<head>
<meta name="dtb:uid" content="` + id + `"/>
<meta name="dtb:depth" content="` + fmt.Sprint(deepest) + `"/>
</head>
<docTitle><text>` + text(m.Title) + `</text></docTitle>
<navMap>
` + points.String() + `</navMap>
</ncx>
`
}

// text is s for XML, without the characters that XML cannot have.
func text(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' && r != '\n' && r != '\t' || r == 0xFFFE || r == 0xFFFF {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, "�"))
	return html.EscapeString(s)
}

func attribute(s string) string { return strings.ReplaceAll(text(s), "\n", "&#10;") }

func extension(name string) string { return strings.ToLower(path.Ext(name)) }
