---
order: 5
tags:
  - output
  - public
  - files
  - scripts
  - javascript
  - csp
  - security
  - hosting
  - sitemap
---

# 📤 Output

| In `public/`                 | From                                        |
| ---------------------------- | ------------------------------------------- |
| `*.html`                     | Your pages, in the same folders             |
| `a-z.html`                   | sheaf: every page and its headings, unless [`pages-index = false`](configuration.md#-pages-index) |
| `tags.html`, `tags/*.html`   | sheaf, with [`tags = true`](configuration.md#-tags), when a page has a tag |
| `ar/`                        | The pages in [another language](../writing/languages.md#-the-same-page-in-two-languages), with `a-z.html`, tags, `words.js`, and `search-index.js` of their own |
| `sitemap.xml`, `robots.txt`  | sheaf, with [`url`](configuration.md#-url)        |
| `colors.css`, `style.css`, `styles/`, `highlight.css` | The theme          |
| `temperature.css`            | sheaf, with a temperature                   |
| `sheaf.js`, `switch.js`      | The theme                                   |
| `search.js`, `search-index.js` | The theme and sheaf, for the built-in [search](../publish/search.md) |
| `words.js`                   | sheaf: its words for the scripts, when they are not English |
| `fonts/*-math.*`             | The theme, when a page has an equation      |
| Other files                  | `static/`, `theme/`, and links in your pages |
| `.sheaf-build`               | The mark by which sheaf knows its own folder |

```text
public/
├── index.html
├── os/
│   ├── index.html
│   └── arch.html
├── a-z.html
├── tags.html
├── tags/
│   └── linux.html
├── sitemap.xml
├── images/             # from static/images/
│   └── hill.svg
├── colors.css
├── temperature.css
├── style.css
├── styles/
│   └── cards.css
├── highlight.css
├── custom.css          # from theme/custom.css
├── search.js
├── search-index.js     # the text of all pages
├── sheaf.js
├── switch.js
└── .sheaf-build
```

sheaf replaces or empties only a folder with that mark. It also never reads such
a folder as pages.

## 📜 Scripts and styles

A page needs none of the scripts:

| Script      | On which pages       | Does                                         |
| ----------- | -------------------- | -------------------------------------------- |
| `sheaf.js`  | All                  | Remembers the widths of the left and right parts; filters the tags; closes all headings at once; marks the heading that is being read; copies code; shows diagrams in full screen; loads Pagefind |
| `search.js` | All, with the built-in search | The search. It fetches `search-index.js` when a reader opens it |
| `words.js`  | All, in [another language](../writing/languages.md) | Gives the other scripts their words |
| `switch.js` | Those with `switches` | The buttons at the top right                |

They load nothing from other sites, and keep the reader's choices only in the
reader's own browser.

If your server sends a Content-Security-Policy, allow inline styles:
`style-src 'self' 'unsafe-inline'`. Pages have short `<style>` elements that
load the style sheets, and diagrams have styles inside them.

## 👴 Old browsers

Pages use recent CSS: nesting, cascade layers, and `light-dark()`. A browser
without them still shows the text and the links, but not the look.
