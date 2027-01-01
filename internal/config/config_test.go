package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadMissingFileGivesDefaults(t *testing.T) {
	cfg, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, Default()) {
		t.Errorf("got %+v, want defaults", cfg)
	}
}

func TestLoadReadsKeys(t *testing.T) {
	root := t.TempDir()
	data := `title = "Notes"
url = "https://example.org/notes/"
search = "pagefind"
sections = ["software", "trading"]
exclude = ["lists/scripts"]

[mermaid]
command = ""
`
	if err := os.WriteFile(filepath.Join(root, File), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Title:          "Notes",
		Language:       "en",
		URL:            "https://example.org/notes/",
		Search:         "pagefind",
		Sections:       []string{"software", "trading"},
		Exclude:        []string{"lists/scripts"},
		Style:          "cards",
		DropdownLevels: 1,
		LineNumbers:    true,
		AZ:             true,
		Mermaid:        Mermaid{Command: ""},
		Math:           Math{Command: "pandoc"},
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadKeepsDefaultMermaidCommand(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, File), []byte(`title = "x"`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mermaid.Command != "mmdc" {
		t.Errorf("mermaid command = %q, want mmdc", cfg.Mermaid.Command)
	}
}

func TestLoadBadTOML(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, File), []byte(`title = `), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root); err == nil {
		t.Error("want an error for bad TOML")
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	for _, data := range []string{"excludes = [\"x\"]", "[mermaid]\ncmd = \"\""} {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, File), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(root); err == nil || !strings.Contains(err.Error(), "unknown key") {
			t.Errorf("%q: err = %v, want an unknown key error", data, err)
		}
	}
}

func TestSearchIsChecked(t *testing.T) {
	if Default().Search != "built-in" {
		t.Error("a site has no search at first")
	}
	for data, ok := range map[string]bool{`search = "built-in"`: true, `search = "pagefind"`: true, `search = ""`: true, `search = "lunr"`: false} {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, File), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(root); (err == nil) != ok {
			t.Errorf("%s: err = %v", data, err)
		}
	}
}

func TestLookIsChecked(t *testing.T) {
	for data, ok := range map[string]bool{
		`temperature = "cool"`:                        true,
		`temperature = "boiling"`:                     false,
		`switches = ["mode", "temperature", "style"]`: true,
		`switches = ["sound"]`:                        false,
	} {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, File), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(root); (err == nil) != ok {
			t.Errorf("%s: err = %v", data, err)
		}
	}
}

func TestLoadLinks(t *testing.T) {
	load := func(data string) (Config, error) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, File), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		return Load(root)
	}
	cfg, err := load("[[links]]\ntitle = \"Git\"\nurl = \"https://git.example/\"\nicon = \"images/git.svg\"\n\n" +
		"[[links]]\ntitle = \"Write\"\nurl = \"mailto:me@example.org\"\n\n" +
		"[[links]]\ntitle = \"Source\"\nicon = \"git\"\n" +
		"[[links.menu]]\ntitle = \"One\"\nurl = \"https://one.example\"\nicon = \"github\"\n" +
		"[[links.menu]]\ntitle = \"Two\"\nurl = \"https://two.example\"\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []Link{
		{Title: "Git", URL: "https://git.example/", Icon: "images/git.svg"},
		{Title: "Write", URL: "mailto:me@example.org"},
		{Title: "Source", Icon: "git", Menu: []MenuLink{
			{Title: "One", URL: "https://one.example", Icon: "github"},
			{Title: "Two", URL: "https://two.example"},
		}},
	}
	if !reflect.DeepEqual(cfg.Links, want) {
		t.Errorf("got %+v, want %+v", cfg.Links, want)
	}
	for data, want := range map[string]string{
		`url = "https://a.example"`:                                   "title",
		`title = "A"`:                                                 "must start with",
		"title = \"A\"\nurl = \"javascript:alert(1)\"":                "must start with",
		"title = \"A\"\nurl = \"a.example\"":                          "must start with",
		"title = \"A\"\nurl = \"https://\"":                           "must start with",
		"title = \"A\"\nurl = \"https://a.example\"\nicn = \"x\"":     "unknown key",
		"title = \"A\"\nurl = \"https://a.example\"\nicon = \"../x\"": "static/",
		"title = \"A\"\nicon = \"git\"\nurl = \"https://a.example\"\n[[links.menu]]\ntitle = \"B\"\nurl = \"https://b.example\"": "url or a menu",
		"title = \"A\"\n[[links.menu]]\ntitle = \"B\"\nurl = \"https://b.example\"":                                              "needs an icon",
		"title = \"A\"\nicon = \"git\"\n[[links.menu]]\ntitle = \"B\"":                                                           "must start with",
		"title = \"A\"\nicon = \"git\"\n[[links.menu]]\nurl = \"https://b.example\"":                                             "title",
		"title = \"A\"\nicon = \"git\"\n[[links.menu]]\ntitle = \"B\"\nicon = \"git\"\n[[links.menu.menu]]\ntitle = \"C\"":       "unknown key",
	} {
		if _, err := load("[[links]]\n" + data + "\n"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want one with %q", data, err, want)
		}
	}
}
