package links

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

// fixture parses pages given as Src → Markdown, with root as the folder for
// linked files.
func fixture(t *testing.T, root string, files map[string]string) (*Resolver, map[string]*site.Page) {
	t.Helper()
	md := markdown.New()
	var pages []*site.Page
	bySrc := map[string]*site.Page{}
	for src, body := range files {
		p := &site.Page{Src: src, Out: strings.TrimSuffix(src, ".md") + ".html", Body: []byte(body), BodyLine: 1}
		markdown.Parse(md, p)
		pages = append(pages, p)
		bySrc[src] = p
	}
	return New(root, pages), bySrc
}

func dests(p *site.Page) []string {
	var out []string
	_ = ast.Walk(p.Doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		switch l := n.(type) {
		case *ast.Link:
			if entering {
				out = append(out, string(l.Destination))
			}
		case *ast.Image:
			if entering {
				out = append(out, string(l.Destination))
			}
		}
		return ast.WalkContinue, nil
	})
	return out
}

func TestRewritesPageLinks(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{
		"index.md":                "# Home\n",
		"general/index.md":        "# General\n",
		"general/vpn.md":          "# VPN\n\n## Setup\n",
		"mobile/index.md":         "# Mobile\n",
		"mobile/android/index.md": "# Android\n",
		"general/guide.md": "# Guide\n\n" +
			"[a](vpn.md) [b](/general/vpn) [c](./vpn.md#setup) [d](../mobile/android/) " +
			"[e](/) [f](https://example.com) [g](#guide) [h](..)\n",
	})
	var ps site.Problems
	r.Page(pages["general/guide.md"], &ps)
	if len(ps.List) != 0 {
		t.Fatalf("problems: %v", ps.List)
	}
	got := strings.Join(dests(pages["general/guide.md"]), " ")
	want := "vpn.html vpn.html vpn.html#setup ../mobile/android/index.html ../index.html https://example.com #guide ../index.html"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if b := pages["general/vpn.md"].Backlinks; len(b) != 1 || b[0].Src != "general/guide.md" {
		t.Errorf("backlinks of vpn = %v, want guide once", b)
	}
}

func TestBrokenLinksAndAnchors(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{
		"a.md": "# A\n\n## Real\n",
		"b.md": "# B\n\n[x](void.md)\n\n[y](a.md#nope)\n\n[z](#missing) [ok](#b)\n",
	})
	var ps site.Problems
	r.Page(pages["b.md"], &ps)
	var got []string
	for _, p := range ps.Sorted() {
		got = append(got, p.String())
	}
	want := []string{
		"b.md:3: link to void.md: no such page",
		"b.md:5: link to a.md#nope: no heading #nope in a.md",
		"b.md:7: link to #missing: no heading with that ID",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestLinkedFilesAreAssets(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "images"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "images", "logo.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, pages := fixture(t, root, map[string]string{
		"docs/a.md": "# A\n\n![logo](../images/logo.svg)\n",
	})
	var ps site.Problems
	r.Page(pages["docs/a.md"], &ps)
	if len(ps.List) != 0 {
		t.Fatal(ps.List)
	}
	if got := dests(pages["docs/a.md"]); len(got) != 1 || got[0] != "../images/logo.svg" {
		t.Errorf("dest = %v", got)
	}
	if !r.Assets["images/logo.svg"] {
		t.Errorf("assets = %v", r.Assets)
	}
}

func TestOutsideRootWarns(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{"a.md": "# A\n\n[up](../../x.md)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	if len(ps.List) != 1 || !ps.List[0].Warning || ps.Errors() != 0 {
		t.Errorf("problems = %+v", ps.List)
	}
	if got := dests(pages["a.md"]); got[0] != "../../x.md" {
		t.Errorf("dest = %v, want unchanged", got)
	}
}

func TestLineAccountsForFrontMatter(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{"a.md": "# A\n\n[x](nope.md)\n"})
	pages["a.md"].BodyLine = 5 // as if four lines of front matter came first
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	if len(ps.List) != 1 || ps.List[0].Line != 7 {
		t.Errorf("problems = %+v, want line 7", ps.List)
	}
}

func TestMarkdownFileThatIsNotAPageIsBroken(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "draft.md"), []byte("---\ndraft: true\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, pages := fixture(t, root, map[string]string{"a.md": "# A\n\n[d](draft.md)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	if ps.Errors() != 1 || len(r.Assets) != 0 {
		t.Errorf("problems=%v assets=%v", ps.List, r.Assets)
	}
}
