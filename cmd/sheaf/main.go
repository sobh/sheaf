// Command sheaf builds a static site from a folder of Markdown.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/sobh/sheaf/internal/build"
)

const usage = `Usage:
  sheaf build [-o DIR] [ROOT]   build the site (default output: ROOT/public)
  sheaf check [ROOT]            check links and anchors, write nothing
  sheaf help                    show this help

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
	case "build", "check":
	default:
		fmt.Fprintf(stderr, "sheaf: unknown command %q\n\n%s", cmd, usage)
		return 2
	}
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("o", "", "output folder")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() > 1 {
		fmt.Fprintf(stderr, "sheaf: expected at most one ROOT\n\n%s", usage)
		return 2
	}
	root := "."
	if flags.NArg() == 1 {
		root = flags.Arg(0)
	}
	if *out == "" {
		*out = root + string(os.PathSeparator) + "public"
	}
	res, err := build.Run(build.Options{Root: root, Out: *out, Write: cmd == "build"})
	if err != nil {
		fmt.Fprintf(stderr, "sheaf: %v\n", err)
		return 1
	}
	for _, p := range res.Problems.Sorted() {
		fmt.Fprintln(stderr, p)
	}
	failed := res.Problems.FailedFiles()
	if failed > 0 {
		fmt.Fprintf(stderr, "%d pages failed, %d built\n", failed, res.Pages-failed)
		return 1
	}
	if cmd == "build" {
		fmt.Fprintf(stdout, "%d pages built in %s\n", res.Pages, *out)
	} else {
		fmt.Fprintf(stdout, "%d pages checked\n", res.Pages)
	}
	return 0
}
