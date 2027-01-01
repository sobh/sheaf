package single

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func testMaker(files map[string]string) *maker {
	return &maker{data: map[string]string{}, Site: Site{
		ID: func(out string) string {
			return map[string]string{"os/arch.html": "os/arch", "é.html": "é"}[out]
		},
		Read: func(out string) ([]byte, error) {
			if out == "broken.png" {
				return nil, errors.New("cannot read")
			}
			if text, ok := files[out]; ok {
				return []byte(text), nil
			}
			return nil, nil
		},
	}}
}

func TestHTML(t *testing.T) {
	files := map[string]string{"os/a.png": "x", "b.png": "y", "other.html": "<p>", "x.js": "f('</script>')"}
	for in, want := range map[string]string{
		`<img srcset="a.png 1x, /b.png 2x">`:       `<img srcset="data:image/png;base64,eA== 1x, data:image/png;base64,eQ== 2x">`,
		`<img src="none.png">`:                     `<img src="none.png">`,
		`<img src="https://a.b/c.png">`:            `<img src="https://a.b/c.png">`,
		`<a href="arch.html#x">`:                   `<a href="#os/arch:x">`,
		`<a href="../é.html">`:                     `<a href="#%C3%A9">`,
		`<a href="mailto:a@b.c">`:                  `<a href="mailto:a@b.c">`,
		`<a href="../other.html">x</a>`:            `<a>x</a>`,
		`<a href="#">`:                             `<a href="#p">`,
		`<label for="a"><input id="a">`:            `<label for="p:a"><input id="p:a">`,
		`<svg viewBox="0 0 1 1"><g id="a"/></svg>`: `<svg viewBox="0 0 1 1"><g id="a"/></svg>`,
		`<svg></svg><i id="a">`:                    `<svg></svg><i id="p:a">`,
		`<script src="/x.js" defer></script>`:      `<script>f('<\/script>')</script>`,
		`<!-- <img src="a.png"> --> &amp; x`:       `<!-- <img src="a.png"> --> &amp; x`,
		`<i style="background: url('a.png')">`:     `<i style="background: url(&#34;data:image/png;base64,eA==&#34;)">`,
		`<MAIN><p>x</MAIN>`:                        `<main id="p"><p>x</MAIN>`,
	} {
		var b bytes.Buffer
		m := testMaker(files)
		m.html(&b, []byte(in), "os/here.html", "p")
		if b.String() != want || m.err != nil {
			t.Errorf("%s\n got %s (%v)\nwant %s", in, b.String(), m.err, want)
		}
	}
	m := testMaker(nil)
	m.html(new(bytes.Buffer), []byte(`<img src="broken.png">`), "x.html", "p")
	if m.err == nil {
		t.Error("no error for a file that cannot be read")
	}
}

func TestCSS(t *testing.T) {
	files := map[string]string{"styles/a.png": "x", "b.css": "b { }", "f.woff2": "wOF2"}
	const face = `@font-face { font-family: "My Math"; src: url("../f.woff2"); }`
	for in, want := range map[string]string{
		`a { background: url(a.png) }`:          `a { background: url("data:image/png;base64,eA==") }`,
		`/* don't */ a { b: url("a.png") }`:     ` a { b: url("data:image/png;base64,eA==") }`,
		`a { content: "/* url(a.png) */" }`:     `a { content: "/* url(a.png) */" }`,
		`a { b: url("data:image/png;,/*x*/") }`: `a { b: url("data:image/png;,/*x*/") }`,
		`a { b: url(#x) }`:                      `a { b: url(#x) }`,
		`@import "../b.css";`:                   `@import url("data:text/css;charset=utf-8;base64,YiB7IH0=");`,
		`body > aside a { }`:                    `:is(body, sheaf-page) > aside a { }`,
		`a { } /* </style> */`:                  `a { } `,
		`a { content: "</style>" }`:             `a { content: "<\/style>" }`,
		face + ` /* "My Math" */`:               ` `,
	} {
		if got := testMaker(files).css(in, "styles/x.css"); got != want {
			t.Errorf("%s\n got %s\nwant %s", in, got, want)
		}
	}
	if got := testMaker(files).css(face+` m { font-family: "My Math" }`, "styles/x.css"); !strings.Contains(got, "data:font/woff2;base64,") {
		t.Errorf("no font: %s", got)
	}
	files["custom.css"] = `:root { --font-math: "My Math" }`
	if got := testMaker(files).css(face, "styles/x.css"); !strings.Contains(got, "data:font/woff2;base64,") {
		t.Errorf("no font that custom.css chooses: %s", got)
	}
}
