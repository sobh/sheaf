package site

import (
	"strings"
	"testing"
)

func TestProblems(t *testing.T) {
	var ps Problems
	ps.Errorf("b.md", 9, "link to %s: no such page", "x.md")
	ps.Warnf("a.md", 2, "diagram failed")
	ps.Errorf("a.md", 5, "bad")
	ps.Errorf("c.md", 0, "template: boom")
	var got []string
	for _, p := range ps.Sorted() {
		got = append(got, p.String())
	}
	want := "a.md:2: warning: diagram failed|a.md:5: bad|b.md:9: link to x.md: no such page|c.md: template: boom"
	if strings.Join(got, "|") != want {
		t.Errorf("got  %s\nwant %s", strings.Join(got, "|"), want)
	}
	if ps.Errors() != 3 {
		t.Errorf("errors=%d, want 3", ps.Errors())
	}
}

func TestLabelAndHeadings(t *testing.T) {
	p := &Page{Title: "Arch Linux install", Headings: []Heading{{Level: 2, ID: "setup"}}}
	if p.Label() != "Arch Linux install" {
		t.Errorf("label = %q, want the title", p.Label())
	}
	p.Meta.Nav = "Arch"
	if p.Label() != "Arch" {
		t.Errorf("label = %q, want nav", p.Label())
	}
	if !p.HasHeading("setup") || p.HasHeading("nope") {
		t.Error("HasHeading is wrong")
	}
}

func TestRoot(t *testing.T) {
	cases := map[string]string{"index.html": "", "a/b.html": "../", "a/b/c.html": "../../"}
	for in, want := range cases {
		if got := Root(in); got != want {
			t.Errorf("Root(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRel(t *testing.T) {
	cases := []struct{ from, to, want string }{
		{"index.html", "a.html", "a.html"},
		{"a/b.html", "a/c.html", "c.html"},
		{"a/b.html", "index.html", "../index.html"},
		{"a/b.html", "c/d.html", "../c/d.html"},
		{"index.html", "a b.html", "a%20b.html"},
		{"index.html", "c#.html", "c%23.html"},
		{"index.html", "q?.html", "q%3F.html"},
		{"index.html", "50%.html", "50%25.html"},
		{"x y/i.html", "x y/c#.html", "c%23.html"},
		{"a/i.html", "x y/c#.html", "../x%20y/c%23.html"},
	}
	for _, c := range cases {
		if got := Rel(c.from, c.to); got != c.want {
			t.Errorf("Rel(%q, %q) = %q, want %q", c.from, c.to, got, c.want)
		}
	}
}

func TestNameTitle(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"open-bsd_notes", "Open bsd notes"},
		{"éclair", "Éclair"},
		{"", ""},
		{"README", "README"},
		{"_x", "X"},
		{"_notes", "Notes"},
		{"-draft", "Draft"},
		{"2026-plan", "2026 plan"},
		{"日本語", "日本語"},
	} {
		if got := NameTitle(c.in); got != c.want {
			t.Errorf("NameTitle(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestCompareLabels(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"alpha", "Beta", -1},
		{"Beta", "alpha", 1},
		{"ARCH", "arch", 0},
		{"Zed", "école", -1},     // by code point: accented initials follow Z
		{"🚀 Alpha", "Beta", -1},  // an emoji in front does not count
		{"⚙️ Zed", "🌊 alpha", 1}, // whichever one it is
		{"🚀", "alpha", 1},        // nothing else to go by
		{"2 notes", "alpha", -1},
	} {
		if got := CompareLabels(c.a, c.b); got != c.want {
			t.Errorf("CompareLabels(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
