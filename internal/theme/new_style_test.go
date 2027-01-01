package theme

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// made is the file that NewStyle makes, and its path.
func made(t *testing.T, name, base string) (css, file string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "theme")
	file, err := NewStyle(dir, name, base)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "styles", name+".css"); file != want {
		t.Errorf("file = %s, want %s", file, want)
	}
	return string(b), file
}

// A new style looks like the one that it starts from, until it is changed.
func TestNewStyleLooksLikeItsBase(t *testing.T) {
	rules := func(fsys fs.FS, name string) string {
		css, err := StyleCSS(fsys, name)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, _ := strings.Cut(strings.Join(strings.Fields(string(css)), " "), "{ ")
		return strings.ReplaceAll(rest, "& { } ", "") // the names, all in comments
	}
	for _, base := range Styles {
		_, file := made(t, "ocean", base)
		got := rules(os.DirFS(filepath.Dir(filepath.Dir(file))), "ocean")
		if want := rules(Files(), base); got != want {
			t.Errorf("from %s:\n%s\nwant:\n%s", base, got, want)
		}
	}
}

// Nobody has to look a name up: all that sheaf has are in there, with their
// values, and so are all the parts of a page that the documentation lists.
func TestNewStyleNamesEverything(t *testing.T) {
	css, _ := made(t, "ocean", "cards")
	root, _, _ := strings.Cut(builtIn(t, "style.css"), "\n}")
	names := regexp.MustCompile(`(?m)^\s*(--[a-z-]+):`).FindAllStringSubmatch(root, -1)
	names = append(names, regexp.MustCompile(`(?m)^\s*(--(?:bg|fg|border|accent)-[a-z-]+):`).FindAllStringSubmatch(builtIn(t, "colors.css"), -1)...)
	names = append(names, regexp.MustCompile(`var\((--syntax-[a-z]+)`).FindAllStringSubmatch(builtIn(t, "highlight.css"), -1)...)
	for _, m := range names {
		if !regexp.MustCompile(`(?m)^\t/\* ` + m[1] + `: [^?]+; \*/ +/\* .+ \*/$`).MatchString(css) {
			t.Errorf("no line sets %s", m[1])
		}
	}
	for _, want := range []string{
		"/* --radius: .5rem; */", "/* --text-width: 94ch; */", "/* --accent-fg: var(--teal-fg); */", "/* --syntax-keyword: var(--violet-fg); */",
		`style = "ocean"`, "ocean: a style of your own, which starts as cards",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("the style lacks %s", want)
		}
	}
	if m := regexp.MustCompile(`\{(name|base|rules)\}|: \?;`).FindString(css); m != "" {
		t.Errorf("%s is left in the style", m)
	}

	parts, err := os.ReadFile("../../docs/content/look/parts.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile("(?m)^\\| `([^`]+)`").FindAllStringSubmatch(string(parts), -1) {
		if !strings.Contains(m[1], "data-style") && !strings.Contains(css, m[1]) {
			t.Errorf("no rule for %s", m[1])
		}
	}
}

// Each line works when its comment marks are taken off.
func TestNewStyleWithoutItsCommentMarks(t *testing.T) {
	css, file := made(t, "ocean", "plain")
	css = regexp.MustCompile(`(?m)^(\t?)/\* (--[a-z-]+: .*;|[^*\n]*\{.*\}) \*/`).ReplaceAllString(css, "$1$2")
	if n := strings.Count(css, "\n\t--"); n < 90 {
		t.Errorf("only %d names are set", n)
	}
	if err := os.WriteFile(file, []byte(css), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := StyleCSS(os.DirFS(filepath.Dir(filepath.Dir(file))), "ocean"); err != nil {
		t.Error(err)
	}
}

func TestNewStyleProblems(t *testing.T) {
	dir := t.TempDir()
	themeFile(t, dir, "styles/mine.css", "")
	themeFile(t, dir, "styles/sand/text.css", "")
	for _, c := range []struct{ name, base, want string }{
		{"Ocean", "cards", `"Ocean": a style's name has only a-z, 0-9 and -`},
		{"../ocean", "cards", `"../ocean": a style's name has only a-z, 0-9 and -`},
		{"cards", "plain", "cards is a style of sheaf: choose another name"},
		{"ocean", "fancy", `"fancy" is not one of plain, airy, compact, cards`},
		{"mine", "cards", "mine.css: file exists"},
		{"sand", "cards", filepath.Join(dir, "styles", "sand") + ": there is a style with this name"},
	} {
		if _, err := NewStyle(dir, c.name, c.base); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s from %s: %v, want %s", c.name, c.base, err, c.want)
		}
	}
}
