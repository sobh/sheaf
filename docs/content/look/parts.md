---
order: 6
tags: [css, classes, selectors, html, layout]
---

# 🧱 Parts of a page

These are the elements and classes that [your style](own-style.md) and
[`custom.css`](custom-css.md) can use.

## 🌳 The whole page

```text
:root                           the page; names such as --radius go here
└── body
    ├── header                  the top bar
    │   ├── .menu-button        opens the left part, on a phone
    │   ├── .site-name          the name of the site
    │   ├── nav                 the sections
    │   └── .site-links         your links, and the icons
    │       ├── .search         the search box
    │       └── .switches       the buttons for readers
    ├── .menu                   the left part
    ├── main
    │   └── article
    │       ├── .breadcrumbs    the folders above
    │       ├── .toc-narrow     "On this page", on a narrow screen
    │       ├── h1, p, …        your Markdown
    │       ├── .page-tags      the page's tags
    │       └── .pager          previous and next
    └── aside                   the right part
        ├── .toc                "On this page"
        └── .backlinks          "Linked from"
```

> [!IMPORTANT]
> Write `body > header` and `body > aside` for the bars. A callout is an `aside`
> too, so `aside` alone finds both.

## 🔝 Top bar

| Selector                    | Part                                    |
| --------------------------- | --------------------------------------- |
| `body > header`             | The bar                                 |
| `.site-name`                | The name of the site                    |
| `header li a`               | A section                               |
| `header li a[aria-current]` | The section that is open                |
| `.dropdown`                 | The list below a section                |
| `.dropdown a`               | A page or a folder in that list         |
| `.dropdown .separator`      | One with a line above it                |
| `.site-links a`             | Your links, and the A–Z and tags icons  |
| `.site-links .text-link`    | One of your links without an icon       |
| `.menu-links`               | The same, in the menu on a phone        |
| `.switch`                   | A button for readers, with its list     |
| `.switch > button`          | The button itself                       |
| `.settings-menu`            | The same, when there is one for all     |
| `.choices`                  | The list: temperatures, modes, styles, or your links in a menu |
| `.choice`                   | One of them; `:has(:checked)` is the one now, and `[aria-current]` the language |
| `.switch-icon`              | The picture of a choice                 |
| `.languages`                | The list of languages, with three or more |
| `.open-search`              | The button for the search               |
| `.search`                   | The search box of Pagefind              |
| `.menu-button`              | The button of the left part, on a phone |
| `.icon`                     | The picture in a button or a link       |

Each icon has a second class: `.open-menu`, `.search-site`, `.a-z`, `.tags`, `.language`, `.style`,
`.temperature`, or `.mode`, as in `.icon.tags`. A link of your own has the name
of its icon, such as `.github`. Around the text there are
`.breadcrumb-separator`, `.nav-previous`, and `.nav-next`, and at the right
`.on-this-page`, `.linked-from`, and `.collapse-all`. On a block of code it is
`.copy`. What fills the thermometer is `[data-name="temperature"]::after`. To
change the pictures, set [their names](names.md#-icons).

## 🔍 Search

`search.js` makes this window when a reader first opens it.

| Selector            | Part                                         |
| ------------------- | -------------------------------------------- |
| `.search-dialog`    | The window, a `<dialog>`                     |
| `.search-input`     | Where the reader types                       |
| `.search-message`   | How many results there are                   |
| `.search-results a` | A result                                     |
| `.search-page`      | The title of its page                        |
| `.search-heading`   | The heading that it leads to                 |
| `.search-tag`       | A tag of the page, when it is what was found |
| `.search-text`      | Some of the text there                       |
| `.search-text mark` | A word that the reader typed                 |

## 👈 Left part

| Selector                       | Part                            |
| ------------------------------ | ------------------------------- |
| `.menu`                        | The whole part                  |
| `.menu.no-pages`               | One with only your links        |
| `.menu a`                      | A page, or a folder with a page |
| `.menu span`                   | A folder without a page         |
| `.menu a[aria-current="page"]` | The page that is open           |
| `.menu summary`                | The line of a folder that opens |
| `.menu details[open]`          | A folder that is open           |
| `.menu ul ul`                  | The pages inside a folder       |

## 📝 Text

| Selector                           | Part                                             |
| ---------------------------------- | ------------------------------------------------ |
| `main`                             | The box around the text; the card in `cards`     |
| `h1`, `h2`, `h3`                   | Headings                                         |
| `main :is(h2, h3):target`          | The heading that a link led to                   |
| `main a`                           | Links                                            |
| `main :is(p, ul, ol)`              | Paragraphs and lists                             |
| `:not(pre) > code`                 | Code in a sentence                               |
| `pre`                              | A block of code                                  |
| `table`, `thead th`, `td`          | A table, its head, and its cells                 |
| `.table-box`                       | The box around a table; a wide one scrolls in it |
| `tbody tr:nth-child(even)`         | Every second row                                 |
| `blockquote`, `hr`, `img`          | A quote, a line, and a picture                   |
| `.code-box`                        | The box around a block of code                   |
| `.code-box[data-language]::before` | The language above the code                      |
| `.code-file`                       | The name of the file, after the language         |
| `.line-numbers .line::before`      | The number beside a line of code                 |
| `.code-tabs`                       | A set of tabs                                    |
| `.code-tabs > label`               | The name of a tab; `:has(:checked)` if it is open |
| `.code-tab`                        | What is in a tab                                 |
| `.copy-code`                       | The button in it that copies the code            |
| `math`                             | An equation                                      |
| `.math-block`                      | The box around one on its own line               |
| `.math-box`                        | The box around that and its `.copy-code` button  |
| `.math-number`                     | Its number, from `\tag`                          |
| `.diagram`                         | A Mermaid diagram; its picture is `.diagram svg` |
| `.open-diagram`                    | The button in it that shows it in full screen    |
| `.diagram-viewer`                  | The window with that diagram, a `<dialog>`       |
| `.viewer-tools`                    | The bar with buttons above it                    |
| `.viewer-tools button`             | A button there: zoom, show all, close            |

Coloured code has the class `.chroma`, with a short class for each kind of word,
such as `.chroma .k` for keywords. It is easier to change
[their colours](names.md#-code).

## 📣 Callouts

```html
<aside class="callout warning">
<p class="callout-title">Warning</p>
<p>Mind the gap.</p>
</aside>
```

| Selector                                                                                      | Part                                 |
| --------------------------------------------------------------------------------------------- | ------------------------------------ |
| `.callout`                                                                                    | Any callout                          |
| `.callout.note`, `.callout.tip`, `.callout.important`, `.callout.warning`, `.callout.caution` | One kind                             |
| `.callout-title`                                                                              | The line with its name               |
| `.callout-title::before`                                                                      | The icon; `display: none` removes it |

## 🧭 Around the text

| Selector                                     | Part                                |
| -------------------------------------------- | ----------------------------------- |
| `.breadcrumbs`                               | The folders above the page          |
| `.breadcrumbs > :not(.icon)`                 | One of them, with a page or without |
| `.page-tags a`                               | A tag                               |
| `.pager`                                     | Previous and next                   |
| `.pager [rel="prev"]`, `.pager [rel="next"]` | One of the two                      |
| `.toc-narrow`                                | "On this page", on a narrow screen  |

## 🛬 Landing page

| Selector                   | Part                                          |
| -------------------------- | --------------------------------------------- |
| `main.landing`             | The box around the text of a [landing page](../writing/landing-page.md) |
| `.hero`                    | Its top: the title, the line, and the buttons |
| `.hero h1`                 | The title                                     |
| `.tagline`                 | The line below it                             |
| `.buttons`                 | The row of buttons                            |
| `.buttons a`               | A button                                      |
| `.buttons a:first-child`   | The first one, which is filled                |

Start with `main.landing .hero`, as in `main.landing .hero h1`. That wins over
what sheaf says.

## 👉 Right part

| Selector                | Part                                                     |
| ----------------------- | -------------------------------------------------------- |
| `body > aside`          | The whole part                                           |
| `.aside-title`          | The icon above each list, which closes it; its tooltip has the name |
| `.toc-toggle`           | The button that closes all parts of the list of headings |
| `.toc a`                | A heading of this page                                   |
| `.toc-2`, `.toc-3`      | Its level; one with others inside has a `details`        |
| `.toc a[aria-current]`  | The heading that is being read                           |
| `.toc a:target-current` | The same without JavaScript, in browsers that know it    |
| `.backlinks a`          | A page that links here                                   |

## 🤖 Pages that sheaf makes

| Selector        | Part                              |
| --------------- | --------------------------------- |
| `.a-z`          | A list on the A–Z page            |
| `.tag-filter`   | The field that filters the tags   |
| `.all-tags`     | The list of all tags              |
| `.all-tags a`   | A tag in it                       |
| `.count`        | How many pages it has             |
| `.no-tags`      | The text for when no tag is left  |
| `.tagged`       | The pages of one tag              |

## 👤 Choices of the reader

The page's own element says what is chosen now:

| Selector                         | When                                        |
| -------------------------------- | ------------------------------------------- |
| `:root[data-style="ocean"]`      | The style is `ocean`                        |
| `:root[data-temperature="cool"]` | The temperature is `cool`                   |
| `:root[data-mode="dark"]`        | The reader pressed the button for dark mode |

In `custom.css`, this changes one style only:

```css
:root[data-style="cards"] main { box-shadow: none; }
```

For dark mode, use `light-dark()` instead. It also works when the mode comes
from the reader's system, where there is no `data-mode`.

## 🍳 Examples

[CSS examples](examples.md) has changes that are ready to copy: tables in the
middle, callouts with a line, wider text, and more.
