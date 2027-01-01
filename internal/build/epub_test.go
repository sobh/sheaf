package build

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// openBook returns the files of an EPUB, each checked to be XML if it says so.
func openBook(t *testing.T, name string) map[string]string {
	t.Helper()
	r, err := zip.OpenReader(name)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if f := r.File[0]; f.Name != "mimetype" || f.Method != zip.Store {
		t.Errorf("the first file is %s, method %d", f.Name, f.Method)
	}
	files := map[string]string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = string(data)
		switch filepath.Ext(f.Name) {
		case ".xhtml", ".opf", ".ncx", ".xml":
			d := xml.NewDecoder(strings.NewReader(string(data)))
			for {
				if _, err := d.Token(); errors.Is(err, io.EOF) {
					break
				} else if err != nil {
					t.Errorf("%s: %v\n%s", f.Name, err, data)
					break
				}
			}
		}
	}
	return files
}

func TestEPUB(t *testing.T) {
	root, write, _, _, _ := testSite(t)
	write("sheaf.toml", "title = \"Notes & more\"\ntags = true\n\n[[translations]]\nlanguage = \"ar\"\n")
	write("index.md", "---\ntags: [x]\n---\n# Home\n\n[Disks](os/arch.md#disks) [pdf](a.pdf) a<br>b\n\n- [x] done\n- [ ] not\n\n> [!NOTE]\n> x\n")
	write("os/arch.md", "# Arch\n\n![A disk](disk.png) ![far](https://a.b/c.png)\n\n## Disks\n\n```sh {tab=\"Arch\"}\nls\n```\n\n```sh {tab=\"Void\"}\nls -l\n```\n\n<script>x</script>\n")
	write("os/disk.png", "\x89\x50\x4e\x47\x0d\x0a\x1a\x0a\x00\x00\x00\x0d\x49\x48\x44\x52\x00\x00\x00\x01\x00\x00\x00\x01\x08\x00\x00\x00\x00\x3a\x7e\x9b\x55\x00\x00\x00\x0a\x49\x44\x41\x54\x78\x9c\x63\x60\x00\x00\x00\x02\x00\x01\x48\xaf\xa4\x71\x00\x00\x00\x00\x49\x45\x4e\x44\xae\x42\x60\x82")
	write("a.pdf", "%PDF")
	write("index.ar.md", "# البداية\n\n[آرتش](os/arch.md)\n")
	out := filepath.Join(t.TempDir(), "notes.epub")
	for range 2 { // it replaces its own
		res, err := Run(Options{Root: root, Single: out, Write: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Problems.List) != 0 || len(res.Files) != 2 {
			t.Fatalf("problems %v, files %v", res.Problems.List, res.Files)
		}
	}
	book := openBook(t, out)
	contains(t, book["mimetype"], "application/epub+zip")
	contains(t, book["META-INF/container.xml"], `full-path="book/book.opf"`)
	contains(t, book["book/book.opf"], "<dc:title>Notes &amp; more</dc:title>", "<dc:language>en</dc:language>",
		`properties="nav"`, `href="p1.xhtml"`, `href="f1.png" media-type="image/png"`, `<itemref idref="p2"/>`)
	contains(t, book["book/p1.xhtml"], `<html xmlns="http://www.w3.org/1999/xhtml"`, `href="p2.xhtml#disks">Disks</a>`, `<a>pdf</a>`,
		"a<br/>b", "☑ done", "☐ not", `<p class="callout-title">Note</p>`)
	contains(t, book["book/p2.xhtml"], `<img src="f1.png" alt="A disk"/>`, `<a href="https://a.b/c.png">far</a>`,
		`<p class="tab-name">Arch</p>`, `<p class="tab-name">Void</p>`, `<h2 id="disks">Disks</h2>`)
	contains(t, book["book/nav.xhtml"], `<a href="p1.xhtml">Home</a>`, `<span>Os</span>`, `<a href="p2.xhtml">Arch</a>`)
	contains(t, book["book/toc.ncx"], `<content src="p2.xhtml"/>`)
	for name, text := range book {
		if strings.Contains(text, "<script") || strings.Contains(text, "<input") || strings.Contains(text, "breadcrumbs") {
			t.Errorf("%s has parts of a website", name)
		}
	}
	if checker, err := exec.LookPath("epubcheck"); err == nil {
		if said, err := exec.Command(checker, out).CombinedOutput(); err != nil {
			t.Errorf("epubcheck: %v\n%s", err, said)
		}
	}
	ar := openBook(t, strings.TrimSuffix(out, ".epub")+".ar.epub")
	contains(t, ar["book/book.opf"], "<dc:language>ar</dc:language>", `page-progression-direction="rtl"`)
	contains(t, ar["book/p1.xhtml"], `lang="ar"`, `dir="rtl"`, `<a href="p2.xhtml">آرتش</a>`)
	contains(t, ar["book/p2.xhtml"], `lang="en"`, `dir="ltr"`)
}
