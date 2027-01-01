---
order: 1
tags: [init, config, commands, cli, terminal, options, flags, build, serve, check, export]
---

# ⌨️ Commands

`ROOT` is the folder of the site, where `sheaf.toml` is. Without it, sheaf uses
the current folder. Options can stand before or after it.

## 🌱 init

```sh
sheaf init [ROOT]
```

Make `ROOT` a site. A folder that is not there is made.

```text
ROOT/
├── sheaf.toml          # every setting, explained
├── .gitignore          # leaves public/ and .sheaf/ out of Git
└── content/
    └── index.md        # the home page
```

- **A folder with notes keeps them.** When it has Markdown already, sheaf makes
  no home page, and the pages stay where they are. A `README.md` at the top alone
  does not count: it is that of the project.
- **No file is written over.** If `sheaf.toml` is there, sheaf stops and makes
  nothing. A `.gitignore` that is there keeps its lines, and gets those that it
  lacks at its end, below a comment.
- It does not run `git init`.

## 🧾 config

```sh
sheaf config
```

Print a `sheaf.toml` with [every setting](configuration.md) explained, the same
as `init` makes. To put it into a site that has none:

```sh
sheaf config > sheaf.toml
```

> [!WARNING]
> `>` is of the shell, and writes over a `sheaf.toml` that is there.

All settings in it are off, so it changes nothing. Take the `#` right before one
away to use it:

```toml
# Numbers beside the lines of code, where the language is named.
# Without it: true.
#line-numbers = true
```

## 🔨 build

```sh
sheaf build [-o DIR] [ROOT]
```

Build the site into `ROOT/public`, or into `DIR`.

| Option               | Meaning                 |
| -------------------- | ----------------------- |
| `-o`, `--output DIR` | Write the site to `DIR` |

## 📦 export

```sh
sheaf export [-o FILE] [ROOT]
```

Put the whole site into [one HTML file](../publish/one-file.md), `ROOT/NAME.html`
with the name of the folder `ROOT`, or into `FILE`. When the name of `FILE` ends in
`.epub`, it is [a book](../publish/book.md).

| Option                | Meaning                                                    |
| --------------------- | ---------------------------------------------------------- |
| `-o`, `--output FILE` | Write to `FILE`, whose name must end in `.html` or `.epub` |

## ✅ check

```sh
sheaf check [ROOT]
```

Report every problem that a build would, except those of diagrams and equations.
Write nothing.

## 📡 serve

```sh
sheaf serve [-a ADDR] [ROOT]
```

Build the site, serve it, and build it again whenever a file changes.

| Option              | Meaning                                       |
| ------------------- | --------------------------------------------- |
| `-a`, `--addr ADDR` | Serve at `ADDR`; otherwise `127.0.0.1:8080`   |

- **Pages reload themselves** when they change, or when the look or a picture
  does. A change to another page does not disturb them. Pages in a hidden tab
  catch up when you open it.
- **With errors, the last good build stays.** The errors are in the terminal. An
  error in `sheaf.toml` at the start ends the command.
- **Only this machine** can open the site. To let others in, give another
  address, such as `-a 0.0.0.0:8080`; sheaf warns you that they can.
- It builds into `.sheaf/serve`, and does not touch `public/`.
- It does not see changes outside `ROOT`, such as the target of a symbolic link.
  Save a file in the site to build again.

> [!NOTE]
> On OpenBSD and macOS, watching uses one open file for each file of the site.
> For a large site, run `ulimit -n 4096` first.

## 🎨 theme

```sh
sheaf theme [--style NAME [--from BASE] | --all] [ROOT]
```

Make `ROOT/theme/custom.css`, to [change a few things](../look/custom-css.md).

| Option  | Meaning                                                                    |
| ------- | -------------------------------------------------------------------------- |
| `--style NAME` | Make a [style of your own](../look/own-style.md), `ROOT/theme/styles/NAME.css`, instead |
| `--from BASE` | The style that it starts from: `plain`, `airy`, `compact`, or `cards`; without it, `cards` |
| `--all` | Copy all [files of the theme](../look/theme-files.md) instead               |

It never writes over a file.

## 📘 man

```sh
sheaf man [-o DIR]
```

Install [the manual pages](../start/install.md#-manual-pages) `sheaf(1)` and
`sheaf.toml(5)`.

| Option               | Meaning                                                          |
| -------------------- | ---------------------------------------------------------------- |
| `-o`, `--output DIR` | Write to `man1/` and `man5/` in `DIR`, not in `~/.local/share/man` |

## ⚡ completion

```sh
sheaf completion bash|zsh|fish
```

Print a script for [completion in your shell](../start/install.md#-completion).

## 🏷️ version

`sheaf version` or `--version` shows the version. A sheaf from a checkout has the
date and the commit in it.

## ❓ help

`sheaf help`, `-h`, or `--help` shows all commands. `sheaf help build` or
`sheaf build --help` shows the options of one.

## 📤 What a command says

What it did goes to the standard output, in one line. Problems go to the standard
error, [one on each line](messages.md), with a count at the end:

```text
content/index.md:3: link to arch.md: no such page
1 error, nothing written
```

With an error in any page, `build` and `export` write nothing, and what was there
before stays.

## 🔢 Exit codes

| Code | Meaning                                        |
| ---- | ---------------------------------------------- |
| 0    | Done; there may be warnings                    |
| 1    | Errors in the site, or the command failed      |
| 2    | A mistake on the command line                  |
