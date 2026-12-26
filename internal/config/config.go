// Package config reads a site's optional sheaf.toml.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// File is the config file's name, at the root.
const File = "sheaf.toml"

// Config is a site's settings. Every key is optional.
type Config struct {
	Title    string   `toml:"title"`
	URL      string   `toml:"url"`
	Sections []string `toml:"sections"`
	Exclude  []string `toml:"exclude"`
	Search   string   `toml:"search"`
	Mermaid  Mermaid  `toml:"mermaid"`
}

// Mermaid configures diagram rendering.
type Mermaid struct {
	Command string `toml:"command"` // "" turns rendering off
}

// Default is the config of a site without sheaf.toml.
func Default() Config {
	return Config{Mermaid: Mermaid{Command: "mmdc"}}
}

// Load reads root/sheaf.toml over the defaults. A missing file is fine; a
// bad one, or one with a key sheaf doesn't know (a typo would otherwise do
// nothing, silently), is an error.
func Load(root string) (Config, error) {
	cfg := Default()
	md, err := toml.DecodeFile(filepath.Join(root, File), &cfg)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return Config{}, err
	}
	if unknown := md.Undecoded(); len(unknown) > 0 {
		return Config{}, fmt.Errorf("unknown key %q", unknown[0].String())
	}
	if cfg.Search != "" && cfg.Search != "pagefind" {
		return Config{}, fmt.Errorf("search = %q: the only search is \"pagefind\"", cfg.Search)
	}
	return cfg, nil
}
