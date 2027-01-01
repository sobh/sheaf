package theme

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// DefaultBase is the style that a new one starts from.
const DefaultBase = "cards"

// newStyle is CSS in which each line of parts 2 and 3 is "what it sets; /* what that is */".
// A ? stands for the value that sheaf has.
//
//go:embed new-style.css
var newStyle string

var (
	nameToSet  = regexp.MustCompile(`(?m)^\t(--[a-z-]+): (.+); /\* (.+) \*/$`)
	ruleToFill = regexp.MustCompile(`(?m)^([^\s/].*\{ \}(?: \})?) /\* (.+) \*/$`)
)

// CheckNewStyle reports a name that a new style cannot have, or a base that is
// not one of sheaf's.
func CheckNewStyle(name, base string) error {
	switch {
	case !styleName.MatchString(name):
		return fmt.Errorf("%q: a style's name has only a-z, 0-9 and -", name)
	case slices.Contains(Styles, name):
		return fmt.Errorf("%s is a style of sheaf: choose another name", name)
	case !slices.Contains(Styles, base):
		return fmt.Errorf("%q is not one of %s", base, strings.Join(Styles, ", "))
	}
	return nil
}

// NewStyle makes the style name in dir (a site's theme/ folder), which looks
// like base until it is changed, and returns its path. Comments in it say what
// each rule does, and list all that a style can set. It never overwrites.
func NewStyle(dir, name, base string) (string, error) {
	if err := CheckNewStyle(name, base); err != nil {
		return "", err
	}
	styles := filepath.Join(dir, "styles")
	if _, err := os.Lstat(filepath.Join(styles, name)); err == nil {
		return "", fmt.Errorf("%s: there is a style with this name", filepath.Join(styles, name))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	file := filepath.Join(styles, name+".css")
	return file, create(file, []byte(newStyleCSS(name, base)))
}

func newStyleCSS(name, base string) string {
	read := func(file string) string {
		data, err := fs.ReadFile(Files(), file)
		if err != nil {
			panic(err) // it is inside the program
		}
		return string(data)
	}
	layout, colors, rules := read("style.css"), read("colors.css"), read("styles/"+base+".css")
	palette := ParsePalette([]byte(colors))

	css := nameToSet.ReplaceAllStringFunc(newStyle, func(line string) string {
		m := nameToSet.FindStringSubmatch(line)
		value := m[2]
		if value == "?" {
			value = valueOf(m[1], layout, colors, palette)
		}
		return fmt.Sprintf("\t%-52s /* %s */", "/* "+m[1]+": "+value+"; */", m[3])
	})
	css = ruleToFill.ReplaceAllStringFunc(css, func(line string) string {
		m := ruleToFill.FindStringSubmatch(line)
		return fmt.Sprintf("%-44s /* %s */", "/* "+m[1]+" */", m[2])
	})
	return strings.NewReplacer("{name}", name, "{base}", base, "{rules}", strings.TrimSpace(rules)+"\n").Replace(css)
}

// valueOf is what sheaf sets name to: in the layout, or else in the palette, in
// light and dark mode and with the greys that a site has at first.
func valueOf(name, layout, colors string, p *Palette) string {
	set := regexp.MustCompile(`(?m)^\s*` + name + `: ([^;]+);`)
	if m := set.FindStringSubmatch(layout); m != nil {
		return m[1]
	}
	m := set.FindAllStringSubmatch(colors, 2)
	if len(m) < 2 {
		panic("new-style.css has " + name + ", which has no value")
	}
	light, dark := p.at(DefaultTemperature, m[0][1]), p.at(DefaultTemperature, m[1][1])
	if light == dark {
		return light
	}
	return "light-dark(" + light + ", " + dark + ")"
}

// create writes a file that is not there yet, and the folders above it.
func create(file string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
