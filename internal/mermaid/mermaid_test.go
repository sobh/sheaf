package mermaid

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
args=$*
while [ $# -gt 0 ]; do
	case $1 in
	-i) in=$2; shift ;;
	-o) out=$2; shift ;;
	-I) id=$2; shift ;;
	-c) cfg=$2; shift ;;
	esac
	shift
done
echo "render $args" >>"` + log + `"
[ -n "$cfg" ] && cat "$cfg" >>"` + log + `"
if grep -q fail "$in"; then echo "Parse error on line 1" >&2; echo more >&2; exit 1; fi
if grep -q nosvg "$in"; then echo "<html>oops</html>" >"$out"; exit 0; fi
if grep -q slow "$in"; then exec sleep 5; fi
case $out in *.png) printf '\211PNG\r\n\032\nfake' >"$out"; exit 0 ;; esac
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
	markdown.Parse(markdown.New(false, false), p)
	return p
}

func render(t *testing.T, p *site.Page) string {
	t.Helper()
	html, err := markdown.Render(markdown.New(false, false), p)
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

func TestOnlyCacheFilesRemain(t *testing.T) {
	command, _ := fakeMmdc(t)
	cache := t.TempDir()
	var ps site.Problems
	bad := page(t, "```mermaid\ngraph fail\n```\n")
	good := page(t, "```mermaid\ngraph ok\n```\n")
	r := New(command, cache)
	r.Pages([]*site.Page{bad, good}, &ps)
	entries, _ := os.ReadDir(cache)
	svgs := 0
	for _, e := range entries {
		switch {
		case e.Name() == "sheaf-mermaid.json":
		case strings.HasSuffix(e.Name(), ".svg") && strings.Count(e.Name(), ".") == 1:
			svgs++
		default:
			t.Errorf("unexpected file %s in the cache", e.Name())
		}
	}
	if svgs != 1 {
		t.Errorf("svg cache files = %d, want 1", svgs)
	}
}

func TestStrictConfigIsPassed(t *testing.T) {
	command, log := fakeMmdc(t)
	cache := t.TempDir()
	var ps site.Problems
	New(command, cache).Pages([]*site.Page{page(t, "```mermaid\ngraph ok\n```\n")}, &ps)
	b, _ := os.ReadFile(log)
	if !strings.Contains(string(b), `"securityLevel":"strict"`) {
		t.Errorf("config not passed to mmdc: %q", b)
	}
	// Changing the config changes the cache key
	if err := os.WriteFile(filepath.Join(cache, "sheaf-mermaid.json"), []byte(`{"securityLevel":"loose"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	New(command, cache).Pages([]*site.Page{page(t, "```mermaid\ngraph ok\n```\n")}, &ps)
	if n := calls(t, log); n != 2 {
		t.Errorf("rendered %d times, want 2 (config is in the key)", n)
	}
}

func TestNonSVGOutputIsRejectedAndNotCached(t *testing.T) {
	command, _ := fakeMmdc(t)
	cache := t.TempDir()
	var ps site.Problems
	p := page(t, "```mermaid\ngraph nosvg\n```\n")
	New(command, cache).Pages([]*site.Page{p}, &ps)
	if len(ps.List) != 1 || !strings.Contains(ps.List[0].Msg, "did not produce SVG") {
		t.Errorf("problems = %v", ps.List)
	}
	if entries, _ := os.ReadDir(cache); len(entries) != 1 {
		t.Errorf("cache has %d entries, want only the config", len(entries))
	}
}

func TestIsSVG(t *testing.T) {
	for in, want := range map[string]bool{
		"<svg></svg>":                       true,
		"\n <?xml version=\"1.0\"?>\n<svg>": true,
		"<html>":                            false,
		"":                                  false,
		"<?xml version=\"1.0\"?>":           false,
	} {
		if got := isSVG([]byte(in)); got != want {
			t.Errorf("isSVG(%q) = %v", in, got)
		}
	}
}

func TestRenderTimeout(t *testing.T) {
	command, _ := fakeMmdc(t)
	old := renderTimeout
	renderTimeout = 200 * time.Millisecond
	defer func() { renderTimeout = old }()
	var ps site.Problems
	p := page(t, "```mermaid\ngraph slow\n```\n")
	New(command, t.TempDir()).Pages([]*site.Page{p}, &ps)
	if len(ps.List) != 1 || !strings.Contains(ps.List[0].Msg, "timed out after 200ms") {
		t.Errorf("problems = %v", ps.List)
	}
}

func TestCannotRunIsNotNotFound(t *testing.T) {
	dir := t.TempDir()
	command := filepath.Join(dir, "mmdc")
	if err := os.WriteFile(command, []byte("#!/bin/sh\n"), 0o644); err != nil { // not executable
		t.Fatal(err)
	}
	var ps site.Problems
	p := page(t, "```mermaid\ngraph A\n```\n")
	New(command, t.TempDir()).Pages([]*site.Page{p}, &ps)
	if len(ps.List) != 1 || !strings.Contains(ps.List[0].Msg, "cannot run "+command) || strings.Contains(ps.List[0].Msg, "not found") {
		t.Errorf("problems = %v", ps.List)
	}
}

func TestEmptyBlockIsSkippedWithWarning(t *testing.T) {
	command, log := fakeMmdc(t)
	var ps site.Problems
	p := page(t, "```mermaid\n```\n")
	New(command, t.TempDir()).Pages([]*site.Page{p}, &ps)
	if len(ps.List) != 1 || !strings.Contains(ps.List[0].Msg, "empty") || calls(t, log) != 0 {
		t.Errorf("problems = %v", ps.List)
	}
}

func TestCacheKeyIsLengthPrefixed(t *testing.T) {
	if cacheKey([]byte("ab"), []byte("c")) == cacheKey([]byte("a"), []byte("bc")) {
		t.Error("fields run together")
	}
}

// The page shows behind a diagram, whatever its colour.
func TestDiagramsHaveNoGround(t *testing.T) {
	command, log := fakeMmdc(t)
	var ps site.Problems
	New(command, t.TempDir()).Pages([]*site.Page{page(t, "```mermaid\ngraph ok\n```\n")}, &ps)
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "-b transparent") {
		t.Errorf("mmdc is not asked for a transparent ground: %q", b)
	}
}

// A book gets pictures on white, as many devices do not show the text in SVG.
func TestPicturesForABook(t *testing.T) {
	command, log := fakeMmdc(t)
	dir := t.TempDir()
	const body = "```mermaid\ngraph ok\n```\n"
	var ps site.Problems
	New(command, dir).Pages([]*site.Page{page(t, body)}, &ps)
	r := New(command, dir)
	r.PNG = true
	p := page(t, body)
	r.Pages([]*site.Page{p}, &ps)
	if got := render(t, p); !strings.Contains(got, `<img src="data:image/png;base64,`) || strings.Contains(got, "<svg") || len(ps.List) != 0 {
		t.Errorf("got %s, problems %v", got, ps.List)
	}
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "-b white") || calls(t, log) != 2 {
		t.Errorf("calls: %q", b)
	}
	r.Pages([]*site.Page{page(t, body)}, &ps)
	if calls(t, log) != 2 {
		t.Error("a picture is not cached")
	}
}
