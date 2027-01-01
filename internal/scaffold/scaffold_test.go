package scaffold

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sobh/sheaf/internal/config"
)

// A folder keeps what it has, and gets what a site needs besides.
func TestSite(t *testing.T) {
	for _, c := range []struct {
		name    string
		has     []string
		made    []string
		content string
	}{
		{"nothing", nil, []string{"sheaf.toml", "content/index.md", ".gitignore"}, "content"},
		{"a new repository", []string{"README.md", ".github/a.md"}, []string{"sheaf.toml", "content/index.md", ".gitignore"}, "content"},
		{"notes", []string{"os/arch.md"}, []string{"sheaf.toml", ".gitignore"}, ""},
		{"notes in content", []string{"content/os/arch.md"}, []string{"sheaf.toml", ".gitignore"}, "content"},
		{"an empty content", []string{"content/.keep"}, []string{"sheaf.toml", "content/index.md", ".gitignore"}, "content"},
	} {
		root := filepath.Join(t.TempDir(), "site")
		for _, f := range c.has {
			file := filepath.Join(root, f)
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("mine"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		made, err := Site(root)
		if err != nil || !reflect.DeepEqual(made.Files, c.made) {
			t.Errorf("%s: made %v (%v), want %v", c.name, made, err, c.made)
		}
		cfg, err := config.Load(root)
		if err != nil || cfg.Content != c.content {
			t.Errorf("%s: content = %q (%v), want %q", c.name, cfg.Content, err, c.content)
		}
		for _, f := range c.has {
			if b, _ := os.ReadFile(filepath.Join(root, f)); string(b) != "mine" {
				t.Errorf("%s: %s changed", c.name, f)
			}
		}
	}
}

// A .gitignore keeps its lines, and gets only those that it lacks.
func TestSiteIgnores(t *testing.T) {
	for _, c := range []struct{ has, want string }{
		{"", "# The website that sheaf makes\n/public/\n/.sheaf/\n\n"},
		{"*.log\n", "*.log\n\n# The website that sheaf makes\n/public/\n/.sheaf/\n\n"},
		{"*.log", "*.log\n\n# The website that sheaf makes\n/public/\n/.sheaf/\n\n"},
		{"*.log\n\n", "*.log\n\n# The website that sheaf makes\n/public/\n/.sheaf/\n\n"},
		{"*.log\r\n\r\n", "*.log\r\n\r\n# The website that sheaf makes\n/public/\n/.sheaf/\n\n"},
		{"# mine\npublic\n", "# mine\npublic\n\n# The website that sheaf makes\n/.sheaf/\n\n"},
		{"public/\r\n.sheaf/\r\n", "public/\r\n.sheaf/\r\n"},
		{"# public/\n/.sheaf\n", "# public/\n/.sheaf\n\n# The website that sheaf makes\n/public/\n\n"},
	} {
		root := t.TempDir()
		file := filepath.Join(root, ".gitignore")
		if err := os.WriteFile(file, []byte(c.has), 0o644); err != nil {
			t.Fatal(err)
		}
		made, err := Site(root)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(file)
		if string(got) != c.want {
			t.Errorf("%q became %q, want %q", c.has, got, c.want)
		}
		if changed := c.has != c.want; changed != (len(made.Ignored) > 0) {
			t.Errorf("%q: says that it added %q", c.has, made.Ignored)
		}
	}
}

func TestSiteOfAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Site(file); err == nil || !strings.Contains(err.Error(), "notes.md") {
		t.Errorf("err = %v", err)
	}
}
