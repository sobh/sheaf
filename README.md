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
  widths of the bars, filters the tags, and loads search. "No
  JavaScript" means the theme needs none; raw HTML in your own Markdown passes through as written.
- 🎨 Colours come from one file of tokens, so a palette restyles a site.

📖 The full documentation is in [docs/content](docs/content/index.md), also
[in Arabic](docs/content/ar/index.md), and is a sheaf site itself:
`sheaf serve docs`.

## 📦 Install

```sh
go install github.com/sobh/sheaf/cmd/sheaf@latest
```

Go 1.25 or later. Or, without Go, download the program for Linux or OpenBSD from
the [releases](https://github.com/sobh/sheaf/releases). Optional: [`mmdc`](https://github.com/mermaid-js/mermaid-cli)
for diagrams, [pandoc](https://pandoc.org) for mathematics, and
[Pagefind](https://pagefind.app) for search on very large sites.

## 🚀 Use

```sh
sheaf init ~/notes               # makes sheaf.toml, a home page, .gitignore
sheaf config                     # prints a sheaf.toml with all settings
sheaf build ~/notes              # writes ~/notes/public
sheaf build -o /tmp/site ~/notes
sheaf export ~/notes             # the whole site in one file, ~/notes/notes.html
sheaf export -o notes.epub ~/notes   # the same as a book, for a Kindle
sheaf check ~/notes              # everything a build checks, writes nothing
sheaf serve ~/notes              # http://127.0.0.1:8080, rebuilds on save
sheaf serve -a 127.0.0.1:9000 ~/notes
sheaf theme ~/notes              # makes theme/custom.css, for your changes
sheaf man                        # installs sheaf(1) and sheaf.toml(5)
```

`sheaf check` and `sheaf build` print problems as `file:line: message` and
exit 1 when there are errors; a failed build never touches the previous
output. `public/` and `.sheaf/` belong in your site's `.gitignore`;
`sheaf init` puts them there. It writes over nothing: a `.gitignore` only gets
the lines that it lacks, and notes that are there stay as they are.

`sheaf check` reports everything a build checks except diagrams: front
matter, links, anchors, output clashes and templates. It writes nothing,
and does not render diagrams.

### On GitHub

`sobh/sheaf` is also an action, which builds a site for GitHub Pages:

```yaml
- uses: actions/checkout@v5
- uses: sobh/sheaf@v0
  with:
    path: docs # where sheaf.toml is; default: the top of the repository
```

The [whole workflow](docs/content/publish/git-hosts.md) has a second job, which
publishes what this one built.

### Serve

`sheaf serve -a, --addr ADDR` sets the address (default `127.0.0.1:8080`,
this machine only). Serve builds into `.sheaf/serve`, rebuilds when a file
changes, and keeps serving the last good build when a rebuild has errors.
An open page reloads itself when it, or the theme or a picture, has changed.
The script for that is only in what serve sends, never in a built site.
Hidden paths and folders without an `index.html` are not served. Binding a
non-loopback address prints a warning, as the site is then reachable from
other machines.

- Serve has no Pagefind index, so its search box removes itself.
- Serve does not see edits to files outside the root, such as the target of
  a symlinked theme file. Save a file in the site to rebuild.
- A rebuild that renders new diagrams holds requests until it is done.

> [!NOTE]
> On OpenBSD and macOS the watcher uses one file descriptor per watched
> file, so a big site can hit the open files limit. Raise it with
> `ulimit -n 4096` before `sheaf serve`.

> [!WARNING]
> `sheaf build` runs the `[mermaid] command` from `sheaf.toml`, so only
> build sites you trust.

## 📄 Pages

Every `.md` file is a page; `index.md` is its folder's page and the root
`index.md` is the home page. In a folder without one, `README.md` is. Hidden folders, `node_modules`, `theme/`,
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
language: ar                # when it is not that of the site
separator: true             # a line above it in its section's dropdown
layout: landing             # a large title, a line, and buttons; no page tree
buttons:                    # those of a landing page; the line is description
  - title: Get started
    url: start/index.md
---
```

> [!TIP]
> Tags on a folder's `index.md` apply to every page under it. Tag pages are
> written to `tags/<tag>.html`, with all tags on `tags.html`, when `sheaf.toml`
> has `tags = true`.

GFM works as on GitHub, callouts (`> [!NOTE]`) included, and heading IDs
match GitHub's, so `#anchors` written for GitHub keep working.

## ⚙️ sheaf.toml

All keys are optional; an unknown key is an error.

```toml
title = "Notes"                         # default: home page title, or folder
language = "en"                         # or "ar", right to left, or your own (see the docs)
content = "content"                     # the pages' folder (see below)
url = "https://sobh.github.io/notes/"   # canonical links, Open Graph, sitemap
sections = ["software", "trading"]      # header order; the rest follow
dropdown-levels = 1                     # below each section in the header; 0 for none
line-numbers = true                     # beside the lines of code; false for none
pages-index = true                      # the A–Z page and its button; false for none
tags = true                             # show the tags of the pages; default: false
exclude = ["lists/software/scripts"]    # globs from the root
search = "built-in"                     # or "pagefind", or "" for none (see below)
style = "cards"                         # or "plain", "airy", "compact", or your own
temperature = "neutral"                 # the greys: cold, cool, neutral, warm, hot
switches = ["mode", "temperature", "style"]   # what readers can change; default: none
styles = ["cards", "plain"]             # those to choose from; default: all, yours too
temperatures = ["cool", "warm"]         # the same for those; default: all five
settings-button = true                  # one button for those and the languages; default: false
icon-order = ["switches", "search"]     # the icons that come first in the top bar; default: search, links, …

[[translations]]                        # other languages: page.ar.md or ar/page.md is page.md in Arabic
language = "ar"
title = "ملاحظات"                       # default: the same title

[[links]]                               # your own in the top bar; any number
title = "GitHub"
url = "https://github.com/me/notes"
icon = "github"                         # or another name, or a picture in static/; omit → the title
                                        # [[links.menu]] in the place of url: several links behind the icon
new-tab = true                          # open it in a new tab; default: false

[mermaid]
command = "mmdc"                        # "" turns diagrams off

[math]
command = "pandoc"                      # "" turns mathematics off
```

With `content` set, only the pages are in that folder, and the rest stays
beside it:

```text
site/
├── sheaf.toml
├── content/    # the Markdown
├── static/     # images and other files, copied to the top of the site
├── theme/      # optional
└── public/     # the output
```

A link finds a file in `static/` as if it were in `content/`: the picture
`static/images/hill.svg` is `/images/hill.svg`. `exclude` and `sections` count
from `content/`.

With `url` set, sheaf writes `sitemap.xml`, and `robots.txt` when the site is
at the host root. A file of the same name in `static/` replaces either.

## 🔍 Search

Every site has a full-text search: the magnifying glass in the header, `/`, or
Ctrl+K. Results lead to the right heading, and a word with a typing mistake finds
the words most like it. The index, `search-index.js`, comes
with each build, also in `sheaf serve`, and a browser fetches it only when a
reader opens the search. The A–Z page (`a-z.html`) lists every page and its
second-level headings; it works with JavaScript off.

`search = ""` turns the search off. For a very large site, set
`search = "pagefind"` and index the build:

```sh
sheaf build ~/notes && pagefind --site ~/notes/public
```

> [!NOTE]
> Pagefind's search UI needs `'wasm-unsafe-eval'` in `script-src` under a
> Content-Security-Policy.

## 📊 Diagrams

` ```mermaid ` blocks become inline SVG at build time with `mmdc`, cached in
`.sheaf/cache/` (safe to delete; it is rebuilt on the next build). Without
`mmdc`, or when a diagram fails, the block stays code and sheaf warns.

Dark mode turns their colours round. A button opens a diagram over the whole
window, to zoom and to move it.

## 💻 Code

````markdown
```sh tab="Arch" filename="setup.sh"
````

`filename` shows the name of a file above the code. Blocks with a `tab` that
follow each other become tabs, and a choice counts for every set of the site.

## 🧮 Mathematics

`$x$` in a sentence, and `$$` or a ` ```math ` block for one on its own line,
become MathML at build time with `pandoc`, cached in `.sheaf/cache/`. Browsers
show it without JavaScript. Prices such as $5 stay text. Without `pandoc`, or
when an equation fails, it stays code and sheaf warns. Sites with equations also
get three fonts, Latin Modern Math, STIX Two Math, and Libertinus Math, and
`--font-math` in `custom.css` chooses one. Their licences are
[beside them](internal/theme/files/fonts/). A button copies the TeX of an
equation on its own line.

## 🎨 Themes

`style` and `temperature` set the look. `switches` shows readers a button for
each one they may change: light or dark `mode`, `temperature`, and `style`.
Pointing at a button shows its choices, and a press takes the next one. Their
browser remembers it. `settings-button` puts them all, and the languages, behind
one button, and `styles` and `temperatures` say which ones are there to choose.
The buttons need JavaScript, and a site without `switches` gets no script for
them.

There are three ways to make the look your own, from the least work to the
most. All of them are files in `theme/`, next to `sheaf.toml`.

**Change a few things.** `sheaf theme` makes `theme/custom.css`, with the usual
settings ready in comments. It wins over sheaf's own rules, whichever style the
page has:

```css
:root {
	--text-width: 105ch;
	--accent-fg: light-dark(#0057b7, #8ec5ff); /* in light mode, in dark mode */
}
```

Icons are names too: `--icon-tags: url("images/bookmark.svg")`.

Fonts go in `static/fonts/`, and are named in `custom.css` with `@font-face` and
`url("fonts/my-font.woff2")`.

**Add a style.** `theme/styles/ocean.css` is the style `ocean`: choose it with
`style = "ocean"`, and it joins the built-in ones in the readers' menu. It is
ordinary CSS over the common layout in `style.css`, and applies only while the
page has that style. A file named after a built-in style replaces it.
`sheaf theme --style ocean` makes that file: it looks like `cards`, or like the
style after `--from`, and its comments explain every rule, name, and part.

- Write `:root` for the page as a whole, not `html`.
- `@import` does not work in a style; sheaf says so when it finds one.
- For a large style, use a folder: sheaf joins all the CSS in
  `theme/styles/ocean/`, by path, and copies its pictures and fonts. An address
  in `url(…)` counts from its own file.

**Replace whole files.** A file in `theme/` replaces the built-in one of the
same name, and no longer gets sheaf's updates. `sheaf theme --all` copies them
all to start from. Other files in `theme/` are copied to the output as they are.

`sheaf theme` never overwrites: if a file it would make already exists, it
refuses and makes none.

| File | What |
| --- | --- |
| `page.html` | the page template (Go `html/template`) |
| `colors.css` | colour tokens only, light and dark |
| `style.css` | layout and type, colours only from tokens |
| `styles/*.css` | what each style adds to it |
| `highlight.css` | syntax colours from the `--syntax-*` tokens |
| `sheaf.js` | the optional script |
| `switch.js` | the buttons of `switches` |

> [!NOTE]
> The accent goes with the temperature: cyan for cold and cool, teal for
> neutral, yellow for warm and hot. Temperatures need a `colors.css` with those
> five greys, such as the built-in one. sheaf makes `temperature.css` from it.

## 🛠️ Development

```sh
go test ./...
go test ./internal/build -run TestGolden -update   # accept new output
```

How it works, and why: [docs/content/development/](docs/content/development/index.md).

## 📄 Licence

Copyright © 2026 Mohamed Sobh. sheaf is free software under the
[GNU General Public License](LICENSE), version 3 or, at your option, any later
version. It comes without any warranty.

The fonts for mathematics and some icons are by others:
[THIRD-PARTY.md](THIRD-PARTY.md).
