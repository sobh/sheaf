package theme

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Styles are the built-in styles, in the order of the menu. Each one is a file
// in styles/.
var Styles = []string{"plain", "airy", "compact", "cards"}

var styleName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// isStyle reports a theme file that holds a style, or a part of one.
func isStyle(p string) bool {
	return strings.HasPrefix(p, "styles/") && path.Ext(p) == ".css"
}

// StyleNames lists the styles of a site: the built-in ones, then the others in
// dir, the site's theme/ folder. A style is the file styles/NAME.css, or the
// folder styles/NAME/ when there is CSS in it.
func StyleNames(dir string) ([]string, error) {
	fsys := os.DirFS(dir)
	entries, err := fs.ReadDir(fsys, "styles")
	if errors.Is(err, fs.ErrNotExist) {
		return slices.Clone(Styles), nil
	}
	if err != nil {
		return nil, fmt.Errorf("theme: %w", err)
	}
	var names []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		name, ok := strings.CutSuffix(e.Name(), ".css")
		if !ok {
			files, err := styleFolder(fsys, e.Name())
			if err != nil {
				return nil, err
			}
			if files == nil {
				continue
			}
		}
		if !styleName.MatchString(name) {
			return nil, fmt.Errorf("theme/styles/%s: a style's name has only a-z, 0-9 and -", e.Name())
		}
		if slices.Contains(names, name) {
			return nil, fmt.Errorf("theme/styles/%s: the style is both a file and a folder; keep one", name)
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return append(slices.Clone(Styles), slices.DeleteFunc(names, func(name string) bool {
		return slices.Contains(Styles, name)
	})...), nil
}

// styleFolder lists the CSS files of a style that is a folder, by path. It is
// nil when there is no such folder, or no CSS in it.
func styleFolder(fsys fs.FS, name string) ([]string, error) {
	var files []string
	var walk func(dir string) error
	walk = func(dir string) error {
		entries, err := fs.ReadDir(fsys, dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			p := path.Join(dir, e.Name())
			info, err := fs.Stat(fsys, p) // follows a symlink
			if err != nil {
				return err
			}
			if info.IsDir() {
				if err := walk(p); err != nil {
					return err
				}
			} else if isStyle(p) {
				files = append(files, p)
			}
		}
		return nil
	}
	dir := "styles/" + name
	info, err := fs.Stat(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return nil, nil
	}
	if err == nil {
		err = walk(dir)
	}
	if err != nil {
		return nil, fmt.Errorf("theme: %w", err)
	}
	slices.Sort(files)
	return files, nil
}

// StyleCSS reads a style, which is ordinary CSS, and makes it apply only while
// the page has that style: all of it goes inside one rule, in which & stands
// for :root. A page can then load every style at once and change between them
// without a flash. The files of a folder become one, in the order of their
// paths.
func StyleCSS(fsys fs.FS, name string) ([]byte, error) {
	files, err := styleFolder(fsys, name)
	if err != nil {
		return nil, err
	}
	if files == nil {
		files = []string{"styles/" + name + ".css"}
	}
	var before, rule strings.Builder
	for _, file := range files {
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("theme: %w", err)
		}
		if err := nest(file, string(data), &before, &rule); err != nil {
			return nil, err
		}
	}
	return fmt.Appendf(nil, "%s:root[data-style=%q] {\n%s}\n", before.String(), name, rule.String()), nil
}

// beforeRule are the at-rules that CSS does not allow inside another rule, and
// that change nothing until a style uses them by name: they go before the rule.
var beforeRule = map[string]bool{"font-face": true, "keyframes": true}

// topLevelOnly are the others that CSS does not allow inside another rule.
var topLevelOnly = map[string]bool{
	"charset": true, "counter-style": true, "font-feature-values": true,
	"font-palette-values": true, "import": true, "namespace": true,
	"page": true, "property": true, "view-transition": true,
}

var (
	atRule       = regexp.MustCompile(`^@(?:-webkit-)?([a-z-]+)`)
	rootSelector = regexp.MustCompile(`^:root(?:[^\w-]|$)`)
	address      = regexp.MustCompile(`^(?i:url)\(\s*(?:"([^"\\\n]*)"|'([^'\\\n]*)'|([^\s"'()\\]+))\s*\)`)
	elsewhere    = regexp.MustCompile(`^(?:[/#]|[A-Za-z][A-Za-z0-9+.-]*:|$)`) // not a path from the file
)

// nest writes the CSS of a style's file to rule, for inside the rule of
// StyleCSS, and the at-rules that cannot be in there to before.
func nest(file, css string, before, rule *strings.Builder) error {
	problem := func(at int, what string) error {
		return fmt.Errorf("theme/%s:%d: %s", file, 1+strings.Count(css[:at], "\n"), what)
	}
	// The CSS that is made is in styles/, and addresses count from there
	folder := strings.TrimPrefix(path.Dir(file)+"/", "styles/")

	out := rule
	var open []int // where each { that is still open stands
	for i := 0; i < len(css); {
		rest, n := css[i:], 1
		switch {
		case strings.HasPrefix(rest, "/*"):
			end := strings.Index(rest[2:], "*/")
			if end < 0 {
				return problem(i, "a comment has no end")
			}
			i += end + 4
			continue
		case rest[0] == '"' || rest[0] == '\'':
			if n = stringLen(rest); n == 0 {
				return problem(i, "a string has no end")
			}
		case rest[0] == '{':
			open = append(open, i)
		case rest[0] == '}':
			if len(open) == 0 {
				return problem(i, "a } has no {")
			}
			open = open[:len(open)-1]
			if len(open) == 0 && out == before {
				out.WriteString("}\n")
				out = rule
				i++
				continue
			}
		case rest[0] == '@':
			m := atRule.FindStringSubmatch(rest)
			switch {
			case m == nil:
			case topLevelOnly[m[1]]:
				return problem(i, m[0]+" does not work in a style: put it in theme/custom.css")
			case beforeRule[m[1]] && len(open) > 0:
				return problem(i, m[0]+" does not work inside another rule")
			case beforeRule[m[1]]:
				out = before
			}
		case rootSelector.MatchString(rest):
			out.WriteByte('&')
			i += len(":root")
			continue
		case folder != "" && (rest[0] == 'u' || rest[0] == 'U'):
			m := address.FindStringSubmatch(rest)
			if m == nil || elsewhere.MatchString(m[1]+m[2]+m[3]) {
				break
			}
			fmt.Fprintf(out, `url("%s")`, strings.ReplaceAll(path.Join(folder, m[1]+m[2]+m[3]), `"`, `\"`))
			i += len(m[0])
			continue
		}
		out.WriteString(rest[:n])
		i += n
	}
	if len(open) > 0 {
		return problem(open[len(open)-1], "a { has no }")
	}
	if !strings.HasSuffix(css, "\n") {
		out.WriteByte('\n')
	}
	return nil
}

// stringLen is the length of the CSS string that s starts with, quotes
// included, or 0 when it does not end on its line.
func stringLen(s string) int {
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '\n':
			return 0
		case s[0]:
			return i + 1
		}
	}
	return 0
}
