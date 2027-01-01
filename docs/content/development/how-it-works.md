---
order: 1
tags: [architecture, internals, go, packages, live-reload]
---

# ⚙️ How sheaf works

```mermaid
flowchart TD
	load[load: read the pages] --> markdown[markdown: parse]
	markdown --> mermaid[mermaid: draw diagrams]
	mermaid --> equations[equations: convert mathematics]
	equations --> links[links: check and rewrite]
	links --> tags[tags, nav: order the site]
	tags --> render[render: fill page.html]
	render --> output[output: write public]
```

Each step is a Go package in `internal/`, with one task:

```text
sheaf/
├── cmd/
│   └── sheaf/          # the command line
├── internal/
│   ├── build/          # runs all the steps
│   │   └── testdata/   # small sites for the tests
│   ├── load/
│   ├── …               # one folder for each package below
│   └── theme/
│       ├── custom.css     # what sheaf theme starts you with
│       ├── new-style.css  # the same for sheaf theme --style
│       └── files/         # the theme that is inside the program
└── docs/               # these pages
```

| Package              | Task                                                            |
| -------------------- | --------------------------------------------------------------- |
| `config`             | Read `sheaf.toml`                                               |
| `load`               | Find the pages, and split off the front matter                  |
| `markdown`           | Parse with goldmark; headings, callouts, and coloured code      |
| `mermaid`            | Draw diagrams, and keep them in the cache                       |
| `equations`          | Convert equations to MathML, and keep them in the cache         |
| `links`              | Check links, make them relative, and note who links to whom     |
| `tags`, `nav`        | Tags, sections, the tree, and previous and next                 |
| `generate`, `sitemap` | The A–Z and the tag pages; `sitemap.xml` and `robots.txt`      |
| `theme`              | The files of the theme, the styles, and the temperatures        |
| `render`             | Put a page into `page.html`                                     |
| `output`             | Write the finished site                                         |
| `build`              | Run all of these in order                                       |
| `serve`              | Serve, watch, build again, and reload pages                     |
| `scaffold`           | Make the first files of a site, for `sheaf init`                |
| `site`, `report`     | What all steps share: pages, problems, and how they are printed |

`cmd/sheaf` is only the command line.

## 💡 Ideas that hold it together

- **All problems at once.** A step adds to a list and goes on. The list is
  printed at the end.
- **All or nothing.** A build is written to a temporary folder, which then takes
  the place of `public/`.
- **Nothing in the browser that can be done before.** Colours of code, diagrams,
  and navigation are finished HTML.
- **Your CSS wins.** sheaf's style sheets are in the cascade layer `sheaf`, and
  `custom.css` is outside it.
- **All styles at once.** Each style is put inside
  `:root[data-style="…"] { … }`, with `&` for `:root`. The page can load all of
  them and change between them without a flash.

## 🔄 Reload

Only `sheaf serve` adds a small script to the pages that it sends. The script
knows the version of its page: a digest of the page and of the site's styles,
scripts, and pictures. It listens to `/.sheaf/changes`, and reloads when the
version there is another.
