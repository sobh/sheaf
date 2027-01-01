package serve

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/sobh/sheaf/internal/search"
)

// changesPath is where an open page listens for changes to itself. It is
// hidden, so no page of a site can have it.
const changesPath = "/.sheaf/changes"

//go:embed reload.js
var reloadJS string

// site is the built site in out, and what open pages need to hear of changes.
type site struct {
	out string

	mu      sync.RWMutex  // held for writing by a rebuild
	assets  string        // digest of the files that any page may use
	changed chan struct{} // closed by the next build
}

func newSite(out string) *site {
	return &site{out: out, changed: make(chan struct{})}
}

// built tells the open pages of a new build. The caller holds mu for writing.
func (s *site) built() error {
	assets, err := assetsDigest(s.out)
	if err != nil {
		return err
	}
	s.assets = assets
	close(s.changed)
	s.changed = make(chan struct{})
	return nil
}

// assetsDigest covers the styles, scripts and pictures in out: everything but
// the pages, and what is made from all of them (sitemap.xml, robots.txt, and the
// index of the search).
func assetsDigest(out string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch path.Ext(d.Name()) {
		case ".html", ".xml", ".txt":
			return nil
		}
		if !d.Type().IsRegular() || p == filepath.Join(out, search.Out) {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		fmt.Fprintf(h, "%q\n", p)
		_, err = io.Copy(h, f)
		return err
	})
	return hex.EncodeToString(h.Sum(nil)), err
}

// page reads the page at a URL path, and its version: a digest that changes
// with the page or with the assets. ok is false when there is no such page.
// The caller holds mu.
func (s *site) page(urlPath string) (html []byte, version string, ok bool) {
	clean := path.Clean("/" + urlPath)
	if hidden(clean) {
		return nil, "", false
	}
	if clean == "/" || strings.HasSuffix(urlPath, "/") {
		clean = path.Join(clean, "index.html")
	}
	if path.Ext(clean) != ".html" {
		return nil, "", false
	}
	html, err := os.ReadFile(filepath.Join(s.out, filepath.FromSlash(clean)))
	if err != nil {
		return nil, "", false
	}
	h := sha256.New()
	io.WriteString(h, s.assets)
	h.Write(html)
	return html, hex.EncodeToString(h.Sum(nil)[:16]), true
}

// servePage writes a page with the script that reloads it. Only the answer has
// the script, never the file.
func servePage(w http.ResponseWriter, r *http.Request, html []byte, version string) {
	script := "<script>" + strings.Replace(reloadJS, "VERSION", version, 1) + "</script>\n"
	end := bytes.LastIndex(html, []byte("</body>"))
	if end < 0 {
		end = len(html)
	}
	page := bytes.Join([][]byte{html[:end], []byte(script), html[end:]}, nil)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(page))
}

// serveChanges sends the version of the page in the query, now and whenever it
// changes, until the browser leaves or the server stops. A page that is gone
// sends nothing: its reader keeps what they have.
func (s *site) serveChanges(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	out := http.NewResponseController(w)
	sent := ""
	for {
		s.mu.RLock()
		_, version, ok := s.page(r.URL.Query().Get("page"))
		changed := s.changed
		s.mu.RUnlock()
		if ok && version != sent {
			if _, err := fmt.Fprintf(w, "data: %s\n\n", version); err != nil {
				return
			}
			sent = version
		}
		if err := out.Flush(); err != nil {
			return
		}
		select {
		case <-changed:
		case <-r.Context().Done():
			return
		}
	}
}
