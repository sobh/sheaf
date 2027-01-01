package theme

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// A site can be from right to left, so what has a side takes it from the text.
// Only code, equations, and diagrams have a left and a right.
func TestStyleHasNoSides(t *testing.T) {
	always := regexp.MustCompile(`code|line|math|mtd|diagram`)
	side := regexp.MustCompile(`(?m)^\s*((?:(?:margin|padding|border)-)?(?:left|right)(?:-\w+)?|text-align): *(.*);`)
	files := []string{"style.css"}
	styles, err := fs.Glob(Files(), "styles/*.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range append(files, styles...) {
		css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(builtIn(t, file), "")
		for _, rule := range regexp.MustCompile(`([^{};]+)\{([^{}]*)\}`).FindAllStringSubmatch(css, -1) {
			if always.MatchString(rule[1]) {
				continue
			}
			body := strings.ReplaceAll(rule[2], "; ", ";\n")
			for _, m := range side.FindAllStringSubmatch(body, -1) {
				if m[1] != "text-align" || m[2] == "left" || m[2] == "right" {
					t.Errorf("%s: %s has %s", file, strings.TrimSpace(rule[1]), m[0])
				}
			}
			for _, m := range regexp.MustCompile(`(?:margin|padding|inset|border-width): *([^;]+);`).FindAllStringSubmatch(body, -1) {
				if f := strings.Fields(regexp.MustCompile(`\([^()]*(?:\([^()]*\)[^()]*)*\)`).ReplaceAllString(m[1], "")); len(f) == 4 && f[1] != f[3] {
					t.Errorf("%s: %s has %s", file, strings.TrimSpace(rule[1]), m[0])
				}
			}
		}
	}
}

func TestRightToLeft(t *testing.T) {
	css := builtIn(t, "style.css")
	for _, want := range []string{
		".icon.nav-previous:dir(rtl)", ".icon.nav-next:dir(rtl)", ".icon.breadcrumb-separator:dir(rtl)",
		"body > aside:has(nav):dir(rtl) {\n\t\tdirection: ltr;", "body > aside > nav:dir(rtl) {\n\t\tdirection: rtl;",
		"unicode-bidi: isolate;",
		":is(.page-tags, .all-tags) a,\n.search-tag {\n\tunicode-bidi: plaintext;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}
