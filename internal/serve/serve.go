// Package serve builds a site into ROOT/.sheaf/serve, serves it locally and
// rebuilds it whenever a file under the root changes. A failed rebuild
// keeps serving the last good build.
package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/sobh/sheaf/internal/build"
)

// Out is where serve builds, under the root (hidden, so never a page).
func Out(root string) string { return filepath.Join(root, ".sheaf", "serve") }

// debounce gathers the events of one save (editors write several).
const debounce = 150 * time.Millisecond

// Serve builds root, serves it on ln until ctx ends, and rebuilds on
// changes. Build reports go to log.
func Serve(ctx context.Context, ln net.Listener, root string, log io.Writer) error {
	out := Out(root)
	rebuild(root, out, log)
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	if err := watchTree(w, root); err != nil {
		return err
	}
	srv := &http.Server{Handler: http.FileServer(http.Dir(out)), ReadHeaderTimeout: 5 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	fmt.Fprintf(log, "serving %s at http://%s/ (Ctrl+C to stop)\n", root, ln.Addr())

	var timer <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return srv.Shutdown(shutdown)
		case err := <-errc:
			return err
		case err := <-w.Errors:
			fmt.Fprintf(log, "watch: %v\n", err)
		case ev := <-w.Events:
			if ignored(root, ev.Name) {
				continue
			}
			if ev.Has(fsnotify.Create) {
				if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
					_ = watchTree(w, ev.Name)
				}
			}
			timer = time.After(debounce)
		case <-timer:
			timer = nil
			rebuild(root, out, log)
		}
	}
}

// rebuild runs one build and reports it; problems keep the last good build.
func rebuild(root, out string, log io.Writer) {
	start := time.Now()
	res, err := build.Run(build.Options{Root: root, Out: out, Write: true})
	if err != nil {
		fmt.Fprintf(log, "build failed: %v\n", err)
		return
	}
	for _, p := range res.Problems.Sorted() {
		if p.File != "" {
			p.File = filepath.Join(root, filepath.FromSlash(p.File))
		}
		fmt.Fprintln(log, p)
	}
	if res.Problems.Errors() > 0 {
		fmt.Fprintln(log, "not rebuilt; still serving the last good build")
		return
	}
	fmt.Fprintf(log, "built %d pages in %s\n", res.Pages, time.Since(start).Round(time.Millisecond))
}

// watchTree watches dir and every folder under it, except the ones the
// build never reads.
func watchTree(w *fsnotify.Watcher, dir string) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil // gone again: an editor's temporary folder
			}
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if p != dir && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		return w.Add(p)
	})
}

// ignored reports changes that can't affect the site: hidden files and
// folders (editor swap files, .git, sheaf's own .sheaf).
func ignored(root, name string) bool {
	rel, err := filepath.Rel(root, name)
	if err != nil {
		return true
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, "~") {
			return true
		}
	}
	return false
}
