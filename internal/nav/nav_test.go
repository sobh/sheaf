package nav

import (
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/site"
)

func page(src, title string, order int) *site.Page {
	p := &site.Page{Src: src, Title: title}
	if order != 0 {
		p.Meta.Order = &order
	}
	return p
}

// outline prints the tree one node per line, indented, folders with "/".
func outline(n *Node, depth int, b *strings.Builder) {
	for _, c := range n.Children {
		b.WriteString(strings.Repeat("  ", depth) + c.Label())
		if c.Dir != "" {
			b.WriteString("/")
		}
		b.WriteString("\n")
		outline(c, depth+1, b)
	}
}

func site1() []*site.Page {
	return []*site.Page{
		page("index.md", "Home", 0),
		page("interests.md", "Interests", 0),
		page("software/index.md", "Software", 0),
		page("software/zsh.md", "Zsh", 0),
		page("software/bash.md", "Bash", 0),
		page("software/first.md", "Zzz first", 1),
		page("software/os/index.md", "Operating Systems", 0),
		page("software/os/void.md", "Void", 0),
		page("software/os/arch.md", "Arch", 0),
		page("trading/index.md", "Trading", 0),
		page("lists/books/sf.md", "Science fiction", 0),
	}
}

func TestTreeOrder(t *testing.T) {
	tree := Build(site1(), nil)
	var b strings.Builder
	outline(tree.Root, 0, &b)
	want := `Interests
Lists/
  Books/
    Science fiction
Software/
  Zzz first
  Bash
  Operating Systems/
    Arch
    Void
  Zsh
Trading/
`
	if b.String() != want {
		t.Errorf("got\n%s\nwant\n%s", b.String(), want)
	}
}

func TestSectionsOrder(t *testing.T) {
	var got []string
	for _, s := range Build(site1(), []string{"trading", "software/"}).Sections {
		got = append(got, s.Label())
	}
	if strings.Join(got, ",") != "Trading,Software,Lists" {
		t.Errorf("sections = %v", got)
	}
}

func TestSectionMenuBreadcrumbs(t *testing.T) {
	pages := site1()
	tree := Build(pages, nil)
	arch := pages[8]
	if s := tree.Section(arch); s == nil || s.Dir != "software" {
		t.Errorf("section = %+v", s)
	}
	if tree.Section(pages[1]) != nil || tree.Menu(pages[1]) != tree.Root {
		t.Error("a root page has no section and the whole tree as menu")
	}
	if tree.Section(pages[0]) != nil {
		t.Error("the home page has no section")
	}
	var crumbs []string
	for _, c := range tree.Breadcrumbs(arch) {
		crumbs = append(crumbs, c.Label())
	}
	if strings.Join(crumbs, " › ") != "Home › Software › Operating Systems" {
		t.Errorf("breadcrumbs = %v", crumbs)
	}
}

func TestPrevNext(t *testing.T) {
	pages := site1()
	tree := Build(pages, nil)
	prev, next := tree.PrevNext(pages[8]) // Arch
	if prev == nil || prev.Title != "Operating Systems" || next == nil || next.Title != "Void" {
		t.Errorf("prev=%v next=%v", prev, next)
	}
	prev, _ = tree.PrevNext(pages[2]) // Software is first in its section
	if prev != nil {
		t.Errorf("prev of section index = %v, want none", prev)
	}
}

func TestSingleFolderSite(t *testing.T) {
	pages := []*site.Page{page("index.md", "Fullerene", 0), page("keyboards.md", "Keyboards", 0), page("development.md", "Development", 0)}
	tree := Build(pages, nil)
	if len(tree.Sections) != 0 {
		t.Errorf("sections = %v, want none", tree.Sections)
	}
	var b strings.Builder
	outline(tree.Menu(pages[1]), 0, &b)
	if b.String() != "Development\nKeyboards\n" {
		t.Errorf("menu =\n%s", b.String())
	}
}

func TestFolderLabel(t *testing.T) {
	if got := folderLabel("lists/open-bsd_notes"); got != "Open bsd notes" {
		t.Errorf("got %q", got)
	}
}
