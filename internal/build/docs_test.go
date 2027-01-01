package build

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestDocsHaveNoProblems keeps sheaf's own documentation right: every link,
// anchor and setting in docs/ must pass, warnings included.
func TestDocsHaveNoProblems(t *testing.T) {
	res, err := Run(Options{Root: "../../docs"})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Problems.Sorted() {
		t.Error(p)
	}
	if res.Pages == 0 {
		t.Error("no pages found in docs/")
	}
}

// TestDocsAreTheSameInArabic: each page has a translation, with as many headings
// and blocks of code, so that a change to one is not forgotten in the other.
func TestDocsAreTheSameInArabic(t *testing.T) {
	pages := os.DirFS("../../docs/content")
	fence := regexp.MustCompile("(?ms)^ *(`{3,})[^`\\n]*\\n.*?^ *`{3,}$")
	heading := regexp.MustCompile(`(?m)^(#+) `)
	shape := func(name string) (levels string, blocks int) {
		text, err := fs.ReadFile(pages, name)
		if err != nil {
			t.Error(err)
			return "", 0
		}
		rest := fence.ReplaceAllString(string(text), "")
		for _, m := range heading.FindAllStringSubmatch(rest, -1) {
			levels += " " + m[1]
		}
		return levels, len(fence.FindAllString(string(text), -1))
	}
	err := fs.WalkDir(pages, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(name, ".md") || strings.HasPrefix(name, "ar/") {
			return err
		}
		levels, blocks := shape(name)
		if l, b := shape("ar/" + name); l != levels || b != blocks {
			t.Errorf("ar/%s: headings%s and %d blocks of code; in English%s and %d", name, l, b, levels, blocks)
		}
		return nil
	})
	if err != nil {
		t.Error(err)
	}
}
