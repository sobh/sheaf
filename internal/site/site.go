// Package site holds the types every build stage shares: pages, their
// metadata, and the problems found along the way.
package site

import (
	"cmp"
	"fmt"
	"net/url"
	"path"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"gopkg.in/yaml.v3"
)

// Output paths of the pages sheaf makes itself, kept together. A tag's own
// page is tags.Out(name).
const (
	AZOut       = "a-z.html"  // the A–Z page
	TagIndexOut = "tags.html" // the page listing every tag; at the root so a tag named "index" cannot overwrite it
)

// Meta is a page's optional front matter.
type Meta struct {
	Title       string `yaml:"title"`
	Nav         string `yaml:"nav"`
	Order       *int   `yaml:"order"`
	Description string `yaml:"description"`
	Draft       bool   `yaml:"draft"`
	Tags        Tags   `yaml:"tags"`
}

// Tags is a page's tags as written in front matter: a list, or a single
// string for one tag ("tags: linux" is "tags: [linux]").
type Tags []string

// UnmarshalYAML accepts a list or one string.
func (t *Tags) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode && n.Tag != "!!null" {
		var s string
		if err := n.Decode(&s); err != nil {
			return err
		}
		*t = Tags{s}
		return nil
	}
	var list []string
	if err := n.Decode(&list); err != nil {
		return err
	}
	*t = list
	return nil
}

// Heading is one heading of a page, for its contents list and anchors.
type Heading struct {
	Level int
	ID    string
	Text  string
}

// Page is one Markdown file and everything the stages learn about it.
type Page struct {
	Src         string // slash path from the root: "software/os/arch.md"
	Out         string // slash path in the output: "software/os/arch.html"
	Meta        Meta
	Body        []byte // the Markdown after the front matter
	BodyLine    int    // the file line where Body starts, from 1
	Doc         ast.Node
	Title       string // front matter, else the first H1, else the file name
	Description string // front matter, else the first paragraph
	Headings    []Heading
	Backlinks   []*Page
	Tags        []string // own and inherited, normalised and sorted
}

// CompareLabels orders two labels for every A–Z list: lower-cased, by code
// point, so "Zed" comes before "école". Callers add their own tie-break.
func CompareLabels(a, b string) int {
	return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
}

// Label is the page's name in navigation: nav, else its title.
func (p *Page) Label() string {
	if p.Meta.Nav != "" {
		return p.Meta.Nav
	}
	return p.Title
}

// HasHeading reports whether id is one of the page's heading IDs.
func (p *Page) HasHeading(id string) bool {
	for _, h := range p.Headings {
		if h.ID == id {
			return true
		}
	}
	return false
}

// Problem is an error or a warning at a file and line.
type Problem struct {
	File    string
	Line    int
	Msg     string
	Warning bool
}

func (p Problem) String() string {
	level := ""
	if p.Warning {
		level = "warning: "
	}
	if p.Line > 0 {
		return fmt.Sprintf("%s:%d: %s%s", p.File, p.Line, level, p.Msg)
	}
	return fmt.Sprintf("%s: %s%s", p.File, level, p.Msg)
}

// Problems collects what the stages find, so one build reports them all.
type Problems struct {
	List []Problem
}

// Errorf adds an error at file and line.
func (ps *Problems) Errorf(file string, line int, format string, args ...any) {
	ps.List = append(ps.List, Problem{File: file, Line: line, Msg: fmt.Sprintf(format, args...)})
}

// Warnf adds a warning at file and line.
func (ps *Problems) Warnf(file string, line int, format string, args ...any) {
	ps.List = append(ps.List, Problem{File: file, Line: line, Msg: fmt.Sprintf(format, args...), Warning: true})
}

// Errors counts the problems that are errors.
func (ps *Problems) Errors() int {
	n := 0
	for _, p := range ps.List {
		if !p.Warning {
			n++
		}
	}
	return n
}

// FailedFiles counts the files with at least one error.
func (ps *Problems) FailedFiles() int {
	files := map[string]bool{}
	for _, p := range ps.List {
		if !p.Warning {
			files[p.File] = true
		}
	}
	return len(files)
}

// Sorted returns the problems by file, then line; a file's problems without
// a line (line 0) come first.
func (ps *Problems) Sorted() []Problem {
	list := append([]Problem(nil), ps.List...)
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].File != list[j].File {
			return list[i].File < list[j].File
		}
		return list[i].Line < list[j].Line
	})
	return list
}

// Rel is the link from output file from to output path to, both slash paths
// from the output root. Each segment is escaped with url.PathEscape, so the
// result is safe in an href even for names holding #, ? or %.
func Rel(from, to string) string {
	var fd []string
	if d := path.Dir(from); d != "." {
		fd = strings.Split(d, "/")
	}
	ts := strings.Split(to, "/")
	i := 0
	for i < len(fd) && i < len(ts)-1 && fd[i] == ts[i] {
		i++
	}
	segs := make([]string, 0, len(fd)-i+len(ts)-i)
	for range fd[i:] {
		segs = append(segs, "..")
	}
	for _, s := range ts[i:] {
		segs = append(segs, url.PathEscape(s))
	}
	return strings.Join(segs, "/")
}

// Root is the way from output file out back to the root: "" or "../" steps.
func Root(out string) string {
	return strings.TrimSuffix(Rel(out, "index.html"), "index.html")
}

// NameTitle turns a file or folder name into a label: "-" and "_" become
// spaces and the first letter is upper case ("open-bsd_notes" gives
// "Open bsd notes").
func NameTitle(name string) string {
	name = strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ").Replace(name))
	r, size := utf8.DecodeRuneInString(name)
	if size == 0 {
		return name
	}
	return string(unicode.ToUpper(r)) + name[size:]
}
