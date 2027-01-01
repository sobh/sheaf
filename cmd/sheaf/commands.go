package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/sobh/sheaf/internal/build"
	"github.com/sobh/sheaf/internal/config"
	"github.com/sobh/sheaf/internal/man"
	"github.com/sobh/sheaf/internal/report"
	"github.com/sobh/sheaf/internal/scaffold"
	"github.com/sobh/sheaf/internal/serve"
	"github.com/sobh/sheaf/internal/theme"
)

// options is what the command line says.
type options struct {
	root   string
	output string
	addr   string
	all    bool
	style  string // the name of a new one
	from   string // the style that it starts from

	stdout, stderr io.Writer
}

// text is an option with a text, which the help calls by its kind.
type text struct {
	value *string
	kind  string
}

func (t text) Set(s string) error { *t.value = s; return nil }
func (t text) Type() string       { return t.kind }
func (t text) String() string {
	if t.value == nil {
		return ""
	}
	return *t.value
}

// newCommand is sheaf with all its commands, in the order of the help.
func newCommand() *cobra.Command {
	cobra.EnableCommandSorting = false
	o := &options{}
	root := &cobra.Command{
		Use:     "sheaf",
		Short:   "make a website of a folder of Markdown",
		Long:    "sheaf makes a website of a folder of Markdown.\n\nROOT is the folder of the site. Without it: the current folder.",
		Version: version(),
		// run says what is wrong, in its own way
		SilenceErrors:     true,
		SilenceUsage:      true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		PersistentPreRun: func(c *cobra.Command, _ []string) {
			o.stdout, o.stderr = c.OutOrStdout(), c.ErrOrStderr()
		},
	}
	root.SetVersionTemplate("sheaf {{.Version}}\n")

	// onSite is a command that works on a site
	onSite := func(use, short, long string, run func(*options) error) *cobra.Command {
		return &cobra.Command{
			Use: use, Short: short, Long: long + "\n\nROOT is the folder of the site. Without it: the current folder.",
			DisableFlagsInUseLine: true,
			Args:                  cobra.MaximumNArgs(1),
			ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
				if len(args) > 0 {
					return nil, cobra.ShellCompDirectiveNoFileComp
				}
				return nil, cobra.ShellCompDirectiveFilterDirs
			},
			RunE: func(_ *cobra.Command, args []string) error {
				o.root = "."
				if len(args) > 0 {
					o.root = args[0]
				}
				if err := isFolder(o.root); err != nil {
					return err
				}
				return run(o)
			},
		}
	}

	start := &cobra.Command{
		Use: "init [ROOT]", Short: "start a new site",
		Long:                  "Make ROOT a site: a sheaf.toml with every setting explained, a home page if\nthere are no pages yet, and a .gitignore.\n\nWithout ROOT: the current folder. A folder that is not there is made. Files that\nare there stay; a .gitignore gets the lines that it lacks, at its end.",
		DisableFlagsInUseLine: true, Args: cobra.MaximumNArgs(1),
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			if len(args) > 0 {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveFilterDirs
		},
		RunE: func(_ *cobra.Command, args []string) error {
			o.root = "."
			if len(args) > 0 {
				o.root = args[0]
			}
			return initSite(o)
		},
	}

	settings := &cobra.Command{
		Use: "config", Short: "print a sheaf.toml with every setting explained",
		Long:                  "Print a sheaf.toml with every setting explained. All of them are off, so it\nchanges nothing until you take the # before one away.",
		DisableFlagsInUseLine: true, Args: cobra.NoArgs, ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(*cobra.Command, []string) error {
			_, err := io.WriteString(o.stdout, config.Full(nil))
			return err
		},
	}

	build := onSite("build [-o DIR] [ROOT]", "build the site", "Build the site.", buildSite)
	build.Flags().VarP(text{&o.output, "DIR"}, "output", "o", "write it to DIR, not to ROOT/public")
	must(build.MarkFlagDirname("output"))

	serve := onSite("serve [-a ADDR] [ROOT]", "show the site, and build it again on every change",
		"Build the site, serve it, and build it again on every change. Pages that are\nopen in a browser reload themselves.", serveSite)
	o.addr = "127.0.0.1:8080"
	serve.Flags().VarP(text{&o.addr, "ADDR"}, "addr", "a", "serve at ADDR")
	must(serve.RegisterFlagCompletionFunc("addr", cobra.NoFileCompletions))

	check := onSite("check [ROOT]", "look for errors, and write nothing",
		"Look for errors, such as links to pages that are not there, and write nothing.\nDiagrams and equations are not looked at.", check)

	export := onSite("export [-o FILE] [ROOT]", "put the site into one file, or make a book of it",
		"Put the whole site into one file, to send or to read offline.", export)
	export.Flags().VarP(text{&o.output, "FILE"}, "output", "o", "write to FILE, not to ROOT/NAME.html (ROOT's own name);\na web page when it ends in .html, a book when it ends\nin .epub")
	must(export.MarkFlagFilename("output", "html", "htm", "epub"))

	look := onSite("theme [--style NAME [--from BASE] | --all] [ROOT]", "start a look of your own",
		"Make ROOT/theme/custom.css, for changes to the look that count for every style.", makeTheme)
	look.Flags().Var(text{&o.style, "NAME"}, "style", "make the style ROOT/theme/styles/NAME.css instead,\nwith comments on all that a style can change")
	o.from = theme.DefaultBase
	look.Flags().Var(text{&o.from, "BASE"}, "from", "the style of sheaf that it starts from: plain, airy,\ncompact, or cards")
	look.Flags().BoolVar(&o.all, "all", false, "copy every file of the theme instead")
	must(look.RegisterFlagCompletionFunc("style", cobra.NoFileCompletions))
	must(look.RegisterFlagCompletionFunc("from", cobra.FixedCompletions(theme.Styles, cobra.ShellCompDirectiveNoFileComp)))
	look.PreRunE = func(c *cobra.Command, _ []string) error {
		style := c.Flags().Changed("style")
		switch {
		case style && o.all:
			return errUsage{errors.New("--style and --all do not go together")}
		case style:
			if err := theme.CheckNewStyle(o.style, o.from); err != nil {
				return errUsage{err}
			}
		case c.Flags().Changed("from"):
			return errUsage{errors.New("--from needs --style, the name of the new style")}
		}
		return nil
	}

	man := &cobra.Command{
		Use: "man [-o DIR]", Short: "install the manual pages", Long: "Install the manual pages sheaf(1) and sheaf.toml(5).",
		DisableFlagsInUseLine: true, Args: cobra.NoArgs, ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(*cobra.Command, []string) error { return installMan(o) },
	}
	man.Flags().VarP(text{&o.output, "DIR"}, "output", "o", "write to man1 and man5 in DIR, not in ~/.local/share/man")
	must(man.MarkFlagDirname("output"))

	shells := []string{"bash", "zsh", "fish"}
	completion := &cobra.Command{
		Use: "completion bash|zsh|fish", Short: "print the completions for a shell",
		Long:                  "Print a script that lets a shell complete the commands and options of sheaf.",
		DisableFlagsInUseLine: true, Args: cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs), ValidArgs: shells,
		RunE: func(_ *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(o.stdout, true)
			case "zsh":
				return root.GenZshCompletion(o.stdout)
			default:
				return root.GenFishCompletion(o.stdout, true)
			}
		},
	}

	show := &cobra.Command{
		Use: "version", Short: "show the version", Long: "Show the version of sheaf.",
		DisableFlagsInUseLine: true, Args: cobra.NoArgs, ValidArgsFunction: cobra.NoFileCompletions,
		Run: func(*cobra.Command, []string) { fmt.Fprintln(o.stdout, "sheaf", root.Version) },
	}

	// Cobra's own says nothing wrong about a command that is not there
	help := &cobra.Command{
		Use: "help [COMMAND]", Short: "show this, or the help of a command", Long: "Show all commands, or the help of COMMAND.",
		DisableFlagsInUseLine: true, Args: cobra.MaximumNArgs(1),
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			var names []string
			for _, c := range root.Commands() {
				if len(args) == 0 {
					names = append(names, cobra.CompletionWithDesc(c.Name(), c.Short))
				}
			}
			return names, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return root.Help()
			}
			for _, c := range root.Commands() {
				if c.Name() == args[0] {
					c.InitDefaultHelpFlag() // as with --help
					return c.Help()
				}
			}
			return errUsage{fmt.Errorf("unknown command %q", args[0])}
		},
	}
	root.SetHelpCommand(help)
	root.AddCommand(start, settings, build, serve, check, export, look, man, completion, show, help)
	root.InitDefaultHelpFlag() // now, so that each way to the help shows the same
	root.InitDefaultVersionFlag()
	return root
}

// must is for what fails only when the code is wrong.
func must(err error) {
	if err != nil {
		panic(err)
	}
}

func version() string {
	v := "(unknown)"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		v = info.Main.Version
	}
	return v
}

func buildSite(o *options) error {
	dir := o.output
	if dir == "" {
		dir = filepath.Join(o.root, "public")
	}
	return o.build(build.Options{Out: dir, Write: true}, func(pages string, _ *build.Result) string {
		return pages + " built in " + dir
	})
}

func check(o *options) error {
	return o.build(build.Options{Out: filepath.Join(o.root, "public")}, func(pages string, _ *build.Result) string {
		return pages + " checked"
	})
}

func export(o *options) error {
	file, err := exportFile(o.output, o.root)
	if err != nil {
		return err
	}
	return o.build(build.Options{Single: file, Write: true}, func(pages string, res *build.Result) string {
		var made []string
		for _, name := range res.Files {
			if info, err := os.Stat(name); err == nil {
				name += " (" + report.Size(info.Size()) + ")"
			}
			made = append(made, name)
		}
		return pages + " exported to " + strings.Join(made, " and ")
	})
}

// build runs a build and reports its problems, and what it did in the words of
// done.
func (o *options) build(opt build.Options, done func(pages string, res *build.Result) string) error {
	opt.Root = o.root
	res, err := build.Run(opt)
	if err != nil {
		return err
	}
	pages := report.Plural(res.Pages, "page")
	warnings := ""
	if n := report.Problems(o.stderr, o.root, &res.Problems); n > 0 {
		warnings = ", " + report.Plural(n, "warning")
	}
	if n := res.Problems.Errors(); n > 0 {
		errs := report.Plural(n, "error") + warnings
		if opt.Write {
			fmt.Fprintln(o.stderr, errs+", nothing written")
		} else {
			fmt.Fprintln(o.stderr, done(pages, res)+", "+errs)
		}
		return errReported
	}
	fmt.Fprintln(o.stdout, done(pages, res)+warnings)
	return nil
}

// exportFile is the file that export writes: output, or else one in root with the
// name of root.
func exportFile(output, root string) (string, error) {
	if output != "" {
		switch strings.ToLower(filepath.Ext(output)) {
		case ".html", ".htm", ".epub":
			return output, nil
		}
		return "", errUsage{fmt.Errorf("%s: the name must end in .html or .epub", output)}
	}
	full, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	name := filepath.Base(full)
	if name == string(filepath.Separator) {
		name = "site"
	}
	return filepath.Join(root, name+".html"), nil
}

func serveSite(o *options) error {
	ln, err := net.Listen("tcp", o.addr)
	if err != nil {
		return err
	}
	if !isLoopback(ln.Addr()) {
		fmt.Fprintf(o.stderr, "sheaf: warning: serving on %s, reachable from other machines\n", ln.Addr())
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve.Serve(ctx, ln, o.root, o.stderr)
}

// isLoopback reports whether addr only accepts connections from this
// machine. An unspecified address (0.0.0.0, ::) is not loopback.
func isLoopback(addr net.Addr) bool {
	tcp, ok := addr.(*net.TCPAddr)
	return ok && tcp.IP.IsLoopback()
}

func initSite(o *options) error {
	made, err := scaffold.Site(o.root)
	if len(made.Files) > 0 { // also when it stopped half-way
		paths := make([]string, len(made.Files))
		for i, f := range made.Files {
			paths[i] = filepath.Join(o.root, f)
		}
		fmt.Fprintf(o.stdout, "made %s\n", strings.Join(paths, ", "))
	}
	if len(made.Ignored) > 0 {
		fmt.Fprintf(o.stdout, "added %s to %s\n", strings.Join(made.Ignored, " and "), filepath.Join(o.root, ".gitignore"))
	}
	return err
}

func makeTheme(o *options) error {
	dir := filepath.Join(o.root, "theme")
	if o.style != "" {
		file, err := theme.NewStyle(dir, o.style, o.from)
		if err != nil {
			return err
		}
		fmt.Fprintf(o.stdout, "made %s, from %s\nTo see it: style = %q in %s\n", file, o.from, o.style, config.File)
		return nil
	}
	if !o.all {
		if err := theme.Start(dir); err != nil {
			return err
		}
		fmt.Fprintf(o.stdout, "made %s\n", filepath.Join(dir, "custom.css"))
		return nil
	}
	names, err := theme.Export(dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(o.stdout, "copied %s to %s: %s\n", report.Plural(len(names), "file"), dir, strings.Join(names, ", "))
	return nil
}

func installMan(o *options) error {
	dir := o.output
	if dir == "" {
		var err error
		if dir, err = man.Dir(); err != nil {
			return err
		}
	}
	paths, err := man.Install(dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(o.stdout, "installed %s\n", strings.Join(paths, " and "))
	return nil
}
