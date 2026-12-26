// Package mermaid renders ```mermaid code blocks to SVG at build time with
// an external command (mmdc, from mermaid-cli), caching each diagram by the
// hash of its source and the command's version.
package mermaid

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark/ast"

	"github.com/sobh/sheaf/internal/markdown"
	"github.com/sobh/sheaf/internal/site"
)

// Renderer runs the diagram command and keeps its cache.
type Renderer struct {
	command  string
	cacheDir string
	version  string // the command's --version output; "" until known
	missing  bool   // the command could not be run at all
	warned   bool   // the missing command has been reported
}

// New returns a renderer running command, caching in cacheDir.
func New(command, cacheDir string) *Renderer {
	return &Renderer{command: command, cacheDir: cacheDir}
}

// errMissing means the command isn't installed or won't start.
var errMissing = errors.New("command not found")

// Pages replaces every mermaid code block in the pages with its diagram.
// A block that can't be rendered stays a code block, with a warning.
func (r *Renderer) Pages(pages []*site.Page, ps *site.Problems) {
	for _, p := range pages {
		var blocks []*ast.FencedCodeBlock
		_ = ast.Walk(p.Doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if b, ok := n.(*ast.FencedCodeBlock); ok && entering && string(b.Language(p.Body)) == "mermaid" {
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
			svg, err := r.SVG(src.Bytes())
			if errors.Is(err, errMissing) {
				if !r.warned {
					ps.Warnf(p.Src, line, "diagram: %s not found; mermaid blocks are shown as code", r.command)
					r.warned = true
				}
				continue
			}
			if err != nil {
				ps.Warnf(p.Src, line, "diagram: %v; shown as code", err)
				continue
			}
			b.Parent().ReplaceChild(b.Parent(), b, &markdown.Diagram{SVG: svg})
		}
	}
}

// SVG renders one diagram, from the cache when it has been rendered before.
func (r *Renderer) SVG(src []byte) ([]byte, error) {
	if r.missing {
		return nil, errMissing
	}
	if r.version == "" {
		out, err := exec.Command(r.command, "--version").Output()
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				r.missing = true
				return nil, errMissing
			}
		}
		r.version = strings.TrimSpace(string(out)) + "\x00" // never "" again
	}
	sum := sha256.Sum256(append([]byte(r.version), src...))
	key := hex.EncodeToString(sum[:])
	cached := filepath.Join(r.cacheDir, key+".svg")
	if svg, err := os.ReadFile(cached); err == nil {
		return svg, nil
	}
	if err := os.MkdirAll(r.cacheDir, 0o755); err != nil {
		return nil, err
	}
	in := filepath.Join(r.cacheDir, key+".mmd")
	if err := os.WriteFile(in, src, 0o644); err != nil {
		return nil, err
	}
	defer os.Remove(in)
	tmp := cached + ".tmp.svg"
	// -I gives the SVG's ids a prefix unique to this diagram, so two diagrams
	// on one page don't share ids
	cmd := exec.Command(r.command, "-q", "-i", in, "-o", tmp, "-I", "d"+key[:12])
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		os.Remove(tmp)
		msg := strings.TrimSpace(stderr.String())
		if i := strings.IndexByte(msg, '\n'); i >= 0 {
			msg = msg[:i]
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("%s failed: %s", r.command, msg)
	}
	svg, err := os.ReadFile(tmp)
	if err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, cached); err != nil {
		return nil, err
	}
	return svg, nil
}
