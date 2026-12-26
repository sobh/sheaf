// Package report prints a build's problems and counts, the same way for the
// command line and for serve.
package report

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/sobh/sheaf/internal/site"
)

// Problems prints ps to w, sorted, one per line, with each file path
// prefixed by root. It returns how many of them are warnings.
func Problems(w io.Writer, root string, ps *site.Problems) (warnings int) {
	for _, p := range ps.Sorted() {
		if p.Warning {
			warnings++
		}
		if p.File != "" {
			p.File = filepath.Join(root, filepath.FromSlash(p.File))
		}
		fmt.Fprintln(w, p)
	}
	return warnings
}

// Plural formats n with noun, adding an s unless n is 1.
func Plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
