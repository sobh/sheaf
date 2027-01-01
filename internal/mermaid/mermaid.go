// Package mermaid renders ```mermaid code blocks to SVG at build time with
// an external command (mmdc, from mermaid-cli), caching each diagram by the
// hash of its source and the command's version.
package mermaid

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuin/goldmark/ast"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

// Timeouts for the command; variables so tests can shorten them.
var (
	renderTimeout  = 60 * time.Second
	versionTimeout = 10 * time.Second
)

// config is the mermaid configuration given to every render: strict security
// keeps scripts and HTML labels out of diagrams that are inlined in pages.
const config = `{"securityLevel":"strict"}` + "\n"

// ground is what is behind a diagram: nothing, so that the page shows.
const ground = "transparent"

// Renderer runs the diagram command and keeps its cache.
type Renderer struct {
	// PNG asks for pictures in place of SVG, for devices that do not show the text in
	// that
	PNG bool

	command     string
	cacheDir    string
	version     string // the command's --version output; valid if haveVersion
	haveVersion bool
	config      []byte // the contents of the config file; nil until known
	unusable    error  // the command can't be run at all
	warned      bool   // the unusable command has been reported
}

// New returns a renderer running command, caching in cacheDir.
func New(command, cacheDir string) *Renderer {
	return &Renderer{command: command, cacheDir: cacheDir}
}

// errMissing means the command isn't installed.
var errMissing = errors.New("command not found")

// errUnusable wraps why the command can't be run at all (not found, not
// executable, timed out on --version); it is reported once, not per block.
type errUnusable struct{ err error }

func (e errUnusable) Error() string { return e.err.Error() }
func (e errUnusable) Unwrap() error { return e.err }

// Pages replaces every mermaid code block in the pages with its diagram.
// A block that can't be rendered stays a code block, with a warning.
func (r *Renderer) Pages(pages []*site.Page, ps *site.Problems) {
	for _, p := range pages {
		var blocks []*ast.FencedCodeBlock
		_ = ast.Walk(p.Doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if b, ok := n.(*ast.FencedCodeBlock); ok && entering && b.Info != nil && string(b.Language(p.Body)) == "mermaid" {
				blocks = append(blocks, b)
			}
			return ast.WalkContinue, nil
		})
		for _, b := range blocks {
			var src bytes.Buffer
			for i := 0; i < b.Lines().Len(); i++ {
				seg := b.Lines().At(i)
				src.Write(seg.Value(p.Body))
			}
			line := 1 + bytes.Count(p.Body[:b.Info.Segment.Start], []byte("\n")) + p.BodyLine - 1
			if len(bytes.TrimSpace(src.Bytes())) == 0 {
				ps.Warnf(p.Src, line, "diagram: empty mermaid block; shown as code")
				continue
			}
			svg, err := r.Draw(src.Bytes())
			var un errUnusable
			if errors.As(err, &un) {
				if !r.warned {
					if errors.Is(err, errMissing) {
						ps.Warnf(p.Src, line, "diagram: %s not found; mermaid blocks are shown as code", r.command)
					} else {
						ps.Warnf(p.Src, line, "diagram: cannot run %s: %v; mermaid blocks are shown as code", r.command, un.err)
					}
					r.warned = true
				}
				continue
			}
			if err != nil {
				ps.Warnf(p.Src, line, "diagram: %v; shown as code", err)
				continue
			}
			diagram := &markdown.Diagram{SVG: svg}
			if r.PNG {
				diagram = &markdown.Diagram{PNG: svg}
			}
			b.Parent().ReplaceChild(b.Parent(), b, diagram)
		}
	}
}

// probe runs the command's --version once.
func (r *Renderer) probe() error {
	ctx, cancel := context.WithTimeout(context.Background(), versionTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.command, "--version")
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return errUnusable{fmt.Errorf("--version timed out after %s", versionTimeout)}
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			// it runs; whatever it printed identifies it well enough
		} else if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return errUnusable{errMissing}
		} else {
			return errUnusable{err}
		}
	}
	r.version = strings.TrimSpace(string(out))
	r.haveVersion = true
	return nil
}

// loadConfig makes sure the config file exists and reads it.
func (r *Renderer) loadConfig() (string, error) {
	path := filepath.Join(r.cacheDir, "sheaf-mermaid.json")
	if r.config != nil {
		return path, nil
	}
	if err := os.MkdirAll(r.cacheDir, 0o755); err != nil {
		return "", err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if err = writeAtomic(path, []byte(config)); err != nil {
			return "", err
		}
		b = []byte(config)
	} else if err != nil {
		return "", err
	}
	r.config = b
	return path, nil
}

// writeAtomic writes data to a temporary file next to path and renames it
// into place, so a reader never sees half a file.
func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(f.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// cacheKey hashes length-prefixed fields, so no two inputs share a key.
func cacheKey(fields ...[]byte) string {
	h := sha256.New()
	for _, f := range fields {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(f)))
		h.Write(n[:])
		h.Write(f)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// isSVG reports whether out starts with an <svg element, after whitespace
// and an optional <?xml ...?> prolog.
func isSVG(out []byte) bool {
	out = bytes.TrimSpace(out)
	if bytes.HasPrefix(out, []byte("<?xml")) {
		i := bytes.Index(out, []byte("?>"))
		if i < 0 {
			return false
		}
		out = bytes.TrimSpace(out[i+2:])
	}
	return bytes.HasPrefix(out, []byte("<svg"))
}

func isPNG(out []byte) bool { return bytes.HasPrefix(out, []byte("\x89PNG\r\n")) }

// Draw renders one diagram, from the cache when it has been rendered before.
func (r *Renderer) Draw(src []byte) ([]byte, error) {
	if r.unusable != nil {
		return nil, r.unusable
	}
	if !r.haveVersion {
		if err := r.probe(); err != nil {
			r.unusable = err
			return nil, err
		}
	}
	cfgPath, err := r.loadConfig()
	if err != nil {
		return nil, err
	}
	behind, ext, is, what := ground, ".svg", isSVG, "SVG"
	var more []string
	if r.PNG {
		// For paper and dark books alike, and sharp on a fine screen
		behind, ext, is, what, more = "white", ".png", isPNG, "PNG", []string{"-s", "2"}
	}
	key := cacheKey([]byte(r.version), r.config, []byte(behind), src)
	cached := filepath.Join(r.cacheDir, key+ext)
	if svg, err := os.ReadFile(cached); err == nil {
		return svg, nil
	}
	// Unique temp files: two sheaf processes may render the same diagram
	in, err := os.CreateTemp(r.cacheDir, key+".*.mmd")
	if err != nil {
		return nil, err
	}
	defer os.Remove(in.Name())
	if _, err := in.Write(src); err != nil {
		in.Close()
		return nil, err
	}
	if err := in.Close(); err != nil {
		return nil, err
	}
	out, err := os.CreateTemp(r.cacheDir, key+".*"+ext)
	if err != nil {
		return nil, err
	}
	out.Close()
	defer os.Remove(out.Name())

	ctx, cancel := context.WithTimeout(context.Background(), renderTimeout)
	defer cancel()
	// -I gives the SVG's ids a prefix unique to this diagram, so two diagrams
	// on one page don't share ids
	cmd := exec.CommandContext(ctx, r.command, append([]string{"-q", "-b", behind, "-c", cfgPath, "-i", in.Name(), "-o", out.Name(), "-I", "d" + key[:12]}, more...)...)
	cmd.WaitDelay = time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("%s timed out after %s", r.command, renderTimeout)
		}
		msg := strings.TrimSpace(stderr.String())
		if i := strings.IndexByte(msg, '\n'); i >= 0 {
			msg = msg[:i]
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("%s failed: %s", r.command, msg)
	}
	svg, err := os.ReadFile(out.Name())
	if err != nil {
		return nil, err
	}
	if !is(svg) {
		return nil, fmt.Errorf("%s did not produce %s", r.command, what)
	}
	// Atomic: the same key always holds the same content, so the last
	// writer winning is fine
	if err := os.Rename(out.Name(), cached); err != nil {
		return nil, err
	}
	return svg, nil
}
