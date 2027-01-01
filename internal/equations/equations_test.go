package equations

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

// fake is a pandoc that answers each equation with its number, except those
// with \bad, and counts its runs.
func fake(t *testing.T) (command, runs string) {
	t.Helper()
	dir := t.TempDir()
	command, runs = filepath.Join(dir, "pandoc"), filepath.Join(dir, "runs")
	script := `#!/bin/sh
[ "$1" = --version ] && { echo "pandoc 1"; exit; }
echo run >>"` + runs + `"
awk '/sheaf-/ { match($0, /<!--sheaf-[0-9]+-->/); print substr($0, RSTART, RLENGTH) }
/Math/ { if (/bad/) { print "<span>no</span>"; print "  unexpected \\bad" > "/dev/stderr" } else print "<math>" ++n "</math>" }'
`
	if err := os.WriteFile(command, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return command, runs
}

func build(t *testing.T, command, cache, body string) (string, site.Problems) {
	t.Helper()
	p := &site.Page{Src: "a.md", Body: []byte(body), BodyLine: 1}
	md := markdown.New(false, true)
	markdown.Parse(md, p)
	var ps site.Problems
	New(command, cache).Pages([]*site.Page{p}, &ps)
	html, err := markdown.Render(md, p)
	if err != nil {
		t.Fatal(err)
	}
	return string(html), ps
}

func TestEquationsAreConvertedAtOnceAndKept(t *testing.T) {
	command, runs := fake(t)
	cache := t.TempDir()
	body := "So $a$, $b$, and $a$.\n\n$$\nc \\tag{7}\n$$\n"
	want := "<p>So <math>1</math>, <math>2</math>, and <math>1</math>.</p>\n" +
		`<div class="math-block" data-tex="c \tag{7}"><math>3</math><span class="math-number">(7)</span></div>` + "\n"
	for range 2 {
		got, ps := build(t, command, cache, body)
		if got != want || len(ps.List) > 0 {
			t.Errorf("got %s\nwant %s\nproblems %v", got, want, ps.List)
		}
	}
	if b, _ := os.ReadFile(runs); string(b) != "run\n" {
		t.Errorf("ran %q, want once for all equations and both builds", b)
	}
}

func TestBadEquationStaysCode(t *testing.T) {
	command, _ := fake(t)
	got, ps := build(t, command, t.TempDir(), "So $a$\nand $\\bad$.\n")
	if !strings.Contains(got, "<math>1</math>") || !strings.Contains(got, `<code class="math">\bad</code>`) {
		t.Errorf("got %s", got)
	}
	if len(ps.List) != 1 || ps.List[0].Line != 2 || !strings.Contains(ps.List[0].String(), `unexpected \bad`) {
		t.Errorf("problems %v", ps.List)
	}
}

func TestMissingCommandWarnsOnce(t *testing.T) {
	got, ps := build(t, filepath.Join(t.TempDir(), "none"), t.TempDir(), "$a$ and $b$\n")
	if !strings.Contains(got, `<code class="math">a</code>`) {
		t.Errorf("got %s", got)
	}
	if len(ps.List) != 1 || !strings.Contains(ps.List[0].String(), "not found") {
		t.Errorf("problems %v", ps.List)
	}
}

func TestPandoc(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("no pandoc")
	}
	got, ps := build(t, "pandoc", t.TempDir(), "$\\text{\"π\" <!--sheaf-1-->} < 1$ and $b$\n\n$$\n\\cfrac{a}{b}\n$$\n")
	if strings.Count(got, "<math") != 3 || !strings.Contains(got, "<mfrac>") || !strings.Contains(got, `&quot;π&quot;`) || len(ps.List) > 0 {
		t.Errorf("got %s\nproblems %v", got, ps.List)
	}
}

// pandoc writes some marks with characters that fonts do not stretch. A root has
// a strut, as the line over a low letter would touch it.
func TestPolish(t *testing.T) {
	for in, want := range map[string]string{
		`<mo stretchy="true" form="prefix">∣</mo>`:   `<mo stretchy="true" form="prefix">|</mo>`,
		`<mo stretchy="false" form="postfix">∥</mo>`: `<mo stretchy="false" form="postfix">‖</mo>`,
		`<mi>a</mi><mo>∥</mo><mi>b</mi>`:             `<mi>a</mi><mo>∥</mo><mi>b</mi>`,
		`<mo accent="true">‾</mo>`:                   `<mo class="line-over" accent="true">‾</mo>`,
		`<mo accent="true">¯</mo>`:                   `<mo class="line-over" accent="true">¯</mo>`,
		`<mo accent="true">_</mo>`:                   `<mo class="line-under" accent="true">_</mo>`,
		`<msqrt><mi>π</mi></msqrt>`:                  `<msqrt><mi>π</mi><mspace height="0.7em"></mspace></msqrt>`,
		`<mroot><mi>x</mi><mn>3</mn></mroot>`:        `<mroot><mrow><mi>x</mi><mspace height="0.7em"></mspace></mrow><mn>3</mn></mroot>`,
	} {
		if got := string(polish([]byte(in))); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}
