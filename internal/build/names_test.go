package build

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestSpecialNames checks that content links and nav links agree for file
// names that need escaping in a URL.
func TestSpecialNames(t *testing.T) {
	src := t.TempDir()
	files := map[string]string{
		"index.md": "# Home\n\n[a](<a b.md>) [c](c%23.md) [pct](50%25.md)\n",
		"a b.md":   "# A\n",
		"c#.md":    "# C\n",
		"50%.md":   "# Pct\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(src, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: src, Out: out, Write: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Problems.Sorted() {
		t.Errorf("problem: %s", p)
	}
	data, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	main := html
	if i := strings.Index(html, "<h1"); i >= 0 {
		main = html[i:]
	}
	for text, want := range map[string]string{"a": "a%20b.html", "c": "c%23.html", "pct": "50%25.html"} {
		re := regexp.MustCompile(`<a href="([^"]*)"[^>]*>` + regexp.QuoteMeta(text) + `</a>`)
		m := re.FindStringSubmatch(main)
		if m == nil || m[1] != want {
			t.Errorf("content link %q = %v, want %q", text, m, want)
		}
	}
	if n := strings.Count(html, `href="`+"c%23.html"+`"`); n < 2 {
		t.Errorf("c%%23.html appears %d times, want content and nav", n)
	}
	for _, want := range []string{"a%20b.html", "c%23.html", "50%25.html"} {
		if n := strings.Count(html, `href="`+want+`"`); n < 2 {
			t.Errorf("%s appears %d times in index.html, want content and nav", want, n)
		}
	}
}
