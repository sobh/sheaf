package build

import (
	"bytes"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/output"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// TestGolden builds each fixture site and compares every output file with
// its golden folder. Run `go test ./internal/build -update` to accept
// changes.
func TestGolden(t *testing.T) {
	for _, c := range []struct{ site, golden string }{
		{"site", "golden"},
		{"docs", "golden-docs"},
		{"single", "golden-single"},
	} {
		t.Run(c.site, func(t *testing.T) {
			checkGolden(t, filepath.Join("testdata", c.site), filepath.Join("testdata", c.golden))
		})
	}
}

func checkGolden(t *testing.T, site, golden string) {
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: site, Out: out, Write: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Problems.Sorted() {
		t.Errorf("problem: %s", p)
	}
	if *update {
		if res.Problems.Errors() > 0 || t.Failed() {
			t.Fatal("refusing to rewrite the golden files: the build reported problems")
		}
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(golden, os.DirFS(out)); err != nil {
			t.Fatal(err)
		}
		return
	}
	got := tree(t, out)
	want := tree(t, golden)
	for name, data := range want {
		if g, ok := got[name]; !ok {
			t.Errorf("missing %s", name)
		} else if !bytes.Equal(g, data) {
			t.Errorf("%s differs at line %d:\n got: %q\nwant: %q (run go test -update to accept)", append([]any{name}, firstDiff(g, data)...)...)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("unexpected %s", name)
		}
	}
}

// firstDiff returns the 1-based number of the first line where a and b
// differ, and that line in each.
func firstDiff(a, b []byte) []any {
	la := strings.Split(string(a), "\n")
	lb := strings.Split(string(b), "\n")
	for i := 0; i < max(len(la), len(lb)); i++ {
		var x, y string
		if i < len(la) {
			x = la[i]
		}
		if i < len(lb) {
			y = lb[i]
		}
		if i >= len(la) || i >= len(lb) || x != y {
			return []any{i + 1, x, y}
		}
	}
	return []any{0, "", ""}
}

func tree(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		data, err := os.ReadFile(p)
		files[filepath.ToSlash(rel)] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestBrokenSiteReportsEveryProblemAndWritesNothing(t *testing.T) {
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: "testdata/broken", Out: out, Write: true})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range res.Problems.Sorted() {
		got = append(got, p.String())
	}
	if len(got) != 3 {
		t.Fatalf("problems:\n%s", strings.Join(got, "\n"))
	}
	if !strings.HasPrefix(got[2], "other.md:2: front matter: ") {
		t.Errorf("third problem = %q", got[2])
	}
	want := []string{
		"index.md:3: link to missing.md: no such page",
		"index.md:5: link to other.md#nope: no such page",
	}
	if !slices.Equal(got[:2], want) {
		t.Errorf("problems:\n got: %q\nwant: %q", got[:2], want)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Error("a failed build must not write output")
	}
}

func TestCheckWritesNothing(t *testing.T) {
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: "testdata/site", Out: out})
	if err != nil || res.Problems.Errors() != 0 || res.Pages != 6 {
		t.Fatalf("err=%v problems=%v pages=%d", err, res.Problems.List, res.Pages)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Error("check must not write output")
	}
}

func TestRefusesForeignOutput(t *testing.T) {
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "keep.txt"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Root: "testdata/site", Out: out, Write: true}); err == nil {
		t.Error("want a refusal for a folder sheaf did not make")
	}
}

// writeSite writes files (slash path → content) under a fresh temp folder.
func writeSite(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, data := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// A landing page has the top bar, and none of what leads through the pages.
func TestLandingPage(t *testing.T) {
	root := writeSite(t, map[string]string{
		"index.md":   "---\nlayout: landing\ndescription: All of it\nbuttons:\n  - title: Start\n    url: os/arch.md#setup\n---\n# Home\n\n## More\n",
		"os/arch.md": "# Arch\n\n## Setup\n\n[Home](../index.md#home)\n",
	})
	out := filepath.Join(t.TempDir(), "out")
	res, err := Run(Options{Root: root, Out: out, Write: true})
	if err != nil || len(problems(res)) != 0 {
		t.Fatal(err, problems(res))
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	home := read("index.html")
	for _, want := range []string{`<main class="landing">`, `<h1 id="home">Home</h1>`, `<a href="os/arch.html#setup">Start</a>`, `class="site-name"`, `id="site-nav"`, `data-pagefind-body`} {
		if !strings.Contains(home, want) {
			t.Errorf("the landing page lacks %s", want)
		}
	}
	for _, not := range []string{"toc", `class="pager"`, `class="breadcrumbs"`, "<aside"} {
		if strings.Contains(home, not) {
			t.Errorf("the landing page has %s", not)
		}
	}
	if arch := read("os/arch.html"); strings.Contains(arch, "landing") || !strings.Contains(arch, `class="backlinks"`) {
		t.Error("another page changed")
	}
}

func TestLandingButtonIsChecked(t *testing.T) {
	root := writeSite(t, map[string]string{"index.md": "---\nlayout: landing\nbuttons:\n  - title: Start\n    url: nope.md\n---\n# Home\n"})
	res, err := Run(Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if got := problems(res); len(got) != 1 || got[0] != "index.md:4: link to nope.md: no such page" {
		t.Errorf("problems: %q", got)
	}
}

func TestOutputClashes(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "page and static file",
			files: map[string]string{
				"index.md":      "# Home\n",
				"a.md":          "# A\n",
				"static/a.html": "x",
			},
			want: []string{"static/a.html: a.html is also made by a.md"},
		},
		{
			name: "linked asset and static file",
			files: map[string]string{
				"index.md":       "# Home\n\n![pic](img.png)\n",
				"img.png":        "png",
				"static/img.png": "other",
			},
			want: []string{"static/img.png: img.png is also made by img.png"},
		},
		{
			name: "reserved marker name",
			files: map[string]string{
				"index.md":            "# Home\n",
				"static/.sheaf-build": "x",
			},
			want: []string{"static/.sheaf-build: .sheaf-build is reserved for sheaf's own marker"},
		},
		{
			name: "site theme file replaces the built-in one",
			files: map[string]string{
				"index.md":        "# Home\n",
				"theme/style.css": "body{}",
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeSite(t, tt.files)
			out := filepath.Join(t.TempDir(), "public")
			res, err := Run(Options{Root: root, Out: out, Write: true})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, p := range res.Problems.Sorted() {
				got = append(got, p.String())
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("problems:\n got: %q\nwant: %q", got, tt.want)
			}
			if tt.want == nil {
				data, err := os.ReadFile(filepath.Join(out, "style.css"))
				if err != nil || string(data) != "body{}" {
					t.Errorf("style.css = %q, %v; want the site's", data, err)
				}
			}
		})
	}
}

// Fonts are in static/fonts, and custom.css names them from the top of the site.
func TestFontsInStaticAreBesideCustomCSS(t *testing.T) {
	root := writeSite(t, map[string]string{
		"sheaf.toml":                 "content = \"content\"",
		"content/index.md":           "# Home\n",
		"static/fonts/my-font.woff2": "font",
		"theme/custom.css":           `@font-face { font-family: F; src: url("fonts/my-font.woff2"); }`,
	})
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: root, Out: out, Write: true})
	if err != nil || len(res.Problems.List) != 0 {
		t.Fatalf("err = %v, problems = %v", err, res.Problems.List)
	}
	for file, want := range map[string]string{"fonts/my-font.woff2": "font", "custom.css": `url("fonts/my-font.woff2")`} {
		if b, err := os.ReadFile(filepath.Join(out, file)); err != nil || !strings.Contains(string(b), want) {
			t.Errorf("%s = %q, %v; want %q in it", file, b, err, want)
		}
	}
}

func TestEmptyOutputIsRejected(t *testing.T) {
	if _, err := Run(Options{Root: "testdata/site", Write: true}); err == nil {
		t.Error("want an error for an empty output path when writing")
	}
	if _, err := Run(Options{Root: "testdata/site"}); err != nil {
		t.Errorf("check needs no output path: %v", err)
	}
}

func TestOutputInsideRootIsNotLoadedAndRebuilds(t *testing.T) {
	root := writeSite(t, map[string]string{"index.md": "# Home\n", "a.md": "# A\n"})
	out := filepath.Join(root, "public")
	for i := 1; i <= 2; i++ {
		res, err := Run(Options{Root: root, Out: out, Write: true})
		if err != nil {
			t.Fatalf("build %d: %v", i, err)
		}
		if res.Problems.Errors() != 0 || res.Pages != 2 {
			t.Fatalf("build %d: problems=%v pages=%d", i, res.Problems.List, res.Pages)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "a.html")); err != nil {
		t.Error(err)
	}
}

func TestSiteThemePageOverride(t *testing.T) {
	root := writeSite(t, map[string]string{
		"index.md":        "# Home\n",
		"theme/page.html": "<!doctype html>CUSTOM {{.Content}}",
	})
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: root, Out: out, Write: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Problems.Errors() != 0 {
		t.Fatalf("problems: %v", res.Problems.List)
	}
	data, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil || !strings.Contains(string(data), "CUSTOM") {
		t.Errorf("index.html = %q, %v; want the site's page.html used", data, err)
	}
}

func TestSiteWithoutRootIndexBuilds(t *testing.T) {
	root := writeSite(t, map[string]string{"a.md": "# A\n", "b.md": "# B\n"})
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: root, Out: out, Write: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Problems.Errors() != 0 || res.Pages != 2 {
		t.Fatalf("problems=%v pages=%d", res.Problems.List, res.Pages)
	}
	// Without a home page, the title falls back to the folder name and the
	// brand links to the first page
	html, err := os.ReadFile(filepath.Join(out, "b.html"))
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(root)
	for _, want := range []string{
		"<title>B – " + name + "</title>",
		`<a class="site-name" href="a.html">` + name + "</a>",
	} {
		if !strings.Contains(string(html), want) {
			t.Errorf("b.html lacks %s", want)
		}
	}
}

func problems(res *Result) []string {
	var got []string
	for _, p := range res.Problems.Sorted() {
		got = append(got, p.String())
	}
	return got
}

func TestCountsPagesNotFiles(t *testing.T) {
	root := writeSite(t, map[string]string{
		"index.md":       "# Home\n\n![x](style.css)\n",
		"style.css":      "body{}",
		"bad.md":         "---\ntitle: [\n---\n# Bad\n",
		"static/img.png": "x",
	})
	res, err := Run(Options{Root: root, Out: filepath.Join(t.TempDir(), "public")})
	if err != nil {
		t.Fatal(err)
	}
	if res.Pages != 2 {
		t.Errorf("pages=%d, want 2; problems: %q", res.Pages, problems(res))
	}
	var onStyle bool
	for _, p := range problems(res) {
		onStyle = onStyle || p == "style.css: style.css is also made by the built-in theme"
	}
	if !onStyle {
		t.Errorf("problems = %q, want the style.css clash under style.css", problems(res))
	}
}

func TestBuiltInClashWithStaticNamesBuiltInTheme(t *testing.T) {
	root := writeSite(t, map[string]string{"index.md": "# Home\n", "static/style.css": "x"})
	res, err := Run(Options{Root: root, Out: filepath.Join(t.TempDir(), "public")})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"static/style.css: style.css is also made by the built-in theme"}
	if got := problems(res); !slices.Equal(got, want) {
		t.Errorf("problems = %q, want %q", got, want)
	}
}

func TestCheckLoadsPagesUnderPublicUnlessItIsABuild(t *testing.T) {
	root := writeSite(t, map[string]string{"index.md": "# Home\n", "public/p.md": "# P\n"})
	elsewhere := filepath.Join(t.TempDir(), "out")
	res, err := Run(Options{Root: root, Out: filepath.Join(root, "public")})
	if err != nil || res.Pages != 2 {
		t.Fatalf("no marker: err=%v pages=%d, want 2", err, res.Pages)
	}
	res, err = Run(Options{Root: root})
	if err != nil || res.Pages != 2 {
		t.Fatalf("no out: err=%v pages=%d, want 2", err, res.Pages)
	}
	res, err = Run(Options{Root: root, Out: elsewhere, Write: true})
	if err != nil || res.Pages != 2 {
		t.Fatalf("build -o elsewhere: err=%v pages=%d, want 2", err, res.Pages)
	}
	if err := os.WriteFile(filepath.Join(root, "public", output.Marker), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = Run(Options{Root: root, Out: filepath.Join(root, "public")})
	if err != nil || res.Pages != 1 {
		t.Fatalf("marker: err=%v pages=%d, want 1", err, res.Pages)
	}
}

func TestSymlinkedStaticFolderIsCopied(t *testing.T) {
	root := writeSite(t, map[string]string{"index.md": "# Home\n"})
	target := writeSite(t, map[string]string{"a.txt": "A", "sub/b.txt": "B"})
	if err := os.MkdirAll(filepath.Join(root, "static"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "static", "linkdir")); err != nil {
		t.Skip(err)
	}
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: root, Out: out, Write: true})
	if err != nil || res.Problems.Errors() != 0 {
		t.Fatalf("err=%v problems=%q", err, problems(res))
	}
	for name, want := range map[string]string{"linkdir/a.txt": "A", "linkdir/sub/b.txt": "B"} {
		data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		if err != nil || string(data) != want {
			t.Errorf("%s = %q, %v; want %q", name, data, err, want)
		}
	}
}

func TestUnreadableStaticFileIsAProblemForCheckAndBuild(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read anything")
	}
	root := writeSite(t, map[string]string{"index.md": "# Home\n", "static/secret.txt": "x"})
	if err := os.Chmod(filepath.Join(root, "static", "secret.txt"), 0); err != nil {
		t.Fatal(err)
	}
	for _, write := range []bool{false, true} {
		out := filepath.Join(t.TempDir(), "public")
		res, err := Run(Options{Root: root, Out: out, Write: write})
		if err != nil {
			t.Fatal(err)
		}
		got := problems(res)
		if len(got) != 1 || got[0] != "static/secret.txt: cannot copy: permission denied" {
			t.Errorf("write=%v: problems = %q", write, got)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Errorf("write=%v: nothing may be written", write)
		}
	}
}

func TestBrokenStaticSymlinkIsAProblem(t *testing.T) {
	root := writeSite(t, map[string]string{"index.md": "# Home\n"})
	if err := os.MkdirAll(filepath.Join(root, "static"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "nowhere"), filepath.Join(root, "static", "dead.txt")); err != nil {
		t.Skip(err)
	}
	res, err := Run(Options{Root: root, Out: filepath.Join(t.TempDir(), "public")})
	if err != nil {
		t.Fatal(err)
	}
	got := problems(res)
	if len(got) != 1 || got[0] != "static/dead.txt: cannot copy: no such file or directory" {
		t.Errorf("problems = %q", got)
	}
}

func TestTagsAZAndSitemap(t *testing.T) {
	root := writeSite(t, map[string]string{
		"sheaf.toml":     "url = \"https://x.org/\"\ntags = true\nsections = [\"docs\", \"nope\"]\n",
		"index.md":       "# Home\n",
		"docs/index.md":  "---\ntags: [Docs]\n---\n# Docs\n",
		"docs/a.md":      "---\ntags: [Open BSD]\n---\n# Alpha\n\n## Setup\n",
		"docs/deep/b.md": "# Beta\n",
	})
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: root, Out: out, Write: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := problems(res); len(got) != 1 || got[0] != `sheaf.toml: warning: sections entry "nope" names no top-level folder with pages` {
		t.Errorf("problems = %v", got)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// docs/deep/b.md inherits "docs" from docs/index.md
	if b := read("docs/deep/b.html"); !strings.Contains(b, `<a href="../../tags/docs.html" rel="tag">docs</a>`) {
		t.Error("b.html lacks its inherited tag")
	}
	if docs := read("tags/docs.html"); !strings.Contains(docs, `<a href="../docs/deep/b.html">Beta</a>`) {
		t.Errorf("tags/docs.html:\n%s", docs)
	}
	if idx := read("tags.html"); !strings.Contains(idx, `<a href="tags/open-bsd.html">open-bsd <span class="count">1</span></a>`) {
		t.Errorf("tags.html:\n%s", idx)
	}
	if az := read("a-z.html"); !strings.Contains(az, `<a href="docs/a.html#setup">Setup</a>`) {
		t.Errorf("a-z.html:\n%s", az)
	}
	sm := read("sitemap.xml")
	for _, want := range []string{"<loc>https://x.org/</loc>", "<loc>https://x.org/docs/</loc>", "<loc>https://x.org/a-z.html</loc>", "<loc>https://x.org/tags/docs.html</loc>"} {
		if !strings.Contains(sm, want) {
			t.Errorf("sitemap lacks %s", want)
		}
	}
	if !strings.Contains(read("robots.txt"), "Sitemap: https://x.org/sitemap.xml") {
		t.Error("robots.txt lacks the sitemap")
	}
}

func TestNoURLNoSitemap(t *testing.T) {
	root := writeSite(t, map[string]string{"index.md": "# Home\n"})
	out := filepath.Join(t.TempDir(), "public")
	if _, err := Run(Options{Root: root, Out: out, Write: true}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sitemap.xml", "robots.txt", "tags.html"} {
		if _, err := os.Stat(filepath.Join(out, name)); !os.IsNotExist(err) {
			t.Errorf("%s written without a url or tags", name)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "a-z.html")); err != nil {
		t.Error("the A–Z page is always written")
	}
}

func TestPageClashesWithGeneratedPage(t *testing.T) {
	root := writeSite(t, map[string]string{"index.md": "# Home\n", "a-z.md": "# Mine\n"})
	res, err := Run(Options{Root: root, Out: filepath.Join(t.TempDir(), "public")})
	if err != nil {
		t.Fatal(err)
	}
	if got := problems(res); len(got) != 1 || got[0] != "a-z.md: a-z.html is also made by sheaf's A–Z page" {
		t.Errorf("problems = %v", got)
	}
}

func buildSite(t *testing.T, files map[string]string, write bool) (*Result, string, error) {
	t.Helper()
	root := writeSite(t, files)
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: root, Out: out, Write: write})
	return res, out, err
}

func TestTagNamedIndexKeepsTheTagIndex(t *testing.T) {
	res, out, err := buildSite(t, map[string]string{
		"sheaf.toml": "tags = true\n",
		"index.md":   "---\ntags: [index]\n---\n# Home\n",
		"a.md":       "---\ntags: [Linux]\n---\n# Alpha\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := problems(res); len(got) != 0 {
		t.Fatalf("problems = %v", got)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	idx := read("tags.html")
	for _, want := range []string{"<h1>Tags</h1>", `<a href="tags/index.html">index <span class="count">2</span></a>`, `<a href="tags/linux.html">linux <span class="count">1</span></a>`} {
		if !strings.Contains(idx, want) {
			t.Errorf("tags.html lacks %s in\n%s", want, idx)
		}
	}
	if page := read("tags/index.html"); !strings.Contains(page, "<h1>Tagged index</h1>") || !strings.Contains(page, `<a href="../index.html">Home</a>`) {
		t.Errorf("tags/index.html:\n%s", page)
	}
}

func TestBadURLIsAnError(t *testing.T) {
	for _, c := range []struct{ url, want string }{
		{"example.org", `sheaf.toml: url "example.org": must start with http:// or https://`},
		{"ftp://example.org/", `sheaf.toml: url "ftp://example.org/": must start with http:// or https://`},
		{"https:///x", `sheaf.toml: url "https:///x": has no host`},
		{"https://example.org/?a=1", `sheaf.toml: url "https://example.org/?a=1": must not have a query`},
		{"https://example.org/#top", `sheaf.toml: url "https://example.org/#top": must not have a fragment`},
		{"https://exa mple.org/", `sheaf.toml: url "https://exa mple.org/": not a valid URL`},
		{"https://user@example.org/", `sheaf.toml: url "https://user@example.org/": must not have a user name or password`},
		{"https://user:pw@example.org/", `sheaf.toml: url "https://user:pw@example.org/": must not have a user name or password`},
	} {
		_, _, err := buildSite(t, map[string]string{
			"sheaf.toml": "url = " + strconv.Quote(c.url) + "\n",
			"index.md":   "# Home\n",
		}, false)
		if err == nil || err.Error() != c.want {
			t.Errorf("url %q: err = %v, want %q", c.url, err, c.want)
		}
	}
	for _, ok := range []string{"https://example.org/", "http://localhost:8080/docs"} {
		if _, _, err := buildSite(t, map[string]string{"sheaf.toml": "url = \"" + ok + "\"\n", "index.md": "# Home\n"}, false); err != nil {
			t.Errorf("url %q: %v", ok, err)
		}
	}
}

func TestTemplateErrorOnGeneratedPageIsAProblem(t *testing.T) {
	res, _, err := buildSite(t, map[string]string{
		"index.md":        "# Home\n",
		"theme/page.html": `{{if not .Page.Src}}{{.Page.NoSuchField}}{{end}}OK {{.Content}}`,
	}, false)
	if err != nil {
		t.Fatalf("a template error on a generated page aborted: %v", err)
	}
	got := problems(res)
	if len(got) != 1 || !strings.HasPrefix(got[0], "theme/page.html: a-z.html: template: ") {
		t.Errorf("problems = %q", got)
	}
}

func TestSitemapListsWrittenPagesHomeFirst(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"sheaf.toml": "url = \"https://x.org/\"\n",
		"index.md":   "# Home\n",
		"b.md":       "# B\n",
		"a.md":       "# A\n",
		"a-z.md":     "# Clash\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "sitemap.xml")); err == nil {
		t.Fatal("a build with errors wrote output")
	}
	// the clash is an error, so check the list through a clean site
	_, out, err = buildSite(t, map[string]string{
		"sheaf.toml": "url = \"https://x.org/\"\n",
		"index.md":   "# Home\n",
		"b.md":       "# B\n",
		"a.md":       "# A\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "sitemap.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var locs []string
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "<url>") {
			locs = append(locs, strings.TrimSuffix(strings.TrimPrefix(l, "<url><loc>"), "</loc></url>"))
		}
	}
	want := "https://x.org/ https://x.org/a-z.html https://x.org/a.html https://x.org/b.html"
	if strings.Join(locs, " ") != want {
		t.Errorf("sitemap = %v", locs)
	}
}

func TestSitemapSkipsPageLostToClash(t *testing.T) {
	res, _, err := buildSite(t, map[string]string{
		"sheaf.toml": "url = \"https://x.org/\"\n",
		"index.md":   "# Home\n",
		"a-z.md":     "# Clash\n",
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := problems(res); len(got) != 1 {
		t.Fatalf("problems = %v", got)
	}
}

func readOut(t *testing.T, out, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestStaticReplacesSitemapAndRobots(t *testing.T) {
	res, out, err := buildSite(t, map[string]string{
		"sheaf.toml":         "url = \"https://x.org/\"\n",
		"index.md":           "# Home\n",
		"static/sitemap.xml": "mine-sitemap",
		"static/robots.txt":  "mine-robots",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := problems(res); len(got) != 0 {
		t.Fatalf("problems = %v", got)
	}
	if got := readOut(t, out, "sitemap.xml"); got != "mine-sitemap" {
		t.Errorf("sitemap.xml = %q", got)
	}
	if got := readOut(t, out, "robots.txt"); got != "mine-robots" {
		t.Errorf("robots.txt = %q", got)
	}
}

func TestRobotsOnlyAtTheHostRoot(t *testing.T) {
	for _, c := range []struct {
		url        string
		robots     bool
		sitemapURL string
	}{
		{"https://x.org", true, "https://x.org/sitemap.xml"},
		{"https://x.org/", true, "https://x.org/sitemap.xml"},
		{"https://x.org/notes", false, "https://x.org/notes/a.html"},
		{"https://x.org/notes/", false, "https://x.org/notes/a.html"},
	} {
		res, out, err := buildSite(t, map[string]string{
			"sheaf.toml": "url = " + strconv.Quote(c.url) + "\n",
			"index.md":   "# Home\n",
			"a.md":       "# A\n",
		}, true)
		if err != nil {
			t.Fatal(err)
		}
		if got := problems(res); len(got) != 0 {
			t.Fatalf("%s: problems = %v", c.url, got)
		}
		_, err = os.Stat(filepath.Join(out, "robots.txt"))
		if c.robots != (err == nil) {
			t.Errorf("%s: robots.txt written = %v, want %v", c.url, err == nil, c.robots)
		}
		if c.robots {
			if r := readOut(t, out, "robots.txt"); !strings.Contains(r, "Sitemap: "+c.sitemapURL) {
				t.Errorf("%s: robots.txt = %q", c.url, r)
			}
		}
		if sm := readOut(t, out, "sitemap.xml"); !strings.Contains(sm, "<loc>"+c.sitemapURL[:strings.LastIndex(c.sitemapURL, "/")+1]+"</loc>") {
			t.Errorf("%s: sitemap.xml = %q", c.url, sm)
		}
	}
}

func TestURLPathIsEscapedEverywhere(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"sheaf.toml": "url = \"https://x.org/my notes\"\n",
		"index.md":   "# Home\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if sm := readOut(t, out, "sitemap.xml"); !strings.Contains(sm, "<loc>https://x.org/my%20notes/</loc>") {
		t.Errorf("sitemap.xml = %q", sm)
	}
	if page := readOut(t, out, "index.html"); !strings.Contains(page, `<link rel="canonical" href="https://x.org/my%20notes/">`) {
		t.Errorf("index.html lacks an escaped canonical")
	}
	if _, err := os.Stat(filepath.Join(out, "robots.txt")); err == nil {
		t.Error("robots.txt written under a subpath")
	}
	// at the host root the robots.txt sitemap line is escaped like the rest
	_, out, err = buildSite(t, map[string]string{
		"sheaf.toml": "url = \"https://x.org\"\n",
		"index.md":   "# Home\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if r := readOut(t, out, "robots.txt"); !strings.Contains(r, "Sitemap: https://x.org/sitemap.xml\n") {
		t.Errorf("robots.txt = %q", r)
	}
}

// TestDraftsAndBadPagesStayOutOfEveryOutput pins that the stages agree: a
// draft or a page that failed to load is in no tag, A–Z or sitemap output.
func TestDraftsAndBadPagesStayOutOfEveryOutput(t *testing.T) {
	files := map[string]string{
		"sheaf.toml":        "url = \"https://x.org/\"\ntags = true\n",
		"index.md":          "# Home\n",
		"notes/index.md":    "---\ndraft: true\ntags: [secret]\n---\n# Secret Notes\n",
		"notes/child.md":    "# Child Page\n",
		"draft.md":          "---\ndraft: true\n---\n# Draft Leaf\n",
		"bad.md":            "---\ntitle: [\n---\n# Broken Page\n",
		"kept.md":           "---\ntags: [Visible]\n---\n# Kept\n",
		"notes/unsaid.md":   "---\ndraft: true\n---\n# Unsaid\n",
		"notes/nested.md":   "# Nested\n",
		"notes/deeper/x.md": "# Deep\n",
	}
	// check mode: only the bad page fails; the drafts are not pages
	res, _, err := buildSite(t, files, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := problems(res); len(got) != 1 || !strings.HasPrefix(got[0], "bad.md:2: front matter:") {
		t.Errorf("check problems = %v", got)
	}
	if res.Pages != 6 {
		t.Errorf("check: pages = %d, want 6", res.Pages)
	}
	// write mode, without the bad page
	delete(files, "bad.md")
	res, out, err := buildSite(t, files, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := problems(res); len(got) != 0 {
		t.Fatalf("problems = %v", got)
	}
	if _, err := os.Stat(filepath.Join(out, "tags", "secret.html")); !os.IsNotExist(err) {
		t.Error("tags/secret.html written for a draft's tag")
	}
	for _, name := range []string{"notes/child.html", "notes/nested.html", "notes/deeper/x.html", "kept.html", "index.html"} {
		if strings.Contains(readOut(t, out, name), "secret") {
			t.Errorf("%s links the draft's tag", name)
		}
	}
	for _, name := range []string{"draft.html", "notes/index.html", "notes/unsaid.html", "bad.html"} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("%s written", name)
		}
	}
	for _, name := range []string{"a-z.html", "tags.html", "tags/visible.html", "sitemap.xml"} {
		got := readOut(t, out, name)
		for _, bad := range []string{"Secret", "secret", "Draft Leaf", "draft.html", "Broken", "bad.html", "Unsaid", "notes/index.html"} {
			if strings.Contains(got, bad) {
				t.Errorf("%s mentions %q:\n%s", name, bad, got)
			}
		}
	}
	if az := readOut(t, out, "a-z.html"); !strings.Contains(az, "Child Page") || !strings.Contains(az, "Kept") {
		t.Errorf("a-z.html lacks the real pages:\n%s", az)
	}
}

func TestMermaidDiagrams(t *testing.T) {
	dir := t.TempDir()
	mmdc := filepath.Join(dir, "mmdc")
	script := "#!/bin/sh\n[ \"$1\" = --version ] && { echo 1; exit 0; }\n" +
		"while [ $# -gt 0 ]; do [ \"$1\" = -o ] && out=$2; shift; done\nprintf '<svg>ok</svg>' >\"$out\"\n"
	if err := os.WriteFile(mmdc, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	root := writeSite(t, map[string]string{
		"sheaf.toml": "[mermaid]\ncommand = \"" + mmdc + "\"\n",
		"index.md":   "# Home\n\n```mermaid\ngraph TD; a-->b\n```\n",
	})
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: root, Out: out, Write: true})
	if err != nil || res.Problems.Errors() != 0 {
		t.Fatalf("err=%v problems=%v", err, res.Problems.List)
	}
	html, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), "<figure class=\"diagram\">\n<svg>ok</svg>") {
		t.Errorf("index.html has no diagram:\n%s", html)
	}
	svgs, _ := filepath.Glob(filepath.Join(root, ".sheaf", "cache", "*.svg"))
	if len(svgs) != 1 {
		t.Errorf("cached SVGs = %d, want 1", len(svgs))
	}
}

func TestMermaidOffWithEmptyCommand(t *testing.T) {
	root := writeSite(t, map[string]string{
		"sheaf.toml": "[mermaid]\ncommand = \"\"\n",
		"index.md":   "# Home\n\n```mermaid\ngraph TD; a-->b\n```\n",
	})
	res, err := Run(Options{Root: root, Out: filepath.Join(t.TempDir(), "public")})
	if err != nil || len(res.Problems.List) != 0 {
		t.Fatalf("err=%v problems=%v", err, res.Problems.List)
	}
}

func TestCheckDoesNotRenderDiagrams(t *testing.T) {
	dir := t.TempDir()
	mmdc := filepath.Join(dir, "mmdc")
	if err := os.WriteFile(mmdc, []byte("#!/bin/sh\necho x >\""+filepath.Join(dir, "ran")+"\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := writeSite(t, map[string]string{
		"sheaf.toml": "[mermaid]\ncommand = \"" + mmdc + "\"\n",
		"index.md":   "# Home\n\n```mermaid\ngraph TD; a-->b\n```\n",
	})
	res, err := Run(Options{Root: root, Out: filepath.Join(t.TempDir(), "public")})
	if err != nil || res.Problems.Errors() != 0 {
		t.Fatalf("err=%v problems=%v", err, res.Problems.List)
	}
	if _, err := os.Stat(filepath.Join(root, ".sheaf")); !os.IsNotExist(err) {
		t.Errorf("check created .sheaf: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
		t.Error("check ran the diagram command")
	}
}

// With content = "…" only pages live in that folder; the settings, static/,
// theme/ and the output stay beside it.
func TestContentFolder(t *testing.T) {
	res, out, err := buildSite(t, map[string]string{
		"sheaf.toml":             "content = \"content\"\n",
		"content/index.md":       "# Home\n\n[Guide](guide/index.md) ![Hill](images/hill.svg)\n",
		"content/guide/index.md": "# Guide\n\n![Hill](../images/hill.svg) [Root](/images/hill.svg)\n",
		"content/theme/index.md": "# Theme\n\nAn ordinary folder in here.\n",
		"static/images/hill.svg": "<svg/>",
		"theme/extra.css":        "a{}",
		"outside.md":             "# Not a page\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Problems.Sorted() {
		t.Errorf("problem: %s", p)
	}
	if res.Pages != 3 {
		t.Errorf("pages = %d, want 3", res.Pages)
	}
	for _, name := range []string{"index.html", "guide/index.html", "theme/index.html", "images/hill.svg", "extra.css"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("missing %s", name)
		}
	}
	for _, name := range []string{"outside.html", "content"} {
		if _, err := os.Stat(filepath.Join(out, name)); err == nil {
			t.Errorf("%s should not be written", name)
		}
	}
	guide := readOut(t, out, "guide/index.html")
	if n := strings.Count(guide, `"../images/hill.svg"`); n != 2 {
		t.Errorf("links to the static file = %d, want 2", n)
	}
}

// Problems name files from the root, so that an editor can open them.
func TestContentFolderProblemsNameTheFile(t *testing.T) {
	res, _, err := buildSite(t, map[string]string{
		"sheaf.toml":       "content = \"content\"\ntags = true\n",
		"content/index.md": "# Home\n\n[Gone](gone.md)\n",
		"content/bad.md":   "---\ntitle: [\n---\n",
		"content/tags.md":  "---\ntags: [a]\n---\n",
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, p := range res.Problems.List {
		got[p.File] = true
	}
	for _, name := range []string{"content/index.md", "content/bad.md", "content/tags.md"} {
		if !got[name] {
			t.Errorf("no problem is filed under %s: %v", name, got)
		}
	}
}

func TestContentFolderMustBeAFolderInTheRoot(t *testing.T) {
	for _, value := range []string{"missing", "../elsewhere", "/tmp", "file"} {
		_, _, err := buildSite(t, map[string]string{
			"sheaf.toml": "content = \"" + value + "\"\n",
			"index.md":   "# Home\n",
			"file":       "",
		}, false)
		if err == nil || !strings.Contains(err.Error(), "content") {
			t.Errorf("content = %q: err = %v, want one naming content", value, err)
		}
	}
}

func TestSwitches(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"sheaf.toml": "style = \"airy\"\ntemperature = \"cold\"\nswitches = [\"mode\", \"temperature\", \"style\"]\n",
		"index.md":   "# Home\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	html := readOut(t, out, "index.html")
	for _, want := range []string{
		`data-style="airy" data-temperature="cold"`,
		`@import url("temperature.css") layer(sheaf);`,
		`@import url("styles/plain.css") layer(sheaf);`,
		`data-styles="plain airy compact cards"`,
		`data-switches="mode temperature style"`,
		`<div class="switches" hidden>`,
		`<button type="button" popovertarget="styles" data-name="style" data-label="Style">`,
		`<button type="button" data-name="temperature" data-label="Temperature">`,
		`<button type="button" data-name="mode" data-label="Mode">`,
		`<form class="choices" id="styles" autocomplete="off" popover>`, `<form class="choices" autocomplete="off">`,
		`name="style" value="plain"`, `name="temperature" value="hot"`, `name="mode" value="system"`,
		`content="#f3f8ff" media="(prefers-color-scheme: light)"`,
		`content="#0e1722" media="(prefers-color-scheme: dark)"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html lacks %s", want)
		}
	}
	readOut(t, out, "temperature.css")
}

// "styles" says which ones a reader can choose, and in which order.
func TestStylesOffered(t *testing.T) {
	for _, c := range []struct{ config, want, fails string }{
		{"", "plain airy compact cards mine", ""},
		{"styles = [\"mine\", \"plain\"]\n", "mine plain", ""},
		{"styles = [\"mine\", \"plain\"]\nstyle = \"plain\"\n", "mine plain", ""},
		{"styles = [\"mine\", \"gone\"]\n", "", `sheaf.toml: styles: "gone" is not one of plain, airy, compact, cards, mine`},
		{"styles = [\"mine\"]\nstyle = \"cards\"\n", "", `sheaf.toml: style: "cards" is not one of mine`},
		{"styles = [\"mine\", \"mine\"]\n", "", `sheaf.toml: styles: "mine" is there twice`},
	} {
		_, out, err := buildSite(t, map[string]string{
			"sheaf.toml": c.config + "switches = [\"style\"]\n", "index.md": "# Home\n", "theme/styles/mine.css": "h1 { margin: 0; }\n",
		}, true)
		if c.fails != "" {
			if err == nil || err.Error() != c.fails {
				t.Errorf("%q: got %v, want %s", c.config, err, c.fails)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		html := readOut(t, out, "index.html")
		if !strings.Contains(html, `data-styles="`+c.want+`"`) {
			t.Errorf("%q: the styles are not %s", c.config, c.want)
		}
		first := "cards"
		if c.config != "" {
			first = strings.Fields(c.want)[0]
		}
		if strings.Contains(c.config, "\nstyle = ") {
			first = "plain"
		}
		if !strings.Contains(html, `data-style="`+first+`"`) {
			t.Errorf("%q: the first style is not %s", c.config, first)
		}
		if _, err := os.Stat(filepath.Join(out, "styles", "airy.css")); (err == nil) != (c.config == "") {
			t.Errorf("%q: airy.css is there = %v", c.config, err == nil)
		}
	}
}

// "temperatures" does the same for those, and "neutral" stays the first that a
// reader sees when it is one of them.
func TestTemperaturesOffered(t *testing.T) {
	const all = "cold cool neutral warm hot"
	for _, c := range []struct{ config, want, first, fails string }{
		{"", all, "neutral", ""},
		{"temperatures = [\"cool\", \"neutral\", \"warm\"]\n", "cool neutral warm", "neutral", ""},
		{"temperatures = [\"warm\", \"cool\"]\n", "warm cool", "warm", ""},
		{"temperatures = [\"warm\", \"cool\"]\ntemperature = \"cool\"\n", "warm cool", "cool", ""},
		{"temperatures = [\"warm\"]\ntemperature = \"hot\"\n", "", "", `sheaf.toml: temperature: "hot" is not one of warm`},
		{"temperatures = [\"warm\", \"boiling\"]\n", "", "", `sheaf.toml: temperatures: "boiling" is not one of cold, cool, neutral, warm, hot`},
		{"temperatures = [\"warm\", \"warm\"]\n", "", "", `sheaf.toml: temperatures: "warm" is there twice`},
	} {
		_, out, err := buildSite(t, map[string]string{"sheaf.toml": c.config + "switches = [\"temperature\"]\n", "index.md": "# Home\n"}, true)
		if c.fails != "" {
			if err == nil || err.Error() != c.fails {
				t.Errorf("%q: got %v, want %s", c.config, err, c.fails)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		html := readOut(t, out, "index.html")
		for _, want := range []string{`data-temperatures="` + c.want + `"`, `data-temperature="` + c.first + `"`} {
			if !strings.Contains(html, want) {
				t.Errorf("%q: index.html lacks %s", c.config, want)
			}
		}
		for _, name := range strings.Fields(all) {
			offered := slices.Contains(strings.Fields(c.want), name)
			if strings.Contains(html, `name="temperature" value="`+name+`"`) != offered {
				t.Errorf("%q: %s is in the list = %v", c.config, name, !offered)
			}
		}
	}
}

// One button can hold all that a reader can choose. The languages in it are
// links, so it is there without a script when the site has them.
func TestSettingsButton(t *testing.T) {
	const on, switches, arabic = "settings-button = true\n", "switches = [\"mode\", \"style\"]\n", "\n[[translations]]\nlanguage = \"ar\"\n"
	for _, c := range []struct {
		config     string
		has, lacks []string
	}{
		{switches + arabic, []string{`<div class="switch">`, `class="icon language"`}, []string{`id="settings"`}},
		{on + switches + arabic, []string{
			`<div class="settings-menu switch">`, `popovertarget="settings" aria-label="Settings"`, `<form class="switches" autocomplete="off" hidden>`,
			`name="mode" value="dark"`, `name="style" value="airy"`, `<span class="choice" aria-current="true">English</span>`,
			`<a class="choice" href="ar/index.html" hreflang="ar" lang="ar">العربية</a>`,
		}, []string{`class="icon language"`, `<div class="switch">`, `id="styles"`}},
		{on + switches, []string{`<div class="settings-menu switch" hidden>`}, []string{"Language"}},
		{on + arabic, []string{`<div class="settings-menu switch">`}, []string{`class="switches"`}},
		{on, nil, []string{`id="settings"`}},
	} {
		_, out, err := buildSite(t, map[string]string{"sheaf.toml": c.config, "index.md": "# Home\n", "index.ar.md": "# البداية\n"}, true)
		if err != nil {
			t.Fatal(err)
		}
		html := readOut(t, out, "index.html")
		for _, want := range c.has {
			if !strings.Contains(html, want) {
				t.Errorf("%q: index.html lacks %s", c.config, want)
			}
		}
		for _, no := range c.lacks {
			if strings.Contains(html, no) {
				t.Errorf("%q: index.html has %s", c.config, no)
			}
		}
	}
}

func TestNoSwitchesNoScript(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{"index.md": "# Home\n"}, true)
	if err != nil {
		t.Fatal(err)
	}
	html := readOut(t, out, "index.html")
	for _, no := range []string{"switch.js", "switches"} {
		if strings.Contains(html, no) {
			t.Errorf("index.html has %s, which no setting asked for", no)
		}
	}
	if !strings.Contains(html, `data-style="cards" data-temperature="neutral"`) {
		t.Error("the default look is not cards, neutral")
	}
	readOut(t, out, "temperature.css")
}

// A palette without the five greys keeps its own, unless sheaf.toml asks.
func TestNoDefaultTemperatureWithoutGreys(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"theme/colors.css": ":root {\n\t--bg-primary: #ffffff;\n}\n",
		"index.md":         "# Home\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readOut(t, out, "index.html"), "temperature") {
		t.Error("index.html has a temperature, which the palette does not")
	}
}

func TestTemperatureNeedsAPaletteWithOne(t *testing.T) {
	_, _, err := buildSite(t, map[string]string{
		"sheaf.toml":       "temperature = \"cold\"\n",
		"theme/colors.css": ":root {\n\t--bg-primary: #ffffff;\n}\n",
		"index.md":         "# Home\n",
	}, false)
	if err == nil || !strings.Contains(err.Error(), "temperature") {
		t.Errorf("err = %v, want one naming temperature", err)
	}
}

// An icon says nothing to a screen reader, so each link keeps its name.
func TestSiteLinksAreNamedIcons(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{"sheaf.toml": "tags = true\n", "index.md": "---\ntags: [x]\n---\n\n# Home\n"}, true)
	if err != nil {
		t.Fatal(err)
	}
	html := readOut(t, out, "index.html")
	for _, want := range []string{
		`<a href="a-z.html" aria-label="A–Z" title="A–Z"><span class="icon a-z"></span></a>`,
		`<a href="tags.html" aria-label="Tags" title="Tags"><span class="icon tags"></span></a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html lacks %s", want)
		}
	}
}

// The search is first, then the site's own links, then the rest. One without an icon is words, which
// a phone has in the menu.
func TestHeaderLinks(t *testing.T) {
	files := map[string]string{
		"sheaf.toml": "[[links]]\ntitle = \"Git\"\nurl = \"https://git.example/?a=1&b=2\"\nicon = \"images/my git.svg\"\n\n" +
			"[[links]]\ntitle = \"Blog\"\nurl = \"https://blog.example\"\n",
		"static/images/my git.svg": "<svg xmlns=\"http://www.w3.org/2000/svg\"/>",
		"docs/index.md":            "# Docs\n",
		"index.md":                 "# Home\n",
	}
	_, out, err := buildSite(t, files, true)
	if err != nil {
		t.Fatal(err)
	}
	html := readOut(t, out, "docs/index.html")
	for _, want := range []string{
		`<nav class="site-links" aria-label="Site">
<button class="open-search" type="button" data-root="../" data-index="../search-index.js" aria-label="Search" title="Search" hidden><span class="icon search-site"></span></button>
<a href="https://git.example/?a=1&amp;b=2" aria-label="Git" title="Git"><span class="icon" style="mask-image: url('../images/my%20git.svg')"></span></a>
<a class="text-link" href="https://blog.example">Blog</a>
<a href="../a-z.html"`,
		`<ul class="menu-links">
<li><a href="https://blog.example">Blog</a></li>
</ul>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("docs/index.html lacks %s", want)
		}
	}

	delete(files, "static/images/my git.svg")
	if _, _, err := buildSite(t, files, true); err == nil || !strings.Contains(err.Error(), `"images/my git.svg": no such file in static/`) {
		t.Errorf("err = %v, want one naming the icon", err)
	}

	_, out, err = buildSite(t, map[string]string{"index.md": "# Home\n"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if html := readOut(t, out, "index.html"); strings.Contains(html, "menu-links") {
		t.Error("a site without links has a list for them")
	}
}

// An icon that sheaf has needs no file: its class takes the picture from CSS.
func TestHeaderLinkWithOwnIcon(t *testing.T) {
	config := func(icon string) map[string]string {
		return map[string]string{
			"sheaf.toml": "[[links]]\ntitle = \"Code\"\nurl = \"https://code.example\"\nicon = \"" + icon + "\"\n",
			"index.md":   "# Home\n",
		}
	}
	for _, icon := range []string{"github", "gitlab", "codeberg", "forgejo", "sourcehut", "git", "blog"} {
		_, out, err := buildSite(t, config(icon), true)
		if err != nil {
			t.Fatal(err)
		}
		html := readOut(t, out, "index.html")
		if want := `<a href="https://code.example" aria-label="Code" title="Code"><span class="icon ` + icon + `"></span></a>`; !strings.Contains(html, want) {
			t.Errorf("index.html lacks %s", want)
		}
		if strings.Contains(html, "menu-links") {
			t.Errorf("the link with the icon %s is also in the menu, as words", icon)
		}
	}
	if _, _, err := buildSite(t, config("gihub"), true); err == nil || !strings.Contains(err.Error(), "no such file in static/, and sheaf's own are github, gitlab, codeberg, forgejo, sourcehut, git, blog") {
		t.Errorf("err = %v, want one with the icons there are", err)
	}
}

// Several links behind one icon. It opens without a script.
// new-tab is for one link, or for all in a menu.
func TestHeaderLinkNewTab(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"sheaf.toml": "[[links]]\ntitle = \"A\"\nurl = \"https://a.example\"\nicon = \"git\"\nnew-tab = true\n" +
			"[[links]]\ntitle = \"B\"\nurl = \"https://b.example\"\nnew-tab = true\n" +
			"[[links]]\ntitle = \"C\"\nurl = \"https://c.example\"\nicon = \"git\"\n" +
			"[[links]]\ntitle = \"All\"\nicon = \"git\"\nnew-tab = true\n" +
			"[[links.menu]]\ntitle = \"D\"\nurl = \"https://d.example\"\n" +
			"[[links]]\ntitle = \"One\"\nicon = \"git\"\n" +
			"[[links.menu]]\ntitle = \"E\"\nurl = \"https://e.example\"\nnew-tab = true\n" +
			"[[links.menu]]\ntitle = \"F\"\nurl = \"https://f.example\"\n",
		"index.md": "# Home\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	html := readOut(t, out, "index.html")
	const tab = ` target="_blank" rel="noopener"`
	for site, want := range map[string]int{"a": 1, "b": 2, "c": 0, "d": 1, "e": 1, "f": 0} { // b is in the menu of phones too
		href := `href="https://` + site + `.example"`
		if !strings.Contains(html, href) || strings.Count(html, href+tab) != want {
			t.Errorf("%s opens a new tab %d times, want %d", site, strings.Count(html, href+tab), want)
		}
	}
}

func TestHeaderLinkMenu(t *testing.T) {
	files := map[string]string{
		"sheaf.toml": "[[links]]\ntitle = \"Source\"\nicon = \"git\"\n" +
			"[[links.menu]]\ntitle = \"GitHub\"\nurl = \"https://github.com/me\"\nicon = \"github\"\n" +
			"[[links.menu]]\ntitle = \"Mine\"\nurl = \"https://git.example\"\nicon = \"my.svg\"\n" +
			"[[links.menu]]\ntitle = \"Mirror\"\nurl = \"https://mirror.example\"\n",
		"static/my.svg":      "<svg xmlns=\"http://www.w3.org/2000/svg\"/>",
		"docs/deep/index.md": "# Deep\n",
		"docs/index.md":      "# Docs\n",
		"index.md":           "# Home\n",
	}
	_, out, err := buildSite(t, files, true)
	if err != nil {
		t.Fatal(err)
	}
	for page, root := range map[string]string{"index.html": "", "docs/index.html": "../", "docs/deep/index.html": "../../"} {
		html := readOut(t, out, page)
		want := `<span class="icon search-site"></span></button>
<div class="switch">
<button type="button" popovertarget="links-0" aria-label="Source"><span class="icon git"></span></button>
<ul class="choices" id="links-0" popover>
<li><a class="choice" href="https://github.com/me"><span class="icon github"></span>GitHub</a></li>
<li><a class="choice" href="https://git.example"><span class="icon" style="mask-image: url('` + root + `my.svg')"></span>Mine</a></li>
<li><a class="choice" href="https://mirror.example">Mirror</a></li>
</ul>
</div>
<a href="` + root + `a-z.html"`
		if !strings.Contains(html, want) {
			t.Errorf("%s lacks %s", page, want)
		}
		if strings.Contains(html, "menu-links") {
			t.Errorf("%s has the links in the left part too", page)
		}
	}

	files["sheaf.toml"] = strings.Replace(files["sheaf.toml"], "my.svg", "no.svg", 1)
	if _, _, err := buildSite(t, files, true); err == nil || !strings.Contains(err.Error(), `"no.svg": no such file in static/`) {
		t.Errorf("err = %v, want one naming the icon", err)
	}
}

// Those that icon-order names come first; the rest keep their usual order.
func TestIconOrder(t *testing.T) {
	const rest = "tags = true\nswitches = [\"mode\"]\n\n[[translations]]\nlanguage = \"ar\"\n\n" +
		"[[links]]\ntitle = \"Code\"\nurl = \"https://code.example\"\nicon = \"git\"\n"
	marks := map[string]string{
		"search": `class="open-search"`, "links": "https://code.example", "pages-index": `"icon a-z"`,
		"tags": `"icon tags"`, "translations": `"icon language"`, "switches": `"icon mode"`, "gear": `"icon settings"`,
	}
	for _, tt := range []struct{ config, want string }{
		{"", "search links pages-index tags translations switches"},
		{`icon-order = ["switches", "links"]`, "switches links search pages-index tags translations"},
		{`icon-order = ["translations", "tags", "pages-index", "switches", "links", "search"]`, "translations tags pages-index switches links search"},
		// The languages are behind the gear, which has the place of the switches
		{"settings-button = true\nicon-order = [\"translations\", \"switches\", \"tags\"]", "gear tags search links pages-index"},
	} {
		_, out, err := buildSite(t, map[string]string{
			"sheaf.toml": tt.config + "\n" + rest, "index.md": "---\ntags: [a]\n---\n# Home\n", "index.ar.md": "# Home\n",
		}, true)
		if err != nil {
			t.Fatal(err)
		}
		html := readOut(t, out, "index.html")
		html = html[strings.Index(html, `<nav class="site-links"`):strings.Index(html, "</header>")]
		last := -1
		for _, name := range strings.Fields(tt.want) {
			at := strings.Index(html, marks[name])
			if at <= last {
				t.Errorf("%q: %s is not where it should be, in %s, in:\n%s", tt.config, name, tt.want, html)
				break
			}
			last = at
		}
		if strings.Count(html, "</nav>") != 1 || !strings.HasSuffix(strings.TrimSpace(html), "</nav>") {
			t.Errorf("%q: not all of the icons are in one place", tt.config)
		}
	}
	if _, _, err := buildSite(t, map[string]string{"sheaf.toml": `icon-order = ["serch"]`, "index.md": "# Home\n"}, true); err == nil || !strings.Contains(err.Error(), "icon-order") {
		t.Errorf("err = %v, want one about icon-order", err)
	}
}

func TestSiteStyle(t *testing.T) {
	files := map[string]string{
		"sheaf.toml":             "style = \"ocean\"\nswitches = [\"style\"]\n",
		"theme/styles/ocean.css": ":root { --radius: 0; }\n",
		"theme/custom.css":       ":root { --text-width: 50rem; }\n",
		"docs/index.md":          "# Docs\n",
		"index.md":               "# Home\n",
	}
	_, out, err := buildSite(t, files, true)
	if err != nil {
		t.Fatal(err)
	}
	html := readOut(t, out, "docs/index.html")
	for _, want := range []string{
		`data-style="ocean"`,
		`data-styles="plain airy compact cards ocean"`,
		`@import url("../styles/ocean.css") layer(sheaf);`,
		`<link rel="stylesheet" href="../custom.css">`,
		`name="style" value="ocean"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("docs/index.html lacks %s", want)
		}
	}
	if css := readOut(t, out, "styles/ocean.css"); !strings.Contains(css, `:root[data-style="ocean"] {`) {
		t.Errorf("styles/ocean.css = %s", css)
	}
	if css := readOut(t, out, "custom.css"); css != files["theme/custom.css"] {
		t.Errorf("custom.css = %s", css)
	}

	// Without the menu, only the site's own style is written and loaded
	files["sheaf.toml"] = "style = \"ocean\"\n"
	_, out, err = buildSite(t, files, true)
	if err != nil {
		t.Fatal(err)
	}
	if html := readOut(t, out, "index.html"); strings.Contains(html, "cards") {
		t.Error("index.html names a style that it does not use")
	}
	if _, err := os.Stat(filepath.Join(out, "styles", "cards.css")); err == nil {
		t.Error("styles/cards.css is written, but not used")
	}
}

func TestSiteStyleFolder(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"sheaf.toml":                         "style = \"ocean\"\n",
		"theme/styles/ocean/text.css":        "h1 { background: url(images/wave.svg); }\n",
		"theme/styles/ocean/images/wave.svg": "<svg/>",
		"index.md":                           "# Home\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if css := readOut(t, out, "styles/ocean.css"); !strings.Contains(css, `url("ocean/images/wave.svg")`) {
		t.Errorf("styles/ocean.css = %s", css)
	}
	readOut(t, out, "styles/ocean/images/wave.svg")
	if _, err := os.Stat(filepath.Join(out, "styles", "ocean", "text.css")); err == nil {
		t.Error("a part of the style is also written by itself")
	}
}

func TestUnknownStyle(t *testing.T) {
	_, _, err := buildSite(t, map[string]string{"sheaf.toml": "style = \"fancy\"\n", "index.md": "# Home\n"}, false)
	if err == nil || err.Error() != `sheaf.toml: style: "fancy" is not one of plain, airy, compact, cards` {
		t.Errorf("err = %v", err)
	}
}

// A folder's README.md does all that an index.md does: its name and place in the
// menu, its tags, and links to the folder.
func TestReadmeAsIndex(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"sheaf.toml":     "tags = true\n",
		"README.md":      "# Home\n\n[Dir](os/) [Bare](os) [File](os/README.md)\n",
		"os/README.md":   "---\ntags: [systems]\n---\n# Operating Systems\n\n[Up](../) [Top](/)\n",
		"os/arch.md":     "# Arch\n\n[Up](README.md)\n",
		"both/index.md":  "# Both\n\n[About](README.md)\n",
		"both/README.md": "# About\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	for name, wants := range map[string][]string{
		"index.html": {
			`<title>Home</title>`,
			`<a href="os/index.html">Dir</a> <a href="os/index.html">Bare</a> <a href="os/index.html">File</a>`,
			`<li><a href="os/index.html">Operating Systems</a></li>`,
		},
		"os/index.html":    {`<a href="../index.html">Up</a> <a href="../index.html">Top</a>`},
		"os/arch.html":     {`<a href="index.html">Up</a>`, `<a href="../tags/systems.html" rel="tag">`, `<a href="index.html">Operating Systems</a>`},
		"both/index.html":  {`<a href="README.html">About</a>`},
		"both/README.html": {`<a href="index.html">Both</a>`},
	} {
		html := readOut(t, out, name)
		for _, want := range wants {
			if !strings.Contains(html, want) {
				t.Errorf("%s lacks %s", name, want)
			}
		}
	}
}

// A section in the top bar drops down what is in it, as deep as sheaf.toml says.
func TestDropdowns(t *testing.T) {
	files := map[string]string{
		"index.md":                "# Home\n",
		"mobile/index.md":         "# Mobile\n",
		"mobile/android/index.md": "# Android\n",
		"mobile/android/setup.md": "# Setup\n",
		"mobile/ios/build.md":     "# Build\n",
		"empty/index.md":          "# Alone\n",
	}
	header := func(config string) string {
		t.Helper()
		files["sheaf.toml"] = config
		_, out, err := buildSite(t, files, true)
		if err != nil {
			t.Fatal(err)
		}
		html, _, _ := strings.Cut(readOut(t, out, "mobile/android/setup.html"), "</header>")
		return html
	}
	one := `<li><a href="../index.html" aria-current="true">Mobile</a>
<div class="dropdown"><ul>
<li><a href="index.html">Android</a></li>
<li><a href="../ios/build.html">Ios</a></li>
</ul></div></li>`
	two := `<div class="dropdown"><ul>
<li><a href="index.html">Android</a><ul>
<li><a href="setup.html" aria-current="page">Setup</a></li>
</ul></li>
<li><span>Ios</span><ul>
<li><a href="../ios/build.html">Build</a></li>
</ul></li>
</ul></div>`
	for config, want := range map[string]string{"": one, "dropdown-levels = 1\n": one, "dropdown-levels = 2\n": two, "dropdown-levels = 9\n": two} {
		if html := header(config); !strings.Contains(html, want) {
			t.Errorf("%q: the top bar lacks\n%s\nin\n%s", config, want, html)
		}
	}
	if html := header(""); strings.Count(html, "dropdown") != 1 {
		t.Error("a section with only its own page drops down")
	}
	if html := header("dropdown-levels = 0\n"); strings.Contains(html, "dropdown") {
		t.Error("dropdown-levels = 0 still has dropdowns")
	}
	files["sheaf.toml"] = "dropdown-levels = -1\n"
	if _, _, err := buildSite(t, files, true); err == nil || !strings.Contains(err.Error(), "dropdown-levels") {
		t.Errorf("err = %v, want one naming dropdown-levels", err)
	}
}

// "separator: true" puts a line above a page or a folder in the dropdown.
func TestDropdownSeparator(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"index.md":      "# Home\n",
		"os/a.md":       "# A\n",
		"os/b.md":       "---\nseparator: true\n---\n# B\n",
		"os/c/index.md": "---\nseparator: true\n---\n# C\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	want := `<div class="dropdown"><ul>
<li><a href="os/a.html">A</a></li>
<li class="separator"><a href="os/b.html">B</a></li>
<li class="separator"><a href="os/c/index.html">C</a></li>
</ul></div>`
	if html := readOut(t, out, "index.html"); !strings.Contains(html, want) {
		t.Errorf("index.html lacks\n%s", want)
	}
}

// Headings of the third level are in a part that closes, under the one of the
// second level; the list has a button to close all of them, for the script.
func TestHeadingsCollapse(t *testing.T) {
	_, out, err := buildSite(t, map[string]string{
		"index.md": "# Home\n\n### Early\n\n## One\n\n### In one\n\n### Also\n\n#### Deep\n\n## Two\n",
		"flat.md":  "# Flat\n\n## One\n\n## Two\n",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	list := `<ul>
<li class="toc-3"><a href="#early">Early</a></li>
<li class="toc-2"><details open><summary><a href="#one">One</a></summary>
<ul>
<li class="toc-3"><a href="#in-one">In one</a></li>
<li class="toc-3"><a href="#also">Also</a></li>
</ul></details></li>
<li class="toc-2"><a href="#two">Two</a></li>
</ul>`
	html := readOut(t, out, "index.html")
	if n := strings.Count(html, list); n != 2 {
		t.Errorf("the list is there %d times, want 2, at the right and on a narrow screen:\n%s", n, html)
	}
	button := `<button class="toc-toggle" type="button" aria-label="Collapse all" title="Collapse all" hidden><span class="icon collapse-all"></span></button>`
	if strings.Count(html, button) != 1 {
		t.Errorf("index.html lacks %s", button)
	}
	if flat := readOut(t, out, "flat.html"); strings.Contains(flat, "toc-toggle") {
		t.Error("a page with nothing to close has the button")
	}
}

func TestLineNumbersSetting(t *testing.T) {
	for config, want := range map[string]bool{"": true, "line-numbers = true\n": true, "line-numbers = false\n": false} {
		_, out, err := buildSite(t, map[string]string{"sheaf.toml": config, "index.md": "# Home\n\n```go\na\nb\n```\n"}, true)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(readOut(t, out, "index.html"), "line-numbers"); got != want {
			t.Errorf("%q: numbered = %v, want %v", config, got, want)
		}
	}
}

// Tags show only when the site asks for them, and has one. Search knows them in
// any case.
func TestTagsSetting(t *testing.T) {
	tagged, plain := "---\ntags: [linux]\n---\n# Home\n", "# Home\n"
	for _, c := range []struct {
		config, page string
		want         bool
	}{
		{"", tagged, false},
		{"tags = false\n", tagged, false},
		{"tags = true\n", tagged, true},
		{"tags = true\n", plain, false},
	} {
		_, out, err := buildSite(t, map[string]string{"sheaf.toml": c.config, "index.md": c.page}, true)
		if err != nil {
			t.Fatal(err)
		}
		html := readOut(t, out, "index.html")
		for _, part := range []string{`href="tags.html"`, `class="page-tags"`} {
			if got := strings.Contains(html, part); got != c.want {
				t.Errorf("%q, %q: %s = %v, want %v", c.config, c.page, part, got, c.want)
			}
		}
		for _, name := range []string{"tags.html", "tags"} {
			if _, err := os.Stat(filepath.Join(out, name)); (err == nil) != c.want {
				t.Errorf("%q, %q: %s is there = %v, want %v", c.config, c.page, name, err == nil, c.want)
			}
		}
		if got, want := strings.Contains(readOut(t, out, "search-index.js"), `"linux"`), c.page == tagged; got != want {
			t.Errorf("%q, %q: the search knows the tag = %v, want %v", c.config, c.page, got, want)
		}
	}
}

// The A–Z page is there unless the site turns it off. Then a page of the site can
// have its name.
func TestAZSetting(t *testing.T) {
	for config, want := range map[string]bool{"": true, "pages-index = true\n": true, "pages-index = false\n": false} {
		_, out, err := buildSite(t, map[string]string{
			"sheaf.toml": "url = \"https://x.org/\"\n" + config + "\n[[translations]]\nlanguage = \"ar\"\n",
			"index.md":   "# Home\n", "index.ar.md": "# البداية\n",
		}, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"index.html", "ar/index.html", "sitemap.xml"} {
			if got := strings.Contains(readOut(t, out, name), "a-z"); got != want {
				t.Errorf("%q: %s has the A–Z page = %v, want %v", config, name, got, want)
			}
		}
		for _, name := range []string{"a-z.html", "ar/a-z.html"} {
			if _, err := os.Stat(filepath.Join(out, name)); (err == nil) != want {
				t.Errorf("%q: %s is there = %v, want %v", config, name, err == nil, want)
			}
		}
	}
	res, _, err := buildSite(t, map[string]string{"sheaf.toml": "pages-index = false\n", "index.md": "# Home\n", "a-z.md": "# Mine\n"}, false)
	if err != nil || len(res.Problems.List) != 0 {
		t.Errorf("a page named a-z.md: %v, %v", err, res.Problems.List)
	}
}

// A section of one page has nothing for the left part: it is not there, nor is
// its button. Links of the site's own, which a phone shows in it, keep it there.
func TestNoEmptyMenu(t *testing.T) {
	files := map[string]string{
		"index.md":      "# Home\n",
		"one/index.md":  "# One\n",
		"many/index.md": "# Many\n",
		"many/page.md":  "# Page\n",
	}
	menus := func() map[string]string {
		_, out, err := buildSite(t, files, true)
		if err != nil {
			t.Fatal(err)
		}
		found := map[string]string{}
		for _, name := range []string{"index.html", "one/index.html", "many/index.html"} {
			html := readOut(t, out, name)
			found[name] = regexp.MustCompile(`class="menu( no-pages)?"`).FindString(html)
			if strings.Contains(html, `class="menu-button"`) != (found[name] != "") {
				t.Errorf("%s: the button and the menu are not together", name)
			}
		}
		return found
	}
	const menu, links = `class="menu"`, `class="menu no-pages"`
	if got := menus(); got["index.html"] != menu || got["many/index.html"] != menu || got["one/index.html"] != "" {
		t.Errorf("menus = %q", got)
	}
	files["sheaf.toml"] = "[[links]]\ntitle = \"Forum\"\nurl = \"https://forum.example/\"\n"
	if got := menus(); got["index.html"] != menu || got["many/index.html"] != menu || got["one/index.html"] != links {
		t.Errorf("with a link of the site's own, menus = %q", got)
	}
}

// The fonts for equations are large, so only a site with equations gets them.
func TestMathFontOnlyWithEquations(t *testing.T) {
	for page, want := range map[string]bool{"# Home\n\nIt costs $5.\n": false, "# Home\n\nIt is $x$.\n": true} {
		_, out, err := buildSite(t, map[string]string{"sheaf.toml": "[math]\ncommand = \"no-such-pandoc\"\n", "index.md": page}, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"latinmodern-math.woff2", "latinmodern-math.txt", "stix-two-math.woff2", "libertinus-math.woff2"} {
			_, err := os.Stat(filepath.Join(out, "fonts", name))
			if got := err == nil; got != want {
				t.Errorf("%q: %s is there: %v, want %v", page, name, got, want)
			}
		}
	}
}

func TestSearchFiles(t *testing.T) {
	for config, want := range map[string]bool{"": true, "search = \"pagefind\"\n": false, "search = \"\"\n": false} {
		_, out, err := buildSite(t, map[string]string{
			"sheaf.toml": config, "index.md": "# Home\n\nFind me.\n", "draft.md": "---\ndraft: true\n---\n# Draft\n\nSecret.\n",
		}, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"search.js", "search-index.js"} {
			if _, err := os.Stat(filepath.Join(out, name)); (err == nil) != want {
				t.Errorf("%q: %s is there: %v, want %v", config, name, err == nil, want)
			}
		}
		if !want {
			continue
		}
		index := readOut(t, out, "search-index.js")
		if !strings.Contains(index, "Find me.") || strings.Contains(index, "Secret") {
			t.Errorf("index = %s", index)
		}
	}
}
