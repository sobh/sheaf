// Package nav builds the site's navigation from its folders: the header
// sections, the left tree, breadcrumbs, and previous and next pages.
package nav

import (
	"path"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sobh/sheaf/internal/site"
)

// Node is a folder or a page in the tree. A folder's Page is its index.md,
// or nil when it has none.
type Node struct {
	Dir      string // a folder's slash path from the root; "" for a page
	Page     *site.Page
	Parent   *Node
	Children []*Node
}

// Label is the node's name in navigation.
func (n *Node) Label() string {
	if n.Page != nil {
		return n.Page.Label()
	}
	return folderLabel(n.Dir)
}

func (n *Node) order() *int {
	if n.Page != nil {
		return n.Page.Meta.Order
	}
	return nil
}

// Tree is the whole site's navigation.
type Tree struct {
	Root     *Node
	Sections []*Node // top-level folders, in header order
	byPage   map[*site.Page]*Node
}

// Build makes the tree of pages. sections orders the header: folders named
// there come first, in that order, the rest A–Z.
func Build(pages []*site.Page, sections []string) *Tree {
	t := &Tree{Root: &Node{Dir: "."}, byPage: map[*site.Page]*Node{}}
	folders := map[string]*Node{".": t.Root}
	var folder func(dir string) *Node
	folder = func(dir string) *Node {
		if n, ok := folders[dir]; ok {
			return n
		}
		parent := folder(path.Dir(dir))
		n := &Node{Dir: dir, Parent: parent}
		parent.Children = append(parent.Children, n)
		folders[dir] = n
		return n
	}
	for _, p := range pages {
		dir := path.Dir(p.Src)
		if path.Base(p.Src) == "index.md" {
			n := folder(dir)
			n.Page = p
			t.byPage[p] = n
			continue
		}
		parent := folder(dir)
		n := &Node{Page: p, Parent: parent}
		parent.Children = append(parent.Children, n)
		t.byPage[p] = n
	}
	sortTree(t.Root)
	for _, c := range t.Root.Children {
		if c.Dir != "" {
			t.Sections = append(t.Sections, c)
		}
	}
	rank := map[string]int{}
	for i, s := range sections {
		rank[strings.Trim(s, "/")] = i + 1
	}
	sort.SliceStable(t.Sections, func(i, j int) bool {
		ri, rj := rank[t.Sections[i].Dir], rank[t.Sections[j].Dir]
		switch {
		case ri > 0 && rj > 0:
			return ri < rj
		case ri > 0 || rj > 0:
			return ri > 0
		}
		return false // already A–Z
	})
	return t
}

// sortTree orders siblings: by order ascending, those without one after, then
// A–Z by label.
func sortTree(n *Node) {
	sort.SliceStable(n.Children, func(i, j int) bool {
		a, b := n.Children[i], n.Children[j]
		oa, ob := a.order(), b.order()
		switch {
		case oa != nil && ob != nil && *oa != *ob:
			return *oa < *ob
		case (oa == nil) != (ob == nil):
			return oa != nil
		}
		return strings.ToLower(a.Label()) < strings.ToLower(b.Label())
	})
	for _, c := range n.Children {
		sortTree(c)
	}
}

// Node returns the page's node.
func (t *Tree) Node(p *site.Page) *Node { return t.byPage[p] }

// Section returns the top-level folder that holds p, or nil for root pages.
func (t *Tree) Section(p *site.Page) *Node {
	n := t.byPage[p]
	if n == nil || n == t.Root {
		return nil
	}
	for n.Parent != t.Root {
		n = n.Parent
	}
	if n.Dir == "" {
		return nil // a page at the root
	}
	return n
}

// Menu is the left nav's top node for p: its section, or the whole tree.
func (t *Tree) Menu(p *site.Page) *Node {
	if s := t.Section(p); s != nil {
		return s
	}
	return t.Root
}

// Breadcrumbs are the folders above p, from the root down, without p.
func (t *Tree) Breadcrumbs(p *site.Page) []*Node {
	n := t.byPage[p]
	if n == nil {
		return nil
	}
	var crumbs []*Node
	for a := n.Parent; a != nil; a = a.Parent {
		crumbs = append([]*Node{a}, crumbs...)
	}
	return crumbs
}

// PrevNext are the pages before and after p in its menu, depth first.
func (t *Tree) PrevNext(p *site.Page) (prev, next *site.Page) {
	var order []*site.Page
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.Page != nil {
			order = append(order, n.Page)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(t.Menu(p))
	for i, q := range order {
		if q == p {
			if i > 0 {
				prev = order[i-1]
			}
			if i < len(order)-1 {
				next = order[i+1]
			}
		}
	}
	return prev, next
}

// folderLabel turns "open-bsd_notes" into "Open bsd notes".
func folderLabel(dir string) string {
	name := strings.NewReplacer("-", " ", "_", " ").Replace(path.Base(dir))
	r, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(r)) + name[size:]
}
