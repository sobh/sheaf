// Package serve builds a site into ROOT/.sheaf/serve, serves it locally and
// rebuilds it whenever a file under the root changes. Open pages that changed
// reload themselves. A failed rebuild keeps serving the last good build.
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
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/sobh/sheaf/internal/build"
	"github.com/sobh/sheaf/internal/output"
	"github.com/sobh/sheaf/internal/report"
)

// outDir is where serve builds, under the root (hidden, so never a page).
func outDir(root string) string { return filepath.Join(root, ".sheaf", "serve") }

// debounce gathers the events of one save (editors write several).
const debounce = 150 * time.Millisecond

// Serve builds root, serves it on ln until ctx ends, and rebuilds on
// changes. Build reports go to log. A root that is not a folder, or a build
// that cannot run at all (a bad sheaf.toml), is an error; problems in the
// content are reported and the site is served anyway.
func Serve(ctx context.Context, ln net.Listener, root string, log io.Writer) error {
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", root)
	}
	out := outDir(root)
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	// Watch before the first build, so a save in between is not missed.
	if err := watchTree(w, root); err != nil {
		return err
	}
	s := newSite(out)
	if err := s.rebuild(root, log); err != nil {
		return err
	}
	srv := &http.Server{Handler: s.handler(), ReadHeaderTimeout: 5 * time.Second}
	// Ends the open pages' connections too, so that Shutdown need not wait
	srv.BaseContext = func(net.Listener) context.Context { return ctx }
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	fmt.Fprintf(log, "serving %s at http://%s/ (Ctrl+C to stop)\n", root, ln.Addr())

	timer := time.NewTimer(debounce)
	timer.Stop()
	for {
		select {
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			err := srv.Shutdown(shutdown)
			cancel()
			if errors.Is(err, context.DeadlineExceeded) {
				srv.Close() // slow clients: drop them, this is still a clean stop
				err = nil
			}
			return err
		case err := <-errc:
			return err
		case err := <-w.Errors:
			fmt.Fprintf(log, "watch: %v\n", err)
		case ev := <-w.Events:
			if ignored(root, ev.Name) {
				continue
			}
			timer.Reset(debounce)
		case <-timer.C:
			// New folders, and renamed ones, whose watch ends with the old name.
			// All of them each time, as that end can come after the event that
			// tells of the new name. Before the build, so no save is missed.
			if err := watchTree(w, root); err != nil {
				fmt.Fprintf(log, "%v\n", err)
			}
			if err := s.rebuild(root, log); err != nil {
				fmt.Fprintf(log, "build failed: %v\n", err)
			}
		}
	}
}

// handler serves the built site. A request waits while a rebuild holds mu for writing,
// because the output folder is removed and renamed into place, and would
// otherwise see a 404. Hidden paths (.sheaf-build) and folders without an
// index.html (no listings) are 404.
func (s *site) handler() http.Handler {
	files := http.FileServer(http.Dir(s.out))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Without this, a reload could show an old style or picture
		w.Header().Set("Cache-Control", "no-cache")
		if r.URL.Path == changesPath {
			s.serveChanges(w, r)
			return
		}
		clean := path.Clean("/" + r.URL.Path)
		if hidden(clean) {
			http.NotFound(w, r)
			return
		}
		s.mu.RLock()
		defer s.mu.RUnlock()
		// FileServer redirects /index.html to ./
		if html, version, ok := s.page(r.URL.Path); ok && !strings.HasSuffix(r.URL.Path, "/index.html") {
			servePage(w, r, html, version)
			return
		}
		dir := filepath.Join(s.out, filepath.FromSlash(clean))
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
				http.NotFound(w, r)
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

// hidden reports a URL path with a part that starts with a dot.
func hidden(clean string) bool { return strings.Contains(clean, "/.") }

// rebuild runs one build and reports it. It holds mu for writing, so
// requests wait for the new build. The error is only for a build that could
// not run; problems in the content keep the last good build and are logged.
func (s *site) rebuild(root string, log io.Writer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	res, err := build.Run(build.Options{Root: root, Out: s.out, Write: true})
	if err != nil {
		return err
	}
	report.Problems(log, root, &res.Problems)
	if res.Problems.Errors() > 0 {
		fmt.Fprintln(log, "not rebuilt; still serving the last good build")
		return nil
	}
	fmt.Fprintf(log, "built %s in %s\n", report.Plural(res.Pages, "page"), time.Since(start).Round(time.Millisecond))
	return s.built()
}

// watchTree watches dir and every folder under it, except the ones the
// build never reads.
func watchTree(w *fsnotify.Watcher, dir string) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p != dir {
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
		if _, err := os.Stat(filepath.Join(p, output.Marker)); err == nil {
			return filepath.SkipDir // a previous build, never source
		}
		if err := w.Add(p); err != nil {
			return fmt.Errorf("watch %s: %w (on BSD and macOS, raise the open files limit: ulimit -n)", p, err)
		}
		return nil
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
