package links

import (
	"os"
	"path/filepath"
	"sort"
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
	md := markdown.New(false, false)
	var pages []*site.Page
	bySrc := map[string]*site.Page{}
	srcs := make([]string, 0, len(files))
	for src := range files {
		srcs = append(srcs, src)
	}
	sort.Strings(srcs)
	for _, src := range srcs {
		body := files[src]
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

func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func msgs(ps *site.Problems) []string {
	var out []string
	for _, p := range ps.List {
		out = append(out, p.String())
	}
	return out
}

func TestInvalidURLIsReported(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{"a.md": "# A\n\n[x](%zz.md)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	if ps.Errors() != 1 || !strings.Contains(ps.List[0].Msg, "link to %zz.md: invalid URL:") {
		t.Fatalf("problems = %v", msgs(&ps))
	}
	if got := dests(pages["a.md"]); got[0] != "%zz.md" {
		t.Errorf("dest = %v, want unchanged", got)
	}
}

func TestQueryIsKept(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "img/p.png", "x")
	r, pages := fixture(t, root, map[string]string{
		"a.md": "# A\n\n## S\n\n[x](a.md?x=1#s) [y](img/p.png?v=2)\n",
	})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	got := strings.Join(dests(pages["a.md"]), " ")
	// the heading is "S" so #s resolves
	if got != "a.html?x=1#s img/p.png?v=2" || len(ps.List) != 0 {
		t.Errorf("got %q problems %v", got, msgs(&ps))
	}
	if !r.Assets["img/p.png"] {
		t.Errorf("assets = %v", r.Assets)
	}
}

func TestUppercaseMDIsNotAnAsset(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "R.MD", "x")
	r, pages := fixture(t, root, map[string]string{"a.md": "# A\n\n[r](R.MD)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	if ps.Errors() != 1 || len(r.Assets) != 0 {
		t.Errorf("problems=%v assets=%v", msgs(&ps), r.Assets)
	}
}

func TestSymlinkOutsideRootIsNotCopied(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("s"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "leak.txt")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	r, pages := fixture(t, root, map[string]string{"a.md": "# A\n\n[l](leak.txt)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	want := "a.md:3: warning: link to leak.txt: not copied (outside the root or hidden), left as written"
	if len(ps.List) != 1 || ps.List[0].String() != want || len(r.Assets) != 0 {
		t.Errorf("problems=%v assets=%v", msgs(&ps), r.Assets)
	}
	if got := dests(pages["a.md"]); got[0] != "leak.txt" {
		t.Errorf("dest = %v", got)
	}
}

func TestSymlinkInsideRootIsCopied(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "real")
	writeFile(t, root, "f.txt", "x")
	link := filepath.Join(base, "link")
	if err := os.Symlink(root, link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	r, pages := fixture(t, link, map[string]string{"a.md": "# A\n\n[f](f.txt)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	if len(ps.List) != 0 || !r.Assets["f.txt"] {
		t.Errorf("problems=%v assets=%v", msgs(&ps), r.Assets)
	}
}

func TestHiddenFileIsNotCopied(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ".hidden/x.txt", "x")
	r, pages := fixture(t, root, map[string]string{"a.md": "# A\n\n[h](.hidden/x.txt)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	want := "a.md:3: warning: link to .hidden/x.txt: not copied (outside the root or hidden), left as written"
	if len(ps.List) != 1 || ps.List[0].String() != want || len(r.Assets) != 0 {
		t.Errorf("problems=%v assets=%v", msgs(&ps), r.Assets)
	}
}

func TestFolderWithoutIndex(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "docs/x.txt", "x")
	r, pages := fixture(t, root, map[string]string{"a.md": "# A\n\n[d](docs) [e](docs/)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	got := msgs(&ps)
	want := []string{
		"a.md:3: link to docs: folder has no index.md or README.md",
		"a.md:3: link to docs/: folder has no index.md or README.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") || len(r.Assets) != 0 {
		t.Errorf("got %v assets %v", got, r.Assets)
	}
}

func TestMissingTargetKind(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "logo.svg", "<svg/>")
	for _, c := range []struct{ link, want string }{
		{"logo.svg/", "page"}, // a trailing slash means a folder, even for an existing file
		{"v1.2/", "page"},
		{"docs.old/", "page"},
		{"x.tar.gz", "file"},
		{"NOPE.MD", "page"},
		{"nope", "page"},
	} {
		r, pages := fixture(t, root, map[string]string{"a.md": "# A\n\n[l](" + c.link + ")\n"})
		var ps site.Problems
		r.Page(pages["a.md"], &ps)
		want := "link to " + c.link + ": no such " + c.want
		if len(ps.List) != 1 || ps.List[0].Msg != want || len(r.Assets) != 0 {
			t.Errorf("%s: problems=%v assets=%v, want %q", c.link, msgs(&ps), r.Assets, want)
		}
	}
}

func TestPercentEncodedPath(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{
		"my note.md": "# N\n",
		"a.md":       "# A\n\n[n](my%20note.md)\n",
	})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	if len(ps.List) != 0 {
		t.Fatal(msgs(&ps))
	}
	// The decoded path is used and escaped once, as the nav does.
	if got := dests(pages["a.md"]); got[0] != "my%20note.html" {
		t.Errorf("dest = %v, want my%%20note.html", got)
	}
}

func TestNonASCIIFragment(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{
		"a.md": "# A\n\n## Café\n",
		"b.md": "# B\n\n[x](a.md#café)\n",
	})
	var ps site.Problems
	r.Page(pages["b.md"], &ps)
	if len(ps.List) != 0 {
		t.Errorf("problems = %v (headings %+v)", msgs(&ps), pages["a.md"].Headings)
	}
}

func TestMailtoUnchanged(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{"a.md": "# A\n\n[m](mailto:a@b.c)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	if got := dests(pages["a.md"]); len(ps.List) != 0 || got[0] != "mailto:a@b.c" {
		t.Errorf("dest=%v problems=%v", got, msgs(&ps))
	}
}

func TestAssetFromRootAndDeepPage(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "logo.svg", "<svg/>")
	r, pages := fixture(t, root, map[string]string{
		"a.md":        "# A\n\n![l](logo.svg)\n",
		"x/y/deep.md": "# D\n\n![l](/logo.svg)\n",
	})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	r.Page(pages["x/y/deep.md"], &ps)
	if len(ps.List) != 0 || !r.Assets["logo.svg"] {
		t.Fatalf("problems=%v assets=%v", msgs(&ps), r.Assets)
	}
	if got := dests(pages["a.md"]); got[0] != "logo.svg" {
		t.Errorf("root dest = %v", got)
	}
	if got := dests(pages["x/y/deep.md"]); got[0] != "../../logo.svg" {
		t.Errorf("deep dest = %v", got)
	}
}

func TestMissingFileSaysFile(t *testing.T) {
	r, pages := fixture(t, t.TempDir(), map[string]string{"a.md": "# A\n\n![x](img/nope.png) [y](nope.md) [z](nope)\n"})
	var ps site.Problems
	r.Page(pages["a.md"], &ps)
	want := "a.md:3: link to img/nope.png: no such file|a.md:3: link to nope.md: no such page|a.md:3: link to nope: no such page"
	if got := strings.Join(msgs(&ps), "|"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
