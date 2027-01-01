package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLanguage(t *testing.T) {
	root, write, read, run, has := testSite(t)
	const note = "> [!NOTE]\n> x\n"
	write("index.md", "---\ntags: [x]\n---\n# Home\n\n"+note)
	write("other.md", "---\nlanguage: ar\n---\n# Other\n\n"+note)

	// English: nothing more than before, but a page can be in another language
	run()
	has("index.html", `<html lang="en" dir="ltr"`, "<article data-pagefind-body>", ">Note</p>", `aria-label="Search"`)
	has("other.html", `<html lang="en" dir="ltr"`, `<article lang="ar" dir="rtl" data-pagefind-body>`, ">ملاحظة</p>", `aria-label="Search"`)
	if strings.Contains(read("index.html"), "words.js") || read("words.js") != "" {
		t.Error("an English site has words.js")
	}

	write("sheaf.toml", "tags = true\nlanguage = \"ar\"\n")
	write("other.md", "---\nlanguage: en\n---\n# Other\n\n"+note)
	run()
	has("index.html", `<html lang="ar" dir="rtl"`, "<article data-pagefind-body>", ">ملاحظة</p>", `aria-label="بحث"`, `<script src="words.js" defer></script>`)
	has("other.html", `<article lang="en" dir="ltr"`, ">Note</p>", `aria-label="بحث"`)
	has("tags.html", "<h1>الوسوم</h1>", `placeholder="تصفية الوسوم"`)
	has("tags/x.html", "<h1>الوسم: x</h1>", "عدد الصفحات بالوسم x: 2.")
	has("a-z.html", "<h1>أ–ي</h1>")
	has("words.js", `"Copy":"نسخ"`)
	if _, err := os.Stat(filepath.Join(root, "public", "languages")); err == nil {
		t.Error("the translations are in the site")
	}

	// A site's own texts, over those of sheaf
	write("theme/languages/ar.toml", "\"Note\" = \"انتبه\"\n")
	run()
	has("index.html", ">انتبه</p>", `aria-label="بحث"`)
	if _, err := os.Stat(filepath.Join(root, "public", "languages")); err == nil {
		t.Error("the site's translations are in the site")
	}

	write("other.md", "---\nlanguage: no such\n---\n# Other\n")
	if res := run(); res.Problems.Errors() != 1 || !strings.Contains(res.Problems.List[0].String(), "other.md") {
		t.Errorf("problems %v", res.Problems.List)
	}
	write("sheaf.toml", "language = \"no such\"\n")
	if _, err := Run(Options{Root: root}); err == nil || !strings.Contains(err.Error(), "language") {
		t.Errorf("got %v", err)
	}
}

// testSite is an empty site, and what a test does with it: write a file, read one
// of the output, build it, and look for texts in the output.
func testSite(t *testing.T) (root string, write func(name, text string), read func(name string) string, run func() *Result, has func(name string, wants ...string)) {
	t.Helper()
	root = t.TempDir()
	write = func(name, text string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read = func(name string) string {
		b, err := os.ReadFile(filepath.Join(root, "public", name))
		if err != nil {
			return ""
		}
		return string(b)
	}
	run = func() *Result {
		t.Helper()
		res, err := Run(Options{Root: root, Out: filepath.Join(root, "public"), Write: true})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	has = func(name string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(read(name), want) {
				t.Errorf("%s lacks %s in\n%s", name, want, read(name))
			}
		}
	}
	return root, write, read, run, has
}

// The same page in two languages: page.md, and page.ar.md, which is in ar/.
func TestTranslations(t *testing.T) {
	root, write, read, run, has := testSite(t)
	hasNot := func(name string, texts ...string) {
		t.Helper()
		for _, text := range texts {
			if strings.Contains(read(name), text) {
				t.Errorf("%s has %s", name, text)
			}
		}
	}
	write("sheaf.toml", `title = "Notes"
url = "https://example.org/n/"
sections = ["os"]
tags = true

[[translations]]
language = "ar"
title = "مفكرتي"
`)
	write("index.md", "---\ntags: [x]\n---\n# Home\n\n[Arch](os/arch.md)\n")
	write("index.ar.md", "---\ntags: [س]\n---\n# البداية\n\n[آرتش](os/arch.md) [فويد](os/void.md) [القسم](os/) ![](a.png)\n\n> [!NOTE]\n> x\n")
	write("a.png", "x")
	write("os/README.md", "# Systems\n")
	write("os/README.ar.md", "# الأنظمة\n")
	write("os/arch.md", "---\norder: 2\n---\n# Arch\n")
	write("os/arch.ar.md", "# آرتش\n")
	write("os/zsh.md", "---\norder: 1\n---\n# Zsh\n")
	write("os/zsh.ar.md", "# يونكس\n")
	write("os/void.md", "# Void\n")
	if res := run(); len(res.Problems.List) != 0 || res.Pages != 9 {
		t.Fatalf("%d pages, problems %v", res.Pages, res.Problems.List)
	}

	// Each has its own bars, home page, generated pages, and words
	has("index.html", `<html lang="en" dir="ltr"`, ">Notes</a>", `href="os/arch.html"`, `data-index="search-index.js"`, `href="a-z.html"`)
	hasNot("index.html", "البداية", "words.js")
	has("ar/index.html", `<html lang="ar" dir="rtl"`, ">مفكرتي</a>", `<a class="site-name" href="index.html">`,
		">ملاحظة</p>", `<script src="words.js"`, `data-index="search-index.js"`, `href="a-z.html"`, `"../style.css"`,
		`<a href="os/arch.html">آرتش</a>`, `<a href="../os/void.html">فويد</a>`, `<a href="os/index.html">القسم</a>`, `src="../a.png"`,
		`href="tags/%D8%B3.html"`)
	hasNot("ar/index.html", "Systems")
	has("ar/a-z.html", "<h1>أ–ي</h1>", "البداية")
	hasNot("ar/a-z.html", "Void")
	has("ar/words.js", "نسخ")
	has("ar/tags.html", ">س ")
	hasNot("tags.html", ">س ")

	// Without an order of its own, a page has that of the first language
	if menu := read("ar/os/index.html"); strings.Index(menu, "يونكس") > strings.Index(menu, "آرتش") {
		t.Error("the translations are not in the order of the pages")
	}

	// From one to the other: the same page, or else the home page
	has("os/arch.html", `href="../ar/os/arch.html" hreflang="ar" lang="ar" aria-label="العربية"`,
		`<link rel="alternate" hreflang="en" href="https://example.org/n/os/arch.html">`,
		`<link rel="alternate" hreflang="ar" href="https://example.org/n/ar/os/arch.html">`,
		`<link rel="alternate" hreflang="x-default" href="https://example.org/n/os/arch.html">`)
	has("ar/os/arch.html", `href="../../os/arch.html" hreflang="en" lang="en" aria-label="English"`, `data-index="../search-index.js"`, `data-root="../../"`)
	has("os/void.html", `href="../ar/index.html" hreflang="ar"`)
	hasNot("os/void.html", `rel="alternate"`)
	has("a-z.html", `href="ar/a-z.html" hreflang="ar"`)
	has("sitemap.xml", "https://example.org/n/ar/os/arch.html")

	// The search of a translation also finds what is not translated
	has("ar/search-index.js", `"ar/os/arch.html"`, `"os/void.html"`)
	hasNot("ar/search-index.js", `"os/arch.html"`)
	hasNot("search-index.js", `"ar/`)

	// A third language: a list to choose from
	write("sheaf.toml", "[[translations]]\nlanguage = \"ar\"\n\n[[translations]]\nlanguage = \"fr\"\n")
	write("index.fr.md", "# Accueil\n")
	write("theme/languages/fr.toml", "\"English\" = \"Français\"\n")
	run()
	has("index.html", `popovertarget="languages"`, `lang="fr">Français</a>`, `lang="ar">العربية</a>`)
	has("ar/index.html", ">البداية</a>")

	// A translation without pages is not in the site
	write("sheaf.toml", "[[translations]]\nlanguage = \"de\"\n")
	res := run()
	if len(res.Problems.List) != 1 || !strings.Contains(res.Problems.List[0].String(), ".de.md") || res.Problems.Errors() != 0 {
		t.Errorf("problems %v", res.Problems.List)
	}
	if read("de/a-z.html") != "" || read("index.ar.html") == "" {
		t.Error("a language without pages has some, or a page in no language of the site is not one")
	}

	for _, bad := range []string{"language = \"no such\"", "language = \"en\"", "title = \"x\"", "language = \"ar\"\n[[translations]]\nlanguage = \"ar\""} {
		write("sheaf.toml", "[[translations]]\n"+bad+"\n")
		if _, err := Run(Options{Root: root}); err == nil || !strings.Contains(err.Error(), "translations") {
			t.Errorf("%s: got %v", bad, err)
		}
	}
}

// A folder for each language works too, and builds the same site. The first
// language is at the top, or in a folder of its own.
func TestTranslationsInFolders(t *testing.T) {
	for _, first := range []string{"", "en/"} {
		_, write, read, run, has := testSite(t)
		write("sheaf.toml", "title = \"Notes\"\nsections = [\"os\"]\ntags = true\n\n[[translations]]\nlanguage = \"ar\"\n")
		write(first+"index.md", "---\ntags: [x]\n---\n# Home\n\n[Arch](os/arch.md) [Top](/os/arch.md)\n")
		write(first+"os/index.md", "# Systems\n")
		write(first+"os/arch.md", "---\norder: 2\n---\n# Arch\n\n![](disk.png)\n")
		write(first+"os/zsh.md", "---\norder: 1\n---\n# Zsh\n\n[In Arabic](/ar/os/arch.md) [all](/ar/os/)\n")
		write(first+"os/void.md", "# Void\n")
		write(first+"os/disk.png", "x")
		write("ar/index.md", "---\ntags: [س]\n---\n# البداية\n\n[آرتش](os/arch.md) [فويد](os/void.md) [القسم](os/) [من فوق](/os/arch.md)\n")
		write("ar/os/index.md", "# الأنظمة\n")
		write("ar/os/arch.md", "# آرتش\n\n![](disk.png) ![](own.png) [فويد](void.md) ![](../images/hill.svg)\n")
		write("static/images/hill.svg", "<svg/>")
		write("ar/os/own.png", "x")
		write("ar/os/zsh.md", "# يونكس\n")
		if res := run(); len(res.Problems.List) != 0 || res.Pages != 9 {
			t.Fatalf("%q: %d pages, problems %v", first, res.Pages, res.Problems.List)
		}
		has("index.html", `href="os/arch.html">Arch</a>`, `href="os/arch.html">Top</a>`, `href="ar/index.html" hreflang="ar"`)
		has("os/zsh.html", `href="../ar/os/arch.html">In Arabic</a>`, `href="../ar/os/index.html">all</a>`)
		has("ar/index.html", `<html lang="ar"`, `href="os/arch.html">آرتش</a>`, `href="../os/void.html">فويد</a>`, `href="os/index.html">القسم</a>`, `href="os/arch.html">من فوق</a>`)
		has("ar/os/arch.html", `hreflang="en"`, `href="../../os/arch.html"`, `src="../../`+first+`os/disk.png"`, `src="own.png"`, `src="../../images/hill.svg"`, `href="../../os/void.html">فويد</a>`, `>س</a>`)
		if read(first+"os/disk.png") == "" || read("ar/os/own.png") == "" {
			t.Errorf("%q: a picture is not in the site", first)
		}
		if strings.Contains(read("index.html"), "الأنظمة") || read("en/index.html") != "" {
			t.Errorf("%q: the languages are mixed", first)
		}
		if menu := read("ar/os/index.html"); strings.Index(menu, "يونكس") > strings.Index(menu, "آرتش") {
			t.Errorf("%q: the translations are not in the order of the pages", first)
		}

		// Both ways for one page: two files for the same place
		write(first+"os/void.ar.md", "# فويد\n")
		write("ar/os/void.md", "# فويد\n")
		if first == "" {
			if res := run(); res.Problems.Errors() != 1 || !strings.Contains(res.Problems.List[0].String(), "ar/os/void.html is also made by") {
				t.Errorf("problems %v", res.Problems.List)
			}
		}
	}

	// page.en.md is a page of the first language. In a site with one language, a
	// folder is only a folder.
	_, write, _, run, has := testSite(t)
	write("index.en.md", "# Home\n")
	write("index.ar.md", "# البداية\n")
	write("sheaf.toml", "[[translations]]\nlanguage = \"ar\"\n")
	run()
	has("index.html", "<h1 id=\"home\">Home</h1>", `href="ar/index.html"`)
	write("sheaf.toml", "")
	write("en/index.md", "# English\n")
	run()
	has("en/index.html", "English</h1>")
}
