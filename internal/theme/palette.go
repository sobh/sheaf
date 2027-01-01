package theme

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

// Temperatures are the families of greys that a palette can have.
var Temperatures = []string{"cold", "cool", "neutral", "warm", "hot"}

// DefaultTemperature is that of a site whose sheaf.toml does not choose one,
// when its palette has temperatures.
const DefaultTemperature = "neutral"

// accents are the hues that go with the greys of a temperature. The others keep
// the palette's own accent.
var accents = map[string]string{"cold": "cyan", "cool": "cyan", "warm": "yellow", "hot": "yellow"}

// calmer are the colours, in light and dark mode, that take the place of a hue's
// own in an accent: solid yellow is too bright for a filled area, such as the
// head of a table.
var calmer = map[string][2]string{
	"--yellow-solid":    {"--yellow-muted", "--yellow-border"},
	"--yellow-contrast": {"--yellow-fg", "--yellow-contrast"},
}

// Palette is what sheaf reads from colors.css: the colour of each semantic
// name in light and dark mode, and the greys of each temperature. The
// temperatures share the same steps, so a grey changes temperature by taking
// the colour of the same step.
type Palette struct {
	Temperature string // the one the palette uses itself; "" when it has none

	names       []string // in the order of the file
	light, dark map[string]string
	grey        map[string]map[string]string // temperature → step → colour
	step        map[string]string            // colour → step, for Temperature
}

var (
	scaleLine = regexp.MustCompile(`^\s*--color-([a-z]+)-(\d+): (#[0-9a-fA-F]+);`)
	nameLine  = regexp.MustCompile(`^\s*(--[a-z-]+): (#[0-9a-fA-F]+);`)
)

// ParsePalette reads colors.css, as the palette exports it: a declaration a
// line, light mode first, then dark mode in a media query.
func ParsePalette(css []byte) *Palette {
	p := &Palette{light: map[string]string{}, dark: map[string]string{}, grey: map[string]map[string]string{}}
	mode := p.light
	for _, line := range strings.Split(string(css), "\n") {
		if strings.HasPrefix(line, "@media") {
			mode = p.dark
		}
		if strings.HasPrefix(line, `:root[data-mode="dark"]`) {
			break // the same colours as in the media query
		}
		if m := scaleLine.FindStringSubmatch(line); m != nil {
			if p.grey[m[1]] == nil {
				p.grey[m[1]] = map[string]string{}
			}
			p.grey[m[1]][m[2]] = m[3]
		} else if m := nameLine.FindStringSubmatch(line); m != nil && !strings.HasPrefix(m[1], "--color-") {
			if p.light[m[1]] == "" && p.dark[m[1]] == "" {
				p.names = append(p.names, m[1])
			}
			mode[m[1]] = m[2]
		}
	}
	p.findTemperature()
	return p
}

// findTemperature sets the temperature whose greys the palette uses most.
func (p *Palette) findTemperature() {
	most := 0
	for _, t := range Temperatures {
		if p.grey[t] == nil {
			p.Temperature = ""
			return // all five, or none
		}
		step := map[string]string{}
		for s, color := range p.grey[t] {
			step[color] = s
		}
		uses := 0
		for _, color := range p.light {
			if step[color] != "" {
				uses++
			}
		}
		if uses > most {
			most, p.Temperature, p.step = uses, t, step
		}
	}
}

// at is color with the greys of a temperature; "" keeps the palette's own.
func (p *Palette) at(temperature, color string) string {
	if grey := p.grey[temperature][p.step[color]]; grey != "" {
		return grey
	}
	return color
}

// Background is the page's colour in light and dark mode, each "" when the
// palette does not name it.
func (p *Palette) Background(temperature string) (light, dark string) {
	return p.at(temperature, p.light["--bg-primary"]), p.at(temperature, p.dark["--bg-primary"])
}

// accent makes the accent of a temperature: each --accent-… takes the colour of
// the same name in another hue, which has both modes already. It is empty when
// the palette lacks one of them.
func (p *Palette) accent(temperature string) string {
	hue := accents[temperature]
	if hue == "" {
		return ""
	}
	var b strings.Builder
	for _, name := range p.names {
		part, ok := strings.CutPrefix(name, "--accent-")
		if !ok {
			continue
		}
		from := "--" + hue + "-" + part
		if c, ok := calmer[from]; ok {
			if p.light[c[0]] == "" || p.light[c[1]] == "" {
				return ""
			}
			fmt.Fprintf(&b, "\t%s: light-dark(var(%s), var(%s));\n", name, c[0], c[1])
			continue
		}
		if p.light[from] == "" {
			return ""
		}
		fmt.Fprintf(&b, "\t%s: var(%s);\n", name, from)
	}
	return b.String()
}

// CSS is temperature.css: the greys and the accent of each temperature, for a
// page with data-temperature. It is nil for a palette without temperatures.
func (p *Palette) CSS() []byte {
	if p.Temperature == "" {
		return nil
	}
	var b bytes.Buffer
	block := func(mode map[string]string, temperature, indent string) {
		for _, name := range p.names {
			if p.step[p.light[name]] == "" && p.step[p.dark[name]] == "" {
				continue // not a grey
			}
			if color := mode[name]; color != "" {
				fmt.Fprintf(&b, "%s%s: %s;\n", indent, name, p.at(temperature, color))
			}
		}
	}
	b.WriteString("/* Made by sheaf from colors.css. Do not edit. */\n")
	for _, t := range Temperatures {
		root := `:root[data-temperature="` + t + `"]`
		fmt.Fprintf(&b, "%s {\n", root)
		block(p.light, t, "\t")
		b.WriteString(p.accent(t))
		fmt.Fprintf(&b, "}\n\n@media (prefers-color-scheme: dark) {\n\t%s:not([data-mode=\"light\"]) {\n", root)
		block(p.dark, t, "\t\t")
		fmt.Fprintf(&b, "\t}\n}\n\n%s[data-mode=\"dark\"] {\n", root)
		block(p.dark, t, "\t")
		b.WriteString("}\n\n")
	}
	return b.Bytes()
}
