package mermaid

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

// fakeMmdc writes a stand-in for mermaid-cli that logs each render to a
// file and writes a tiny SVG naming its -I id prefix. "graph fail" fails.
func fakeMmdc(t *testing.T) (command, log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "calls")
	command = filepath.Join(dir, "mmdc")
	script := `#!/bin/sh
if [ "$1" = --version ]; then echo 11.0.0; exit 0; fi
while [ $# -gt 0 ]; do
	case $1 in
	-i) in=$2; shift ;;
	-o) out=$2; shift ;;
	-I) id=$2; shift ;;
	esac
	shift
done
echo render >>"` + log + `"
if grep -q fail "$in"; then echo "Parse error on line 1" >&2; echo more >&2; exit 1; fi
printf '<svg id="%s">fake</svg>' "$id" >"$out"
`
	if err := os.WriteFile(command, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return command, log
}

func calls(t *testing.T, log string) int {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), "render")
}

func page(t *testing.T, body string) *site.Page {
	t.Helper()
	p := &site.Page{Src: "a.md", Out: "a.html", Body: []byte(body), BodyLine: 1}
	markdown.Parse(markdown.New(), p)
	return p
}

func render(t *testing.T, p *site.Page) string {
	t.Helper()
	html, err := markdown.Render(markdown.New(), p)
	if err != nil {
		t.Fatal(err)
	}
	return string(html)
}

func TestDiagramReplacesBlockAndIsCached(t *testing.T) {
	command, log := fakeMmdc(t)
	cache := t.TempDir()
	body := "# A\n\n```mermaid\ngraph TD; a-->b\n```\n"
	var ps site.Problems
	p := page(t, body)
	New(command, cache).Pages([]*site.Page{p}, &ps)
	html := render(t, p)
	if len(ps.List) != 0 || !strings.Contains(html, "<figure class=\"diagram\">\n<svg id=\"d") || strings.Contains(html, "language-mermaid") {
		t.Fatalf("problems=%v html=%s", ps.List, html)
	}
	// A second build, with a new renderer, reads the cache
	p2 := page(t, body)
	New(command, cache).Pages([]*site.Page{p2}, &ps)
	if n := calls(t, log); n != 1 {
		t.Errorf("rendered %d times, want 1 (cached)", n)
	}
	if render(t, p2) != html {
		t.Error("cached output differs")
	}
}

func TestFailingDiagramStaysCode(t *testing.T) {
	command, _ := fakeMmdc(t)
	var ps site.Problems
	p := page(t, "# A\n\ntext\n\n```mermaid\ngraph fail\n```\n")
	New(command, t.TempDir()).Pages([]*site.Page{p}, &ps)
	if len(ps.List) != 1 || ps.List[0].String() != "a.md:5: warning: diagram: "+command+" failed: Parse error on line 1; shown as code" {
		t.Errorf("problems = %v", ps.List)
	}
	if !strings.Contains(render(t, p), `class="language-mermaid"`) {
		t.Error("a failed diagram should stay a code block")
	}
}

func TestMissingCommandWarnsOnce(t *testing.T) {
	var ps site.Problems
	a := page(t, "```mermaid\ngraph A\n```\n")
	b := page(t, "```mermaid\ngraph B\n```\n")
	b.Src = "b.md"
	New(filepath.Join(t.TempDir(), "no-such-mmdc"), t.TempDir()).Pages([]*site.Page{a, b}, &ps)
	if len(ps.List) != 1 || !ps.List[0].Warning || !strings.Contains(ps.List[0].Msg, "not found") {
		t.Errorf("problems = %v", ps.List)
	}
}

func TestOtherCodeBlocksUntouched(t *testing.T) {
	command, log := fakeMmdc(t)
	var ps site.Problems
	p := page(t, "```go\nreturn\n```\n")
	New(command, t.TempDir()).Pages([]*site.Page{p}, &ps)
	if calls(t, log) != 0 || !strings.Contains(render(t, p), "chroma") {
		t.Error("only mermaid blocks are rendered")
	}
}
