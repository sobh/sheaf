// Package tags gives pages their tags: their own front matter tags plus
// those of every index.md above them, and groups pages by tag.
package tags

import (
	"cmp"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/sobh/sheaf/internal/site"
)

// maxName is the most runes a normalised tag may have.
const maxName = 100

// Normalize turns a tag as written into its canonical form, safe as a file
// name under tags/: lower-cased, every rune but a letter, digit, "+" or "_"
// becomes "-", runs of "-" collapse, and leading or trailing "-" and "."
// go. It is at most 100 runes; "" means the tag is dropped. "Open BSD"
// gives "open-bsd".
func Normalize(tag string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(tag) {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+' && r != '_' {
			r = '-'
		}
		if r == '-' && strings.HasSuffix(b.String(), "-") {
			continue
		}
		b.WriteRune(r)
	}
	name := strings.Trim(b.String(), "-.")
	if rs := []rune(name); len(rs) > maxName {
		name = strings.Trim(string(rs[:maxName]), "-.")
	}
	return name
}

// Assign sets each page's Tags: its own tags and those of every index.md
// in the folders above it (and in its own folder), normalised, without
// duplicates, sorted.
func Assign(pages []*site.Page) {
	byDir := map[string][]string{} // folder → its index.md's own tags
	for _, p := range pages {
		if path.Base(p.Src) == "index.md" {
			byDir[path.Dir(p.Src)] = p.Meta.Tags
		}
	}
	for _, p := range pages {
		seen := map[string]bool{}
		add := func(list []string) {
			for _, t := range list {
				if t := Normalize(t); t != "" {
					seen[t] = true
				}
			}
		}
		add(p.Meta.Tags)
		for dir := path.Dir(p.Src); ; dir = path.Dir(dir) {
			add(byDir[dir])
			if dir == "." {
				break
			}
		}
		p.Tags = nil
		for t := range seen {
			p.Tags = append(p.Tags, t)
		}
		slices.Sort(p.Tags)
	}
}

// Tag is one tag and its pages, sorted by label.
type Tag struct {
	Name  string
	Pages []*site.Page
}

// Index groups pages by tag, tags in A–Z order. Run Assign first.
func Index(pages []*site.Page) []Tag {
	by := map[string][]*site.Page{}
	for _, p := range pages {
		for _, t := range p.Tags {
			by[t] = append(by[t], p)
		}
	}
	var out []Tag
	for name, list := range by {
		slices.SortFunc(list, func(a, b *site.Page) int {
			if c := cmp.Compare(strings.ToLower(a.Label()), strings.ToLower(b.Label())); c != 0 {
				return c
			}
			return cmp.Compare(a.Src, b.Src)
		})
		out = append(out, Tag{Name: name, Pages: list})
	}
	slices.SortFunc(out, func(a, b Tag) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// Out is the output path of a tag's page.
func Out(tag string) string { return "tags/" + tag + ".html" }

// IndexOut is the output path of the page listing every tag. It lives at
// the root so that a tag named "index" cannot overwrite it.
const IndexOut = "tags.html"
