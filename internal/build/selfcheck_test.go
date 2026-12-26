package build

import (
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TestSelfCheck builds the fixture site and checks every page it wrote: each
// internal link and anchor resolves, ids are unique, the only script is
// sheaf.js, and the menu is a popover.
func TestSelfCheck(t *testing.T) {
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: "testdata/site", Out: out, Write: true})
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
			if n.Data == "script" && path.Base(attr(n, "src")) != "sheaf.js" {
				t.Errorf("%s: a script other than sheaf.js: %q", page, attr(n, "src"))
			}
			for _, key := range []string{"href", "src"} {
				v := attr(n, key)
				u, err := url.Parse(v)
				if v == "" || err != nil || u.Scheme != "" || u.Host != "" {
					continue // external, or not a link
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
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(r.target))); err != nil {
			t.Errorf("%s: link to missing %s", r.from, r.target)
			continue
		}
		if r.frag != "" && !ids[r.target][r.frag] {
			t.Errorf("%s: link to %s#%s: no such id", r.from, r.target, r.frag)
		}
	}
	if len(refs) == 0 {
		t.Fatal("no links checked")
	}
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
