// Command sheaf builds a static site from a folder of Markdown.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// errReported is the error of a command that has said what is wrong itself.
var errReported = errors.New("reported")

// errUsage wraps a mistake on the command line that a command finds.
type errUsage struct{ error }

// run is main without the exit, for tests. It returns the exit code: 0 when it
// is done, 1 for errors in the site or a command that failed, 2 for bad usage.
func run(args []string, stdout, stderr io.Writer) int {
	root := newCommand()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	if len(args) == 0 {
		root.SetOut(stderr)
		_ = root.Help()
		return 2
	}
	// An error before a command runs is one in how it was called
	started := false
	before := root.PersistentPreRun
	root.PersistentPreRun = func(c *cobra.Command, args []string) {
		started = true
		before(c, args)
	}
	c, err := root.ExecuteC()
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errReported):
		return 1
	}
	fmt.Fprintf(stderr, "sheaf: %v\n", err)
	if started && !errors.As(err, new(errUsage)) {
		return 1
	}
	fmt.Fprintf(stderr, "Try: %s --help\n", c.CommandPath())
	return 2
}

func isFolder(name string) error {
	info, err := os.Stat(name)
	if errors.Is(err, os.ErrNotExist) || err == nil && !info.IsDir() {
		return fmt.Errorf("%s: no such folder", name)
	}
	return err
}
