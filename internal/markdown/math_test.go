package markdown

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/site"
)

func renderMath(t *testing.T, src string, math bool) string {
	t.Helper()
	p := &site.Page{Src: "a.md", Body: []byte(src)}
	md := New(false, math)
	Parse(md, p)
	html, err := Render(md, p)
	if err != nil {
		t.Fatal(err)
	}
	return string(bytes.TrimSpace(html))
}

// Before they are converted, equations show as code.
func TestMath(t *testing.T) {
	inline := func(tex string) string { return `<code class="math">` + tex + `</code>` }
	block := func(tex string) string { return `<pre class="math"><code>` + tex + `</code></pre>` }
	for _, tt := range []struct{ name, src, want string }{
		{"in a sentence", "So $x_1 * y_1 * z$ is.", "<p>So " + inline("x_1 * y_1 * z") + " is.</p>"},
		{"over two lines", "So $a +\nb$ is.", "<p>So " + inline("a +\nb") + " is.</p>"},
		{"as on GitHub", "So $`a_1`$ is.", "<p>So " + inline("a_1") + " is.</p>"},
		{"an escaped dollar in it", `$5\$ + x$`, "<p>" + inline(`5\$ + x`) + "</p>"},
		{"in bold", `**$90\%$ less**`, "<p><strong>" + inline(`90\%`) + " less</strong></p>"},
		{"two", "$a$ and $b$", "<p>" + inline("a") + " and " + inline("b") + "</p>"},
		{"less than", "$a < b$", "<p>" + inline("a &lt; b") + "</p>"},
		{"on one line", "$$a = b$$", block("a = b")},
		{"on lines", "$$\na\n= b\n\n- c\n$$", block("a\n= b\n- c")},
		{"after text", "Text\n$$\na\n$$\nmore", "<p>Text</p>\n" + block("a") + "\n<p>more</p>"},
		{"in a quote", "> $$\n> a\n> $$", "<blockquote>\n" + block("a") + "\n</blockquote>"},
		{"fence", "```math\na_1\n```", block("a_1")},
		{"large in a sentence", "So $$a$$ is.", "<p>So " + inline("a") + " is.</p>"},

		{"prices", "From $5 to $10.", "<p>From $5 to $10.</p>"},
		{"a range", "It is $5-$10 a day", "<p>It is $5-$10 a day</p>"},
		{"a price and math", "$5 for $x$", "<p>$5 for " + inline("x") + "</p>"},
		{"variables", "$HOME/bin and $PATH", "<p>$HOME/bin and $PATH</p>"},
		{"a currency", "US$5 and US$6$", "<p>US$5 and US$6$</p>"},
		{"escaped", `\$a$`, "<p>$a$</p>"},
		{"code", "`$a$` $b", "<p><code>$a$</code> $b</p>"},
		{"code after a dollar", "$5 in `a$`", "<p>$5 in <code>a$</code></p>"},
		{"never closed", "$$\na\n\nText", "<p>$$\na</p>\n<p>Text</p>"},
		{"empty", "$$ $$", "<p>$$ $$</p>"},
	} {
		if got := renderMath(t, tt.src, true); got != tt.want {
			t.Errorf("%s:\n got %s\nwant %s", tt.name, got, tt.want)
		}
	}
	if got := renderMath(t, "$a$\n\n$$\nb\n$$", false); strings.Contains(got, "math") {
		t.Errorf("mathematics is off, but: %s", got)
	}
}

func TestMathInTitle(t *testing.T) {
	p := &site.Page{Src: "a.md", Body: []byte("# Why $a^2$ grows\n\nIt is $b$.\n")}
	Parse(New(false, true), p)
	if p.Title != "Why a^2 grows" || p.Description != "It is b." {
		t.Errorf("title %q, description %q", p.Title, p.Description)
	}
}

// What readers copy is what was written, also what MathML has no place for.
func TestEquationKeepsItsSource(t *testing.T) {
	e := newEquation([]byte("\na < \"b\" \\tag{7}\n"), true, 0)
	if string(e.Source) != `a < "b" \tag{7}` || string(e.TeX) != `a < "b"` {
		t.Errorf("source %q, TeX %q", e.Source, e.TeX)
	}
}
