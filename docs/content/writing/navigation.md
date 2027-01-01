---
order: 8
tags:
  - navigation
  - menu
  - sidebar
  - top-bar
  - dropdown
  - breadcrumbs
  - table-of-contents
  - order
  - a-z
---

# 🧭 Navigation

All navigation comes from the folders and the front matter.

| Part                | Shows                                                       |
| ------------------- | ----------------------------------------------------------- |
| Top bar             | The sections: folders at the top that have pages. Point at one to see [what is in it](#-lists-in-the-top-bar) |
| Left                | The pages of this section; on a page at the top, the whole site |
| Above the title     | The folders above this page                                 |
| Below the text      | The page's tags, and the previous and the next page         |
| Right               | The headings of this page, and the pages that link to it    |
| A–Z, in the top bar | Every page, with its second-level headings; [`pages-index`](../reference/configuration.md#-pages-index) turns it off |

A section of one page has no left part, as there is nothing to go to.

On a phone the left part opens with the menu button, and the headings are at the
top of the page.

Headings of the third level are inside the one above them, and the arrow beside
it closes them. At the right, the button at the top closes all of them, or opens
them again; it needs JavaScript. The icon above each list closes the whole list.

On a wide screen, readers can drag the left and the right part wider or
narrower, by the corner at the bottom. Their browser remembers both widths.

## 🔢 Change the order

Pages and folders are in A–Z order. To put some first, number them:

```yaml
---
order: 1
---
```

Those with an `order` come first, from low to high. The rest follow, A–Z. For a
folder, write it in the folder's `index.md`.

```text
guide/                  in the navigation
├── index.md            Guide
├── apples.md           ├── Start     (order: 1)
├── start.md            ├── Setup     (order: 2)
├── zebras.md           ├── Apples
└── setup/              └── Zebras
    └── index.md
```

Sections follow the same order, unless `sheaf.toml` names them:

```toml
sections = ["guide", "reference"]
```

An emoji or another sign in front of a name does not count: "⚙️ Settings" is
under S.

## 🔽 Lists in the top bar

Point at a section in the top bar, and a list of what is in it drops down. It
has the same order and names as the left part. It is only CSS, without a script.

[`dropdown-levels`](../reference/configuration.md#-dropdown-levels) in `sheaf.toml`
says how deep the list goes: `1` at first, and `0` for no lists.

To part the list into groups, put a line above a page or a folder:

```yaml
---
order: 3
separator: true
---
```

```text
guide/                     in the list
├── start.md    order: 1   Start
├── setup.md    order: 2   Setup
└── faq.md      order: 3   ─────────
                           FAQ
```

[CSS examples](../look/examples.md#-bars) shows how to change the look of both.

## 📛 Change a name

The navigation uses the title. Give a page with a long title a shorter name with
`nav`:

```yaml
---
title: How to install Arch Linux on a laptop
nav: Arch on a laptop
---
```

An emoji in the title or in `nav` shows in the navigation too. These pages have
one in their `#` heading, and no `title` in the front matter:

```markdown
---
order: 2
---

# ⚙️ Settings
```

For a folder, write it in its `index.md`. A folder without one is named after
itself: `open-bsd` is "Open bsd".
