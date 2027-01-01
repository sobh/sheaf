package man

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInstallLeavesOthersAlone(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "man5", "sheaf.toml.5")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(dir); err == nil {
		t.Error("no error")
	}
	if data, _ := os.ReadFile(file); string(data) != "other" {
		t.Error("the page of something else is gone")
	}
	if _, err := os.Stat(filepath.Join(dir, "man1")); err == nil {
		t.Error("one of the pages was written")
	}
}

// The pages are good mdoc, as far as the formatter here knows.
func TestPagesAreGood(t *testing.T) {
	for _, name := range []string{"sheaf.1", "sheaf.toml.5"} {
		if data, _ := os.ReadFile(name); !bytes.HasPrefix(data, []byte(mark)) {
			t.Errorf("%s does not start with the mark", name)
		}
		cmd := exec.Command("mandoc", "-T", "lint", "-W", "warning", name)
		if _, err := exec.LookPath("mandoc"); err != nil {
			if _, err := exec.LookPath("groff"); err != nil {
				t.Skip("neither mandoc nor groff is here")
			}
			cmd = exec.Command("groff", "-mdoc", "-Tutf8", "-ww", "-z", name)
		}
		if out, err := cmd.CombinedOutput(); err != nil || len(out) > 0 {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
}
