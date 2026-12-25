package build

import (
	"bytes"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// TestGolden builds testdata/site and compares every output file with
// testdata/golden. Run `go test ./internal/build -update` to accept changes.
func TestGolden(t *testing.T) {
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: "testdata/site", Out: out, Write: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Problems.Sorted() {
		t.Errorf("problem: %s", p)
	}
	golden := filepath.Join("testdata", "golden")
	if *update {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(golden, os.DirFS(out)); err != nil {
			t.Fatal(err)
		}
		return
	}
	got := tree(t, out)
	want := tree(t, golden)
	for name, data := range want {
		if g, ok := got[name]; !ok {
			t.Errorf("missing %s", name)
		} else if !bytes.Equal(g, data) {
			t.Errorf("%s differs from golden; run go test -update to see and accept", name)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("unexpected %s", name)
		}
	}
}

func tree(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		data, err := os.ReadFile(p)
		files[filepath.ToSlash(rel)] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestBrokenSiteReportsEveryProblemAndWritesNothing(t *testing.T) {
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: "testdata/broken", Out: out, Write: true})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range res.Problems.Sorted() {
		got = append(got, p.String())
	}
	if len(got) != 3 ||
		got[0] != "index.md:3: link to missing.md: no such page" ||
		got[1] != "index.md:5: link to other.md#nope: no such page" ||
		!strings.HasPrefix(got[2], "other.md:2: front matter: ") {
		t.Errorf("problems:\n%s", strings.Join(got, "\n"))
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Error("a failed build must not write output")
	}
}

func TestCheckWritesNothing(t *testing.T) {
	out := filepath.Join(t.TempDir(), "public")
	res, err := Run(Options{Root: "testdata/site", Out: out})
	if err != nil || res.Problems.Errors() != 0 || res.Pages != 6 {
		t.Fatalf("err=%v problems=%v pages=%d", err, res.Problems.List, res.Pages)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Error("check must not write output")
	}
}

func TestRefusesForeignOutput(t *testing.T) {
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "keep.txt"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Root: "testdata/site", Out: out, Write: true}); err == nil {
		t.Error("want a refusal for a folder sheaf did not make")
	}
}
