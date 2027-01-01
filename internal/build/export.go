package build

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"

	"github.com/sobh/sheaf/internal/epub"
	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/nav"
	"github.com/sobh/sheaf/internal/output"
	"github.com/sobh/sheaf/internal/search"
	"github.com/sobh/sheaf/internal/single"
	"github.com/sobh/sheaf/internal/site"
)

// writeSingle writes each language of the site into one file: the first at
// name, the others beside it, as in notes.ar.html. files is the built site.
func writeSingle(name string, versions []*version, files map[string]output.File, md goldmark.Markdown, published string, look fs.FS) ([]string, error) {
	data := map[string][]byte{}
	var names []string
	for _, v := range versions {
		name := name
		if v.dir != "" {
			ext := filepath.Ext(name)
			name = strings.TrimSuffix(name, ext) + "." + v.language + ext
		}
		err := ours(name)
		if err != nil {
			return nil, err
		}
		made := v.single
		if isEPUB(name) {
			made = func(p parts) ([]byte, error) { return v.epub(p, look) }
		}
		if data[name], err = made(v.parts(versions[0], files, md, published)); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	for _, name := range names {
		if err := replace(name, data[name]); err != nil {
			return nil, err
		}
	}
	return names, nil
}

func isEPUB(name string) bool { return strings.EqualFold(filepath.Ext(name), ".epub") }

// parts is what goes into the one file of a language.
type parts struct {
	first     *version     // the site's first language
	pages     []*site.Page // in the order of the menu, then those of first that the language lacks
	own       int          // how many of pages are in the language itself
	files     map[string]output.File
	md        goldmark.Markdown
	published string
}

func (v *version) parts(first *version, files map[string]output.File, md goldmark.Markdown, published string) parts {
	p := parts{first: first, files: files, md: md, published: published}
	var walk func(n *nav.Node)
	walk = func(n *nav.Node) {
		if n.Page != nil {
			p.pages = append(p.pages, n.Page)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(v.tree.Root)
	p.own = len(p.pages)
	p.pages = append(p.pages, v.untranslated(first.pages)...)
	return p
}

func (p parts) read(out string) ([]byte, error) {
	f, ok := p.files[out]
	if !ok || f.From == "" {
		return f.Data, nil
	}
	return os.ReadFile(f.From)
}

// epub is the book with v. It has no pages that sheaf makes.
func (v *version) epub(p parts, look fs.FS) ([]byte, error) {
	style, err := fs.ReadFile(look, "epub.css")
	if err != nil {
		return nil, fmt.Errorf("theme: %w", err)
	}
	has := map[string]bool{}
	b := epub.Book{
		Title: v.title, Language: v.words.Language(), Direction: v.words.Direction(), Style: style,
		ContentsTitle: v.words.T("Contents"), Diagram: v.words.T("Diagram"), URL: p.published, Read: p.read,
		Page: func(out string) string {
			if own := path.Join(v.dir, out); has[own] {
				return own // also for a link in a page that is not translated
			}
			return out
		},
	}
	for i, page := range p.pages {
		has[page.Out] = true
		content, err := markdown.Render(p.md, page)
		if err != nil {
			return nil, err
		}
		part := epub.Page{Out: page.Out, Title: page.Title, HTML: content}
		if i >= p.own {
			part.Language, part.Direction = p.first.words.Language(), p.first.words.Direction()
		}
		b.Pages = append(b.Pages, part)
	}
	var entries func(nodes []*nav.Node) []epub.Entry
	entries = func(nodes []*nav.Node) []epub.Entry {
		var list []epub.Entry
		for _, n := range nodes {
			e := epub.Entry{Title: n.Label(), Children: entries(n.Children)}
			if n.Page != nil {
				e.Out = n.Page.Out
			}
			list = append(list, e)
		}
		return list
	}
	if home := v.tree.Root.Page; home != nil {
		b.Contents = append(b.Contents, epub.Entry{Title: home.Label(), Out: home.Out})
	}
	b.Contents = append(b.Contents, entries(v.tree.Root.Children)...)
	for _, page := range p.pages[p.own:] {
		b.Contents = append(b.Contents, epub.Entry{Title: page.Label(), Out: page.Out})
	}
	return epub.Make(b)
}

// single is the HTML file with v, and the pages that sheaf makes.
func (v *version) single(p parts) ([]byte, error) {
	// A page has the same name in each language, without the folder of it
	ids := map[string]string{}
	name := func(out string) string {
		return strings.TrimSuffix(strings.TrimPrefix(out, v.dir+"/"), ".html")
	}
	for _, page := range p.pages {
		ids[page.Out] = name(page.Out)
	}
	for _, g := range v.generated {
		ids[g.Page.Out] = name(g.Page.Out)
	}
	s := single.Site{
		Out: path.Join(v.dir, "index.html"),
		URL: p.published,
		ID: func(out string) string {
			if id := ids[path.Join(v.dir, out)]; id != "" {
				return id // also for a link in a page that is not translated
			}
			return ids[out]
		},
		Read: p.read,
	}
	var err error
	if s.Around, err = v.renderer.Around(single.Here); err != nil {
		return nil, fmt.Errorf("theme/page.html: %w", err)
	}
	if !bytes.Contains(s.Around, []byte(single.Here)) {
		return nil, errors.New("theme/page.html: no {{.Pages}}, which has the pages of a site in one file")
	}
	add := func(from *version, p *site.Page, content []byte, generated bool) error {
		html, err := from.renderer.Part(p, content)
		if err != nil {
			return fmt.Errorf("theme/page.html: %w", err)
		}
		part := single.Page{Out: p.Out, Title: p.Title, HTML: html, Generated: generated}
		if p.Title != v.title {
			part.Title += " – " + v.title
		}
		if from != v {
			part.Language, part.Direction = from.words.Language(), from.words.Direction()
		}
		s.Pages = append(s.Pages, part)
		return nil
	}
	for i, page := range p.pages {
		content, err := markdown.Render(p.md, page)
		if err != nil {
			return nil, err
		}
		from := v
		if i >= p.own {
			from = p.first
		}
		if err := add(from, page, content, false); err != nil {
			return nil, err
		}
	}
	for _, g := range v.generated {
		if err := add(v, g.Page, g.Content, true); err != nil {
			return nil, err
		}
	}
	if _, ok := p.files[path.Join(v.dir, search.Out)]; ok {
		s.Index = search.IndexAt(p.pages, func(p *site.Page) string { return single.Address(s.ID(p.Out)) })
	}
	return single.Make(s)
}

// ours reports an error when the file at name is there and not from sheaf.
func ours(name string) error {
	data, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil && !bytes.Contains(data[:min(len(data), 200)], []byte(single.Mark)) && !epub.Made(data) {
		err = fmt.Errorf("%s is there already and was not made by sheaf", name)
	}
	return err
}

// replace writes a file so that it is never there in part.
func replace(name string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(name), ".sheaf-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Chmod(0o644), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), name)
}
