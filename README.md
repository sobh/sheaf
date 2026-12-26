# 🌾 sheaf

A minimal static site generator for plain Markdown: a Zettelkasten, project
docs or a personal site become a three-pane site (header, left nav, content,
right nav) of semantic HTML that works with JavaScript off.

- 📁 Folders are the structure; the left nav, header sections, breadcrumbs
  and previous/next links come from them.
- 🔗 Every link and anchor is checked; `foo.md`, `/root/path` and `./dir/`
  links all work, and your Markdown still reads right on GitHub.
- 🚫 No JavaScript needed: highlighting and diagrams are made at build time,
  the phone menu is a native popover. One optional script remembers the
  sidebar width and loads search.
- 🎨 Colours come from one file of tokens, so a palette restyles a site.

## 📦 Install

```sh
go install github.com/sobh/sheaf/cmd/sheaf@latest
```

Go 1.25 or later. Optional: [`mmdc`](https://github.com/mermaid-js/mermaid-cli)
for diagrams and [Pagefind](https://pagefind.app) for search.

## 🚀 Use

```sh
sheaf build ~/notes              # writes ~/notes/public
sheaf build -o /tmp/site ~/notes
sheaf check ~/notes              # links and anchors, writes nothing
sheaf serve ~/notes              # http://127.0.0.1:8080, rebuilds on save
sheaf theme ~/notes              # copies the built-in theme into theme/
```

`sheaf check` and `sheaf build` print problems as `file:line: message` and
exit 1 when there are errors; a failed build never touches the previous
output. Add `public/` and `.sheaf/` to your site's `.gitignore`.

## 📄 Pages

Every `.md` file is a page; `index.md` is its folder's page and the root
`index.md` is the home page. Hidden folders, `node_modules`, `theme/`,
`static/` and drafts are skipped. Files a page links to (images, scripts)
are copied; `static/` is copied as it is.

Front matter is optional:

```yaml
---
title: Arch Linux install   # else the first # heading, else the file name
nav: Arch                   # shorter label for the left nav
order: 2                    # position among its siblings
description: Notes on …     # else the first paragraph
tags: [linux, os]           # or one tag: tags: linux
draft: true                 # skip the page
---
```

> [!TIP]
> Tags on a folder's `index.md` apply to every page under it. Tag pages are
> written to `tags/<tag>.html`, with all tags on `tags.html`.

GFM works as on GitHub, callouts (`> [!NOTE]`) included, and heading IDs
match GitHub's, so `#anchors` written for GitHub keep working.

## ⚙️ sheaf.toml

All keys are optional; an unknown key is an error.

```toml
title = "Notes"                         # default: home page title, or folder
url = "https://sobh.github.io/notes/"   # canonical links, Open Graph, sitemap
sections = ["software", "trading"]      # header order; the rest follow
exclude = ["lists/software/scripts"]    # globs from the root
search = "pagefind"                     # a search box (see below)

[mermaid]
command = "mmdc"                        # "" turns diagrams off
```

With `url` set, sheaf writes `sitemap.xml`, and `robots.txt` when the site is
at the host root. A file of the same name in `static/` replaces either.

## 🔍 Search

The A–Z page (`a-z.html`) lists every page and its headings; it works with
JavaScript off. For a search box, set `search = "pagefind"` and index the
build:

```sh
sheaf build ~/notes && pagefind --site ~/notes/public
```

## 📊 Diagrams

` ```mermaid ` blocks become inline SVG at build time with `mmdc`, cached in
`.sheaf/cache/`. Without `mmdc`, or when a diagram fails, the block stays
code and sheaf warns.

## 🎨 Themes

`sheaf theme` copies the built-in files into `theme/`; any file there
replaces the built-in one of the same name.

| File | What |
| --- | --- |
| `page.html` | the page template (Go `html/template`) |
| `colors.css` | colour tokens only, light and dark |
| `style.css` | layout and type, colours only from tokens |
| `highlight.css` | syntax colours from the `--syn-*` tokens |
| `sheaf.js` | the optional script |

> [!NOTE]
> `page.html`'s two `theme-color` values must match `--bg` in `colors.css`;
> change them together.

## 🛠️ Development

```sh
go test ./...
go test ./internal/build -run TestGolden -update   # accept new output
```

The design is in
[docs/superpowers/specs/2026-12-25-sheaf-design.md](docs/superpowers/specs/2026-12-25-sheaf-design.md).
