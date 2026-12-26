// Package sitemap writes sitemap.xml and robots.txt for a site published at
// a known address.
package sitemap

import (
	"bytes"
	"encoding/xml"
	"net/url"
	"strings"
)

// URL joins the site's address and an output path ("index.html" is the
// address itself, a folder's "x/index.html" is "x/").
func URL(base, out string) string {
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	switch {
	case out == "index.html":
		out = ""
	case strings.HasSuffix(out, "/index.html"):
		out = strings.TrimSuffix(out, "index.html")
	}
	return base + escapePath(out)
}

// escapePath percent-escapes each segment of a slash path.
func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return strings.Join(parts, "/")
}

// Sitemap lists the output pages, in the order given, at base.
func Sitemap(base string, outs []string) []byte {
	var b bytes.Buffer
	b.WriteString(xml.Header)
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, out := range outs {
		b.WriteString("<url><loc>")
		_ = xml.EscapeText(&b, []byte(URL(base, out)))
		b.WriteString("</loc></url>\n")
	}
	b.WriteString("</urlset>\n")
	return b.Bytes()
}

// Robots allows everything and points to the sitemap.
func Robots(base string) []byte {
	return []byte("User-agent: *\nAllow: /\n\nSitemap: " + URL(base, "sitemap.xml") + "\n")
}
