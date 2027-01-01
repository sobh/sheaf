package build

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// exportSite exports the site that write makes, and returns its files by name.
func exportSite(t *testing.T) (write func(name, data string), export func() (*Result, map[string]string)) {
	t.Helper()
	root, write, _, _, _ := testSite(t)
	return write, func() (*Result, map[string]string) {
		t.Helper()
		out := filepath.Join(t.TempDir(), "notes.html")
		res, err := Run(Options{Root: root, Single: out, Write: true})
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, f := range res.Files {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			files[filepath.Base(f)] = string(data)
		}
		return res, files
	}
}

func contains(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("no %s", part)
		}
	}
}

func TestExport(t *testing.T) {
	write, export := exportSite(t)
	write("sheaf.toml", "title = \"Notes\"\nurl = \"https://example.com/\"\ntags = true\nswitches = [\"mode\"]\nsearch = \"pagefind\"\n")
	write("index.md", "---\ntags: [x]\n---\n# Home\n\n[Arch](os/arch.md) [disks](os/arch.md#disks) [out](https://a.b/) [report](report.pdf) [below](#below)\n\n## Below\n")
	write("os/index.md", "# Systems\n")
	write("os/arch.md", "# Arch\n\n![](disk.png) <img src=\"/hill.svg\" id=\"hill\"> [home](../index.md)\n\n## Disks\n\n```sh {tab=\"a\"}\nls\n```\n")
	write("os/disk.png", "\x89PNG\r\n\x1a\n")
	write("report.pdf", "%PDF-1.7")
	write("static/hill.svg", "<svg/>")
	write("theme/custom.css", "body { background: url(images/paper.png); } /* </style> */")
	write("theme/images/paper.png", "\x89PNG\r\n\x1a\n")
	res, files := export()
	if len(res.Problems.List) != 0 || len(files) != 1 {
		t.Fatalf("problems %v, %d files", res.Problems.List, len(files))
	}
	html := files["notes.html"]
	contains(t, html,
		`<main id="index">`, `<main id="os/index">`, `<main id="os/arch">`, `<main id="a-z">`, `<main id="tags/x">`,
		`<a href="#os/arch">Arch</a>`, `<a href="#os/arch:disks">disks</a>`, `<a href="https://a.b/">out</a>`,
		`<a href="#index:below">below</a>`, `<h2 id="index:below">`, `<h2 id="os/arch:disks">`, `<a href="#index">home</a>`,
		`<a href="data:application/pdf;base64,JVBERi0xLjc=" download="report.pdf">report</a>`,
		`<img src="data:image/png;base64,`, `<img src="data:image/svg+xml;base64,PHN2Zy8+" id="os/arch:hill">`,
		`name="os/arch:tabs-1"`, `url("data:image/png;base64,`, `"u":"#os/arch"`, `@layer sheaf {`,
		`<sheaf-page data-title="Arch – Notes">`, `popovertarget="site-nav"`, `id="site-nav"`,
		`<nav id="site-nav" class="menu" popover`)
	// Nothing is fetched, and nothing names the site's address
	if m := regexp.MustCompile(`<script[^>]* src=|<link[^>]*stylesheet|@import|<link rel="canonical|pagefind/`).FindString(html); m != "" {
		t.Errorf("the file has %s", m)
	}
	// The pages are in the order of the site, the home page first
	if a, b, c := strings.Index(html, `<main id="index">`), strings.Index(html, `<main id="os/arch">`), strings.Index(html, `<main id="a-z">`); a > b || b > c {
		t.Errorf("the pages are not in order: %d %d %d", a, b, c)
	}
	// A font is there only when the site uses it
	if strings.Contains(html, "data:font/woff2") {
		t.Error("the file has fonts for equations")
	}
	if n := strings.Count(html, "</style>"); n != strings.Count(html, "<style>") {
		t.Errorf("%d </style> for %d <style>", n, strings.Count(html, "<style>"))
	}

	write("os/math.md", "# Maths\n\n$$x^2$$\n")
	if _, err := os.Stat("/usr/bin/pandoc"); err == nil {
		_, files = export()
		if n := strings.Count(files["notes.html"], "data:font/woff2"); n != 1 {
			t.Errorf("%d fonts for equations, want 1", n)
		}
	}
}

// Each language has a file of its own. What is not translated is there in the
// first language.
func TestExportLanguages(t *testing.T) {
	write, export := exportSite(t)
	write("sheaf.toml", "title = \"Notes\"\n\n[[translations]]\nlanguage = \"ar\"\n")
	write("index.md", "# Home\n\n[In Arabic](/index.ar.md)\n")
	write("os/arch.md", "---\ntags: [x]\n---\n# Arch\n\n[void](void.md)\n")
	write("os/void.md", "# Void\n")
	write("index.ar.md", "# البداية\n\n[آرتش](os/arch.md) [فويد](os/void.md)\n")
	write("os/void.ar.md", "# فويد\n")
	res, files := export()
	if len(res.Problems.List) != 0 || len(files) != 2 {
		t.Fatalf("problems %v, %d files", res.Problems.List, len(files))
	}
	en, ar := files["notes.html"], files["notes.ar.html"]
	contains(t, ar, `<html lang="ar" dir="rtl"`, `<a href="#os/arch">آرتش</a>`, `<a href="#os/void">فويد</a>`,
		`<sheaf-page data-title="Arch – Notes" lang="en" dir="ltr">`, `<a href="#os/void">void</a>`, `<main id="a-z">`, `sheafWords = `)
	contains(t, en, `<html lang="en" dir="ltr"`, `<a>In Arabic</a>`)
	if strings.Contains(en, "فويد") || strings.Count(ar, `<main id="os/void">`) != 1 {
		t.Error("the languages are mixed")
	}
	if strings.Contains(en, `"icon language"`) {
		t.Error("the file has a button to another language")
	}
}

// Export replaces only what it made.
func TestExportKeepsOtherFiles(t *testing.T) {
	root, write, read, _, _ := testSite(t)
	write("index.md", "# Home\n")
	out := filepath.Join(root, "mine.html")
	if err := os.WriteFile(out, []byte("<p>mine</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Root: root, Single: out, Write: true}); err == nil || !strings.Contains(err.Error(), "was not made by sheaf") {
		t.Errorf("error %v", err)
	}
	if data, _ := os.ReadFile(out); string(data) != "<p>mine</p>" {
		t.Error("the file was replaced")
	}
	out = filepath.Join(root, "new.html")
	for range 2 {
		if _, err := Run(Options{Root: root, Single: out, Write: true}); err != nil {
			t.Error(err)
		}
	}
	write("theme/page.html", "<p>{{.Content}}</p>")
	if _, err := Run(Options{Root: root, Single: out, Write: true}); err == nil || !strings.Contains(err.Error(), "{{.Pages}}") {
		t.Errorf("error %v", err)
	}
	_ = read
}
