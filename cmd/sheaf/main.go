// Command sheaf builds a static site from a folder of Markdown.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/sobh/sheaf/internal/build"
	"github.com/sobh/sheaf/internal/serve"
	"github.com/sobh/sheaf/internal/theme"
)

const usage = `Usage:
  sheaf build [-o, --output DIR] [ROOT]
                    build the site (default output: ROOT/public)
  sheaf check [ROOT]
                    check links and anchors, write nothing
  sheaf serve [-a, --addr ADDR] [ROOT]
                    build, serve at ADDR (default 127.0.0.1:8080) and
                    rebuild on every change
  sheaf theme [ROOT]
                    copy the built-in theme into ROOT/theme to customise it
  sheaf help        show this help

Flags may come before or after ROOT. -h, --help shows this help.

ROOT is the site's folder (default: the current folder).
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the exit, for tests. It returns the exit code: 0 for
// a clean build, 1 for problems or a failed build, 2 for bad usage.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "build", "check", "serve", "theme":
	default:
		fmt.Fprintf(stderr, "sheaf: unknown command %q\n\n%s", cmd, usage)
		return 2
	}
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	var output string
	if cmd == "build" {
		flags.StringVar(&output, "o", "", "output folder")
		flags.StringVar(&output, "output", "", "output folder")
	}
	addr := "127.0.0.1:8080"
	if cmd == "serve" {
		flags.StringVar(&addr, "a", addr, "address")
		flags.StringVar(&addr, "addr", addr, "address")
	}
	var roots []string
	for {
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprint(stdout, usage)
				return 0
			}
			fmt.Fprintf(stderr, "sheaf: %v\n\n%s", err, usage)
			return 2
		}
		if flags.NArg() == 0 {
			break
		}
		roots = append(roots, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if len(roots) > 1 {
		fmt.Fprintf(stderr, "sheaf: expected at most one ROOT\n\n%s", usage)
		return 2
	}
	root := "."
	if len(roots) == 1 {
		root = roots[0]
	}
	if cmd == "serve" {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			fmt.Fprintf(stderr, "sheaf: %v\n", err)
			return 1
		}
		if !isLoopback(ln.Addr()) {
			fmt.Fprintf(stderr, "sheaf: warning: serving on %s, reachable from other machines\n", ln.Addr())
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := serve.Serve(ctx, ln, root, stderr); err != nil {
			fmt.Fprintf(stderr, "sheaf: %v\n", err)
			return 1
		}
		return 0
	}
	if cmd == "theme" {
		dir := filepath.Join(root, "theme")
		names, err := theme.Export(dir)
		if err != nil {
			fmt.Fprintf(stderr, "sheaf: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "copied %s to %s: %s\n", plural(len(names), "file"), dir, strings.Join(names, ", "))
		return 0
	}
	outDir := output
	if outDir == "" {
		outDir = filepath.Join(root, "public")
	}
	res, err := build.Run(build.Options{Root: root, Out: outDir, Write: cmd == "build"})
	if err != nil {
		fmt.Fprintf(stderr, "sheaf: %v\n", err)
		return 1
	}
	warnings := 0
	for _, p := range res.Problems.Sorted() {
		if p.Warning {
			warnings++
		}
		if p.File != "" {
			p.File = filepath.Join(root, filepath.FromSlash(p.File))
		}
		fmt.Fprintln(stderr, p)
	}
	if res.FailedPages > 0 {
		done := "built"
		if cmd == "check" {
			done = "checked"
		}
		fmt.Fprintf(stderr, "%s failed, %d %s\n", plural(res.FailedPages, "page"), res.Pages-res.FailedPages, done)
		return 1
	}
	if n := res.Problems.Errors(); n > 0 {
		fmt.Fprintf(stderr, "%s found, nothing written\n", plural(n, "error"))
		return 1
	}
	if cmd == "build" {
		fmt.Fprintf(stdout, "%s built in %s", plural(res.Pages, "page"), outDir)
	} else {
		fmt.Fprintf(stdout, "%s checked", plural(res.Pages, "page"))
	}
	if warnings > 0 {
		fmt.Fprintf(stdout, ", %s", plural(warnings, "warning"))
	}
	fmt.Fprintln(stdout)
	return 0
}

// isLoopback reports whether addr only accepts connections from this
// machine. An unspecified address (0.0.0.0, ::) is not loopback.
func isLoopback(addr net.Addr) bool {
	tcp, ok := addr.(*net.TCPAddr)
	return ok && tcp.IP.IsLoopback()
}

// plural formats n with noun, adding an s unless n is 1.
func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
