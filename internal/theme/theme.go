// Package theme holds the built-in theme, embedded in the binary.
package theme

import (
	"embed"
	"io/fs"
)

//go:embed files
var files embed.FS

// Files returns the built-in theme: page.html, colors.css and style.css.
func Files() fs.FS {
	sub, err := fs.Sub(files, "files")
	if err != nil {
		panic(err) // the embedded folder always exists
	}
	return sub
}
