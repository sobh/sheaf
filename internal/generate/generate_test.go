package generate

import (
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/tags"
)

func pg(src, title string, heads ...string) *site.Page {
	p := &site.Page{Src: src, Out: strings.TrimSuffix(src, ".md") + ".html", Title: title}
	for _, h := range heads {
		p.Headings = append(p.Headings, site.Heading{Level: 2, ID: strings.ToLower(h), Text: h})
	}
	return p
}

func TestAZ(t *testing.T) {
	pages := []*site.Page{
		pg("os/void.md", "Void", "Install"),
		pg("os/arch.md", "arch", "Install", "Setup"),
		pg("ai.md", "AI tools"),
		pg("2fa.md", "2FA"),
	}
	g := AZ(pages)
	html := string(g.Content)
	for _, want := range []string{
		`<h2 id="letter-a">A</h2>`,
		`<li><a href="ai.html">AI tools</a></li>`,
		"<li><a href=\"os/arch.html\">arch</a>\n<ul>\n<li><a href=\"os/arch.html#install\">Install</a></li>\n<li><a href=\"os/arch.html#setup\">Setup</a></li>\n</ul></li>",
		`<h2 id="other">#</h2>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if strings.Index(html, "AI tools") > strings.Index(html, ">arch<") {
		t.Error("entries not A–Z case-insensitively")
	}
	if strings.Index(html, `id="other"`) < strings.Index(html, `id="letter-v"`) {
		t.Error("# must come after the letters")
	}
	var toc []string
	for _, h := range g.Page.Headings {
		toc = append(toc, h.Text)
	}
	if strings.Join(toc, "") != "AV#" || g.Page.Out != site.AZOut {
		t.Errorf("headings %v out %s", toc, g.Page.Out)
	}
}

func TestTags(t *testing.T) {
	if Tags(nil) != nil {
		t.Error("no tags, no pages")
	}
	arch := pg("os/arch.md", "Arch")
	arch.Description = "Install <notes>"
	void := pg("os/void.md", "Void")
	arch.Meta.Tags, void.Meta.Tags = []string{"linux", "os"}, []string{"os"}
	tags.Assign([]*site.Page{arch, void}, &site.Problems{})
	got := Tags(tags.Index([]*site.Page{arch, void}))
	if len(got) != 3 || got[0].Page.Out != "tags.html" || got[1].Page.Out != "tags/linux.html" || got[2].Page.Out != "tags/os.html" {
		t.Fatalf("pages = %+v", got)
	}
	if got[0].Label != "tag index" || got[2].Label != `tag page for "os"` {
		t.Errorf("labels %q, %q", got[0].Label, got[2].Label)
	}
	if idx := string(got[0].Content); !strings.Contains(idx, `<li><a href="tags/os.html">os</a> (2)</li>`) {
		t.Errorf("index:\n%s", idx)
	}
	if os := string(got[2].Content); !strings.Contains(os, `<li><a href="../os/arch.html">Arch</a> — Install &lt;notes&gt;</li>`) {
		t.Errorf("os page:\n%s", os)
	}
}

func TestAZIDsAreUnique(t *testing.T) {
	g := AZ([]*site.Page{pg("a.md", "İstanbul"), pg("b.md", "ısı"), pg("c.md", "iron"), pg("d.md", "Ice")})
	seen := map[string]bool{}
	html := string(g.Content)
	if len(g.Page.Headings) < 2 {
		t.Fatalf("headings = %+v", g.Page.Headings)
	}
	for _, h := range g.Page.Headings {
		if seen[h.ID] {
			t.Errorf("duplicate ID %q", h.ID)
		}
		seen[h.ID] = true
		if n := strings.Count(html, `<h2 id="`+h.ID+`">`+h.Text+`</h2>`); n != 1 {
			t.Errorf("group %q with ID %q appears %d times in\n%s", h.Text, h.ID, n, html)
		}
	}
	if g.Label != "A–Z page" {
		t.Errorf("label = %q", g.Label)
	}
}

func TestUniqueID(t *testing.T) {
	used := map[string]bool{}
	got := []string{uniqueID("x", used), uniqueID("x", used), uniqueID("x", used)}
	if strings.Join(got, ",") != "x,x-2,x-3" {
		t.Errorf("got %v", got)
	}
}
