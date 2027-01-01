package theme

import (
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
)

func TestBuiltInFiles(t *testing.T) {
	for _, name := range []string{"page.html", "colors.css", "style.css", "highlight.css", "switch.js"} {
		if _, err := fs.Stat(Files(), name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSiteOverridesByName(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "colors.css"), []byte(":root{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "logo.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(Site(dir), "colors.css")
	if err != nil || string(got) != ":root{}" {
		t.Errorf("colors.css = %q, %v; want the site's", got, err)
	}
	if _, err := fs.Stat(Site(dir), "page.html"); err != nil {
		t.Errorf("page.html should fall back to the built-in: %v", err)
	}
	disk, builtIn, err := Assets(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(Names(disk), " ") != "colors.css logo.svg" || strings.Join(Names(builtIn), " ") != "fonts/latinmodern-math.txt fonts/latinmodern-math.woff2 fonts/libertinus-math.txt fonts/libertinus-math.woff2 fonts/stix-two-math.txt fonts/stix-two-math.woff2 highlight.css search.js sheaf.js style.css switch.js" {
		t.Errorf("disk=%v builtIn=%v", Names(disk), Names(builtIn))
	}
}

func TestAssetsWithoutThemeFolder(t *testing.T) {
	disk, builtIn, err := Assets(filepath.Join(t.TempDir(), "theme"))
	if err != nil {
		t.Fatal(err)
	}
	if len(disk) != 0 || strings.Join(Names(builtIn), " ") != "colors.css fonts/latinmodern-math.txt fonts/latinmodern-math.woff2 fonts/libertinus-math.txt fonts/libertinus-math.woff2 fonts/stix-two-math.txt fonts/stix-two-math.woff2 highlight.css search.js sheaf.js style.css switch.js" {
		t.Errorf("disk=%v builtIn=%v", disk, Names(builtIn))
	}
}

func TestPageTemplateParses(t *testing.T) {
	if _, err := template.New("page.html").Funcs(template.FuncMap{"t": func(s string) string { return s }}).ParseFS(Files(), "page.html"); err != nil {
		t.Fatal(err)
	}
}

func builtIn(t *testing.T, name string) string {
	t.Helper()
	b, err := fs.ReadFile(Files(), name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var comment = regexp.MustCompile(`(?s)/\*.*?\*/`)

func TestStyleUsesOnlyTokens(t *testing.T) {
	usesOnlyTokens(t, "style.css")
	usesOnlyTokens(t, "highlight.css")
	for _, name := range Styles {
		usesOnlyTokens(t, "styles/"+name+".css")
	}
}

func usesOnlyTokens(t *testing.T, file string) {
	css := comment.ReplaceAllString(builtIn(t, file), "")
	css = regexp.MustCompile(`url\("data:[^"]*"\)`).ReplaceAllString(css, "") // icons, used as masks
	colors := comment.ReplaceAllString(builtIn(t, "colors.css"), "")
	layout := builtIn(t, "style.css")
	literal := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\b(rgba?|hsla?|hwb|lab|lch|oklab|oklch)\(|\b(black|white|red|green|blue|gray|grey|orange|yellow|purple|pink|silver)\b`)
	names := regexp.MustCompile(`--[\w-]+|white-space`)
	if m := literal.FindString(names.ReplaceAllString(css, "")); m != "" {
		t.Errorf("%s has a literal colour: %q", file, m)
	}
	for _, m := range regexp.MustCompile(`var\((--[\w-]+)`).FindAllStringSubmatch(css, -1) {
		name := m[1]
		if !strings.Contains(colors, name+":") && !strings.Contains(layout, name+":") && !strings.Contains(css, name+":") {
			t.Errorf("%s uses %s, which no stylesheet defines", file, name)
		}
	}
}

func TestOverlayReportsOtherErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "page.html"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadFile(Site(dir), "page.html"); err == nil {
		t.Error("a directory named page.html should be an error, not fall back")
	}
	if _, err := fs.ReadFile(Site(filepath.Join(dir, "page.html", "x")), "style.css"); err != nil {
		t.Errorf("missing files should still fall back: %v", err)
	}
	file := filepath.Join(dir, "afile")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadFile(Site(file), "style.css"); err == nil {
		t.Error("a theme path that is a file should be an error")
	}
}

func TestAssetsThemeIsFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "theme")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Assets(file); err == nil || !strings.Contains(err.Error(), "not a folder") {
		t.Errorf("err = %v, want not a folder", err)
	}
}

func TestAssetsSymlinkedThemeAndDotfiles(t *testing.T) {
	real := filepath.Join(t.TempDir(), "real")
	if err := os.MkdirAll(filepath.Join(real, "img"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"logo.svg", "img/a.png", ".DS_Store", "x.swp.", ".hidden"} {
		if err := os.WriteFile(filepath.Join(real, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(t.TempDir(), "theme")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	disk, _, err := Assets(link)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(Names(disk), " "); got != "img/a.png logo.svg x.swp." {
		t.Errorf("disk = %q", got)
	}
}

func TestAssetsFollowsSymlinks(t *testing.T) {
	outside := t.TempDir()
	pal := filepath.Join(outside, "palette.css")
	if err := os.WriteFile(pal, []byte(":root{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(outside, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "dir", "f.png"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(pal, filepath.Join(dir, "colors.css")); err != nil {
		t.Skip(err)
	}
	if err := os.Symlink(filepath.Join(outside, "dir"), filepath.Join(dir, "img")); err != nil {
		t.Fatal(err)
	}
	disk, built, err := Assets(dir)
	if err != nil {
		t.Fatal(err)
	}
	if disk["colors.css"] == "" {
		t.Errorf("colors.css should be from disk: %v", Names(disk))
	}
	if _, ok := built["colors.css"]; ok {
		t.Error("built-in colors.css should be replaced")
	}
	if disk["img/f.png"] == "" {
		t.Errorf("files under a linked folder should be listed: %v", Names(disk))
	}
}

func TestAssetsDanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "style.css")); err != nil {
		t.Skip(err)
	}
	if _, _, err := Assets(dir); err == nil || !strings.Contains(err.Error(), "theme/style.css") {
		t.Errorf("err = %v, want one naming theme/style.css", err)
	}
}

// Names returns (for tests) the keys of m, sorted.
func Names[V any](m map[string]V) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func TestNoBreakpointGap(t *testing.T) {
	if strings.Contains(builtIn(t, "style.css"), "(max-width:") {
		t.Error("style.css: use not all and (min-width: …) for narrow, not a max-width")
	}
	// The script must agree with the stylesheet on where the sidebar starts
	const wide = "(min-width: 48rem)"
	for _, file := range []string{"style.css", "sheaf.js"} {
		if !strings.Contains(builtIn(t, file), wide) {
			t.Errorf("%s lacks the sidebar's breakpoint, %s", file, wide)
		}
	}
}

// colorBlocks returns the declarations of colors.css's light (first) and dark
// (second) :root blocks, as name to value.
func colorBlocks(t *testing.T) (light, dark map[string]string) {
	t.Helper()
	css := comment.ReplaceAllString(builtIn(t, "colors.css"), "")
	i := strings.Index(css, "@media (prefers-color-scheme: dark)")
	if i < 0 {
		t.Fatal("colors.css has no dark block")
	}
	decl := regexp.MustCompile(`(--[\w-]+):\s*([^;]+);`)
	parse := func(s string) map[string]string {
		m := map[string]string{}
		for _, d := range decl.FindAllStringSubmatch(s, -1) {
			m[d[1]] = strings.TrimSpace(d[2])
		}
		return m
	}
	return parse(css[:i]), parse(css[i:])
}

func TestDarkBlockCoversLightTokens(t *testing.T) {
	light, dark := colorBlocks(t)
	for name := range light {
		if strings.HasPrefix(name, "--color-") {
			continue // the palette's scales, the same in both modes
		}
		if _, ok := dark[name]; !ok {
			t.Errorf("%s is in the light block of colors.css but not the dark one", name)
		}
	}
}

func TestScriptIsScopedAndValid(t *testing.T) {
	js := builtIn(t, "sheaf.js")
	// the first line of code (after // comments) opens the IIFE, so nothing
	// is bound at the top level
	for _, line := range strings.Split(js, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if !strings.HasPrefix(line, "(() =>") {
			t.Errorf("first code line = %q, want the script wrapped in (() => { ... })();", line)
		}
		break
	}
	if !strings.HasSuffix(strings.TrimSpace(js), "})();") {
		t.Error("sheaf.js does not end by calling the IIFE")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not on PATH")
	}
	file := filepath.Join(t.TempDir(), "sheaf.js")
	if err := os.WriteFile(file, []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(node, "--check", file).CombinedOutput(); err != nil {
		t.Errorf("node --check: %v\n%s", err, out)
	}
}

func TestScriptIsOptional(t *testing.T) {
	js := builtIn(t, "sheaf.js")
	for _, want := range []string{"--menu-width", "localStorage", "PagefindUI", "bundlePath", "matchMedia", "try {"} {
		if !strings.Contains(js, want) {
			t.Errorf("sheaf.js lacks %s", want)
		}
	}
	if !strings.Contains(builtIn(t, "style.css"), "resize: horizontal") {
		t.Error("the sidebar must resize without the script")
	}
	// The right bar too, by its left edge: CSS puts the corner there for rtl
	_, wide, ok := strings.Cut(builtIn(t, "style.css"), "body > aside:has(nav) {")
	wide, _, _ = strings.Cut(wide, "}")
	if !ok || !strings.Contains(wide, "resize: horizontal") || !strings.Contains(wide, "direction: rtl") {
		t.Error("the right bar must resize by its left edge without the script")
	}
	for _, media := range []string{"(min-width: 48rem)", "(min-width: 72rem)"} {
		if !strings.Contains(builtIn(t, "sheaf.js"), media) || !strings.Contains(builtIn(t, "style.css"), media) {
			t.Errorf("sheaf.js and style.css must agree on %s, where a bar is a column", media)
		}
	}
}

func TestExport(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "theme")
	names, err := Export(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, " ") != "colors.css epub.css fonts/latinmodern-math.txt fonts/latinmodern-math.woff2 fonts/libertinus-math.txt fonts/libertinus-math.woff2 fonts/stix-two-math.txt fonts/stix-two-math.woff2 highlight.css languages/ar.toml page.html search.js sheaf.js style.css styles/airy.css styles/cards.css styles/compact.css styles/plain.css switch.js" {
		t.Errorf("names = %v", names)
	}
	for _, n := range names {
		got, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil || string(got) != builtIn(t, n) {
			t.Errorf("%s not copied as is: %v", n, err)
		}
	}
}

func TestExportNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "colors.css"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(dir); err == nil || !strings.Contains(err.Error(), "colors.css") {
		t.Fatalf("err = %v, want one naming colors.css", err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "colors.css"))
	entries, _ := os.ReadDir(dir)
	if string(got) != "mine" || len(entries) != 1 {
		t.Errorf("Export changed the folder: colors.css=%q entries=%d", got, len(entries))
	}
}

// failingFS is a theme whose file "z.css" can't be read.
type failingFS struct{ fstest.MapFS }

func (f failingFS) Open(name string) (fs.File, error) {
	if name == "z.css" {
		return nil, errors.New("boom")
	}
	return f.MapFS.Open(name)
}

func (f failingFS) ReadFile(name string) ([]byte, error) {
	if name == "z.css" {
		return nil, errors.New("boom")
	}
	return f.MapFS.ReadFile(name)
}

func TestExportRemovesWhatItCreatedOnFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "theme")
	fsys := failingFS{fstest.MapFS{
		"a.css":     {Data: []byte("a")},
		"sub/b.css": {Data: []byte("b")},
		"z.css":     {Data: []byte("z")},
	}}
	if names, err := export(dir, fsys); err == nil || names != nil {
		t.Fatalf("names=%v err=%v, want an error", names, err)
	}
	var left []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			left = append(left, p)
		}
		return nil
	})
	if len(left) != 0 {
		t.Errorf("files left behind: %v", left)
	}
	if _, err := os.Stat(filepath.Join(dir, "sub")); !os.IsNotExist(err) {
		t.Errorf("empty sub folder left behind: %v", err)
	}
}

func TestExportCreatesNestedFolders(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "theme")
	fsys := fstest.MapFS{"sub/b.css": {Data: []byte("b")}}
	if _, err := export(dir, fsys); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "sub", "b.css")); err != nil || string(got) != "b" {
		t.Errorf("got %q, %v", got, err)
	}
}

// Every callout type that the Markdown renderer writes has its colours and icon.
func TestCalloutsAreStyled(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, kind := range []string{"note", "tip", "important", "warning", "caution"} {
		rule := regexp.MustCompile(`\.callout\.` + kind + ` \{[^}]*\}`).FindString(css)
		for _, want := range []string{"--callout-fg:", "--callout-border:", "--callout-bg:", "--callout-icon:"} {
			if !strings.Contains(rule, want) {
				t.Errorf(".callout.%s does not set %s", kind, want)
			}
		}
	}
}

// Sizes follow the reader's font size, and headings the size of the text.
func TestSizesAreRelative(t *testing.T) {
	absolute := regexp.MustCompile(`\d(px|pt|pc|cm|mm|in)\b`)
	heading := regexp.MustCompile(`(?m)^h[1-6][^{]*\{[^}]*font-size: [\d.]+rem`)
	for _, name := range []string{"style.css", "highlight.css", "styles/airy.css", "styles/cards.css", "styles/compact.css", "styles/plain.css"} {
		css := comment.ReplaceAllString(builtIn(t, name), "")
		if m := absolute.FindString(css); m != "" {
			t.Errorf("%s has an absolute size: %s", name, m)
		}
		if m := heading.FindString(css); m != "" {
			t.Errorf("%s: a heading does not follow --text-size: %s", name, m)
		}
	}
}

// The folders above a page, and the previous and next pages, are filled buttons
// in two of the styles, and plain text in the others.
func TestLinksAroundTheTextAreButtonsInTwoStyles(t *testing.T) {
	if !strings.Contains(builtIn(t, "page.html"), "{{else}}<span>{{.Label}}</span>{{end}}") {
		t.Error("a folder without a page has no element to fill")
	}
	for name, want := range map[string]bool{"cards": true, "compact": true, "airy": false, "plain": false} {
		for _, part := range []string{".breadcrumbs > :not(.icon)", ".pager a"} {
			filled := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(part) + ` \{[^}]*background: var\(--bg-block\)`)
			if got := filled.MatchString(builtIn(t, "styles/"+name+".css")); got != want {
				t.Errorf("%s fills %s: %v, want %v", name, part, got, want)
			}
		}
	}
}

// The arrows around the text are icons, so that CSS can change them.
func TestArrowsAreIcons(t *testing.T) {
	html := builtIn(t, "page.html")
	for _, want := range []string{
		`{{if $i}} <span class="icon breadcrumb-separator"></span> {{end}}`,
		`><span class="icon nav-previous"></span>{{.Label}}</a>`,
		`>{{.Label}}<span class="icon nav-next"></span></a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page.html lacks %s", want)
		}
	}
	if m := regexp.MustCompile(`[‹›←→]`).FindString(html); m != "" {
		t.Errorf("page.html writes an arrow as text: %s", m)
	}
}

// The name of the site has the accent, and no style gives it another colour.
func TestSiteNameHasTheAccent(t *testing.T) {
	_, brand, _ := strings.Cut(builtIn(t, "style.css"), "\n.site-name {")
	brand, _, _ = strings.Cut(brand, "}")
	if !strings.Contains(brand, "\tcolor: var(--accent-fg);") {
		t.Errorf("the site's name does not have the accent: %s", brand)
	}
	for _, name := range []string{"airy", "cards", "compact", "plain"} {
		if m := regexp.MustCompile(`\.site-name[^{]*\{[^}]*\bcolor:`).FindString(builtIn(t, "styles/"+name+".css")); m != "" {
			t.Errorf("%s gives the site's name another colour: %s", name, m)
		}
	}
}

// Tables fill the text's width in every style, and scroll in their box.
func TestTablesFillTheText(t *testing.T) {
	_, box, _ := strings.Cut(builtIn(t, "style.css"), "\n.table-box {")
	_, table, ok := strings.Cut(box, "\n.table-box > table {")
	box, _, _ = strings.Cut(box, "}")
	table, _, _ = strings.Cut(table, "}")
	if !ok || !strings.Contains(box, "overflow-x: auto") || !strings.Contains(table, "width: 100%") {
		t.Error("style.css: a table in .table-box does not fill it")
	}
	for _, name := range []string{"airy", "cards", "compact", "plain"} {
		if m := regexp.MustCompile(`(?m)^table \{[^}]*\b(width|display):`).FindString(builtIn(t, "styles/"+name+".css")); m != "" {
			t.Errorf("%s gives tables a width of its own: %s", name, m)
		}
	}
}

// The text's width counts characters of the text, whatever its size. The grid
// that uses it is on body, so body has to have that size.
func TestMeasureIsInCharacters(t *testing.T) {
	for _, name := range []string{"style.css", "styles/airy.css", "styles/cards.css", "styles/compact.css", "styles/plain.css"} {
		css := builtIn(t, name) // a style without a width has that of style.css
		if (name == "style.css" || strings.Contains(css, "--text-width:")) && !regexp.MustCompile(`--text-width: \d+ch;`).MatchString(css) {
			t.Errorf("%s does not give --text-width in ch", name)
		}
	}
	if !strings.Contains(builtIn(t, "style.css"), "font: var(--text-size)/1.6") {
		t.Error("body does not have the size of the text")
	}
}

// A width the reader dragged is kept in rem, so it grows with their font.
func TestDraggedWidthIsRelative(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not on PATH")
	}
	const page = `
const set = {}, kept = { "sheaf-menu-width": process.argv[1] };
const bar = { style: { width: "" }, addEventListener() {} };
let resized;
globalThis.localStorage = { getItem: (k) => kept[k] ?? null, setItem: (k, v) => { kept[k] = v; } };
globalThis.document = {
	documentElement: { style: { setProperty: (k, v) => { set[k] = v; } } },
	querySelectorAll: (q) => (q === ".menu" ? [bar] : []), querySelector: () => null,
	getElementById: () => null,
};
globalThis.getComputedStyle = () => ({ fontSize: "20px" });
globalThis.window = { matchMedia: () => ({ matches: true, addEventListener() {} }), ResizeObserver: 1, getComputedStyle };
globalThis.ResizeObserver = class { constructor(f) { resized = f; } observe() {} };
bar.addEventListener = (_, f) => { bar.drop = f; };
`
	const after = `
const before = set["--menu-width"];
bar.style.width = "300px";
resized();
bar.drop();
console.log(before, set["--menu-width"], kept["sheaf-menu-width"]);
`
	for stored, want := range map[string]string{
		"18rem":  "18rem 15rem 15rem",
		"320px":  "16rem 15rem 15rem", // kept by an older sheaf
		"99rem":  "30rem 15rem 15rem",
		"1rem":   "9rem 15rem 15rem",
		"12em;x": "undefined 15rem 15rem",
	} {
		out, err := exec.Command(node, "-e", page+builtIn(t, "sheaf.js")+after, stored).CombinedOutput()
		if got := strings.TrimSpace(string(out)); err != nil || got != want {
			t.Errorf("kept %q: got %q, want %q (%v)", stored, got, want, err)
		}
	}
}

// In every list, the row under the pointer stands apart from the marked one, and
// is fainter.
func TestRowsOfListsStandApart(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, want := range []string{
		".menu li + li,\n:is(.dropdown, .languages, .choices) li + li,\n.choice + .choice,\nbody > aside li + li {\n\tmargin-top: .125rem;",
		".choice:hover {\n\tbackground: color-mix(in srgb, var(--bg-muted) 50%, transparent);",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

// A button and the choices in its list stay the same, whichever a reader uses. A
// press takes the next choice, but the button of the styles opens its list.
func TestSwitchesAndTheirLists(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not on PATH")
	}
	const page = `
const kept = { "sheaf-mode": "dark" }, on = {};
globalThis.localStorage = { getItem: (k) => kept[k] ?? null, setItem: (k, v) => { kept[k] = v; } };
const element = (more) => ({ ...more, addEventListener(type, f) { this[type] = f; }, setAttribute(k, v) { this[k] = v; } });
const button = (name) => element({ dataset: { name, label: name } });
const choices = (name, values) => values.map((value) => element({ name, value, checked: false }));
const buttons = { mode: button("mode"), style: button("style") };
const lists = { mode: choices("mode", ["system", "light", "dark"]), style: choices("style", ["plain", "cards"]) };
const switches = {
	hidden: true,
	querySelectorAll: (q) => (q.startsWith("button") ? Object.values(buttons) : Object.values(lists).flat()),
};
globalThis.document = {
	documentElement: { dataset: { style: "cards" } },
	currentScript: { dataset: { switches: "mode style", styles: "plain cards", temperatures: "cool warm" } },
	querySelectorAll: () => [], querySelector: () => switches,
	addEventListener: (_, f) => { on.ready = f; },
};
globalThis.addEventListener = () => {};
globalThis.matchMedia = () => ({ addEventListener() {} });
globalThis.getComputedStyle = () => ({ getPropertyValue: () => "" });
const show = () => console.log(Object.entries(lists).map(([name, list]) =>
	[buttons[name]["aria-label"], list.filter((c) => c.checked).map((c) => c.value)].join(" = ")).join(", "), JSON.stringify(kept));
`
	const after = `
on.ready();
show();
buttons.mode.click();
show();
lists.mode[1].change();
show();
buttons.style.click?.();
lists.style[0].change();
show();
`
	const want = `mode: dark = dark, style: cards = cards {"sheaf-mode":"dark"}
mode: system = system, style: cards = cards {"sheaf-mode":"system"}
mode: light = light, style: cards = cards {"sheaf-mode":"light"}
mode: light = light, style: plain = plain {"sheaf-mode":"light","sheaf-style":"plain"}`
	out, err := exec.Command(node, "-e", page+builtIn(t, "switch.js")+after).CombinedOutput()
	if got := strings.TrimSpace(string(out)); err != nil || got != want {
		t.Errorf("got\n%s\nwant\n%s\n(%v)", got, want, err)
	}
}

func TestPalette(t *testing.T) {
	p := ParsePalette([]byte(builtIn(t, "colors.css")))
	if p.Temperature != "warm" {
		t.Errorf("temperature = %q, want warm", p.Temperature)
	}
	if light, dark := p.Background(""); light != "#fbf9ee" || dark != "#1a150d" {
		t.Errorf("background = %s, %s", light, dark)
	}
	if light, dark := p.Background("cold"); light != "#f3f8ff" || dark != "#0e1722" {
		t.Errorf("cold background = %s, %s", light, dark)
	}
	css := string(p.CSS())
	for _, name := range Temperatures {
		for _, want := range []string{
			`:root[data-temperature="` + name + `"] {`,
			`	:root[data-temperature="` + name + `"]:not([data-mode="light"]) {`,
			`:root[data-temperature="` + name + `"][data-mode="dark"] {`,
		} {
			if !strings.Contains(css, want) {
				t.Errorf("no rule %s", want)
			}
		}
	}
	if strings.Contains(css, "--red-fg:") {
		t.Error("only the greys and the accent change with the temperature")
	}
	// The accent goes with the greys; neutral keeps the palette's own
	for name, hue := range map[string]string{"cold": "cyan", "cool": "cyan", "neutral": "", "warm": "yellow", "hot": "yellow"} {
		_, rule, _ := strings.Cut(css, `:root[data-temperature="`+name+`"] {`)
		rule, _, _ = strings.Cut(rule, "}")
		if hue == "" {
			if strings.Contains(rule, "--accent") {
				t.Errorf("%s has an accent of its own:\n%s", name, rule)
			}
			continue
		}
		for _, part := range []string{"fg", "solid", "contrast", "subtle", "focus-ring"} {
			if hue == "yellow" && (part == "solid" || part == "contrast") {
				continue // TestYellowIsMuted
			}
			if want := "--accent-" + part + ": var(--" + hue + "-" + part + ");"; !strings.Contains(rule, want) {
				t.Errorf("%s lacks %s", name, want)
			}
		}
	}
}

// The filled areas of a yellow accent are calmer than its solid yellow, which is
// too bright for the head of a table.
func TestYellowIsMuted(t *testing.T) {
	css := string(ParsePalette([]byte(builtIn(t, "colors.css"))).CSS())
	for want, n := range map[string]int{
		"--accent-solid: light-dark(var(--yellow-muted), var(--yellow-border));":   2,
		"--accent-contrast: light-dark(var(--yellow-fg), var(--yellow-contrast));": 2,
		"--accent-fg: var(--yellow-fg);":                                           2,
		"--accent-subtle: var(--yellow-subtle);":                                   2,
		"var(--yellow-solid)":                                                      0,
	} {
		if got := strings.Count(css, want); got != n {
			t.Errorf("%s: %d times, want %d", want, got, n)
		}
	}
}

// A palette without one of the hues keeps its accent, rather than lose it.
func TestPaletteWithoutHue(t *testing.T) {
	css := strings.ReplaceAll(builtIn(t, "colors.css"), "--yellow-muted:", "--amber-muted:")
	css = string(ParsePalette([]byte(css)).CSS())
	if strings.Contains(css, "--yellow-") || !strings.Contains(css, "--accent-fg: var(--cyan-fg);") {
		t.Errorf("css = %s", css)
	}
}

func TestPaletteWithoutTemperatures(t *testing.T) {
	p := ParsePalette([]byte(":root {\n\t--bg-primary: #ffffff;\n}\n"))
	if p.Temperature != "" || p.CSS() != nil {
		t.Errorf("temperature = %q, css = %q; want none", p.Temperature, p.CSS())
	}
	if light, dark := p.Background(""); light != "#ffffff" || dark != "" {
		t.Errorf("background = %q, %q", light, dark)
	}
}

func themeFile(t *testing.T, dir, name, data string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestStyleNames(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "theme")
	names, err := StyleNames(dir)
	if err != nil || strings.Join(names, " ") != "plain airy compact cards" {
		t.Fatalf("without a theme folder: %v, %v", names, err)
	}
	themeFile(t, dir, "styles/ocean.css", "")
	themeFile(t, dir, "styles/cards.css", "") // replaces sheaf's own
	themeFile(t, dir, "styles/wave.svg", "")
	themeFile(t, dir, "styles/.ocean.css", "")
	names, err = StyleNames(dir)
	if err != nil || strings.Join(names, " ") != "plain airy compact cards ocean" {
		t.Errorf("names = %v, %v", names, err)
	}
	disk, _, err := Assets(dir)
	if err != nil || strings.Join(Names(disk), " ") != "styles/wave.svg" {
		t.Errorf("assets = %v, %v; the styles are not copied as they are", Names(disk), err)
	}
	themeFile(t, dir, "styles/My Style.css", "")
	if _, err := StyleNames(dir); err == nil || !strings.Contains(err.Error(), "My Style.css") {
		t.Errorf("err = %v, want one naming My Style.css", err)
	}
}

// Every built-in style is a file, and every file a built-in style.
func TestBuiltInStyles(t *testing.T) {
	files, err := fs.Glob(Files(), "styles/*.css")
	if err != nil || len(files) != len(Styles) {
		t.Errorf("files = %v, %v; styles = %v", files, err, Styles)
	}
	for _, name := range Styles {
		if _, err := StyleCSS(Files(), name); err != nil {
			t.Error(err)
		}
	}
}

func TestStyleCSSAppliesToItsStyleOnly(t *testing.T) {
	dir := t.TempDir()
	themeFile(t, dir, "styles/ocean.css", `/* :root { */
:root { --radius: 0; }
:root[data-mode="dark"] h2, h1 { content: ":root } \" {"; }
`)
	css, err := StyleCSS(Site(dir), "ocean")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`:root[data-style="ocean"] {`, `& { --radius: 0; }`, `&[data-mode="dark"] h2, h1 {`, `":root } \" {"`,
	} {
		if !strings.Contains(string(css), want) {
			t.Errorf("lacks %s:\n%s", want, css)
		}
	}
}

func TestStyleCSSProblems(t *testing.T) {
	for css, want := range map[string]string{
		"a {}\nb {":                       "ocean.css:2: a { has no }",
		"a {}\n}":                         "ocean.css:2: a } has no {",
		"\n/* open":                       "ocean.css:2: a comment has no end",
		"a { content: \"x; }\n":           "ocean.css:1: a string has no end",
		"@import \"a.css\";":              "ocean.css:1: @import does not work in a style: put it in theme/custom.css",
		"@media print { @font-face { } }": "ocean.css:1: @font-face does not work inside another rule",
	} {
		dir := t.TempDir()
		themeFile(t, dir, "styles/ocean.css", css)
		if _, err := StyleCSS(Site(dir), "ocean"); err == nil || !strings.HasSuffix(err.Error(), want) {
			t.Errorf("%q: err = %v, want %s", css, err, want)
		}
	}
}

// A style can be a folder, for one that is too large for a file.
func TestStyleFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "theme")
	themeFile(t, dir, "styles/ocean/b.css", "h1 { color: red; }\n")
	themeFile(t, dir, "styles/ocean/a.css", ":root { --radius: 0; }\n")
	themeFile(t, dir, "styles/ocean/parts/table.css", "table { background: url(../images/wave.svg); }")
	themeFile(t, dir, "styles/ocean/images/wave.svg", "")
	themeFile(t, dir, "styles/ocean/.draft.css", "}")
	themeFile(t, dir, "styles/cards/all.css", "h2 { color: red; }\n") // replaces sheaf's own
	themeFile(t, dir, "styles/pictures/sand.svg", "")                 // no CSS, no style
	themeFile(t, dir, "styles/air.css", "")

	names, err := StyleNames(dir)
	if err != nil || strings.Join(names, " ") != "plain airy compact cards air ocean" {
		t.Fatalf("names = %v, %v", names, err)
	}
	disk, _, err := Assets(dir)
	if err != nil || strings.Join(Names(disk), " ") != "styles/ocean/images/wave.svg styles/pictures/sand.svg" {
		t.Errorf("assets = %v, %v", Names(disk), err)
	}
	css, err := StyleCSS(Site(dir), "ocean")
	if err != nil {
		t.Fatal(err)
	}
	want := `:root[data-style="ocean"] {
& { --radius: 0; }
h1 { color: red; }
table { background: url("ocean/images/wave.svg"); }
}
`
	if string(css) != want {
		t.Errorf("css = %s\nwant %s", css, want)
	}
	css, err = StyleCSS(Site(dir), "cards")
	if err != nil || string(css) != ":root[data-style=\"cards\"] {\nh2 { color: red; }\n}\n" {
		t.Errorf("cards = %s, %v; want the site's folder", css, err)
	}

	themeFile(t, dir, "styles/ocean/parts/table.css", "a {}\n}")
	if _, err := StyleCSS(Site(dir), "ocean"); err == nil || err.Error() != "theme/styles/ocean/parts/table.css:2: a } has no {" {
		t.Errorf("err = %v, want one naming the file in the folder", err)
	}
	themeFile(t, dir, "styles/ocean.css", "")
	if _, err := StyleNames(dir); err == nil || !strings.Contains(err.Error(), "both") {
		t.Errorf("err = %v, want one naming both the file and the folder", err)
	}
}

// Fonts and animations cannot stand inside a rule, so they go before it.
func TestStyleCSSFontsAndAnimations(t *testing.T) {
	dir := t.TempDir()
	themeFile(t, dir, "styles/ocean.css", `h1 { color: red; }
@font-face { font-family: "My } Font"; src: url("fonts/a.woff2"); }
@keyframes wave { from { opacity: 0; } to { opacity: 1; } }
h2 { color: red; }
`)
	css, err := StyleCSS(Site(dir), "ocean")
	if err != nil {
		t.Fatal(err)
	}
	want := `@font-face { font-family: "My } Font"; src: url("fonts/a.woff2"); }
@keyframes wave { from { opacity: 0; } to { opacity: 1; } }
:root[data-style="ocean"] {
h1 { color: red; }


h2 { color: red; }
}
`
	if string(css) != want {
		t.Errorf("css = %s\nwant %s", css, want)
	}
}

// An address counts from the file it is in, as in any CSS.
func TestStyleAddresses(t *testing.T) {
	for in, want := range map[string]string{
		`url(x.svg)`:                "url(\"ocean/parts/x.svg\")",
		`url( '../x y.svg' )`:       "url(\"ocean/x y.svg\")",
		`url("../../../fonts/a.b")`: "url(\"../fonts/a.b\")",
		`url("/x.svg")`:             `url("/x.svg")`,
		`url("#id")`:                `url("#id")`,
		`url(https://a.b/x.svg)`:    `url(https://a.b/x.svg)`,
		`url("data:image/png;,a")`:  `url("data:image/png;,a")`,
		`"url(x.svg)"`:              `"url(x.svg)"`,
	} {
		css, err := StyleCSS(fstest.MapFS{"styles/ocean/parts/a.css": {Data: []byte("a { b: " + in + "; }")}}, "ocean")
		if err != nil || !strings.Contains(string(css), "a { b: "+want+"; }") {
			t.Errorf("%s: %s, %v; want %s", in, css, err, want)
		}
	}
}

// Each icon of the top bar is a name in style.css, so that CSS can change it.
func TestIconsAreNames(t *testing.T) {
	html, css := builtIn(t, "page.html"), builtIn(t, "style.css")
	if strings.Contains(html, "<svg") {
		t.Error("page.html draws an icon itself")
	}
	icons := regexp.MustCompile(`class="icon ([a-z-]+)"`).FindAllStringSubmatch(html, -1)
	if len(icons) < 6 {
		t.Errorf("found only %d icons", len(icons))
	}
	for _, m := range icons {
		if !strings.Contains(css, ".icon."+m[1]+" {") {
			t.Errorf("style.css has no icon for %s", m[1])
		}
		// A part of the page with the same class would style the icon too
		if regexp.MustCompile(`(?m)(^|[^n])\.` + m[1] + `[^a-z-]`).MatchString(css) {
			t.Errorf("the icon %s shares its class with another part", m[1])
		}
	}
	root, _, _ := strings.Cut(css, "\n}")
	for _, m := range regexp.MustCompile(`var\((--icon-[a-z-]+)\)`).FindAllStringSubmatch(css, -1) {
		if m[1] != "--icon-size" && !strings.Contains(root, m[1]+": url(") {
			t.Errorf(":root does not set %s", m[1])
		}
	}
}

// A filled table head has light text, which the ground of code would hide.
func TestCodeInAFilledTableHead(t *testing.T) {
	_, after, _ := strings.Cut(builtIn(t, "styles/cards.css"), "\n:not(pre) > code {")
	if !strings.Contains(after, "\nthead th code { background: none; color: inherit; }") {
		t.Error("cards.css keeps the ground of code in a table head")
	}
}

// Every icon that a link can ask for by name has a picture, which CSS can change.
func TestLinkIcons(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, name := range LinkIcons {
		for _, want := range []string{"\t--icon-" + name + ": url(", ".icon." + name + " { --icon: var(--icon-" + name + "); }"} {
			if !strings.Contains(css, want) {
				t.Errorf("style.css lacks %s", want)
			}
		}
	}
}

// What the starting custom.css offers is what the theme uses.
func TestStarter(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "theme")
	if err := Start(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "custom.css"))
	if err != nil {
		t.Fatal(err)
	}
	all := builtIn(t, "style.css") + builtIn(t, "colors.css")
	offered := regexp.MustCompile(`(--[\w-]+):`).FindAllStringSubmatch(string(data), -1)
	if len(offered) == 0 {
		t.Error("custom.css offers nothing to change")
	}
	for _, m := range offered {
		if !strings.Contains(all, m[1]+":") {
			t.Errorf("custom.css offers %s, which the theme does not have", m[1])
		}
	}
	if css := comment.ReplaceAllString(string(data), ""); strings.Contains(css, "--") {
		t.Errorf("the starting custom.css changes the look:\n%s", css)
	}
	if err := Start(dir); err == nil {
		t.Error("a second Start overwrites custom.css")
	}
}

// Tags are pills, below a page and in the list of all tags.
func TestTagsArePills(t *testing.T) {
	_, pill, ok := strings.Cut(builtIn(t, "style.css"), "\n:is(.page-tags, .all-tags) a {")
	pill, _, _ = strings.Cut(pill, "}")
	if !ok || !strings.Contains(pill, "\tborder-radius: 1rem;") {
		t.Errorf("tags are not pills: %s", pill)
	}
}

// The titles of the right part are icons, which close the list below them. Their
// text is a tooltip, and the name for a screen reader.
func TestAsideTitlesAreIcons(t *testing.T) {
	html := builtIn(t, "page.html")
	for name, icon := range map[string]string{"On this page": "on-this-page", "Linked from": "linked-from"} {
		name = `{{t "` + name + `"}}`
		want := `aria-label="` + name + `"><details open>` + "\n" +
			`<summary class="aside-title" aria-label="` + name + `" title="` + name + `"><span class="icon ` + icon + `"></span></summary>`
		if !strings.Contains(html, want) {
			t.Errorf("page.html lacks %s", want)
		}
	}
}

// A jump to a small heading stops closer to the top bar than one to a large
// heading: it has less room above, and the text before it would show.
func TestJumpsHideTheTextBefore(t *testing.T) {
	css := builtIn(t, "style.css")
	all := strings.Index(css, "main [id] {\n\tscroll-margin-top: calc(var(--topbar-height) + 1.5rem);")
	small := strings.Index(css, "main :is(h3, h4, h5, h6)[id] {\n\tscroll-margin-top: calc(var(--topbar-height) + .75rem);")
	if all < 0 || small < all {
		t.Errorf("scroll-margin-top: all at %d, small headings at %d", all, small)
	}
}

// The script marks the heading that is being read, and then turns off the mark
// of the browser, which stays for a reader without JavaScript.
func TestHeadingBeingRead(t *testing.T) {
	css, js := builtIn(t, "style.css"), builtIn(t, "sheaf.js")
	for _, want := range []string{
		".toc > details > ul {\n\tscroll-target-group: auto;",
		// :is() keeps the rule in browsers that do not know :target-current
		".toc a:is([aria-current], :target-current),",
		":has(ul a:is([aria-current], :target-current))",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
	for _, want := range []string{`setProperty("scroll-target-group", "none")`, `setAttribute("aria-current", "location")`} {
		if !strings.Contains(js, want) {
			t.Errorf("sheaf.js lacks %s", want)
		}
	}
}

// Code in the text has a colour of its own in airy and cards, except in a link,
// which keeps that of links.
func TestInlineCodeStandsOut(t *testing.T) {
	for _, name := range []string{"airy", "cards"} {
		if !strings.Contains(builtIn(t, "styles/"+name+".css"), "\n:not(pre, a) > code { color: var(--syntax-constant); }") {
			t.Errorf("code in the text has no colour of its own in %s", name)
		}
	}
}

// Code in a filled callout has its colours: a darker ground of the same hue.
func TestCodeInACallout(t *testing.T) {
	want := `
.callout :not(pre) > code { background: color-mix(in srgb, var(--callout-fg) 12%, var(--callout-bg)); }
.callout :not(pre, a) > code { color: color-mix(in srgb, var(--callout-fg) 70%, var(--fg-primary)); }
`
	if !strings.Contains(builtIn(t, "styles/cards.css"), want) {
		t.Errorf("cards.css lacks %s", want)
	}
}

// Each block of code gets a button that copies it, from the script: without
// JavaScript, or a clipboard, there is none that does nothing.
func TestCopyCode(t *testing.T) {
	js, css := builtIn(t, "sheaf.js"), builtIn(t, "style.css")
	for _, want := range []string{"if (navigator.clipboard)", `querySelectorAll("main pre > code")`, "navigator.clipboard.writeText("} {
		if !strings.Contains(js, want) {
			t.Errorf("sheaf.js lacks %s", want)
		}
	}
	for _, want := range []string{
		"\t--icon-copy: url(", "\t--icon-copied: url(",
		"\n.icon.copy { --icon: var(--icon-copy); }", `[data-value="copied"] .icon.copy { --icon: var(--icon-copied); }`,
		"\n.code-box {", "\n.copy-code, .open-diagram {", "@media (hover: hover) {\n\t.code-box:not(:hover, :focus-within) > .copy-code,",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
	if strings.Contains(builtIn(t, "page.html"), "copy-code") {
		t.Error("page.html has the button, which is for the script to add")
	}
}

// The language has a line of its own above the code, without JavaScript, and
// the button goes in the box that has it.
func TestCodeShowsItsLanguage(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, want := range []string{"\n.code-box[data-language]::before {\n\tcontent: attr(data-name);", "\n.code-box:is([data-language], :has(> .code-file)) > pre {\n\tpadding-top: "} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
	if !strings.Contains(builtIn(t, "sheaf.js"), `pre.closest(".code-box")`) {
		t.Error("sheaf.js does not use the box that is there")
	}
}

// The numbers are counted by CSS: they are not copied, and one line has none.
func TestLineNumbersAreCounted(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, want := range []string{"\n.line-numbers code:has(.line + .line) {", "counter-increment: line;", "content: counter(line);"} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

// A line has as many characters in every style: the card alone is wider, by its
// larger padding.
func TestStylesHaveTheSameLineLength(t *testing.T) {
	if !strings.Contains(builtIn(t, "style.css"), "\t--text-width: 94ch;") || !strings.Contains(builtIn(t, "styles/cards.css"), "\t--text-width: 100ch;") {
		t.Error("the text is not 94ch wide, and the card 100ch")
	}
	for _, name := range []string{"airy", "compact", "plain"} {
		if strings.Contains(builtIn(t, "styles/"+name+".css"), "--text-width:") {
			t.Errorf("%s has a width of its own", name)
		}
	}
}

// A diagram is drawn in light colours: dark mode turns them round, whether the
// system or the reader chose it. The ground of its labels is that of the page.
func TestDiagramsFitThePage(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, want := range []string{
		"\t--diagram-bg: ", "\tbackground: var(--diagram-bg);",
		"@media (prefers-color-scheme: dark) {\n\t:root:not([data-mode=\"light\"]) .diagram svg {\n\t\tfilter: invert(1) hue-rotate(180deg);\n\t\tmix-blend-mode: screen;",
		"\n:root[data-mode=\"dark\"] .diagram svg {\n\tfilter: invert(1) hue-rotate(180deg);\n\tmix-blend-mode: screen;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

// A browser can show the text of a diagram larger than it was measured, as with
// a smallest font size. Then it has to run over its box, not be cut.
func TestDiagramTextIsNotCut(t *testing.T) {
	if !strings.Contains(builtIn(t, "style.css"), "\n.diagram foreignObject {\n\toverflow: visible;\n}") {
		t.Error("style.css cuts the text of diagrams")
	}
}

// A large diagram is too small to read in the text: a button, which the script
// adds, opens it over the whole window, to zoom and to move.
func TestDiagramViewer(t *testing.T) {
	js, css := builtIn(t, "sheaf.js"), builtIn(t, "style.css")
	for _, want := range []string{`querySelectorAll("main .diagram")`, ".showModal()", `"wheel"`, `"pointermove"`, `"keydown"`} {
		if !strings.Contains(js, want) {
			t.Errorf("sheaf.js lacks %s", want)
		}
	}
	for _, name := range []string{"full-screen", "zoom-in", "zoom-out", "fit", "close"} {
		for _, want := range []string{"\t--icon-" + name + ": url(", "\n.icon." + name + " { --icon: var(--icon-" + name + "); }"} {
			if !strings.Contains(css, want) {
				t.Errorf("style.css lacks %s", want)
			}
		}
	}
	for _, want := range []string{
		"\n.diagram-viewer {", "\n.viewer-tools {", "\ttouch-action: none;",
		".diagram:not(:hover, :focus-within) > .open-diagram",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
	if strings.Contains(builtIn(t, "page.html"), "open-diagram") {
		t.Error("page.html has the button, which is for the script to add")
	}
}

// A wide equation scrolls by itself, and its number is at the right.
func TestMathFitsThePage(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, want := range []string{"\n\t--font-math: ", "\n@font-face {\n\tfont-family: \"Latin Modern Math\";\n\tsrc: url(\"fonts/latinmodern-math.woff2\") format(\"woff2\");", "\nmath {\n\tfont-family: var(--font-math);", "\n.math-block {\n\tdisplay: flex;\n\talign-items: center;\n\toverflow-x: auto;", "\n.math-number {"} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

// --font-math can name any of the fonts that come with sheaf, and each has its
// licence beside it.
func TestMathFonts(t *testing.T) {
	css := builtIn(t, "style.css")
	if !strings.Contains(css, "\n\t--font-math: \"Latin Modern Math\", math;") {
		t.Error("Latin Modern Math is not the font at first")
	}
	for family, file := range map[string]string{
		"Latin Modern Math": "latinmodern-math", "STIX Two Math": "stix-two-math", "Libertinus Math": "libertinus-math",
	} {
		want := "\n@font-face {\n\tfont-family: \"" + family + "\";\n\tsrc: url(\"fonts/" + file + ".woff2\") format(\"woff2\");"
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
		if font := builtIn(t, "fonts/"+file+".woff2"); !strings.HasPrefix(font, "wOF2") {
			t.Errorf("%s is not a web font", file)
		}
		if !strings.Contains(strings.ToLower(builtIn(t, "fonts/"+file+".txt")), "license") {
			t.Errorf("%s has no licence", file)
		}
	}
}

// What a reader types finds the right places, the best first.
func TestSearchFinds(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not on PATH")
	}
	const stub = `globalThis.document = { querySelector: () => null };`
	const after = `
const index = [
	{ u: "arch.html", t: "Arch Linux", s: [["", "", "A rolling release with pacman."], ["set-up", "Set up", "Run the installer, then pacman."]] },
	{ u: "void.html", t: "Void", g: ["independent", "open-source"], s: [["", "", "Not like Arch Linux. It has XBPS."], ["cafe", "Caf\u00e9", "An \u00c9cole."]] },
	{ u: "ar.html", t: "\u0645\u0644\u0627\u062d\u0638\u0627\u062a", s: [["", "", "\u0623\u064e\u0647\u0652\u0644\u064b\u0627 \u0628\u0643"]] },
];
const show = (q) => findInSheaf(index, q).map((r) => r.url).join(" ");
const marks = (q) => findInSheaf(index, q)[0].snippet.filter((p) => p.mark).map((p) => p.text).join("|");
console.log(JSON.stringify([
	show("arch"), show("PACMAN"), show("pacman installer"), show("set"), show("cafe"), show("ecole"), show("\u0627\u0647\u0644\u0627"),
	show("nothing"), show("  "), marks("pacman"), marks("\u0627\u0647\u0644\u0627"), marks("ecole"), show("arch xbps"), show("(.*"),
	// With a mistake: a letter missing, added, wrong, or in the wrong place
	show("pacmn"), show("pacmaan"), show("pecman"), show("apcman"), marks("pacmn"), show("instalelr pacman"), show("relaese"),
	show("installre th"), show("\u0645\u0644\u062d\u0638\u0627\u062a"), String(findInSheaf(index, "pacmn").similar), String(findInSheaf(index, "pacman").similar),
	show("xbp"), show("vod"), show("archh xbps"), show("pacmn nothing"), show("rolling xbps"),
	// By a tag, which is of the page and not of each heading
	show("independent"), show("#independent"), show("open source"), show("indepndent"), show("independent cafe"),
	findInSheaf(index, "independent")[0].tags.join(), findInSheaf(index, "void")[0].tags.join(),
]));`
	want := []string{
		"arch.html void.html", "arch.html arch.html#set-up", "arch.html#set-up", "arch.html#set-up", "void.html#cafe", "void.html#cafe", "ar.html",
		"", "", "pacman", "\u0623\u064e\u0647\u0652\u0644\u064b\u0627", "\u00c9cole", "void.html", "",
		"arch.html arch.html#set-up", "arch.html arch.html#set-up", "arch.html arch.html#set-up", "arch.html arch.html#set-up", "pacman", "arch.html#set-up", "arch.html",
		"arch.html#set-up", "ar.html", "true", "false",
		"void.html", "", "void.html", "", "", // three letters are too few to guess from
		"void.html", "void.html", "void.html", "void.html", "void.html#cafe", "independent", "",
	}
	out, err := exec.Command(node, "-e", stub+builtIn(t, "search.js")+after).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got []string
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Errorf("%d: got %q, want %q", i, got[i], want[i])
		}
	}
}

// On a phone the links without an icon are in the menu. A stronger rule for the
// icons of the bar would bring them back.
func TestIconsOfTheBarAreOneSimpleRule(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, want := range []string{"\n.site-links > a,\n.site-links > button,\n.switch > button {\n\tdisplay: grid;", "\n.open-search[hidden] {\n\tdisplay: none;"} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

// A phone's bar has no room for one more icon, so the search takes the place of
// A–Z there, if there is a search. And Esc closes it even with text in the box,
// which the browser would only empty.
func TestSearchOnAPhoneAndEsc(t *testing.T) {
	if want := "\t.site-links:has(> .open-search:not([hidden])) > a:has(.icon.a-z) {\n\t\tdisplay: none;"; !strings.Contains(builtIn(t, "style.css"), want) {
		t.Errorf("style.css lacks %s", want)
	}
	if !strings.Contains(builtIn(t, "search.js"), `event.key === "Escape"`) {
		t.Error("search.js leaves Esc to the browser")
	}
	if n := strings.Count(builtIn(t, "search.js"), `.dir = "auto"`); n != 2 {
		t.Errorf("%d of the box and the texts go by their own direction, want 2", n)
	}
}

// An equation on lines of its own has the same button. It stands beside the
// equation, as its number is where the button of code is.
func TestCopyEquation(t *testing.T) {
	js, css := builtIn(t, "sheaf.js"), builtIn(t, "style.css")
	for _, want := range []string{`querySelectorAll("main .math-block[data-tex]")`, `block.dataset.tex + "\n"`} {
		if !strings.Contains(js, want) {
			t.Errorf("sheaf.js lacks %s", want)
		}
	}
	for _, want := range []string{"\n.math-box {\n\tdisplay: flex;", "\n.math-box > .copy-code {\n\tposition: static;", "@media (min-width: 48rem) {\n\t.math-box {\n\t\tpadding-left: ", "\t.math-box:not(:hover, :focus-within) > .copy-code,"} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

// Copied code ends with a new line, but a terminal would run a command that does
// at once. Code without a name may be one too.
func TestCopiedCommandsHaveNoNewLine(t *testing.T) {
	js := builtIn(t, "sheaf.js")
	if want := `const end = name && !shells.test(name) ? "\n" : "";`; !strings.Contains(js, want) {
		t.Errorf("sheaf.js lacks %s", want)
	}
	m := regexp.MustCompile(`const shells = /(.+)/i;`).FindStringSubmatch(js)
	if m == nil {
		t.Fatal("sheaf.js does not say which names are shells")
	}
	shells := regexp.MustCompile("(?i)" + m[1])
	for _, name := range []string{"Shell", "Bash", "Bash Session", "BashSession", "Zsh", "Fish", "Ksh", "Tcsh", "Console", "Terminal", "PowerShell", "Batchfile", "Cmd", "Nu", "install.sh", "setup.ps1"} {
		if !shells.MatchString(name) {
			t.Errorf("%s is not a shell", name)
		}
	}
	for _, name := range []string{"Python", "CSS", "TOML", "Go", "Crontab", "Nginx", "Numpy", "CMake", "tmux.conf", "Dockerfile", "Makefile"} {
		if shells.MatchString(name) {
			t.Errorf("%s is a shell", name)
		}
	}
}

// The name of a file stands on the same line as the language.
func TestCodeShowsItsFile(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, want := range []string{"\n.code-box:has(> .code-file) {\n\tdisplay: grid;", "\n\tisolation: isolate; /* under the header */\n\tmargin: .75rem 0;", "\n.code-file {", ":is([data-language], :has(> .code-file)) > pre {\n\tpadding-top: 2.5rem;"} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

// Tabs are CSS alone. The script opens the same one in every set, and next time.
func TestCodeTabs(t *testing.T) {
	js, css := builtIn(t, "sheaf.js"), builtIn(t, "style.css")
	for _, want := range []string{"\n.code-tabs {", "\n.code-tabs > label:has(:not(:checked)) + .code-tab {\n\tdisplay: none;", "\n.code-tabs > label:has(:focus-visible) {", "@media print {\n\t.code-tabs, .code-tabs > label:has(:not(:checked)) + .code-tab {\n\t\tdisplay: block;"} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
	for _, want := range []string{`querySelectorAll(".code-tabs > label > input")`, `localStorage.setItem("sheaf-tabs"`} {
		if !strings.Contains(js, want) {
			t.Errorf("sheaf.js lacks %s", want)
		}
	}
}
