package report

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/sobh/sheaf/internal/site"
)

func TestProblemsSortedWithRootAndWarningCount(t *testing.T) {
	var ps site.Problems
	ps.Errorf("b.md", 2, "bad")
	ps.Warnf("a/x.md", 1, "careful")
	ps.Errorf("", 0, "config")
	var buf bytes.Buffer
	n := Problems(&buf, "root", &ps)
	want := ": config\n" +
		filepath.Join("root", "a", "x.md") + ":1: warning: careful\n" +
		filepath.Join("root", "b.md") + ":2: bad\n"
	if buf.String() != want || n != 1 {
		t.Errorf("got %q, %d warnings; want %q, 1", buf.String(), n, want)
	}
}

func TestPlural(t *testing.T) {
	for n, want := range map[int]string{0: "0 pages", 1: "1 page", 2: "2 pages"} {
		if got := Plural(n, "page"); got != want {
			t.Errorf("Plural(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestSize(t *testing.T) {
	for n, want := range map[int64]string{0: "1 kB", 1499: "1 kB", 12_600: "13 kB", 999_499: "999 kB", 999_500: "1.0 MB", 11_040_000: "11.0 MB"} {
		if got := Size(n); got != want {
			t.Errorf("Size(%d) = %s, want %s", n, got, want)
		}
	}
}
