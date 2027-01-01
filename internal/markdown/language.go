package markdown

import (
	"strings"

	"github.com/alecthomas/chroma/v2/lexers"
)

// languageNames are the names that Chroma does not have, or that it has in a way
// that is no good above a block of code.
var languageNames = map[string]string{
	"console":    "Console",
	"docker":     "Dockerfile",
	"dockerfile": "Dockerfile",
	"env":        "Env",
	"json5":      "JSON5",
	"jsonc":      "JSONC",
	"jsx":        "JSX",
	"latex":      "LaTeX",
	"md":         "Markdown",
	"nginx":      "Nginx",
	"postgres":   "PostgreSQL",
	"proto":      "Protobuf",
	"protobuf":   "Protobuf",
	"sh":         "Shell",
	"shell":      "Shell",
	"svg":        "SVG",
	"systemd":    "systemd",
	"tsx":        "TSX",
	"vim":        "Vim",
	"zsh":        "Zsh",
}

// languageName is the proper name of the language after a fence: Python for
// python and py. A word that nothing knows gets a capital. Anything else, such
// as the name of a file, stays as it was written.
func languageName(written string) string {
	lower := strings.ToLower(written)
	if name, ok := languageNames[lower]; ok {
		return name
	}
	if strings.Contains(written, ".") {
		return written // Chroma would take a file's name for its language
	}
	if lexer := lexers.Get(written); lexer != nil {
		written = lexer.Config().Name
	}
	if written == "" || strings.Trim(written, "abcdefghijklmnopqrstuvwxyz") != "" {
		return written
	}
	return strings.ToUpper(written[:1]) + written[1:]
}
