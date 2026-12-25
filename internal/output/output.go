// Package output writes a built site safely: into a temporary folder that
// replaces the output folder only once everything is written.
package output

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Marker is the file that marks a folder as sheaf's output, so sheaf only
// ever replaces folders it made.
const Marker = ".sheaf-build"

// File is one output file: Data, or a copy of the file at From.
type File struct {
	Path string // slash path in the output
	Data []byte
	From string // absolute path to copy from, when Data is nil
}

// Check refuses output folders sheaf must not replace: the root, a folder
// holding the root, or an existing folder that is not empty and has no
// marker.
func Check(root, out string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	out, err = filepath.Abs(out)
	if err != nil {
		return err
	}
	if out == root || strings.HasPrefix(root, out+string(filepath.Separator)) {
		return fmt.Errorf("output %s is or holds the root %s", out, root)
	}
	entries, err := os.ReadDir(out)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return nil
	}
	if _, err := os.Stat(filepath.Join(out, Marker)); err != nil {
		return fmt.Errorf("output %s is not empty and was not made by sheaf (no %s)", out, Marker)
	}
	return nil
}

// Write writes files into a temporary folder next to out, then replaces out
// with it. Call Check first.
func Write(out string, files []File) error {
	out, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(out), ".sheaf-tmp-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp) // gone after the rename; cleans up after a failure
	files = append(files, File{Path: Marker, Data: []byte{}})
	for _, f := range files {
		if err := writeFile(filepath.Join(tmp, filepath.FromSlash(f.Path)), f); err != nil {
			return err
		}
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	return os.Rename(tmp, out)
}

func writeFile(dst string, f File) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if f.Data != nil {
		return os.WriteFile(dst, f.Data, 0o644)
	}
	src, err := os.Open(f.From)
	if err != nil {
		return err
	}
	defer src.Close()
	w, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, src); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}
