package epub

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestXHTML(t *testing.T) {
	m := &maker{pages: map[string]string{"os/arch.html": "p2.xhtml"}, files: map[string]string{}, Book: Book{
		Diagram: "Diagram",
		Page:    func(out string) string { return out },
		Read: func(out string) ([]byte, error) {
			switch out {
			case "os/a.png", "os/a.pdf":
				return []byte("x"), nil
			case "os/broken.png":
				return nil, errors.New("cannot read")
			}
			return nil, nil
		},
	}}
	for in, want := range map[string]string{
		"a<br>b<hr>":                                 "a<br/>b<hr/>",
		"&nbsp;&amp;&lt;\x01":                        "\u00a0&amp;&lt;",
		"<!-- x --><script>1</script>y":              "y",
		`<a href="arch.html#x y">a</a>`:              `<a href="p2.xhtml#x y">a</a>`,
		`<a href="a.pdf" download>a</a>`:             `<a>a</a>`,
		`<a href="javascript:x">a</a>`:               `<a>a</a>`,
		`<a href="file://app/x.js">a</a>`:            `<a>a</a>`,
		`<pre>x</pre>`:                               `<pre dir="ltr">x</pre>`,
		`<pre dir="rtl">x</pre>`:                     `<pre dir="rtl">x</pre>`,
		`<a href="#">a</a>`:                          `<a>a</a>`,
		`<img src="a.png" loading="lazy">`:           `<img src="f1.png" alt=""/>`,
		`<img src="none.png" alt="A">`:               `A`,
		`<img src="https://a.b/c.png" alt="C">`:      `<a href="https://a.b/c.png">C</a>`,
		`<tabs><p>x</p></tabs>`:                      `<p>x</p>`,
		`<center>x</center>`:                         `<div style="text-align: center">x</div>`,
		`<p align="center">x</p>`:                    `<p style="text-align: center">x</p>`,
		`<details><summary>s</summary>x</details>`:   `<details open="open"><summary>s</summary>x</details>`,
		`<input type="checkbox" checked disabled> x`: `☑ x`,
		`<p onclick="x" data-a="b" id="i">x</p>`:     `<p id="i">x</p>`,
		`<math><mi>x</mi></math>`:                    `<math xmlns="http://www.w3.org/1998/Math/MathML"><mi>x</mi></math>`,
	} {
		got, _, err := m.page(Page{Out: "os/here.html", HTML: []byte(in)})
		if string(got) != want || err != nil {
			t.Errorf("%s\n got %s (%v)\nwant %s", in, got, err, want)
		}
	}
	if _, properties, _ := m.page(Page{HTML: []byte(`<svg viewBox="0 0 1 1"></svg><math></math><math></math>`)}); properties != "mathml svg" {
		t.Errorf("properties %q", properties)
	}
	if _, _, err := m.page(Page{Out: "os/x.html", HTML: []byte(`<img src="broken.png">`)}); err == nil {
		t.Error("no error for a file that cannot be read")
	}
}

func TestPlainSVG(t *testing.T) {
	got := string(plainSVG([]byte(`<svg><style>:root { --ink: #111 } @media (prefers-color-scheme: dark) { :root { --ink: #eee } } .a { fill: var(--ink) }</style></svg>`)))
	if !strings.Contains(got, ".a { fill: #111 }") || strings.Contains(got, "#eee") {
		t.Error(got)
	}
}

func TestMade(t *testing.T) {
	data, err := Make(Book{Title: "T", Language: "en", Direction: "ltr"})
	if err != nil || !Made(data) {
		t.Errorf("its own book is unknown (%v)", err)
	}
	if Made([]byte("PK")) || Made(bytes.ReplaceAll(data, []byte("book/book.opf"), []byte("book/b00k.opf"))) {
		t.Error("another file is taken for a book of sheaf")
	}
}
