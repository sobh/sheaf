package build

import (
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TestSelfCheck builds the fixture site and checks every page it wrote: each
// internal link and anchor resolves, ids are unique, the only scripts
// are sheaf.js and search.js, and the menu is a popover.
func TestSelfCheck(t *testing.T) {
	selfCheck(t, "testdata/site")
}

// TestSelfCheckSubpath runs the same check over a small site published
// under a URL subpath, with tags, Pagefind search and two diagrams on one
// page, where absolute links and shared SVG ids would break.
func TestSelfCheckSubpath(t *testing.T) {
	// A fake mmdc: it makes an SVG whose ids start with the -I prefix.
	mmdc := filepath.Join(t.TempDir(), "mmdc")
	script := "#!/bin/sh\n[ \"$1\" = --version ] && { echo 1; exit 0; }\n" +
		"while [ $# -gt 0 ]; do\n" +
		"  case $1 in -o) out=$2;; -I) id=$2;; esac\n" +
		"  shift\ndone\n" +
		"printf '<svg id=\"%s\"><g id=\"%s-x\"/></svg>' \"$id\" \"$id\" >\"$out\"\n"
	if err := os.WriteFile(mmdc, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	root := writeSite(t, map[string]string{
		"sheaf.toml":     "url = \"https://example.com/notes/\"\nsearch = \"pagefind\"\ntags = true\n[mermaid]\ncommand = \"" + mmdc + "\"\n",
		"index.md":       "# Home\n\n[Docs](docs/) [A](docs/a.md#alpha)\n",
		"docs/index.md":  "---\ntags: [one, two]\n---\n# Docs\n\n[Home](../index.md)\n",
		"docs/a.md":      "---\ntags: one\n---\n# A\n\n## Alpha\n\n[up](../index.md) [self](#alpha)\n",
		"docs/deep/b.md": "# B\n\n[A](../a.md)\n\n```mermaid\ngraph TD; a-->b\n```\n\n```mermaid\ngraph TD; c-->d\n```\n",
	})
	out := selfCheck(t, root)
	b, err := os.ReadFile(filepath.Join(out, "docs", "deep", "b.html"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "<svg id=\"d"); n != 2 {
		t.Errorf("b.html has %d diagrams with their own ids, want 2:\n%s", n, b)
	}
}

// selfCheck builds the site at root and checks every page it wrote. Output
// links are always relative (never "/x" or a full URL to the site itself),
// so the same output works at any host root or subpath; links with a scheme
// or host are external and skipped.
func selfCheck(t *testing.T, root string) (out string) {
	t.Helper()
	out = filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: root, Out: out, Write: true})
	if err != nil || res.Problems.Errors() != 0 {
		t.Fatalf("err=%v problems=%v", err, res.Problems.List)
	}
	ids := map[string]map[string]bool{} // page → its ids
	type ref struct{ from, target, frag string }
	var refs []ref
	err = filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".html" {
			return err
		}
		rel, _ := filepath.Rel(out, p)
		page := filepath.ToSlash(rel)
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		doc, err := html.Parse(f)
		if err != nil {
			return err
		}
		ids[page] = map[string]bool{}
		popovers := 0
		for n := range doc.Descendants() {
			if n.Type != html.ElementNode {
				continue
			}
			if id := attr(n, "id"); id != "" {
				if ids[page][id] {
					t.Errorf("%s: duplicate id %q", page, id)
				}
				ids[page][id] = true
			}
			if n.Data == "nav" && hasAttr(n, "popover") {
				popovers++
			}
			if n.Data == "script" && !slices.Contains([]string{"sheaf.js", "search.js"}, path.Base(attr(n, "src"))) {
				t.Errorf("%s: a script other than sheaf.js and search.js: %q", page, attr(n, "src"))
			}
			var links []string
			for _, key := range []string{"href", "src"} {
				links = append(links, attr(n, key))
			}
			for c := range strings.SplitSeq(attr(n, "srcset"), ",") {
				if f := strings.Fields(c); len(f) > 0 {
					links = append(links, f[0]) // "url 2x": the URL only
				}
			}
			for _, v := range links {
				u, err := url.Parse(v)
				if v == "" || err != nil || u.Scheme != "" || u.Host != "" {
					continue // external, or not a link
				}
				if strings.HasPrefix(u.Path, "/") {
					t.Errorf("%s: absolute link %q; output links must be relative", page, v)
					continue
				}
				target := page
				if u.Path != "" {
					target = path.Join(path.Dir(page), u.Path)
				}
				refs = append(refs, ref{page, target, u.Fragment})
			}
		}
		if popovers != 1 {
			t.Errorf("%s: %d popover navs, want 1", page, popovers)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range refs {
		if strings.HasPrefix(r.target, "pagefind/") {
			continue // made by Pagefind after the build
		}
		file := filepath.Join(out, filepath.FromSlash(r.target))
		info, err := os.Stat(file)
		if err != nil {
			t.Errorf("%s: link to missing %s", r.from, r.target)
			continue
		}
		if info.IsDir() {
			// A folder link only works if the server shows its index.html.
			if _, err := os.Stat(filepath.Join(file, "index.html")); err != nil {
				t.Errorf("%s: link to folder %s without index.html", r.from, r.target)
			}
			continue
		}
		if r.frag != "" && !ids[r.target][r.frag] {
			t.Errorf("%s: link to %s#%s: no such id", r.from, r.target, r.frag)
		}
	}
	if len(refs) == 0 {
		t.Fatal("no links checked")
	}
	return out
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}
