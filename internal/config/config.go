// Package config reads a site's optional sheaf.toml.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/sobh/sheaf/internal/theme"
	"github.com/sobh/sheaf/internal/words"
)

// File is the config file's name, at the root.
const File = "sheaf.toml"

// Config is a site's settings. Every key is optional.
type Config struct {
	Title          string        `toml:"title"`
	Language       string        `toml:"language"`
	Content        string        `toml:"content"` // the pages' folder, from the root; "" is the root
	URL            string        `toml:"url"`
	Sections       []string      `toml:"sections"`
	Exclude        []string      `toml:"exclude"`
	DropdownLevels int           `toml:"dropdown-levels"` // below each section in the top bar; 0 for no dropdowns
	LineNumbers    bool          `toml:"line-numbers"`    // beside code
	AZ             bool          `toml:"pages-index"`     // the A–Z page
	Tags           bool          `toml:"tags"`            // shown, with a page for each
	Search         string        `toml:"search"`          // "built-in", "pagefind", or "" for none
	Translations   []Translation `toml:"translations"`    // the site's other languages
	Links          []Link        `toml:"links"`           // in the top bar
	Mermaid        Mermaid       `toml:"mermaid"`
	Math           Math          `toml:"math"`

	Style       string   `toml:"style"`       // checked by the build, which knows the site's own
	Temperature string   `toml:"temperature"` // of the greys; "" is the default, if the palette has temperatures
	Switches    []string `toml:"switches"`    // what readers can change
	Styles      []string `toml:"styles"`      // those that readers can choose; none is all

	Temperatures []string `toml:"temperatures"` // the same for those

	SettingsButton bool `toml:"settings-button"` // one button for the Switches and the languages

	IconOrder []string `toml:"icon-order"` // of theme.BarIcons: those that come first
}

// Translation is another language of the site. The translation of page.md is
// page.LANGUAGE.md.
type Translation struct {
	Language string `toml:"language"`
	Title    string `toml:"title"` // of the site; "" is the same as in its first language
}

// Link is a link of the site's own in the top bar, or several behind one icon.
type Link struct {
	Title  string     `toml:"title"`
	URL    string     `toml:"url"`
	Icon   string     `toml:"icon"`    // a name from theme.LinkIcons, or a picture in static/; "" shows the title
	Menu   []MenuLink `toml:"menu"`    // in the place of a URL
	NewTab bool       `toml:"new-tab"` // opens in a tab of its own; with a Menu, all of it does
}

// MenuLink is one of the links behind an icon.
type MenuLink struct {
	Title  string `toml:"title"`
	URL    string `toml:"url"`
	Icon   string `toml:"icon"` // as in Link, beside the title
	NewTab bool   `toml:"new-tab"`
}

// check finds what is missing or wrong in l.
func (l Link) check() error {
	if len(l.Menu) == 0 {
		return MenuLink{Title: l.Title, URL: l.URL, Icon: l.Icon}.check()
	}
	if strings.TrimSpace(l.Title) == "" {
		return errors.New("links: the one with a menu has no title")
	}
	if l.URL != "" {
		return fmt.Errorf("links: %q can have a url or a menu, not both", l.Title)
	}
	if l.Icon == "" {
		return fmt.Errorf("links: %q has a menu, so it needs an icon", l.Title)
	}
	if err := checkIcon(l.Title, l.Icon); err != nil {
		return err
	}
	for _, m := range l.Menu {
		if err := m.check(); err != nil {
			return err
		}
	}
	return nil
}

func (l MenuLink) check() error {
	if strings.TrimSpace(l.Title) == "" {
		return fmt.Errorf("links: the one with url %q has no title", l.URL)
	}
	u, err := url.Parse(l.URL)
	if err != nil || !(u.Scheme == "mailto" && u.Opaque != "" || (u.Scheme == "http" || u.Scheme == "https") && u.Host != "") {
		return fmt.Errorf("links: url %q of %q must start with https://, http:// or mailto:", l.URL, l.Title)
	}
	return checkIcon(l.Title, l.Icon)
}

func checkIcon(title, icon string) error {
	if icon != "" && !filepath.IsLocal(filepath.FromSlash(icon)) {
		return fmt.Errorf("links: icon %q of %q must be a file in static/", icon, title)
	}
	return nil
}

// Mermaid configures diagram rendering.
type Mermaid struct {
	Command string `toml:"command"` // "" turns rendering off
}

// Math configures equations.
type Math struct {
	Command string `toml:"command"` // pandoc; "" leaves the dollars as text
}

// BuiltInSearch is the value of search for sheaf's own.
const BuiltInSearch = "built-in"

// Default is the config of a site without sheaf.toml.
func Default() Config {
	return Config{Language: words.Default, Style: "cards", DropdownLevels: 1, LineNumbers: true, AZ: true, Search: BuiltInSearch, Mermaid: Mermaid{Command: "mmdc"}, Math: Math{Command: "pandoc"}}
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
	if len(cfg.Styles) > 0 && !md.IsDefined("style") {
		cfg.Style = cfg.Styles[0]
	}
	if err := words.Check(cfg.Language); err != nil {
		return Config{}, err
	}
	if cfg.Search != "" {
		if err := oneOf("search", cfg.Search, []string{BuiltInSearch, "pagefind"}); err != nil {
			return Config{}, err
		}
	}
	if cfg.DropdownLevels < 0 {
		return Config{}, fmt.Errorf("dropdown-levels = %d: must be 0 or more", cfg.DropdownLevels)
	}
	if err := CheckList("icon-order", cfg.IconOrder, theme.BarIcons); err != nil {
		return Config{}, err
	}
	if err := CheckList("temperatures", cfg.Temperatures, theme.Temperatures); err != nil {
		return Config{}, err
	}
	offered := theme.Temperatures
	if len(cfg.Temperatures) > 0 {
		offered = cfg.Temperatures
		if cfg.Temperature == "" && slices.Contains(offered, theme.DefaultTemperature) {
			cfg.Temperature = theme.DefaultTemperature
		} else if cfg.Temperature == "" {
			cfg.Temperature = offered[0]
		}
	}
	if cfg.Temperature != "" {
		if err := oneOf("temperature", cfg.Temperature, offered); err != nil {
			return Config{}, err
		}
	}
	for _, s := range cfg.Switches {
		if err := oneOf("switches", s, []string{"mode", "temperature", "style"}); err != nil {
			return Config{}, err
		}
	}
	languages := []string{cfg.Language}
	for _, t := range cfg.Translations {
		if err := words.Check(t.Language); err != nil {
			return Config{}, fmt.Errorf("translations: %w", err)
		}
		if slices.ContainsFunc(languages, func(l string) bool { return strings.EqualFold(l, t.Language) }) {
			return Config{}, fmt.Errorf("translations: the site has the language %q already", t.Language)
		}
		languages = append(languages, t.Language)
	}
	for _, l := range cfg.Links {
		if err := l.check(); err != nil {
			return Config{}, err
		}
	}
	if cfg.Content != "" && !filepath.IsLocal(filepath.FromSlash(cfg.Content)) {
		return Config{}, fmt.Errorf("content = %q: must be a folder inside the site's own", cfg.Content)
	}
	return cfg, nil
}

// oneOf checks that key has one of the values that sheaf knows.
// CheckList reports the first of values that is not known, or is there twice.
func CheckList(key string, values, known []string) error {
	for i, v := range values {
		if err := oneOf(key, v, known); err != nil {
			return err
		}
		if slices.Contains(values[:i], v) {
			return fmt.Errorf("%s: %q is there twice", key, v)
		}
	}
	return nil
}

func oneOf(key, value string, known []string) error {
	if slices.Contains(known, value) {
		return nil
	}
	return fmt.Errorf("%s: %q is not one of %s", key, value, strings.Join(known, ", "))
}
