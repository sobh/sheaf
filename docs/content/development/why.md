---
order: 3
tags: [design, decisions, architecture, security, caching]
---

# 🤔 Why it is so

Decisions that the code alone does not explain. Read the part about what you
change.

## 🎯 What it is for

- It builds notes, the documentation of a project, and a personal site, from
  Markdown that stays as it is.
- Every page works without JavaScript, on phones too.
- One file, `colors.css`, changes the colours of a site.
- It is small enough to understand as a whole.

## 📄 Pages and addresses

- **Links are relative** in the output. So a site opens from a disk and works
  below any address, without a setting.
- **Other files are copied only when a page links to them.** What nobody links to
  may be private.
- **An old build is never a source.** Each output has a file `.sheaf-build`. A
  folder with it is not read and not watched, and sheaf replaces only such a
  folder.
- **Tags become safe file names:** lower case, with `-` for all but letters,
  digits, `+`, and `_`. So "Open BSD" and `open-bsd` are one tag. `tags.html` is
  at the top, or a tag named `index` would write over it.
- **`robots.txt` is only for a site at the top of its domain,** as crawlers read
  it nowhere else.

## 🎨 The theme

- **A file replaces one of the same name,** and nothing more: no inheritance.
  `custom.css` and the styles exist so that few sites need this.
- **Without JavaScript,** the menu is a popover, and the tree is made of
  `<details>`. The browser closes them and moves the focus.
- **`switch.js` runs in the head,** before the page is painted, or the page would
  flash in another style.
- **Hover opens the list of a button, and a press takes the next choice.** A touch
  screen has no hover, and needs no more than that. There can be many styles, so
  there a press opens the list.
- **No left or right in the CSS,** only start and end, for languages from right to
  left. A test checks it. Code, equations, and diagrams are always from left to
  right.

## 🔍 Search

- The search is sheaf's own by default, and not Pagefind: it needs no other
  program, and works in `sheaf serve`.
- The index is a script, and not JSON, so that it loads from a page that was
  opened as a file.
- Only a word that is nowhere in the site stands for the words nearest to it. So
  exact results stay exact.

## 📊 Diagrams

- Each SVG is kept in `.sheaf/cache`. Its name is a digest of the version of the
  program, its settings, and the diagram, so a change to any of them draws it
  again.
- Mermaid runs with `securityLevel: strict`: a diagram is inside the page, and
  must not bring scripts.
- Each diagram gets a prefix for its IDs, as two in one page would clash.
- The program may take 60 seconds for a diagram. One that fails is a warning, and
  stays code.
- `sheaf check` draws nothing. It would have to write, and a diagram cannot give
  an error.

## 🧮 Mathematics

- pandoc converts it, so sheaf needs no new library, and the reader no script.
- All new equations of a build go through one run of pandoc, in its `native`
  format. No equation can break out of that.
- The rules for a single dollar are those of pandoc and GitHub together, so that
  prices stay text.
- `data-tex` has the equation as it was written. What pandoc puts into the MathML
  is not that.
- The fonts are in the theme, as few readers have one for mathematics. Only a site
  with equations gets them, and a browser loads one.

## 🗂️ Code in tabs

Blocks with a `tab` that follow each other are one set. So there is no syntax of
sheaf's own, and the Markdown shows ordinary blocks elsewhere. Radio buttons and
CSS open them.

## 🌍 Languages

- **Each language is a site of its own in the build,** with its tree, tags, words,
  and search. Styles, scripts, and files are shared.
- **A page has a place:** its path without the language. Navigation and links go
  by places, so they do not know whether it is `page.ar.md` or `ar/page.md`.
- **A page without a translation is not built twice.** Search engines would take
  it for a copy. Links lead to the first language.
- **Nobody is sent to another language.** An address shows the same to all.
- **The English text is the key** of a word, so one that is missing stays English.
- **Counts are written as "the number of results: 7" in Arabic,** which avoids its
  many forms of the plural.

## 📦 One file and a book

- **The one file is made from the finished site,** so that the raw HTML of a
  writer works too. CSS shows the page that the address names, so links work
  without JavaScript, as in the preview of a mail program.
- **The book is made from the Markdown,** and not from the pages: a reading device
  has its own bars, search, and back button.
- **Diagrams in a book are PNG.** Mermaid's SVG has its text as HTML, which these
  devices leave out.
- **A book is known by the `url`,** or else by the title, so that a device replaces
  it with the new one.

## ⌨️ Commands

- Each command does one thing. `-o` always says where to write, and `ROOT` is
  always the site.
- The manual pages are written by hand, as they say more than the help. They are
  inside the program, because `go install` installs nothing else.
- `sheaf serve` lets no request see a site that is half written, and lists no
  folders. A hidden tab listens for changes only once it is shown, as browsers
  allow about six connections to a server.
