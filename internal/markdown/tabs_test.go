package markdown

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/site"
)

func fence(info string) string { return "```" + info + "\na\n```\n\n" }

// Blocks of code with a tab that follow each other become one set of tabs, of
// which the first is open.
func TestTabs(t *testing.T) {
	got := render(t, parse(t, fence(`sh tab="A <b>"`)+fence(`{.python tab="Python" filename="a.py"}`)))
	const label = `<label><input type="radio" name="tabs-1" value="%s"%s>%s</label>` + "\n"
	for _, want := range []string{
		`<div class="code-tabs" role="group">` + "\n" + fmt.Sprintf(label, "A &lt;b&gt;", " checked", "A &lt;b&gt;") + `<div class="code-tab">` + "\n" + `<div class="code-box" data-language="sh"`,
		fmt.Sprintf(label, "Python", "", "Python") + `<div class="code-tab names-language">` + "\n" + `<div class="code-box" data-language="python"`,
		`<div class="code-file" title="a.py">`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
	if !strings.HasSuffix(got, "</div>\n</div>\n</div>\n") {
		t.Errorf("the boxes do not close:\n%s", got)
	}
}

func TestSetsOfTabs(t *testing.T) {
	a, b, plain := fence(`sh tab="A"`), fence(`sh tab="B"`), fence("sh")
	for src, want := range map[string]int{
		a + b:                      1,
		a:                          1, // its name still shows
		a + b + "Text\n\n" + a + b: 2,
		a + b + a + b:              2, // a name that is there begins the next
		a + plain + b:              2,
		plain + plain:              0,
		fence(`sh tab=""`) + plain: 0,
		"- One\n\n  ```sh tab=A\n  a\n  ```\n\n  ```sh tab=B\n  b\n  ```\n": 1,
	} {
		got := render(t, parse(t, src))
		if n := strings.Count(got, `class="code-tabs"`); n != want {
			t.Errorf("%q: %d sets, want %d", src, n, want)
		}
		if n := strings.Count(got, " checked>"); n != want {
			t.Errorf("%q: %d tabs are open, want %d", src, n, want)
		}
		if want == 2 && !strings.Contains(got, `name="tabs-2"`) {
			t.Errorf("%q: both sets have the same name", src)
		}
	}
}

// An equation is made of its block after the tabs are.
func TestEquationInATab(t *testing.T) {
	p := &site.Page{Src: "a.md", Body: []byte(fence(`math tab="Equation"`) + fence(`{.math tab="Other"}`))}
	md := New(true, true)
	Parse(md, p)
	html, err := Render(md, p)
	if err != nil {
		t.Fatal(err)
	}
	got := string(html)
	if strings.Count(got, `class="code-tabs"`) != 1 || strings.Count(got, `class="code-tab"`) != 2 || strings.Count(got, `<pre class="math">`) != 2 {
		t.Errorf("got\n%s", got)
	}
}
