package serve

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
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

func TestIgnored(t *testing.T) {
	root := "/site"
	for name, want := range map[string]bool{
		"/site/a.md":                true,
		"/site/.sheaf/serve/x.html": false,
		"/site/.git/index":          false,
		"/site/docs/.a.md.swp":      false,
		"/site/docs/a.md~":          false,
	} {
		if got := !ignored(root, name); got != want {
			t.Errorf("ignored(%s) = %v", name, !got)
		}
	}
}
