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

	"github.com/spf13/pflag"

	"github.com/sobh/sheaf/internal/config"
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
	want := filepath.Join(root, "index.md") + ":3: link to nope.md: no such page\n1 page checked, 1 error\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
	if _, err := os.Stat(filepath.Join(root, "public")); !os.IsNotExist(err) {
		t.Error("check wrote output")
	}
}

// A mistake on the command line gets one line that names it, and one that says
// where the help is.
func TestUsageErrors(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"frobnicate"}, "unknown command \"frobnicate\" for \"sheaf\"\nTry: sheaf --help\n"},
		{[]string{"biuld"}, "Did you mean this?\n\tbuild\n\nTry: sheaf --help\n"},
		{[]string{"help", "frobnicate"}, "unknown command \"frobnicate\"\nTry: sheaf help --help\n"},
		{[]string{"check", "-o", "x"}, "unknown shorthand flag: 'o' in -o\nTry: sheaf check --help\n"},
		{[]string{"build", "--foo=x"}, "unknown flag: --foo\nTry: sheaf build --help\n"},
		{[]string{"build", "--output"}, "flag needs an argument: --output\nTry: sheaf build --help\n"},
		{[]string{"build", "a", "b"}, "accepts at most 1 arg(s), received 2\nTry: sheaf build --help\n"},
		{[]string{"version", "a"}, "unknown command \"a\" for \"sheaf version\"\nTry: sheaf version --help\n"},
		{[]string{"completion", "tcsh"}, "invalid argument \"tcsh\" for \"sheaf completion\"\nTry: sheaf completion --help\n"},
		{[]string{"export", "-o", "a.txt", "."}, "a.txt: the name must end in .html or .epub\nTry: sheaf export --help\n"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(c.args, &stdout, &stderr); code != 2 || !strings.HasPrefix(stderr.String(), "sheaf: ") || !strings.HasSuffix(stderr.String(), c.want) || stdout.Len() != 0 {
			t.Errorf("%v: code %d, stdout %q, stderr %q, want %q", c.args, code, stdout.String(), stderr.String(), c.want)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "\n  build ") {
		t.Errorf("no arguments: code %d, stderr %q", code, stderr.String())
	}
}

func TestNoSuchRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "nope")
	for _, cmd := range []string{"build", "export", "check", "serve", "theme"} {
		var stdout, stderr bytes.Buffer
		if code := run([]string{cmd, root}, &stdout, &stderr); code != 1 || stderr.String() != "sheaf: "+root+": no such folder\n" {
			t.Errorf("%s: code %d, stderr %q", cmd, code, stderr.String())
		}
	}
	if _, err := os.Stat(root); err == nil {
		t.Error("the folder is there now")
	}
}

func TestHelp(t *testing.T) {
	help := func(args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
			t.Errorf("%v: code %d, stderr %q", args, code, stderr.String())
		}
		for _, line := range strings.Split(stdout.String(), "\n") {
			if len(line) > 80 {
				t.Errorf("%v: a line is too long: %q", args, line)
			}
		}
		return stdout.String()
	}
	all := help("help")
	if help("-h") != all || help("--help") != all {
		t.Error("-h and --help differ from help")
	}
	for _, c := range newCommand().Commands() {
		if !strings.Contains(all, "\n  "+c.Name()+" ") {
			t.Errorf("help lacks %s", c.Name())
		}
		one := help("help", c.Name())
		if !strings.Contains(one, "Usage:\n  sheaf "+c.Name()) || help(c.Name(), "--help") != one || help(c.Name(), "-h") != one {
			t.Errorf("help of %s: %q", c.Name(), one)
		}
	}
}

func TestVersion(t *testing.T) {
	for _, arg := range []string{"version", "--version"} {
		var stdout, stderr bytes.Buffer
		if code := run([]string{arg}, &stdout, &stderr); code != 0 || !strings.HasPrefix(stdout.String(), "sheaf ") || strings.Count(stdout.String(), "\n") != 1 {
			t.Errorf("%s: code %d, %q", arg, code, stdout.String())
		}
	}
}

// The options of each command are in its help, in the man page, and in the
// documentation.
func TestOptionsAreDocumented(t *testing.T) {
	page, err := os.ReadFile("../../docs/content/reference/commands.md")
	if err != nil {
		t.Fatal(err)
	}
	roff, err := os.ReadFile("../../internal/man/sheaf.1")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range newCommand().Commands() {
		_, doc, ok := strings.Cut(string(page), " "+c.Name()+"\n")
		doc, _, _ = strings.Cut(doc, "\n## ")
		_, man, inMan := strings.Cut(string(roff), "\n.It Ic "+c.Name())
		man, _, _ = strings.Cut(man, "\n.It Ic ")
		if !ok || !inMan {
			t.Errorf("%s: in commands.md %v, in the man page %v", c.Name(), ok, inMan)
		}
		c.Flags().VisitAll(func(f *pflag.Flag) {
			long := "`--" + f.Name
			if f.Shorthand != "" {
				long = "`-" + f.Shorthand + "`, " + long
			}
			if !strings.Contains(doc, long) || !strings.Contains(man, "Fl Fl "+f.Name) || !strings.Contains(man, "Fl "+f.Shorthand) {
				t.Errorf("%s --%s is not in commands.md or the man page", c.Name(), f.Name)
			}
		})
	}
}

func TestCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var stdout, stderr bytes.Buffer
		if code := run([]string{"completion", shell}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "__complete") {
			t.Errorf("%s: code %d, %s", shell, code, stderr.String())
		}
	}
	for _, c := range []struct{ line, want string }{
		{"ex", "export\t"},
		{"help ex", "export\t"},
		{"completion z", "zsh\n"},
		{"build --o", "--output\twrite it to DIR, not to ROOT/public\n"},
		{"check ", ":16\n"},                     // only folders
		{"build -o ", ":16\n"},                  // the same
		{"export -o ", "html\nhtm\nepub\n:8\n"}, // these files
		{"version ", ":4\n"},                    // nothing, not even files
	} {
		var stdout, stderr bytes.Buffer
		run(append([]string{"__complete"}, strings.Split(c.line, " ")...), &stdout, &stderr)
		if !strings.Contains(stdout.String(), c.want) {
			t.Errorf("%q: %q, want %q", c.line, stdout.String(), c.want)
		}
	}
}

func TestMan(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	for _, args := range [][]string{{"man"}, {"man"}, {"man", "-o", filepath.Join(dir, "other")}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 0 {
			t.Fatalf("%v: code %d, %s", args, code, stderr.String())
		}
	}
	for _, name := range []string{"man/man1/sheaf.1", "man/man5/sheaf.toml.5", "other/man1/sheaf.1"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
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
	if !strings.HasSuffix(stderr.String(), "2 pages checked, 2 errors\n") {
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
	if !strings.HasSuffix(stderr.String(), "2 pages checked, 1 error\n") {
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
	want := filepath.Join(root, "style.css") + ": style.css is also made by the built-in theme\n1 page checked, 1 error\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestBuildFailureSaysNothingWritten(t *testing.T) {
	root := site(t, map[string]string{
		"index.md": "# Home\n",
		"bad.md":   "# Bad\n\n[x](nope.md)\n",
	})
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", root}, &stdout, &stderr); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	if !strings.HasSuffix(stderr.String(), "no such page\n1 error, nothing written\n") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestTheme(t *testing.T) {
	root := t.TempDir()
	custom := filepath.Join(root, "theme", "custom.css")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"theme", root}, &stdout, &stderr); code != 0 || stdout.String() != "made "+custom+"\n" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	if entries, err := os.ReadDir(filepath.Dir(custom)); err != nil || len(entries) != 1 {
		t.Errorf("theme/ has %v (err %v), want custom.css alone", entries, err)
	}
	if code := run([]string{"theme", root}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "custom.css") {
		t.Errorf("second run: code %d, stderr %q", code, stderr.String())
	}
}

func TestConfig(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"config"}, &stdout, &stderr); code != 0 || stdout.String() != config.Full(nil) {
		t.Errorf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestInit(t *testing.T) {
	root := filepath.Join(t.TempDir(), "my notes")
	in := func(names ...string) string {
		for i, n := range names {
			names[i] = filepath.Join(root, n)
		}
		return strings.Join(names, ", ")
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"init", root}, &stdout, &stderr)
	if want := "made " + in("sheaf.toml", "content/index.md", ".gitignore") + "\n"; code != 0 || stdout.String() != want {
		t.Fatalf("code %d, stdout %q, want %q, stderr %q", code, stdout.String(), want, stderr.String())
	}
	stdout.Reset()
	if code := run([]string{"build", root}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("build: code %d, stderr %q", code, stderr.String())
	}
	page, err := os.ReadFile(filepath.Join(root, "public", "index.html"))
	if err != nil || !strings.Contains(string(page), "my notes") {
		t.Errorf("the home page (%v) lacks the name of the site", err)
	}
	if code := run([]string{"init", root}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "sheaf.toml is there already; nothing made\n") {
		t.Errorf("second run: code %d, stderr %q", code, stderr.String())
	}
}

func TestThemeStyle(t *testing.T) {
	root := t.TempDir()
	style := filepath.Join(root, "theme", "styles", "ocean.css")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"theme", "--style", "ocean", root}, &stdout, &stderr); code != 0 || stdout.String() != "made "+style+", from cards\nTo see it: style = \"ocean\" in sheaf.toml\n" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	if entries, err := os.ReadDir(filepath.Join(root, "theme")); err != nil || len(entries) != 1 {
		t.Errorf("theme/ has %v (err %v), want styles/ alone", entries, err)
	}
	if code := run([]string{"theme", "--style", "sand", "--from", "airy", root}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "sand.css, from airy\n") {
		t.Errorf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"--style", "ocean"}, 1, "ocean.css"},
		{[]string{"--from", "airy"}, 2, "--from needs --style"},
		{[]string{"--style", "a", "--all"}, 2, "--style and --all do not go together"},
		{[]string{"--style", ""}, 2, `"": a style's name has only a-z, 0-9 and -`},
		{[]string{"--style", "a", "--from", "b"}, 2, `"b" is not one of plain, airy, compact, cards`},
	} {
		stderr.Reset()
		if code := run(append(append([]string{"theme"}, c.args...), root), &stdout, &stderr); code != c.code || !strings.Contains(stderr.String(), c.want) {
			t.Errorf("%q: code %d, stderr %q, want %d and %s", c.args, code, stderr.String(), c.code, c.want)
		}
	}
}

func TestThemeAll(t *testing.T) {
	root := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := run([]string{"theme", "--all", root}, &stdout, &stderr); code != 0 {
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
	if code := run([]string{"theme", "--all", root}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "nothing copied") {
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

func TestExport(t *testing.T) {
	root := filepath.Join(t.TempDir(), "notes")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.md"), []byte("# Home\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		code int
		want string // in what it says
		file string
	}{
		{[]string{"export", root}, 0, "1 page exported to " + filepath.Join(root, "notes.html") + " (", "notes.html"},
		{[]string{"export", root, "-o", filepath.Join(root, "a.htm")}, 0, "a.htm", "a.htm"},
		{[]string{"export", "-o", "a.pdf", root}, 2, "must end in .html", ""},
	} {
		var out, problems strings.Builder
		if code := run(c.args, &out, &problems); code != c.code || !strings.Contains(out.String()+problems.String(), c.want) {
			t.Errorf("%v: code %d, %s%s", c.args, code, out.String(), problems.String())
		}
		if c.file != "" {
			if _, err := os.Stat(filepath.Join(root, c.file)); err != nil {
				t.Error(err)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(root, "public")); err == nil {
		t.Error("export made the output folder")
	}
}
