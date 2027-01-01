package tags

import (
	"slices"
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/site"
)

func TestNormalize(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Open BSD", "open-bsd"},
		{"  shell  ", "shell"},
		{"open-bsd", "open-bsd"},
		{"a \t b", "a-b"},
		{"", ""},
		{"C/C++", "c-c++"},
		{"..", ""},
		{"a?b", "a-b"},
		{"c#", "c"},
		{"x:y\\z", "x-y-z"},
		{"-.a.-", "a"},
		{"a__b", "a__b"},
		{strings.Repeat("é", 300), strings.Repeat("é", 100)},
	} {
		if got := Normalize(c.in); got != c.want {
			t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func page(src, title string, tags ...string) *site.Page {
	return &site.Page{Src: src, Out: strings.TrimSuffix(src, ".md") + ".html", Title: title, Meta: site.Meta{Tags: tags}}
}

func TestAssignInherits(t *testing.T) {
	root := page("index.md", "Home", "notes")
	sw := page("software/index.md", "Software", "Software")
	os := page("software/os/index.md", "OS")
	arch := page("software/os/arch.md", "Arch", "Linux", "software")
	lone := page("trading/x.md", "X")
	Assign([]*site.Page{root, sw, os, arch, lone}, &site.Problems{})
	cases := map[*site.Page]string{
		root: "notes",
		sw:   "notes software",
		os:   "notes software",
		arch: "linux notes software",
		lone: "notes",
	}
	for p, want := range cases {
		if got := strings.Join(p.Tags, " "); got != want {
			t.Errorf("%s tags = %q, want %q", p.Src, got, want)
		}
	}
}

func TestIndex(t *testing.T) {
	b := page("b.md", "beta", "x")
	a := page("a.md", "Alpha", "x", "y")
	Assign([]*site.Page{b, a}, &site.Problems{})
	idx := Index([]*site.Page{b, a})
	if len(idx) != 2 || idx[0].Name != "x" || idx[1].Name != "y" {
		t.Fatalf("index = %+v", idx)
	}
	if idx[0].Pages[0] != a || idx[0].Pages[1] != b {
		t.Errorf("x pages not sorted by label: %v", idx[0].Pages)
	}
}

func TestOut(t *testing.T) {
	if Out("open-bsd") != "tags/open-bsd.html" || site.TagIndexOut != "tags.html" {
		t.Error("tag output paths")
	}
}

func TestAssignWarnsOnEmptyTag(t *testing.T) {
	root := page("index.md", "Home", "..")
	a := page("a.md", "A", "ok", "??")
	var ps site.Problems
	Assign([]*site.Page{root, a}, &ps)
	if got := strings.Join(a.Tags, " "); got != "ok" {
		t.Errorf("tags = %q", got)
	}
	var got []string
	for _, p := range ps.List {
		got = append(got, p.String())
	}
	want := `a.md: warning: tag "??" is empty once normalised; dropped|index.md: warning: tag ".." is empty once normalised; dropped`
	if strings.Join(sorted(got), "|") != want {
		t.Errorf("problems = %q", got)
	}
}

func sorted(s []string) []string {
	slices.Sort(s)
	return s
}

func TestNormalizeDropsDots(t *testing.T) {
	if got := Normalize("v1.2."); got != "v1-2" {
		t.Errorf("Normalize = %q", got)
	}
}
