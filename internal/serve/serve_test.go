package serve

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/sobh/sheaf/internal/output"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func get(t *testing.T, url string) string {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func TestServeAndRebuild(t *testing.T) {
	root := t.TempDir()
	write := func(name, data string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sheaf.toml", "[mermaid]\ncommand = \"\"\n")
	write("index.md", "# First\n")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var log syncBuffer
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, root, &log) }()
	base := "http://" + ln.Addr().String() + "/"

	waitFor := func(path, want string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if resp, err := http.Get(base + path); err == nil {
				b, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if strings.Contains(string(b), want) {
					return
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("%s never contained %q; log:\n%s", path, want, log.String())
	}
	waitFor("index.html", "<h1 id=\"first\">First</h1>")

	// An edit is rebuilt; a new folder is watched too
	write("index.md", "# Second\n")
	waitFor("index.html", "<h1 id=\"second\">Second</h1>")
	write("docs/a.md", "# Alpha\n")
	waitFor("docs/a.html", "Alpha")
	write("docs/a.md", "# Beta\n")
	waitFor("docs/a.html", "Beta")

	// A broken edit keeps the last good build
	write("index.md", "# Third\n\n[x](nope.md)\n")
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(log.String(), "still serving the last good build") && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if html := get(t, base+"index.html"); !strings.Contains(html, "Second") {
		t.Errorf("a failed rebuild replaced the site:\n%s", html)
	}

	cancel()
	if err := <-done; err != nil {
		t.Errorf("Serve: %v", err)
	}
}

// start serves root on a random loopback port until the test ends.
func start(t *testing.T, root string) (base string, log *syncBuffer) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	log = &syncBuffer{}
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, root, log) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Serve: %v", err)
		}
	})
	return "http://" + ln.Addr().String() + "/", log
}

func writeFile(t *testing.T, root, name, data string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestServeRootErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "f")
	writeFile(t, filepath.Dir(file), "f", "x")
	badConfig := t.TempDir()
	writeFile(t, badConfig, "sheaf.toml", "nonsense = [\n")
	for name, root := range map[string]string{
		"missing":    filepath.Join(t.TempDir(), "nope"),
		"not folder": file,
		"bad config": badConfig,
	} {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		err = Serve(context.Background(), ln, root, io.Discard)
		ln.Close()
		if err == nil {
			t.Errorf("%s: Serve returned nil", name)
		}
	}
}

func TestNoNotFoundDuringRebuild(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sheaf.toml", "[mermaid]\ncommand = \"\"\n")
	writeFile(t, root, "index.md", "# v0\n")
	base, log := start(t, root)

	stop := make(chan struct{})
	bad := make(chan string, 1)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				resp, err := http.Get(base + "index.html")
				if err != nil {
					continue
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					select {
					case bad <- resp.Status:
					default:
					}
					return
				}
			}
		}()
	}
	for i := 1; i <= 20; i++ {
		writeFile(t, root, "index.md", fmt.Sprintf("# v%d\n", i))
		waitBody(t, base+"index.html", fmt.Sprintf("v%d</h1>", i), log)
	}
	close(stop)
	wg.Wait()
	select {
	case status := <-bad:
		t.Fatalf("index.html answered %s during a rebuild", status)
	default:
	}
}

func TestHandlerHidesPathsAndListings(t *testing.T) {
	out := t.TempDir()
	writeFile(t, out, "index.html", "home")
	writeFile(t, out, "docs/index.html", "docs")
	writeFile(t, out, "bare/x.html", "x")
	writeFile(t, out, ".sheaf-build/secret.html", "secret")
	writeFile(t, out, ".hidden.html", "hidden")
	h := handler(&sync.RWMutex{}, out)
	for path, want := range map[string]int{
		"/":                         200,
		"/index.html":               301, // FileServer's own redirect to ./
		"/docs/":                    200,
		"/bare/x.html":              200,
		"/bare/":                    404,
		"/bare":                     404,
		"/.sheaf-build":             404,
		"/.sheaf-build/":            404,
		"/.sheaf-build/secret.html": 404,
		"/docs/../.sheaf-build/":    404,
		"/.hidden.html":             404,
		"/missing.html":             404,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, want)
		}
	}
}

func TestNestedFolderCreatedWithFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sheaf.toml", "[mermaid]\ncommand = \"\"\n")
	writeFile(t, root, "index.md", "# Home\n")
	base, log := start(t, root)
	waitBody(t, base+"index.html", "Home", log)
	writeFile(t, root, "a/b/c.md", "# Deep\n")
	waitBody(t, base+"a/b/c.html", "Deep", log)
	// and the new folders are watched
	writeFile(t, root, "a/b/c.md", "# Deeper\n")
	waitBody(t, base+"a/b/c.html", "Deeper", log)
}

func waitBody(t *testing.T, url, want string, log *syncBuffer) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := http.Get(url); err == nil {
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if strings.Contains(string(b), want) {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s never contained %q; log:\n%s", url, want, log.String())
}

func TestIgnored(t *testing.T) {
	tests := []struct {
		name        string
		wantIgnored bool
	}{
		{"/site/a.md", false},
		{"/site/docs/a.md", false},
		{"/site/.sheaf/serve/x.html", true},
		{"/site/.git/index", true},
		{"/site/docs/.a.md.swp", true},
		{"/site/docs/a.md~", true},
	}
	for _, tt := range tests {
		if got := ignored("/site", tt.name); got != tt.wantIgnored {
			t.Errorf("ignored(%s) = %v, want %v", tt.name, got, tt.wantIgnored)
		}
	}
}

func TestMarkedFolderIsNeitherSourceNorWatched(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sheaf.toml", "[mermaid]\ncommand = \"\"\n")
	writeFile(t, root, "index.md", "# Home\n")
	writeFile(t, root, "public/old.md", "# Old\n")
	writeFile(t, root, "public/"+output.Marker, "")
	writeFile(t, root, "docs/a.md", "# A\n")

	_, log := start(t, root)
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(log.String(), "built ") && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(log.String(), "built 2 pages ") {
		t.Errorf("want only the 2 real pages built; log:\n%s", log.String())
	}

	w, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := watchTree(w, root); err != nil {
		t.Fatal(err)
	}
	list := w.WatchList()
	sort.Strings(list)
	want := []string{root, filepath.Join(root, "docs")}
	if strings.Join(list, "|") != strings.Join(want, "|") {
		t.Errorf("watching %v, want %v", list, want)
	}
}
