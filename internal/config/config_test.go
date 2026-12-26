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
		Title:    "Notes",
		URL:      "https://example.org/notes/",
		Search:   "pagefind",
		Sections: []string{"software", "trading"},
		Exclude:  []string{"lists/scripts"},
		Mermaid:  Mermaid{Command: ""},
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

func TestSearchMustBePagefind(t *testing.T) {
	for data, ok := range map[string]bool{`search = "pagefind"`: true, `search = "lunr"`: false} {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, File), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(root); (err == nil) != ok {
			t.Errorf("%s: err = %v", data, err)
		}
	}
}
