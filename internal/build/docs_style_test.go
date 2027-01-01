package build

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sobh/sheaf/internal/theme"
)

func doc(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestDocsNameEveryPart keeps the lists for writers of styles complete: every
// class that a page can have, and every size and colour that a style can set.
func TestDocsNameEveryPart(t *testing.T) {
	read := func(name string) string {
		b, err := fs.ReadFile(theme.Files(), name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	html := read("page.html")
	for _, file := range []string{"../generate/generate.go", "../markdown/callout.go", "../markdown/diagram.go"} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		html += string(b)
	}
	parts := doc(t, "content/look/parts.md")
	for _, m := range regexp.MustCompile(`class="([a-z-]+)`).FindAllStringSubmatch(html, -1) {
		class := strings.TrimSuffix(m[1], "-") // toc-{{.Level}}
		if !regexp.MustCompile(`\.` + class + `\b`).MatchString(parts) {
			t.Errorf("parts.md lacks .%s", class)
		}
	}

	names := doc(t, "content/look/names.md")
	root, _, _ := strings.Cut(read("style.css"), "\n}")
	colors := regexp.MustCompile(`(?m)^\s*(--(?:bg|fg|border|accent|syntax)-[a-z-]+):`).FindAllStringSubmatch(read("colors.css"), -1)
	sizes := regexp.MustCompile(`(?m)^\s*(--[a-z-]+):`).FindAllStringSubmatch(root, -1)
	seen := map[string]bool{}
	for _, m := range append(colors, sizes...) {
		if !seen[m[1]] && !strings.Contains(names, "`"+m[1]+"`") {
			t.Errorf("names.md lacks %s", m[1])
		}
		seen[m[1]] = true
	}
	if len(seen) < 50 {
		t.Errorf("found only %d names in the theme", len(seen))
	}
}

// TestDocsStylesAreCSS: the styles that the pages show can be copied as they
// are.
func TestDocsStylesAreCSS(t *testing.T) {
	block := regexp.MustCompile("(?ms)(?:^`([a-z/]+\\.css)`:\n\n)?^```css\n(.*?)^```$")
	forest := fstest.MapFS{}
	for _, m := range block.FindAllStringSubmatch(doc(t, "content/look/style-folder.md"), -1) {
		if m[1] != "" {
			forest["styles/forest/"+m[1]] = &fstest.MapFile{Data: []byte(m[2])}
		}
	}
	if len(forest) < 6 {
		t.Errorf("found only %d files of forest", len(forest))
	}
	if _, err := theme.StyleCSS(forest, "forest"); err != nil {
		t.Error(err)
	}
	for _, page := range []string{"own-style.md", "several-styles.md", "names.md"} {
		var css string
		for _, m := range block.FindAllStringSubmatch(doc(t, "content/look/"+page), -1) {
			css += m[2]
		}
		if css == "" {
			t.Errorf("%s shows no CSS", page)
		}
		if _, err := theme.StyleCSS(fstest.MapFS{"styles/x.css": {Data: []byte(css)}}, "x"); err != nil {
			t.Errorf("%s: %v", page, err)
		}
	}
}

// TestDocsExamplesAreCSS: every example can be copied into a style.
func TestDocsExamplesAreCSS(t *testing.T) {
	examples := regexp.MustCompile("(?ms)^```css\n(.*?)^```$").FindAllStringSubmatch(doc(t, "content/look/examples.md"), -1)
	if len(examples) < 20 {
		t.Errorf("found only %d examples", len(examples))
	}
	for _, m := range examples {
		if _, err := theme.StyleCSS(fstest.MapFS{"styles/x.css": {Data: []byte(m[1])}}, "x"); err != nil {
			t.Errorf("%v in:\n%s", err, m[1])
		}
	}
}
