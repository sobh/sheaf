package theme

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltInFiles(t *testing.T) {
	for _, name := range []string{"page.html", "colors.css", "style.css"} {
		if _, err := fs.Stat(Files(), name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSiteOverridesByName(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "colors.css"), []byte(":root{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "logo.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(Site(dir), "colors.css")
	if err != nil || string(got) != ":root{}" {
		t.Errorf("colors.css = %q, %v; want the site's", got, err)
	}
	if _, err := fs.Stat(Site(dir), "page.html"); err != nil {
		t.Errorf("page.html should fall back to the built-in: %v", err)
	}
	disk, builtIn, err := Assets(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(Names(disk), " ") != "colors.css logo.svg" || strings.Join(Names(builtIn), " ") != "style.css" {
		t.Errorf("disk=%v builtIn=%v", Names(disk), Names(builtIn))
	}
}

func TestAssetsWithoutThemeFolder(t *testing.T) {
	disk, builtIn, err := Assets(filepath.Join(t.TempDir(), "theme"))
	if err != nil {
		t.Fatal(err)
	}
	if len(disk) != 0 || strings.Join(Names(builtIn), " ") != "colors.css style.css" {
		t.Errorf("disk=%v builtIn=%v", disk, Names(builtIn))
	}
}
