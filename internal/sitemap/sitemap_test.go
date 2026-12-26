package sitemap

import (
	"strings"
	"testing"
)

func TestURL(t *testing.T) {
	for _, c := range []struct{ base, out, want string }{
		{"https://x.org/notes/", "index.html", "https://x.org/notes/"},
		{"https://x.org/notes", "a.html", "https://x.org/notes/a.html"},
		{"https://x.org/", "software/index.html", "https://x.org/software/"},
		{"https://x.org/", "c#/a b.html", "https://x.org/c%23/a%20b.html"},
	} {
		if got := URL(c.base, c.out); got != c.want {
			t.Errorf("URL(%q, %q) = %q, want %q", c.base, c.out, got, c.want)
		}
	}
}

func TestSitemap(t *testing.T) {
	got := string(Sitemap("https://x.org/", []string{"index.html", "a&b.html"}))
	want := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
<url><loc>https://x.org/</loc></url>
<url><loc>https://x.org/a&amp;b.html</loc></url>
</urlset>
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestRobots(t *testing.T) {
	if got := string(Robots("https://x.org/n")); !strings.HasSuffix(got, "Sitemap: https://x.org/n/sitemap.xml\n") || !strings.HasPrefix(got, "User-agent: *\nAllow: /\n") {
		t.Errorf("robots = %q", got)
	}
}
