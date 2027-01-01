package search

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

func index(t *testing.T, body string) []page {
	t.Helper()
	p := &site.Page{Src: "os/a b.md", Out: "os/a b.html", Body: []byte(body)}
	markdown.Parse(markdown.New(true, true), p)
	js := strings.TrimSpace(string(Index([]*site.Page{p})))
	data, ok := strings.CutPrefix(js, "sheafIndex = ")
	data, end := strings.CutSuffix(data, ";")
	if !ok || !end {
		t.Fatalf("not a script that sets sheafIndex: %s", js)
	}
	var got []page
	if err := json.Unmarshal([]byte(data), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// A page is cut at its headings, so that a result leads to the right one.
func TestIndexHasSections(t *testing.T) {
	got := index(t, "# Arch *Linux*\n\nA **rolling** release.\n\n## Set up\n\n- One\n- Two\n\n### More `code`\n\nLast.\n")
	want := []page{{URL: "os/a%20b.html", Title: "Arch Linux", Sections: []section{
		{Text: "A rolling release."},
		{ID: "set-up", Heading: "Set up", Text: "One Two"},
		{ID: "more-code", Heading: "More code", Text: "Last."},
	}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// Everything that a reader sees can be found, and nothing else.
func TestIndexText(t *testing.T) {
	for src, want := range map[string]string{
		"```sh\npacman -Syu\n\nls\n```\n":                                "pacman -Syu ls",
		"```ini title=\"/etc/passwd\"\na=1\n```\n":                       "/etc/passwd a=1",
		"```sh tab=\"Arch\"\none\n```\n\n```sh tab=\"Void\"\ntwo\n```\n": "Arch one Void two",
		"    indented\n":                                          "indented",
		"| A | B |\n|---|---|\n| one | two |\n":                   "A B one two",
		"> [!NOTE]\n> Mind *this*.\n":                             "Mind this.",
		"> quote\n":                                               "quote",
		"Press <kbd>Ctrl</kbd> &amp; go\nnow":                     "Press Ctrl & go now",
		"<details>\n<summary>Sum</summary>\n\nIn\n\n</details>\n": "Sum In",
		"<!-- a note to self -->\n\nText\n":                       "Text",
		"<style>\np { color: red }\n</style>\n\nText":             "Text",
		"See [the docs](https://example.org/x).":                  "See the docs.",
		"![a hill](hill.svg)":                                     "a hill",
		"Is $x^2$ it\n\n$$\ny\n$$\n":                              "Is x^2 it y",
	} {
		got := index(t, src)
		if len(got) != 1 || len(got[0].Sections) != 1 || got[0].Sections[0].Text != want {
			t.Errorf("%q: got %+v, want %q", src, got, want)
		}
	}
}

func TestIndexHasTags(t *testing.T) {
	js := string(Index([]*site.Page{
		{Out: "a.html", Title: "A", Tags: []string{"configuration", "open-bsd"}, Doc: ast.NewDocument()},
		{Out: "b.html", Title: "B", Doc: ast.NewDocument()},
	}))
	if !strings.Contains(js, `"t":"A","g":["configuration","open-bsd"],`) || strings.Count(js, `"g":`) != 1 {
		t.Errorf("got %s", js)
	}
}
