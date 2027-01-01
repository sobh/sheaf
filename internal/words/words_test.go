package words

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sobh/sheaf/internal/theme"
)

func load(t *testing.T, language string, own fstest.MapFS) *Words {
	t.Helper()
	w, err := Load(language, theme.Files(), own)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestWords(t *testing.T) {
	own := fstest.MapFS{
		"languages/fr.toml":    {Data: []byte(`"Search" = "Recherche"`)},
		"languages/en.toml":    {Data: []byte(`"Search" = "Find"`)},
		"languages/ar-EG.toml": {Data: []byte(`"Search" = "دوّر"`)},
	}
	for _, tt := range []struct{ language, text, want string }{
		{"en", "Tags", "Tags"},
		{"en", "Search", "Find"},
		{"ar", "Search", "بحث"},
		{"ar-EG", "Search", "دوّر"},
		{"ar-EG", "Copy", "نسخ"}, // the rest as in ar
		{"fr", "Search", "Recherche"},
		{"fr", "Copy", "Copy"}, // not translated
		{"de", "Search", "Search"},
	} {
		if got := load(t, tt.language, own).T(tt.text); got != tt.want {
			t.Errorf("%s: %q = %q, want %q", tt.language, tt.text, got, tt.want)
		}
	}
	if got := load(t, "en", nil).T("{n} pages tagged {tag}.", "n", "3", "tag", "{n}"); got != "3 pages tagged {n}." {
		t.Errorf("got %q", got)
	}
	var none *Words
	if none.T("Search") != "Search" || none.Language() != "en" || none.Direction() != "ltr" || none.Script() != nil {
		t.Error("no words are not English")
	}
}

func TestBadWords(t *testing.T) {
	for file, want := range map[string]string{`"Serach" = "x"`: `languages/fr.toml: unknown text "Serach"`, `x`: "languages/fr.toml"} {
		_, err := Load("fr", theme.Files(), fstest.MapFS{"languages/fr.toml": {Data: []byte(file)}})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", file, err)
		}
	}
}

func TestLanguages(t *testing.T) {
	for language, want := range map[string]string{"en": "ltr", "ar": "rtl", "ar-EG": "rtl", "AR": "rtl", "fa": "rtl", "he": "rtl", "ur": "rtl", "ar-Latn": "ltr", "pa-Arab": "rtl", "pt-BR": "ltr", "arn": "ltr"} {
		if err := Check(language); err != nil {
			t.Error(err)
		}
		if got := Direction(language); got != want {
			t.Errorf("%s is %s, want %s", language, got, want)
		}
	}
	for _, bad := range []string{"", "Arabic!", "a", "../ar", "ar_EG", "arabic"} {
		if Check(bad) == nil {
			t.Errorf("%q is a language", bad)
		}
	}
}

// Every text that the theme and sheaf have is in ar.toml, and nothing else.
func TestArabicIsComplete(t *testing.T) {
	used := map[string]bool{}
	for _, text := range []string{ // those that code puts together, or takes from a list
		"English", "Note", "Tip", "Important", "Warning", "Caution", "system", "light", "dark", "cold", "cool", "neutral", "warm", "hot",
		"Zoom out", "Zoom in", "Show all", "Close", "Copy", "Copied", "Could not copy",
		"Every page and heading, A–Z.", "Every tag, with its pages.", "Filter tags", "No tag has this in its name.",
		"Tagged {tag}", "1 page tagged {tag}.", "{n} pages tagged {tag}.",
	} {
		used[text] = true
	}
	used["Contents"] = true                                         // of a book
	for _, text := range []string{"Style", "Temperature", "Mode"} { // of the buttons
		used[text] = true
	}
	for _, file := range []string{"page.html", "sheaf.js", "search.js", "switch.js"} {
		data, err := fs.ReadFile(theme.Files(), file)
		if err != nil {
			t.Fatal(err)
		}
		call := regexp.MustCompile(`word\("([^"]+)"`)
		if file == "page.html" {
			call = regexp.MustCompile(`\{\{t "([^"]+)"\}\}`)
			// Nothing in the page is English itself
			if m := regexp.MustCompile(`(?:aria-label|title|data-label|placeholder)="[A-Za-z][^"]*"|>[A-Z][a-z]+`).FindAllString(string(data), -1); m != nil {
				t.Errorf("page.html has texts of its own: %q", m)
			}
		} else if m := regexp.MustCompile(`(?:placeholder|textContent|\.title) = "[A-Z][^"]*"|"aria-label", "[^"]*"`).FindAllString(string(data), -1); m != nil {
			t.Errorf("%s has texts of its own: %q", file, m)
		}
		for _, m := range call.FindAllStringSubmatch(string(data), -1) {
			used[m[1]] = true
		}
	}
	arabic := load(t, "ar", nil).text
	hole := regexp.MustCompile(`\{\w+\}`)
	for text := range used {
		got, ok := arabic[text]
		if !ok {
			t.Errorf("ar.toml lacks %q", text)
		}
		a, b := hole.FindAllString(text, -1), hole.FindAllString(got, -1)
		slices.Sort(a)
		slices.Sort(b)
		if !slices.Equal(a, b) {
			t.Errorf("%q and %q have other holes", text, got)
		}
	}
	for text := range arabic {
		if !used[text] {
			t.Errorf("ar.toml has %q, which nothing uses", text)
		}
	}
}
