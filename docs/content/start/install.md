---
order: 1
tags:
  - installation
  - setup
  - update
  - linux
  - openbsd
  - go
  - man-pages
  - shell-completion
  - zsh
  - bash
  - fish
---

# 📦 Install

sheaf is one program, with its themes inside. Download it, or build it with Go.

## ⬇️ Download

Each [release](https://github.com/sobh/sheaf/releases) has it for Linux and
OpenBSD, on `amd64` and `arm64`. On Linux:

```sh
file=sheaf-linux-amd64
url=https://github.com/sobh/sheaf/releases/latest/download
curl -fLO "$url/$file" -fLO "$url/SHA256SUMS"
grep " $file\$" SHA256SUMS | sha256sum -c
mkdir -p ~/.local/bin
install -m 755 "$file" ~/.local/bin/sheaf
```

`~/.local/bin` must be on your `PATH`.

## 🐹 With Go

With Go 1.25 or later, the newest release:

```sh
go install github.com/sobh/sheaf/cmd/sheaf@latest
```

Or from a checkout of the repository:

```sh
go install ./cmd/sheaf
```

This puts `sheaf` in `~/go/bin`, or in `$(go env GOPATH)/bin` if you changed
that. The folder must be on your `PATH`. Check it:

```sh
sheaf version
```

> [!NOTE]
> After you change or update sheaf's code, run `go install` again. A message
> such as `unknown key "content"` for a setting that is in these pages means
> that the installed sheaf is older than they are.

## 📘 Manual pages

```sh
sheaf man
```

Then `man sheaf` shows the commands, and `man sheaf.toml` the settings. Run it again
after an update.

The pages go to `~/.local/share/man`. If `man` does not find them there, as on
OpenBSD, add that folder in your shell's startup file. The colon at the end keeps
the usual folders:

```sh
export MANPATH="$HOME/.local/share/man:"
```

For all users, install them as root with `sheaf man -o /usr/local/share/man`, or
`/usr/local/man` on OpenBSD.

## ⚡ Completion

With this, the Tab key completes commands, options, folders, and the files that
`export -o` can make. Start a new shell after it:

```sh tab="zsh"
# In a folder of your fpath, before compinit runs:
sheaf completion zsh > ~/.config/zsh/completions/_sheaf
```

```sh tab="bash"
# Needs the package bash-completion:
mkdir -p ~/.local/share/bash-completion/completions
sheaf completion bash > ~/.local/share/bash-completion/completions/sheaf
```

```sh tab="fish"
mkdir -p ~/.config/fish/completions
sheaf completion fish > ~/.config/fish/completions/sheaf.fish
```

```sh tab="ksh of OpenBSD"
# In ~/.kshrc; it knows the names of the commands only:
set -A complete_sheaf_1 -- build serve check export theme man completion version help
```

Run it again after an update that has new commands.

## 🧰 Optional programs

| Program                                                | For                                        |
| ------------------------------------------------------ | ------------------------------------------ |
| [`mmdc`](https://github.com/mermaid-js/mermaid-cli)    | [Mermaid diagrams](../writing/diagrams.md) |
| [`pandoc`](https://pandoc.org)                         | [Mathematics](../writing/mathematics.md)   |
| [`pagefind`](https://pagefind.app)                     | [Search](../publish/search.md) on very large sites |

sheaf works without them. Diagrams and equations then stay as code, with a
warning.

## 💻 Systems

sheaf is made for Linux and OpenBSD. Its tests run on Linux, and each change is
also compiled for OpenBSD.
