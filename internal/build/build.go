// Package build runs the stages in order: load, parse, links, nav, render,
// write.
package build

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/sobh/sheaf/internal/config"
	"github.com/sobh/sheaf/internal/equations"
	"github.com/sobh/sheaf/internal/generate"
	"github.com/sobh/sheaf/internal/links"
	"github.com/sobh/sheaf/internal/load"
	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/mermaid"
	"github.com/sobh/sheaf/internal/nav"
	"github.com/sobh/sheaf/internal/output"
	"github.com/sobh/sheaf/internal/render"
	"github.com/sobh/sheaf/internal/search"
	"github.com/sobh/sheaf/internal/site"
	"github.com/sobh/sheaf/internal/sitemap"
	"github.com/sobh/sheaf/internal/tags"
	"github.com/sobh/sheaf/internal/theme"
	"github.com/sobh/sheaf/internal/words"
)

// Options says what to build and whether to write it.
type Options struct {
	Root  string // the source folder
	Out   string // the output folder; may be empty when Write is false
	Write bool   // false checks only

	// Single is the file to write instead of Out, with the whole site in it: a book
	// when its name ends in .epub, else a web page. The site's other languages have
	// a file of their own beside it.
	Single string
}

// Result is what a build found.
type Result struct {
	Problems site.Problems
	Pages    int      // the site's pages: every Markdown file found, drafts apart
	Files    []string // those written for Options.Single
}

// Run builds the site. An error means the build could not run at all;
// problems in the content are in the result.
func Run(opt Options) (*Result, error) {
	if opt.Out == "" && opt.Single == "" && opt.Write {
		return nil, errors.New("no output folder given")
	}
	root, err := filepath.Abs(opt.Root)
	if err != nil {
		return nil, err
	}
	out := ""
	if opt.Out != "" {
		if out, err = filepath.Abs(opt.Out); err != nil {
			return nil, err
		}
		if opt.Write {
			if err := output.Check(root, out); err != nil {
				return nil, err
			}
		}
	}
	themeDir, staticDir := filepath.Join(root, "theme"), filepath.Join(root, "static")
	// A build skips its output folder even before it has a marker. A
	// folder with a marker is never source, whatever skips it.
	skip := []string{themeDir, staticDir}
	if out != "" && opt.Write {
		skip = append(skip, out)
	}
	cfg, err := config.Load(root)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", config.File, err)
	}
	if err := checkURL(cfg.URL); err != nil {
		return nil, fmt.Errorf("%s: url %q: %w", config.File, cfg.URL, err)
	}
	published, _ := siteBase(cfg.URL)
	if opt.Single != "" {
		cfg.URL = "" // the file has no address
		if cfg.Search != "" {
			cfg.Search = config.BuiltInSearch // Pagefind needs a server
		}
	}
	contentDir := filepath.Join(root, filepath.FromSlash(cfg.Content))
	if info, err := os.Stat(contentDir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%s: content = %q: no such folder", config.File, cfg.Content)
	}
	// A page's Src is its path from the content folder; problems name files
	// from the root
	fromRoot := func(src string) string { return path.Join(cfg.Content, src) }
	base, rootURL := siteBase(cfg.URL)
	res := &Result{}
	ps := &res.Problems

	var siteLanguages []string // only when there is more than one
	for i, t := range cfg.Translations {
		if i == 0 {
			siteLanguages = append(siteLanguages, cfg.Language)
		}
		siteLanguages = append(siteLanguages, t.Language)
	}
	pages, found, err := load.Pages(contentDir, cfg.Exclude, skip, siteLanguages, ps)
	if err != nil {
		return nil, err
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].Src < pages[j].Src })
	res.Pages = found

	languages := map[string]*words.Words{}
	wordsOf := func(language string) (*words.Words, error) {
		if languages[language] == nil {
			w, err := words.Load(language, theme.Files(), os.DirFS(themeDir))
			if err != nil {
				return nil, fmt.Errorf("theme: %w", err)
			}
			languages[language] = w
		}
		return languages[language], nil
	}
	md := markdown.New(cfg.LineNumbers, cfg.Math.Command != "")
	for _, p := range pages {
		markdown.Parse(md, p)
		if l := p.Meta.Language; l != "" {
			if err := words.Check(l); err != nil {
				ps.Errorf(p.Src, 0, "%v", err)
				p.Meta.Language = ""
			}
		}
		w, err := wordsOf(cmp.Or(p.Meta.Language, p.Language, cfg.Language))
		if err != nil {
			return nil, err
		}
		markdown.Translate(p, w)
	}
	// A check writes nothing, not even the cache, so it skips diagrams and
	// equations; their problems are only warnings, so it loses no errors.
	if cfg.Mermaid.Command != "" && opt.Write {
		diagrams := mermaid.New(cfg.Mermaid.Command, filepath.Join(root, ".sheaf", "cache"))
		diagrams.PNG = isEPUB(opt.Single)
		diagrams.Pages(pages, ps)
	}
	if cfg.Math.Command != "" && opt.Write {
		equations.New(cfg.Math.Command, filepath.Join(root, ".sheaf", "cache")).Pages(pages, ps)
	}
	resolver := links.New(contentDir, pages)
	resolver.Static = staticDir
	for _, p := range pages {
		resolver.Page(p, ps)
	}
	// The site in each of its languages
	versions := []*version{{title: cfg.Title, language: cfg.Language}}
	for _, t := range cfg.Translations {
		versions = append(versions, &version{title: t.Title, language: t.Language, dir: t.Language})
	}
	for _, v := range versions {
		if v.words, err = wordsOf(v.language); err != nil {
			return nil, err
		}
		for _, p := range pages {
			if p.Language == v.dir {
				v.pages = append(v.pages, p)
			}
		}
		tags.Assign(v.pages, ps)
	}
	// All the problems so far are about pages
	for i := range ps.List {
		ps.List[i].File = fromRoot(ps.List[i].File)
	}
	versions = slices.DeleteFunc(versions, func(v *version) bool {
		if v.dir == "" || len(v.pages) > 0 {
			return false
		}
		ps.Warnf(config.File, 0, "translations: no page in %q; the translation of page.md is page.%[1]s.md or %[1]s/page.md", v.language)
		return true
	})
	for _, v := range versions {
		if cfg.Tags {
			v.tags = tags.Index(v.pages)
		}
		v.tree = nav.Build(v.pages, cfg.Sections)
	}
	tree := versions[0].tree
	for _, name := range cfg.Sections {
		if !hasSection(tree, name) {
			ps.Warnf(config.File, 0, "sections entry %q names no top-level folder with pages", name)
		}
	}

	siteLinks, err := headerLinks(root, cfg.Links)
	if err != nil {
		return nil, err
	}

	for _, v := range versions {
		v.title = cmp.Or(v.title, cfg.Title)
		if home := v.tree.Root.Page; v.title == "" && home != nil {
			v.title = home.Title
		}
		// Without a title in the config or a home page
		v.title = cmp.Or(v.title, versions[0].title, filepath.Base(root))
	}
	look := theme.Site(themeDir)
	colors, err := fs.ReadFile(look, "colors.css")
	if err != nil {
		return nil, fmt.Errorf("theme: %w", err)
	}
	palette := theme.ParsePalette(colors)
	temperature := cfg.Temperature
	if palette.Temperature != "" {
		temperature = cmp.Or(temperature, theme.DefaultTemperature)
	} else if temperature != "" || slices.Contains(cfg.Switches, "temperature") {
		return nil, fmt.Errorf("%s: temperature: the palette in colors.css has no temperatures", config.File)
	}
	temperatures := cfg.Temperatures
	if len(temperatures) == 0 {
		temperatures = theme.Temperatures
	}
	light, dark := palette.Background(temperature)
	// First, as it finds the links that lead nowhere or back
	fromDisk, builtIn, err := theme.Assets(themeDir)
	if err != nil {
		return nil, err
	}
	styles, err := theme.StyleNames(themeDir)
	if err != nil {
		return nil, err
	}
	if err := config.CheckList("styles", cfg.Styles, styles); err != nil {
		return nil, fmt.Errorf("%s: %w", config.File, err)
	}
	if len(cfg.Styles) > 0 {
		styles = cfg.Styles
	}
	if !slices.Contains(styles, cfg.Style) {
		return nil, fmt.Errorf("%s: style: %q is not one of %s", config.File, cfg.Style, strings.Join(styles, ", "))
	}
	if !slices.Contains(cfg.Switches, "style") {
		styles = []string{cfg.Style}
	}
	_, custom := fromDisk["custom.css"]
	// The generated pages first, as pages link to those of other languages
	var known []render.Version
	for _, v := range versions {
		if cfg.AZ {
			v.generated = append(v.generated, generate.AZ(v.pages, v.words, v.dir))
		}
		v.generated = append(v.generated, generate.Tags(v.tags, v.words, v.dir)...)
		k := render.Version{Words: v.words, Dir: v.dir, Outs: map[string]bool{}}
		for _, p := range v.pages {
			k.Outs[p.Out] = true
		}
		for _, g := range v.generated {
			k.Outs[g.Page.Out] = true
		}
		if home := render.FirstPage(v.tree.Root); home != nil {
			k.Home = home.Out
		} else if cfg.AZ {
			k.Home = path.Join(v.dir, site.AZOut)
		} else {
			continue // nothing to link to
		}
		known = append(known, k)
	}
	if opt.Single != "" {
		known = nil // each language has its own file
	}
	for _, v := range versions {
		v.renderer, err = render.New(look, v.tree, render.Site{
			Title: v.title, Words: v.words, URL: base, AZ: cfg.AZ, Tags: len(v.tags) > 0, Search: cfg.Search,
			Style: cfg.Style, Styles: styles, Custom: custom, Temperature: temperature, Temperatures: temperatures,
			Light: light, Dark: dark, Switches: cfg.Switches, SettingsButton: cfg.SettingsButton, Icons: iconOrder(cfg.IconOrder), Links: siteLinks,
			DropdownLevels: cfg.DropdownLevels, Dir: v.dir, Versions: known,
		})
		if err != nil {
			return nil, fmt.Errorf("theme: %w", err)
		}
	}

	files := map[string]output.File{}
	type origin struct {
		path    string // the site's own path to the source; "" when built in
		builtIn string // what sheaf made it as, e.g. "the built-in theme"
	}
	source := map[string]origin{} // output path → what made it, for clashes
	// add records f, made from the site's file at path, or by sheaf itself
	// when builtIn names what. A clash is filed under the site's path,
	// never under a label.
	add := func(f output.File, path, builtIn string) bool {
		if f.Path == output.Marker {
			ps.Errorf(path, 0, "%s is reserved for sheaf's own marker", f.Path)
			return false
		}
		if prev, ok := source[f.Path]; ok {
			switch {
			case builtIn != "":
				ps.Errorf(prev.path, 0, "%s is also made by %s", f.Path, builtIn)
			case prev.builtIn != "":
				ps.Errorf(path, 0, "%s is also made by %s", f.Path, prev.builtIn)
			default:
				ps.Errorf(path, 0, "%s is also made by %s", f.Path, prev.path)
			}
			return false
		}
		if f.From != "" {
			if err := readable(f.From); err != nil {
				ps.Errorf(path, 0, "cannot copy: %v", err)
				return false
			}
		}
		source[f.Path] = origin{path, builtIn}
		files[f.Path] = f
		return true
	}
	var outs []string // the pages written, for the sitemap
	for _, v := range versions {
		for _, p := range v.pages {
			content, err := markdown.Render(md, p)
			if err != nil {
				ps.Errorf(fromRoot(p.Src), 0, "markdown: %v", err)
				continue
			}
			html, err := v.renderer.Page(p, content)
			if err != nil {
				ps.Errorf(fromRoot(p.Src), 0, "template: %v", err)
				continue
			}
			if add(output.File{Path: p.Out, Data: html}, fromRoot(p.Src), "") {
				outs = append(outs, p.Out)
			}
		}
	}
	for _, v := range versions {
		for _, g := range v.generated {
			html, err := v.renderer.Page(g.Page, g.Content)
			if err != nil {
				ps.Errorf("theme/page.html", 0, "%s: %v", g.Page.Out, err)
				continue
			}
			if add(output.File{Path: g.Page.Out, Data: html}, "", "sheaf's "+g.Label) {
				outs = append(outs, g.Page.Out)
			}
		}
	}
	if base != "" {
		// the home page first, then the rest in order
		slices.SortFunc(outs, func(a, b string) int {
			if (a == "index.html") != (b == "index.html") {
				if a == "index.html" {
					return -1
				}
				return 1
			}
			return strings.Compare(a, b)
		})
		// A file of the same name in static/ replaces sheaf's own. Crawlers
		// read robots.txt only at the host root, so a site under a path
		// gets no robots.txt.
		if !inStatic(root, "sitemap.xml") {
			add(output.File{Path: "sitemap.xml", Data: sitemap.Sitemap(base, outs)}, "", "sheaf's sitemap")
		}
		if rootURL && !inStatic(root, "robots.txt") {
			add(output.File{Path: "robots.txt", Data: sitemap.Robots(base)}, "", "sheaf's robots.txt")
		}
	}
	for _, a := range slices.Sorted(maps.Keys(resolver.Assets)) {
		add(output.File{Path: a, From: filepath.Join(contentDir, filepath.FromSlash(a))}, fromRoot(a), "")
	}
	for _, name := range styles {
		css, err := theme.StyleCSS(look, name)
		if err != nil {
			return nil, err
		}
		add(output.File{Path: "styles/" + name + ".css", Data: css}, "", "sheaf's styles")
	}
	if temperature != "" {
		add(output.File{Path: "temperature.css", Data: palette.CSS()}, "", "sheaf's temperatures")
	}
	hasSearch := cfg.Search == config.BuiltInSearch
	for _, v := range versions {
		if script := v.words.Script(); script != nil {
			add(output.File{Path: path.Join(v.dir, words.Out), Data: script}, "", "sheaf's words")
		}
		if hasSearch {
			data := search.Index(append(slices.Clone(v.pages), v.untranslated(versions[0].pages)...))
			add(output.File{Path: path.Join(v.dir, search.Out), Data: data}, "", "sheaf's search")
		}
	}
	// The fonts for equations are large, so they are there only when needed
	hasMath := slices.ContainsFunc(pages, func(p *site.Page) bool { return len(markdown.Equations(p.Doc)) > 0 })
	for _, name := range slices.Sorted(maps.Keys(builtIn)) {
		if strings.HasPrefix(name, "fonts/") && !hasMath || name == "search.js" && !hasSearch {
			continue
		}
		add(output.File{Path: name, Data: builtIn[name]}, "", "the built-in theme")
	}
	for _, name := range slices.Sorted(maps.Keys(fromDisk)) {
		add(output.File{Path: name, From: fromDisk[name]}, "theme/"+name, "")
	}
	if err := addStatic(staticDir, func(f output.File, p, b string) { add(f, p, b) }); err != nil {
		return nil, err
	}

	if !opt.Write || ps.Errors() > 0 {
		return res, nil
	}
	list := make([]output.File, 0, len(files))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		list = append(list, files[name])
	}
	if opt.Single != "" {
		res.Files, err = writeSingle(opt.Single, versions, files, md, published, look)
		return res, err
	}
	return res, output.Write(out, list)
}

// version is the site in one of its languages.
type version struct {
	title, language string
	dir             string // in the output, and the Language of its pages; "" for the first
	words           *words.Words
	pages           []*site.Page
	tags            []tags.Tag
	tree            *nav.Tree
	generated       []generate.Page
	renderer        *render.Renderer
}

// untranslated are those of the pages of the first language that v lacks.
func (v *version) untranslated(first []*site.Page) []*site.Page {
	if v.dir == "" {
		return nil
	}
	has := map[string]bool{}
	for _, p := range v.pages {
		has[p.Out] = true
	}
	var list []*site.Page
	for _, p := range first {
		if !has[path.Join(v.dir, p.Out)] {
			list = append(list, p)
		}
	}
	return list
}

// checkURL checks the site's address: an http or https URL with a host,
// and no query or fragment. "" is allowed: no sitemap is made.
func checkURL(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	switch {
	case err != nil:
		return errors.New("not a valid URL")
	case u.Scheme != "http" && u.Scheme != "https":
		return errors.New("must start with http:// or https://")
	case u.User != nil:
		return errors.New("must not have a user name or password")
	case u.Host == "" || u.Hostname() == "":
		return errors.New("has no host")
	case u.RawQuery != "" || u.ForceQuery:
		return errors.New("must not have a query")
	case u.Fragment != "" || strings.Contains(raw, "#"):
		return errors.New("must not have a fragment")
	}
	return nil
}

// siteBase is the site's address as every output uses it: scheme, host and
// escaped path, with a trailing slash. rootURL says the path is "/". Both are
// "" and false without a url. The url must have passed checkURL.
func siteBase(raw string) (base string, rootURL bool) {
	if raw == "" {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	base = u.Scheme + "://" + u.Host + u.EscapedPath()
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base, u.Path == "" || u.Path == "/"
}

// inStatic reports whether the site's static/ folder holds a file at name.
func inStatic(root, name string) bool {
	info, err := os.Stat(filepath.Join(root, "static", name))
	return err == nil && !info.IsDir()
}

// hasSection reports whether the tree has the top-level folder name.
func hasSection(tree *nav.Tree, name string) bool {
	for _, s := range tree.Sections {
		if s.Dir == strings.Trim(name, "/") {
			return true
		}
	}
	return false
}

// readable checks that from, followed through symlinks, is a regular file
// that can be opened. The error says why, without the file's full path.
func readable(from string) error {
	info, err := os.Stat(from)
	if err == nil && !info.Mode().IsRegular() {
		return errors.New("not a regular file")
	}
	if err == nil {
		var f *os.File
		if f, err = os.Open(from); err == nil {
			f.Close()
		}
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

// addStatic adds every file under dir, as it is, at the same path. A
// symlinked folder is walked into, its files added under the link's name.
func addStatic(dir string, add func(output.File, string, string)) error {
	err := walkStatic(dir, "", nil, add)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func walkStatic(dir, prefix string, chain []string, add func(output.File, string, string)) error {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	if slices.Contains(chain, real) {
		return fmt.Errorf("static/%s: symlink loop", strings.TrimSuffix(prefix, "/"))
	}
	chain = append(chain, real)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		rel := prefix + e.Name()
		isDir := e.IsDir()
		if e.Type()&fs.ModeSymlink != 0 {
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				isDir = true
			}
		}
		if isDir {
			if err := walkStatic(p, rel+"/", chain, add); err != nil {
				return err
			}
			continue
		}
		add(output.File{Path: rel, From: p}, "static/"+rel, "")
	}
	return nil
}

// iconOrder is first, and then the rest of the icons in their usual order.
func iconOrder(first []string) []string {
	order := slices.Clone(first)
	for _, name := range theme.BarIcons {
		if !slices.Contains(first, name) {
			order = append(order, name)
		}
	}
	return order
}

// headerLinks finds the icons of links, and of those in their menus.
func headerLinks(root string, links []config.Link) ([]render.SiteLink, error) {
	find := func(title, url, icon string, newTab bool) (render.SiteLink, error) {
		link := render.SiteLink{Label: title, Href: url, NewTab: newTab}
		if slices.Contains(theme.LinkIcons, icon) {
			link.IconName = icon
		} else if icon != "" {
			link.Icon = path.Clean(icon)
			if !inStatic(root, link.Icon) {
				return link, fmt.Errorf("%s: links: icon %q: no such file in static/, and sheaf's own are %s",
					config.File, icon, strings.Join(theme.LinkIcons, ", "))
			}
		}
		return link, nil
	}
	var out []render.SiteLink
	for _, l := range links {
		link, err := find(l.Title, l.URL, l.Icon, l.NewTab)
		if err != nil {
			return nil, err
		}
		for _, m := range l.Menu {
			item, err := find(m.Title, m.URL, m.Icon, l.NewTab || m.NewTab)
			if err != nil {
				return nil, err
			}
			link.Menu = append(link.Menu, item)
		}
		out = append(out, link)
	}
	return out, nil
}
