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
	if ps.Errors() != 3 || ps.FailedFiles() != 3 {
		t.Errorf("errors=%d failed=%d, want 3 and 3", ps.Errors(), ps.FailedFiles())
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
