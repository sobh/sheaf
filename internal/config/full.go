package config

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// full is sheaf.toml with every key in use, and comments on each. It is also the
// full example in the documentation.
//
//go:embed full.toml
var full string

const fullIntro = "# sheaf.toml: the settings of this site. Every key is optional.\n"

// inUse finds the lines that are not comments: a key, or the [name] of a part.
var inUse = regexp.MustCompile(`(?m)^(?:([a-z-]+) = .*|\[.*\])$`)

// Full is a sheaf.toml with every key and comments on each. The keys are off, so
// that the file changes nothing, except those in set.
func Full(set map[string]string) string {
	top := true // the keys of set are above the parts
	text := inUse.ReplaceAllStringFunc(full, func(line string) string {
		key := inUse.FindStringSubmatch(line)[1]
		switch {
		case line == "[mermaid]" || line == "[math]":
			return line // empty, it changes nothing, and a key below it is right
		case key == "":
			top = false
		case top:
			if value, ok := set[key]; ok {
				text, err := toml.Marshal(map[string]string{key: value})
				if err != nil {
					panic(err) // a text always has a form in TOML
				}
				return strings.TrimSpace(string(text))
			}
		}
		return "#" + line
	})
	rest, ok := strings.CutPrefix(text, fullIntro)
	if !ok {
		panic(fmt.Sprintf("full.toml does not start with %q", fullIntro))
	}
	return fullIntro + "# A line with # right before its key is off: take the # away to use it.\n" + rest
}
