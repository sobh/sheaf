// Package equations converts the equations of pages from TeX to MathML, which
// browsers show by themselves, with pandoc. It converts all new ones in one run
// and keeps each in the cache.
package equations

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

const timeout = 60 * time.Second

// Converter runs pandoc and keeps its cache.
type Converter struct {
	command  string
	cacheDir string
}

// New returns a converter that runs command and caches in cacheDir.
func New(command, cacheDir string) *Converter {
	return &Converter{command: command, cacheDir: cacheDir}
}

// Pages gives every equation in the pages its MathML. One that can't be
// converted stays as code, with a warning.
func (c *Converter) Pages(pages []*site.Page, ps *site.Problems) {
	type use struct {
		page     *site.Page
		equation *markdown.Equation
	}
	var uses []use
	for _, p := range pages {
		for _, e := range markdown.Equations(p.Doc) {
			uses = append(uses, use{p, e})
		}
	}
	if len(uses) == 0 {
		return
	}
	line := func(u use) int {
		return bytes.Count(u.page.Body[:u.equation.Start], []byte("\n")) + u.page.BodyLine
	}
	giveUp := func(err error) {
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			err = errors.New("not found")
		}
		ps.Warnf(uses[0].page.Src, line(uses[0]), "mathematics: %s: %v; equations are shown as code", c.command, err)
	}
	version, _, err := c.run(nil, "--version")
	if err != nil {
		giveUp(err)
		return
	}

	// The same equation is often on many pages
	known := map[string][]byte{}
	var fresh []*markdown.Equation
	var keys []string
	for _, u := range uses {
		key := cacheKey(version, u.equation)
		if _, ok := known[key]; ok {
			continue
		}
		mathml, err := os.ReadFile(c.file(key))
		known[key] = mathml
		if err != nil {
			fresh = append(fresh, u.equation)
			keys = append(keys, key)
		}
	}
	if len(fresh) > 0 {
		converted, _, err := c.convert(fresh)
		if err != nil {
			giveUp(err)
			return
		}
		for i, mathml := range converted {
			known[keys[i]] = mathml
			if mathml == nil {
				continue
			}
			if err := c.keep(keys[i], mathml); err != nil {
				giveUp(err)
				return
			}
		}
	}

	for _, u := range uses {
		u.equation.MathML = known[cacheKey(version, u.equation)]
		if u.equation.MathML == nil {
			ps.Warnf(u.page.Src, line(u), "mathematics: %s; shown as code", c.reason(u.equation))
		}
	}
}

// reason is why an equation can't be converted. The messages of a run do not
// say which equation they are about, so it runs again, for this one.
func (c *Converter) reason(e *markdown.Equation) string {
	_, messages, err := c.convert([]*markdown.Equation{e})
	if err != nil {
		return err.Error()
	}
	for _, l := range strings.Split(messages, "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "unexpected") {
			return l
		}
	}
	return "cannot convert " + strings.Join(strings.Fields(string(e.TeX)), " ")
}

// convert returns the MathML of each equation, or nil for a bad one, and what
// pandoc said.
func (c *Converter) convert(es []*markdown.Equation) ([][]byte, string, error) {
	// Pandoc's own format, as nothing in an equation can end it. Comments
	// separate the equations; MathML has none of its own, as it escapes <.
	mark := func(i int) string { return fmt.Sprintf("<!--sheaf-%d-->", i) }
	var in strings.Builder
	for i, e := range es {
		in.WriteByte("[,"[min(i, 1)])
		kind := "InlineMath"
		if e.Display {
			kind = "DisplayMath"
		}
		fmt.Fprintf(&in, "RawBlock (Format \"html\") %s\n,Plain [Math %s %s]\n", quote(mark(i)), kind, quote(cfrac.ReplaceAllString(string(e.TeX), `\dfrac`)))
	}
	fmt.Fprintf(&in, ",RawBlock (Format \"html\") %s]\n", quote(mark(len(es))))

	args := []string{"-f", "native", "-t", "html", "--wrap=none"}
	out, messages, err := c.run([]byte(in.String()), append(args, "--mathml")...)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 6 { // an unknown option: the new name of it
		out, messages, err = c.run([]byte(in.String()), append(args, "--math-method=mathml")...)
	}
	if err != nil {
		return nil, messages, err
	}
	result := make([][]byte, len(es))
	for i := range es {
		_, after, ok := bytes.Cut(out, []byte(mark(i)))
		mathml, _, ok2 := bytes.Cut(after, []byte(mark(i+1)))
		if !ok || !ok2 {
			return nil, messages, errors.New("its output is not what sheaf expects")
		}
		if mathml = bytes.TrimSpace(mathml); bytes.HasPrefix(mathml, []byte("<math")) {
			result[i] = polish(mathml)
		}
	}
	return result, messages, nil
}

// cfrac is a fraction that is as large inside another. pandoc knows it only by
// its other name.
var cfrac = regexp.MustCompile(`\\cfrac\b`)

// fence is a bar as a bracket. pandoc writes the signs for "divides" and
// "parallel", which stay short beside something tall.
var fence = regexp.MustCompile(`(form="(?:prefix|postfix)">)([∣∥])</mo>`)

// line is a line over or under letters. Few fonts have one that gets longer, so
// the theme draws it.
var line = regexp.MustCompile(`<mo( accent="true")?>([‾¯_])</mo>`)

// strut is as tall as a digit, and has no width. It keeps the line of a root off
// a low letter, such as π, and at one height for most letters. It comes last, as
// a minus that is not first would get the space of a minus between two things.
const strut = `<mspace height="0.7em"></mspace>`

// root is a root other than the square one, of one letter or number.
var root = regexp.MustCompile(`<mroot>(<m[in][^>]*>[^<]*</m[in]>)`)

func polish(mathml []byte) []byte {
	mathml = bytes.ReplaceAll(mathml, []byte("</msqrt>"), []byte(strut+"</msqrt>"))
	mathml = root.ReplaceAll(mathml, []byte("<mroot><mrow>${1}"+strut+"</mrow>"))
	mathml = fence.ReplaceAllFunc(mathml, func(m []byte) []byte {
		m = bytes.Replace(m, []byte("∣"), []byte("|"), 1)
		return bytes.Replace(m, []byte("∥"), []byte("‖"), 1)
	})
	return line.ReplaceAllFunc(mathml, func(m []byte) []byte {
		class := ` class="line-over"`
		if bytes.Contains(m, []byte(">_<")) {
			class = ` class="line-under"`
		}
		return append([]byte("<mo"+class), m[len("<mo"):]...)
	})
}

// quote writes s as a string of pandoc's native format, which is Haskell's.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < ' ' || r > '~':
			fmt.Fprintf(&b, `\%d\&`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func (c *Converter) run(in []byte, args ...string) (out []byte, messages string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.command, args...)
	cmd.WaitDelay = time.Second
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err = cmd.Output()
	if ctx.Err() != nil {
		err = fmt.Errorf("timed out after %s", timeout)
	}
	return out, stderr.String(), err
}

func (c *Converter) file(key string) string { return filepath.Join(c.cacheDir, key+".mathml") }

// keep writes the file under another name first, so that no reader sees half.
func (c *Converter) keep(key string, mathml []byte) error {
	if err := os.MkdirAll(c.cacheDir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(c.cacheDir, key+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(mathml)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), c.file(key))
}

func cacheKey(version []byte, e *markdown.Equation) string {
	h := sha256.New()
	// The first number goes up when polish changes
	fmt.Fprintf(h, "3 %d %s %t %s", len(version), version, e.Display, e.TeX)
	return hex.EncodeToString(h.Sum(nil))
}
