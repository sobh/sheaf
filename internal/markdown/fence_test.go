package markdown

import (
	"strings"
	"testing"
)

// The line after a fence can have a file's name, as MkDocs, Docusaurus, and
// pandoc write it.
func TestCodeNamesItsFile(t *testing.T) {
	const box = `<div class="code-box" data-language="ini" data-name="INI">` + "\n"
	const file = `<div class="code-file" title="/etc/passwd">/etc/passwd</div>` + "\n"
	for info, want := range map[string]string{
		`ini filename="/etc/passwd"`:                 box + file,
		`ini title="/etc/passwd"`:                    box + file,
		`ini title='/etc/passwd'`:                    box + file,
		`ini title=/etc/passwd`:                      box + file,
		`ini {filename="/etc/passwd"}`:               box + file,
		`ini {filename=/etc/passwd}`:                 box + file,
		`ini{title="/etc/passwd"}`:                   box + file,
		`{.ini filename="/etc/passwd"}`:              box + file,
		`{ .ini .other filename="/etc/passwd" }`:     box + file,
		`{filename="/etc/passwd"}`:                   `<div class="code-box">` + "\n" + file + "<pre><code>a",
		`text title="/etc/passwd"`:                   `<div class="code-box">` + "\n" + file,
		`ini title="a <b> {c}"`:                      `<div class="code-file" title="a &lt;b&gt; {c}">a &lt;b&gt; {c}</div>`,
		`ini {linenos=true title="/etc/passwd"}`:     `<div class="code-box line-numbers" data-language="ini" data-name="INI">` + "\n" + file,
		`ini title="/etc/passwd" {linenos=true}`:     `<div class="code-box line-numbers" data-language="ini" data-name="INI">` + "\n" + file,
		`{.ini linenos=true filename="/etc/passwd"}`: `<div class="code-box line-numbers" data-language="ini" data-name="INI">` + "\n" + file,
		`{.ini}`: box + "<pre",
	} {
		got := render(t, parse(t, "```"+info+"\na=1\n```\n"))
		if !strings.Contains(got, want) {
			t.Errorf("%s: missing %s in\n%s", info, want, got)
		}
	}
	for _, info := range []string{`ini subtitle="x"`, `ini title=""`, `ini`, `ini some words`} {
		got := render(t, parse(t, "```"+info+"\na=1\n```\n"))
		if strings.Contains(got, "code-file") || !strings.Contains(got, `data-language="ini"`) {
			t.Errorf("%s: got\n%s", info, got)
		}
	}
}
