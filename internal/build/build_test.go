package build

import (
	"bytes"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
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
		`<a class="brand" href="a.html">` + name + "</a>",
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
	if res.Pages != 2 || res.FailedPages != 1 {
		t.Errorf("pages=%d failed=%d, want 2 and 1; problems: %q", res.Pages, res.FailedPages, problems(res))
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
	if got := problems(res); !slices.Equal(got, want) || res.FailedPages != 0 {
		t.Errorf("problems = %q failed=%d, want %q and 0", got, res.FailedPages, want)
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
		"sheaf.toml":     "url = \"https://x.org/\"\nsections = [\"docs\", \"nope\"]\n",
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
	if idx := read("tags.html"); !strings.Contains(idx, `<a href="tags/open-bsd.html">open-bsd</a> (1)`) {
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
		"index.md": "---\ntags: [index]\n---\n# Home\n",
		"a.md":     "---\ntags: [Linux]\n---\n# Alpha\n",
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
	for _, want := range []string{"<h1>Tags</h1>", `<a href="tags/index.html">index</a> (2)`, `<a href="tags/linux.html">linux</a> (1)`} {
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
		"sheaf.toml":        "url = \"https://x.org/\"\n",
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
	if res.FailedPages != 1 || res.Pages != 6 {
		t.Errorf("check: pages = %d, failed = %d; want 6, 1", res.Pages, res.FailedPages)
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
