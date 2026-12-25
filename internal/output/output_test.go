package output

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheck(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "site")
	foreign := filepath.Join(base, "foreign")
	ours := filepath.Join(base, "ours")
	for _, d := range []string{root, foreign, ours} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(foreign, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ours, Marker), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		out string
		ok  bool
	}{
		{filepath.Join(root, "public"), true}, // missing: fine
		{filepath.Join(base, "empty"), true},
		{ours, true},
		{root, false},    // the root itself
		{base, false},    // holds the root
		{foreign, false}, // someone else's folder
	}
	if err := os.MkdirAll(filepath.Join(base, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		err := Check(root, c.out)
		if (err == nil) != c.ok {
			t.Errorf("Check(%s) = %v, want ok=%v", c.out, err, c.ok)
		}
	}
}

func TestWriteReplacesOutput(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "logo.svg")
	if err := os.WriteFile(src, []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(base, "public")
	if err := Write(out, []File{{Path: "old.html", Data: []byte("old")}}); err != nil {
		t.Fatal(err)
	}
	err := Write(out, []File{
		{Path: "index.html", Data: []byte("home")},
		{Path: "images/logo.svg", From: src},
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"index.html": "home", "images/logo.svg": "<svg/>", Marker: ""} {
		got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", name, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "old.html")); !os.IsNotExist(err) {
		t.Error("stale old.html survived")
	}
	leftovers, _ := filepath.Glob(filepath.Join(base, ".sheaf-tmp-*"))
	if len(leftovers) != 0 {
		t.Errorf("temporary folders left: %v", leftovers)
	}
}

func TestWriteFailureKeepsOldOutput(t *testing.T) {
	base := t.TempDir()
	out := filepath.Join(base, "public")
	if err := Write(out, []File{{Path: "index.html", Data: []byte("good")}}); err != nil {
		t.Fatal(err)
	}
	err := Write(out, []File{{Path: "x.svg", From: filepath.Join(base, "missing.svg")}})
	if err == nil {
		t.Fatal("want an error for a missing source file")
	}
	got, _ := os.ReadFile(filepath.Join(out, "index.html"))
	if string(got) != "good" {
		t.Errorf("index.html = %q, want the previous build", got)
	}
}
