package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/sobh/sheaf/internal/theme"
)

func site(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestBuild(t *testing.T) {
	root := site(t, map[string]string{"index.md": "# Home\n\n[a](a.md)\n", "a.md": "# A\n"})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", root}, &stdout, &stderr); code != 0 {
		t.Fatalf("code %d, stderr: %s", code, stderr.String())
	}
	if want := "2 pages built in " + filepath.Join(root, "public") + "\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if _, err := os.Stat(filepath.Join(root, "public", "a.html")); err != nil {
		t.Error(err)
	}
}

func TestCheckReportsProblems(t *testing.T) {
	root := site(t, map[string]string{"index.md": "# Home\n\n[a](nope.md)\n"})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", root}, &stdout, &stderr); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	want := filepath.Join(root, "index.md") + ":3: link to nope.md: no such page\n1 page failed, 0 checked\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
	if _, err := os.Stat(filepath.Join(root, "public")); !os.IsNotExist(err) {
		t.Error("check wrote output")
	}
}

func TestUsage(t *testing.T) {
	cases := []struct {
		name string
		args []string
		code int
	}{
		{"no args", nil, 2},
		{"unknown command", []string{"frobnicate"}, 2},
		{"check -o", []string{"check", "-o", "x"}, 2},
		{"two roots", []string{"build", "a", "b"}, 2},
		{"bad flag", []string{"build", "-z"}, 2},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		if code := run(c.args, &stdout, &stderr); code != c.code {
			t.Errorf("%s: code %d, want %d", c.name, code, c.code)
		}
		if !strings.Contains(stderr.String(), "sheaf build") {
			t.Errorf("%s: stderr lacks usage: %q", c.name, stderr.String())
		}
	}
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{
		{"help"}, {"-h"}, {"--help"},
		{"build", "-h"}, {"build", "--help"}, {"check", "-h"}, {"check", "--help"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 0 {
			t.Errorf("%v: code %d, want 0", args, code)
		}
		if stdout.String() != usage {
			t.Errorf("%v: stdout = %q", args, stdout.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("%v: stderr = %q", args, stderr.String())
		}
	}
	if !strings.Contains(usage, "-o, --output DIR") {
		t.Error("usage lacks -o, --output DIR")
	}
}

func TestBuildFlagOrder(t *testing.T) {
	for _, order := range []string{"root-first", "flag-first", "long"} {
		root := site(t, map[string]string{"index.md": "# Home\n"})
		dir := filepath.Join(t.TempDir(), "o")
		args := map[string][]string{
			"root-first": {"build", root, "-o", dir},
			"flag-first": {"build", "-o", dir, root},
			"long":       {"build", "--output", dir, root},
		}[order]
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 0 {
			t.Fatalf("%s: code %d, stderr: %s", order, code, stderr.String())
		}
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
			t.Errorf("%s: %v", order, err)
		}
		if want := "1 page built in " + dir + "\n"; stdout.String() != want {
			t.Errorf("%s: stdout = %q, want %q", order, stdout.String(), want)
		}
	}
}

func TestCheckSummaries(t *testing.T) {
	root := site(t, map[string]string{"index.md": "# Home\n\n[a](a.md)\n", "a.md": "# A\n"})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", root}, &stdout, &stderr); code != 0 {
		t.Fatalf("code %d, stderr: %s", code, stderr.String())
	}
	if want := "2 pages checked\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	root = site(t, map[string]string{"index.md": "# Home\n"})
	stdout.Reset()
	run([]string{"check", root}, &stdout, &stderr)
	if want := "1 page checked\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestFailedPlural(t *testing.T) {
	root := site(t, map[string]string{
		"index.md": "# Home\n\n[a](nope.md)\n",
		"a.md":     "# A\n\n[b](nope.md)\n",
	})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", root}, &stdout, &stderr); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	if !strings.HasSuffix(stderr.String(), "2 pages failed, 0 checked\n") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestWarningsOnly(t *testing.T) {
	root := site(t, map[string]string{"index.md": "# Home\n\n[x](../../outside.md)\n"})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", root}, &stdout, &stderr); code != 0 {
		t.Fatalf("code %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), filepath.Join(root, "index.md")+":3: warning: ") {
		t.Errorf("stderr = %q", stderr.String())
	}
	want := "1 page built in " + filepath.Join(root, "public") + ", 1 warning\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestOneBadPageOneGood(t *testing.T) {
	root := site(t, map[string]string{
		"index.md": "# Home\n",
		"bad.md":   "---\ntitle: [\n---\n# Bad\n",
	})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", root}, &stdout, &stderr); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	if !strings.HasSuffix(stderr.String(), "1 page failed, 1 checked\n") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestBuiltInThemeClashIsReportedAtTheSitePath(t *testing.T) {
	root := site(t, map[string]string{
		"index.md":  "# Home\n\n![x](style.css)\n",
		"style.css": "body{}",
	})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", root}, &stdout, &stderr); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	want := filepath.Join(root, "style.css") + ": style.css is also made by the built-in theme\n1 error found, nothing written\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestBuildFailureSaysBuilt(t *testing.T) {
	root := site(t, map[string]string{
		"index.md": "# Home\n",
		"bad.md":   "# Bad\n\n[x](nope.md)\n",
	})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", root}, &stdout, &stderr); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	if !strings.HasSuffix(stderr.String(), "1 page failed, 1 built\n") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestTheme(t *testing.T) {
	root := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := run([]string{"theme", root}, &stdout, &stderr); code != 0 {
		t.Fatalf("code %d, stderr %s", code, stderr.String())
	}
	// the built-in theme's files, sorted by path
	var names []string
	_ = fs.WalkDir(theme.Files(), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, p)
		}
		return err
	})
	sort.Strings(names)
	if len(names) == 0 {
		t.Fatal("the built-in theme has no files")
	}
	want := fmt.Sprintf("copied %d files to %s: %s\n", len(names), filepath.Join(root, "theme"), strings.Join(names, ", "))
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	stdout.Reset()
	if code := run([]string{"theme", root}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "nothing copied") {
		t.Errorf("second run: code %d, stderr %s", code, stderr.String())
	}
}

func TestServeBadAddress(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"serve", "-a", "not an address", t.TempDir()}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "sheaf: ") {
		t.Errorf("code %d, stderr %q", code, stderr.String())
	}
	if code := run([]string{"serve", "-o", "x"}, &stdout, &stderr); code != 2 {
		t.Errorf("serve takes no -o: code %d", code)
	}
}

func TestIsLoopback(t *testing.T) {
	tests := []struct {
		addr string
		want bool
	}{
		{"127.0.0.1:8080", true},
		{"[::1]:8080", true},
		{"0.0.0.0:8080", false},
		{"[::]:8080", false},
		{"192.168.1.5:8080", false},
	}
	for _, tt := range tests {
		a, err := net.ResolveTCPAddr("tcp", tt.addr)
		if err != nil {
			t.Fatal(err)
		}
		if got := isLoopback(a); got != tt.want {
			t.Errorf("isLoopback(%s) = %v, want %v", tt.addr, got, tt.want)
		}
	}
}

func TestServeLoopbackNoWarning(t *testing.T) {
	root := site(t, map[string]string{"index.md": "# Home\n"})
	proc, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	var stderr syncBuf
	done := make(chan int, 1)
	go func() { done <- run([]string{"serve", "-a", "127.0.0.1:0", root}, &stdout, &stderr) }()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(stderr.String(), "serving ") && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if code := <-done; code != 0 {
		t.Errorf("code %d, stderr: %s", code, stderr.String())
	}
	if strings.Contains(stderr.String(), "warning") {
		t.Errorf("loopback bind warned: %s", stderr.String())
	}
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
