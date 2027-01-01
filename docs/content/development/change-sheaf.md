---
order: 2
tags: [contributing, testing, go, golden-files]
---

# 🧪 Change sheaf

```sh
go test ./...
go vet ./...
gofmt -l cmd internal    # prints nothing when all is well
```

Write the test first, and see it fail.

## 🌐 Whole sites as tests

`internal/build/testdata` has three small sites, and the output that each must
give. When you change the output on purpose, accept it:

```sh
go test ./internal/build -run TestGolden -update
git diff internal/build/testdata
```

```text
internal/build/testdata/
├── site/               # notes, and what they must give:
├── golden/
├── docs/               # documentation
├── golden-docs/
├── single/             # one folder without sections
├── golden-single/
└── broken/             # a site with mistakes, for the messages
```

Read the difference before you keep it.

## 🔬 Other tests

- **Each package** has tests of its own, mostly tables of cases.
- **The finished pages** are read again: links inside the site lead somewhere, and
  no ID is there twice.
- **Diagrams** are tested with a small script in the place of `mmdc`, so no
  browser is needed.
- **The documentation** is compared with the code: commands, settings, and the
  names and parts for CSS.

GitHub also runs the tests with `-race`, and builds for OpenBSD. To do the same:

```sh
go test -race ./...
GOOS=openbsd go vet ./...
GOOS=openbsd go build ./...
```

Before a release, run `sheaf check` on a few real sites.

## 📦 Libraries

| Library                            | For                          |
| ---------------------------------- | ---------------------------- |
| `yuin/goldmark`                    | Markdown                     |
| `alecthomas/chroma`, `yuin/goldmark-highlighting` | The colours of code |
| `BurntSushi/toml`                  | `sheaf.toml`                 |
| `gopkg.in/yaml.v3`                 | Front matter                 |
| `fsnotify/fsnotify`                | `sheaf serve`                |
| `spf13/cobra`                      | Commands, help, completion   |
| `golang.org/x/net/html`            | Exports, and reading pages in tests |

## 📏 Keep to

- **Sizes** in the theme are in relative units, never `px`.
- **Colours** come only from `colors.css`, which is the export of a palette and
  is not edited by hand.
- **Scripts** are optional. Every page must read well without them.
- **Messages** name the file, and the line when there is one.
- **New dependencies** need a good reason.

> [!WARNING]
> No private notes or company documents go into the repository, also not as test
> data. Make up pages with the same shape.

## 📚 These pages

They are in `docs/`, and built with sheaf:

```text
docs/
├── sheaf.toml
└── content/            # the pages
    └── ar/             # the same in Arabic
```

```sh
sheaf serve docs
```

When you change what sheaf does, change them in the same commit, in both
languages. `go test` also checks them, and fails on a broken link, or when one
language has more headings or blocks of code than the other.
