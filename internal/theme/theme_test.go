package theme

import (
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
	for _, name := range []string{"page.html", "colors.css", "style.css", "highlight.css"} {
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
	if strings.Join(Names(disk), " ") != "colors.css logo.svg" || strings.Join(Names(builtIn), " ") != "highlight.css sheaf.js style.css" {
		t.Errorf("disk=%v builtIn=%v", Names(disk), Names(builtIn))
	}
}

func TestAssetsWithoutThemeFolder(t *testing.T) {
	disk, builtIn, err := Assets(filepath.Join(t.TempDir(), "theme"))
	if err != nil {
		t.Fatal(err)
	}
	if len(disk) != 0 || strings.Join(Names(builtIn), " ") != "colors.css highlight.css sheaf.js style.css" {
		t.Errorf("disk=%v builtIn=%v", disk, Names(builtIn))
	}
}

func TestPageTemplateParses(t *testing.T) {
	if _, err := template.ParseFS(Files(), "page.html"); err != nil {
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
	for _, file := range []string{"style.css", "highlight.css"} {
		usesOnlyTokens(t, file)
	}
}

func usesOnlyTokens(t *testing.T, file string) {
	css := comment.ReplaceAllString(builtIn(t, file), "")
	colors := comment.ReplaceAllString(builtIn(t, "colors.css"), "")
	literal := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\b(rgba?|hsla?|hwb|lab|lch|oklab|oklch)\(|\b(black|white|red|green|blue|gray|grey|orange|yellow|purple|pink|silver)\b`)
	if m := literal.FindString(css); m != "" {
		t.Errorf("%s has a literal colour: %q", file, m)
	}
	for _, m := range regexp.MustCompile(`var\((--[\w-]+)`).FindAllStringSubmatch(css, -1) {
		name := m[1]
		if strings.HasPrefix(name, "--menu") || name == "--aside" || name == "--callout" {
			continue // layout and per-callout properties set in style.css
		}
		if !strings.Contains(colors, name+":") {
			t.Errorf("%s uses %s, which colors.css does not define", file, name)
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
	if strings.Contains(builtIn(t, "style.css"), "59.99rem") {
		t.Error("style.css: use not all and (min-width: 60rem) for narrow, not a max-width just under it")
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
	// Shared by design: the same in both schemes
	shared := map[string]bool{"--info": true, "--success": true, "--hint": true, "--warning": true, "--error": true}
	for name := range light {
		if _, ok := dark[name]; !ok && !shared[name] {
			t.Errorf("%s is in the light block of colors.css but not the dark one", name)
		}
	}
	for name := range shared {
		if _, ok := light[name]; !ok {
			t.Errorf("shared token %s is not defined in the light block", name)
		}
	}
}

func TestThemeColorMatchesBackground(t *testing.T) {
	light, dark := colorBlocks(t)
	page := builtIn(t, "page.html")
	re := regexp.MustCompile(`<meta name="theme-color" content="(#[0-9a-fA-F]+)" media="\(prefers-color-scheme: (light|dark)\)">`)
	got := map[string]string{}
	for _, m := range re.FindAllStringSubmatch(page, -1) {
		got[m[2]] = m[1]
	}
	if got["light"] != light["--bg"] || got["dark"] != dark["--bg"] {
		t.Errorf("theme-color light/dark = %q/%q, want --bg %q/%q", got["light"], got["dark"], light["--bg"], dark["--bg"])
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
	for _, want := range []string{"--menu", "localStorage", "PagefindUI", "bundlePath", "matchMedia", "try {"} {
		if !strings.Contains(js, want) {
			t.Errorf("sheaf.js lacks %s", want)
		}
	}
	if !strings.Contains(builtIn(t, "style.css"), "resize: horizontal") {
		t.Error("the sidebar must resize without the script")
	}
}

func TestExport(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "theme")
	names, err := Export(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, " ") != "colors.css highlight.css page.html sheaf.js style.css" {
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
