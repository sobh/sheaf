package load

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/site"
)

func TestParseWithoutFrontMatter(t *testing.T) {
	var ps site.Problems
	p, ok := Parse("os/arch.md", []byte("# Arch\n\nText\n"), &ps)
	if !ok {
		t.Fatal(ps.List)
	}
	if p.Out != "os/arch.html" || p.BodyLine != 1 || string(p.Body) != "# Arch\n\nText\n" {
		t.Errorf("got out=%q line=%d body=%q", p.Out, p.BodyLine, p.Body)
	}
}

func TestParseFrontMatter(t *testing.T) {
	var ps site.Problems
	src := "---\ntitle: Arch\nnav: Arch Linux\norder: 2\ntags: [os, linux]\n---\n# Heading\n"
	p, ok := Parse("arch.md", []byte(src), &ps)
	if !ok {
		t.Fatal(ps.List)
	}
	if p.Meta.Title != "Arch" || p.Meta.Nav != "Arch Linux" || p.Meta.Order == nil || *p.Meta.Order != 2 {
		t.Errorf("meta = %+v", p.Meta)
	}
	if strings.Join(p.Meta.Tags, ",") != "os,linux" {
		t.Errorf("tags = %v", p.Meta.Tags)
	}
	if string(p.Body) != "# Heading\n" || p.BodyLine != 7 {
		t.Errorf("body=%q line=%d, want heading at line 7", p.Body, p.BodyLine)
	}
}

func TestParseLanding(t *testing.T) {
	var ps site.Problems
	p, ok := Parse("index.md", []byte("---\nlayout: landing\nbuttons:\n  - title: Start\n    url: a.md\n  - {title: Code, url: b.md}\n---\n"), &ps)
	if !ok || len(ps.List) != 0 {
		t.Fatalf("problems: %v", ps.List)
	}
	want := []site.Button{{Title: "Start", URL: "a.md", Line: 4}, {Title: "Code", URL: "b.md", Line: 6}}
	if p.Meta.Layout != site.Landing || !reflect.DeepEqual(p.Meta.Buttons, want) {
		t.Errorf("meta = %+v", p.Meta)
	}
}

func TestParseLandingProblems(t *testing.T) {
	for _, c := range []struct{ front, want string }{
		{"layout: post", `a.md:1: warning: layout: "post" is not one of landing; the page looks as usual`},
		{"buttons: [{title: A, url: a.md}]", "a.md:2: warning: buttons: they show only with layout: landing"},
		{"layout: landing\nbuttons:\n  - title: A", "a.md:4: buttons: each one needs a title and a url"},
		{"layout: landing\nbuttons:\n  - url: a.md", "a.md:4: buttons: each one needs a title and a url"},
	} {
		var ps site.Problems
		Parse("a.md", []byte("---\n"+c.front+"\n---\n"), &ps)
		if len(ps.List) != 1 || ps.List[0].String() != c.want {
			t.Errorf("%q: %v, want %s", c.front, ps.List, c.want)
		}
	}
}

func TestParseFrontMatterOnly(t *testing.T) {
	var ps site.Problems
	p, ok := Parse("a.md", []byte("---\ntitle: A\n---"), &ps)
	if !ok || p.Meta.Title != "A" || len(p.Body) != 0 {
		t.Errorf("ok=%v page=%+v problems=%v", ok, p, ps.List)
	}
}

func TestParseBadFrontMatterReportsLine(t *testing.T) {
	var ps site.Problems
	_, ok := Parse("t.md", []byte("---\ntitle: a\nnav: b: c\n---\n"), &ps)
	if ok {
		t.Fatal("want failure")
	}
	if len(ps.List) != 1 || ps.List[0].Line != 3 || !strings.Contains(ps.List[0].Msg, "front matter") {
		t.Errorf("problems = %+v", ps.List)
	}
}

func TestParseUnclosedFrontMatter(t *testing.T) {
	var ps site.Problems
	if _, ok := Parse("t.md", []byte("---\ntitle: a\n"), &ps); ok || ps.Errors() != 1 {
		t.Errorf("ok=%v problems=%v", ok, ps.List)
	}
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPagesSkipsWhatIsNotAPage(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"index.md":              "# Home\n",
		"os/arch.md":            "# Arch\n",
		"os/image.png":          "png",
		"draft.md":              "---\ndraft: true\n---\n# Draft\n",
		".obsidian/x.md":        "# Hidden\n",
		"node_modules/pkg/r.md": "# Module\n",
		"theme/page.md":         "# Theme\n",
		"static/s.md":           "# Static\n",
		"docs/theme/ok.md":      "# Nested theme folder is fine\n",
		"lists/scripts/s.md":    "# Excluded\n",
		"public/index.md":       "# Output\n",
	})
	var ps site.Problems
	pages, _, err := Pages(root, []string{"lists/scripts"}, []string{filepath.Join(root, "public"), filepath.Join(root, "theme"), filepath.Join(root, "static")}, nil, &ps)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range pages {
		got = append(got, p.Src)
	}
	sort.Strings(got)
	want := "docs/theme/ok.md index.md os/arch.md"
	if strings.Join(got, " ") != want {
		t.Errorf("pages = %v, want %s", got, want)
	}
}

func TestParseEmptyFrontMatter(t *testing.T) {
	var ps site.Problems
	p, ok := Parse("a.md", []byte("---\n---\nbody\n"), &ps)
	if !ok || string(p.Body) != "body\n" || p.BodyLine != 3 || p.Meta.Title != "" {
		t.Errorf("ok=%v body=%q line=%d problems=%v", ok, p.Body, p.BodyLine, ps.List)
	}
	p, ok = Parse("a.md", []byte("---\n---"), &ps)
	if !ok || len(p.Body) != 0 {
		t.Errorf("at EOF: ok=%v page=%+v problems=%v", ok, p, ps.List)
	}
}

func TestParseFencesWithTrailingSpace(t *testing.T) {
	var ps site.Problems
	p, ok := Parse("a.md", []byte("--- \ntitle: A\n---\t\nbody\n"), &ps)
	if !ok || p.Meta.Title != "A" || string(p.Body) != "body\n" || p.BodyLine != 4 {
		t.Errorf("ok=%v page=%+v problems=%v", ok, p, ps.List)
	}
}

func TestParseBOM(t *testing.T) {
	var ps site.Problems
	p, ok := Parse("a.md", []byte("\xef\xbb\xbf---\ntitle: A\n---\nbody\n"), &ps)
	if !ok || p.Meta.Title != "A" || string(p.Body) != "body\n" || p.BodyLine != 4 {
		t.Errorf("ok=%v page=%+v problems=%v", ok, p, ps.List)
	}
	p, ok = Parse("b.md", []byte("\xef\xbb\xbf# Plain\n"), &ps)
	if !ok || string(p.Body) != "# Plain\n" {
		t.Errorf("plain: ok=%v body=%q", ok, p.Body)
	}
}

func TestParseCRLF(t *testing.T) {
	var ps site.Problems
	p, ok := Parse("a.md", []byte("---\r\ntitle: A\r\n---\r\nbody\r\n"), &ps)
	if !ok || p.Meta.Title != "A" || string(p.Body) != "body\n" || p.BodyLine != 4 {
		t.Errorf("ok=%v page=%+v problems=%v", ok, p, ps.List)
	}
}

func TestParseRuleInBody(t *testing.T) {
	var ps site.Problems
	p, ok := Parse("a.md", []byte("---\ntitle: A\n---\none\n\n---\n\ntwo\n"), &ps)
	if !ok || string(p.Body) != "one\n\n---\n\ntwo\n" || p.BodyLine != 4 {
		t.Errorf("ok=%v body=%q line=%d problems=%v", ok, p.Body, p.BodyLine, ps.List)
	}
}

func TestParseYAMLErrorUsesFileLine(t *testing.T) {
	var ps site.Problems
	Parse("t.md", []byte("---\ntitle: a\nnav: b: c\n---\n"), &ps)
	if len(ps.List) != 1 {
		t.Fatalf("problems = %+v", ps.List)
	}
	got := ps.List[0]
	if got.Line != 3 || strings.Contains(got.Msg, "line 2") {
		t.Errorf("line=%d msg=%q, want file line only", got.Line, got.Msg)
	}
}

func TestPagesBadGlob(t *testing.T) {
	var ps site.Problems
	_, _, err := Pages(t.TempDir(), []string{"[x"}, nil, nil, &ps)
	if err == nil || !strings.Contains(err.Error(), `exclude "[x"`) {
		t.Errorf("err = %v", err)
	}
}

func TestPagesRelativeRoot(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"site/index.md":      "# Home\n",
		"site/public/out.md": "# Output\n",
		"site/a/../b.md":     "# B\n",
	})
	t.Chdir(dir)
	var ps site.Problems
	pages, _, err := Pages("site", nil, []string{"site/./public", "site/nothing/../public"}, nil, &ps)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range pages {
		got = append(got, p.Src)
	}
	sort.Strings(got)
	if strings.Join(got, " ") != "b.md index.md" {
		t.Errorf("pages = %v", got)
	}
}

func TestPagesUnreadableFileIsAProblem(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"ok.md": "# Ok\n"})
	if err := os.Symlink(filepath.Join(root, "missing.md"), filepath.Join(root, "dangling.md")); err != nil {
		t.Skip(err)
	}
	var ps site.Problems
	pages, found, err := Pages(root, nil, nil, nil, &ps)
	if err != nil {
		t.Fatal(err)
	}
	if found != 2 {
		t.Errorf("found = %d, want 2 (the unreadable file counts)", found)
	}
	if len(pages) != 1 || pages[0].Src != "ok.md" {
		t.Errorf("pages = %v", pages)
	}
	if len(ps.List) != 1 || ps.List[0].File != "dangling.md" || ps.List[0].Line != 0 ||
		!strings.HasPrefix(ps.List[0].Msg, "read: ") {
		t.Errorf("problems = %+v", ps.List)
	}
}

func TestPagesFoundCountsFailedButNotDrafts(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"good.md":  "# Good\n",
		"bad.md":   "---\ntitle: [\n---\n# Bad\n",
		"draft.md": "---\ndraft: true\n---\n# Draft\n",
	})
	var ps site.Problems
	pages, found, err := Pages(root, nil, nil, nil, &ps)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 || found != 2 || ps.Errors() != 1 {
		t.Errorf("pages=%d found=%d errors=%d, want 1, 2, 1", len(pages), found, ps.Errors())
	}
}

func TestSingleStringTag(t *testing.T) {
	var ps site.Problems
	for _, c := range []struct{ front, want string }{
		{"tags: linux", "linux"},
		{"tags: [linux, os]", "linux,os"},
		{"tags:\n  - a\n  - b", "a,b"},
		{"tags:", ""},
		{"tags: \"Open BSD\"", "Open BSD"},
	} {
		p, ok := Parse("a.md", []byte("---\n"+c.front+"\n---\n# A\n"), &ps)
		if !ok || strings.Join(p.Meta.Tags, ",") != c.want {
			t.Errorf("%q: ok=%v tags=%q, want %q", c.front, ok, p.Meta.Tags, c.want)
		}
	}
	if _, ok := Parse("a.md", []byte("---\ntags: {a: b}\n---\n"), &ps); ok {
		t.Error("a map for tags was accepted")
	}
}

func TestPagesSkipsFolderWithOutputMarker(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"index.md":               "# Home\n",
		"public/old.md":          "# Old build\n",
		"public/.sheaf-build":    "",
		"elsewhere/deep/x.md":    "# Other output\n",
		"elsewhere/.sheaf-build": "",
		"plain/p.md":             "# Plain\n",
	})
	var ps site.Problems
	pages, found, err := Pages(root, nil, nil, nil, &ps)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range pages {
		got = append(got, p.Src)
	}
	sort.Strings(got)
	if strings.Join(got, " ") != "index.md plain/p.md" || found != 2 {
		t.Errorf("pages = %v, found %d; want index.md plain/p.md", got, found)
	}
}

// A README.md is its folder's page, unless the folder has an index.md.
func TestReadmeIsTheIndex(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"README.md":       "# Home\n",
		"both/README.md":  "# About\n",
		"both/index.md":   "# Both\n",
		"small/readme.md": "# Small\n",
		"draft/index.md":  "---\ndraft: true\n---\n# Later\n",
		"draft/README.md": "# Now\n",
		"a/my-README.md":  "# Other\n",
	})
	var ps site.Problems
	pages, _, err := Pages(root, nil, nil, nil, &ps)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range pages {
		got = append(got, p.Src+" "+p.Out)
	}
	sort.Strings(got)
	want := []string{
		"README.md index.html",
		"a/my-README.md a/my-README.html",
		"both/README.md both/README.html",
		"both/index.md both/index.html",
		"draft/README.md draft/index.html",
		"small/readme.md small/index.html",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
