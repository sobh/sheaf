---
order: 10
tags: [landing-page, home, hero, buttons, layout, welcome]
---

# 🛬 Landing page

A page that welcomes readers: a large title, a line about the site, and buttons.
It has the top bar, but no tree of pages, no contents, and no previous and next.

```markdown
---
layout: landing
description: What grows here, and how.
buttons:
  - title: See the plants
    url: plants/index.md
  - title: Source code
    url: https://example.org/garden
---

# My garden

Welcome. This is ordinary Markdown, below the buttons.
```

It is most useful for the home page, `content/index.md`, but any page can have
it.

## 🧩 What is where

| On the page        | Comes from                                                   |
| ------------------ | ------------------------------------------------------------ |
| The large title    | The first `#` heading, or else `title`                       |
| The line below it  | `description`; without it, there is no line                  |
| The buttons        | `buttons`, each with a `title` and a `url`; the first is filled |
| The rest           | The Markdown                                                 |

- Write a `url` as in a [link](links.md): a Markdown file, a heading such as
  `#more`, or a full address. sheaf checks it as it checks any link.
- On a phone, the menu button still opens the tree of pages.
- On GitHub, the page is still readable: the heading and the text are Markdown.
- [One file](../publish/one-file.md) and [a book](../publish/book.md) have the
  title, the line, and the buttons too. One file keeps its tree of pages.
- In a site with [several languages](languages.md), each translation has its own
  `layout`, `description`, and `buttons`.

## 🎨 Change its look

In [`custom.css`](../look/custom-css.md) or in [your style](../look/own-style.md):

```css
/* Everything starts at the side, not in the middle */
main.landing .hero { text-align: start; }
main.landing .hero .tagline { margin-inline: 0; }
main.landing .hero .buttons { justify-content: start; }
```

[Parts of a page](../look/parts.md#-landing-page) has every name.
