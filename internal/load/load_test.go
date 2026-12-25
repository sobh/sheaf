package load

import (
	"os"
	"path/filepath"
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
	pages, err := Pages(root, []string{"lists/scripts"}, []string{filepath.Join(root, "public")}, &ps)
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
