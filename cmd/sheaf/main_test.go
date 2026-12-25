package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if !strings.HasPrefix(stdout.String(), "2 pages built in ") {
		t.Errorf("stdout = %q", stdout.String())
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
	want := "index.md:3: link to nope.md: no such page\n1 pages failed, 0 built\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
	if _, err := os.Stat(filepath.Join(root, "public")); !os.IsNotExist(err) {
		t.Error("check wrote output")
	}
}

func TestUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Errorf("no args: code %d, want 2", code)
	}
	if code := run([]string{"frobnicate"}, &stdout, &stderr); code != 2 {
		t.Errorf("unknown command: code %d, want 2", code)
	}
	if code := run([]string{"help"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "sheaf build") {
		t.Errorf("help: code %d, stdout %q", code, stdout.String())
	}
}
