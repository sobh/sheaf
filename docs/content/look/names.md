---
nav: 🎚️ Sizes and colours
order: 5
tags: [css, variables, colours, palette, sizes, fonts, icons, width]
---

# 🎚️ Names for sizes and colours

These are CSS custom properties. Set one in `:root`, in [your
style](own-style.md) or in [`custom.css`](custom-css.md), and it changes
wherever it is used:

```css
:root { --radius: 0; }
```

Use one in any rule with `var()`:

```css
h1 { color: var(--accent-fg); }
```

## 📐 Sizes and fonts

| Name              | At first               | What                                    |
| ----------------- | ---------------------- | --------------------------------------- |
| `--font-sans`     | Inter, or the system's | The font of the page                    |
| `--font-math`     | Latin Modern Math      | The font of equations                   |
| `--text-size`     | `.9rem`                | The size of the text and its headings   |
| `--text-width`    | `94ch`                 | The width of the text, with its padding |
| `--main-gap`      | `0rem`                 | The space above and below the text      |
| `--menu-width`    | `15rem`                | The width of the left part              |
| `--aside-width`   | `15rem`                | The width of the right part             |
| `--topbar-height` | `3.5rem`               | The height of the top bar               |
| `--radius`        | `.5rem`                | How round the corners of blocks are     |
| `--line-width`    | `.0625rem`             | How thick a thin line is                |

`ch` is the width of a `0` in the text. A width in `ch` keeps about as many
characters in a line when the text gets larger or smaller.

The styles of sheaf change some of these. When a reader drags the left or the
right part, their width wins over `--menu-width` or `--aside-width`.

## 🧱 Backgrounds

| Name                     | Where sheaf uses it                                            |
| ------------------------ | -------------------------------------------------------------- |
| `--bg-primary`           | The page                                                       |
| `--bg-panel`             | The bars and the menus                                         |
| `--bg-subtle`            | A little darker than the page; for blocks                      |
| `--bg-muted`             | Darker again; the link that is open                            |
| `--bg-emphasized`        | The darkest of them; free for you                              |
| `--bg-inverted`          | The other mode's background; free for you                      |
| `--bg-block`             | Behind code and rows; `--bg-subtle`, unless a style changes it |
| `--diagram-bg`           | Behind a diagram, and the labels on its lines; as the page     |
| `--shadow`, `--backdrop` | Shadows, and the veil behind the menu on a phone               |

"Darker" is for light mode. In dark mode they are lighter in the same order.

## 📝 Text

| Name            | Where sheaf uses it                    |
| --------------- | -------------------------------------- |
| `--fg-primary`  | The text                               |
| `--fg-muted`    | Links in the bars, and the breadcrumbs |
| `--fg-subtle`   | Comments in code                       |
| `--fg-inverted` | Text on `--bg-inverted`; free for you  |

## ➖ Lines

| Name                  | Where sheaf uses it                        |
| --------------------- | ------------------------------------------ |
| `--border-primary`    | Around and between parts                   |
| `--border-muted`      | Fainter; above the previous and next links |
| `--border-subtle`     | Hardly to be seen; free for you            |
| `--border-emphasized` | Stronger; under table heads in `plain`     |
| `--border-inverted`   | On `--bg-inverted`; free for you           |

## 🎯 The accent

The one strong colour of the site:

| Name                  | What                                            |
| --------------------- | ----------------------------------------------- |
| `--accent-fg`         | Text: links, and the heading that a link led to |
| `--accent-solid`      | A filled area, such as a table head             |
| `--accent-contrast`   | Text on `--accent-solid`                        |
| `--accent-subtle`     | A faint area; the open link in `cards`          |
| `--accent-muted`      | A stronger one; free for you                    |
| `--accent-emphasized` | Stronger again; free for you                    |
| `--accent-border`     | A line; free for you                            |
| `--accent-focus-ring` | A ring around what has the focus; free for you  |

### 🎨 Another accent from the palette

The palette has ten colours, each with the same eight names: `gray`, `red`,
`orange`, `yellow`, `green`, `teal`, `cyan`, `blue`, `violet`, and `pink`. The
accent is `teal`. To make it violet:

```css
:root {
	--accent-fg: var(--violet-fg);
	--accent-solid: var(--violet-solid);
	--accent-contrast: var(--violet-contrast);
	--accent-subtle: var(--violet-subtle);
	--accent-muted: var(--violet-muted);
	--accent-emphasized: var(--violet-emphasized);
	--accent-border: var(--violet-border);
	--accent-focus-ring: var(--violet-focus-ring);
}
```

### ✨ Another accent of your own

Give each colour for light mode, then for dark mode:

```css
:root {
	--accent-fg: light-dark(#075985, #7dd3fc);
	--accent-solid: light-dark(#0369a1, #0284c7);
	--accent-contrast: #ffffff;
}
```

### 🔥 The accent and the temperature

The accent goes with the greys, as teal looks cold on warm ones:

| Temperature | Accent                               |
| ----------- | ------------------------------------ |
| `cold`      | `cyan`                               |
| `cool`      | `cyan`                               |
| `neutral`   | That of the palette, which is `teal` |
| `warm`      | `yellow`                             |
| `hot`       | `yellow`                             |

It changes at once when a reader presses the button for the temperature.

Filled areas, such as the head of a table, have the `-solid` colour of the hue.
For yellow that is too bright, so they have `--yellow-muted` in light mode and
`--yellow-border` in dark mode.

An accent that you set as above, for `:root`, takes the place of all five. To
choose one for a single temperature, name it. This tells `hot` from `warm`, and
`cold` from `cool`:

```css
:root[data-temperature="hot"] {
	--accent-fg: var(--orange-fg);
	--accent-solid: var(--orange-solid);
	--accent-contrast: var(--orange-contrast);
	--accent-subtle: var(--orange-subtle);
}

:root[data-temperature="cold"] {
	--accent-fg: var(--blue-fg);
	--accent-solid: var(--blue-solid);
	--accent-contrast: var(--blue-contrast);
	--accent-subtle: var(--blue-subtle);
}
```

These four names are all that sheaf's styles use. In [a style](own-style.md),
this counts for that style; in [`custom.css`](custom-css.md), for all of them.

To have `teal` with every temperature, write the same four for `:root`, with
`teal`.

## 📣 Messages and callouts

| Callout     | Background     | Text           | Line               |
| ----------- | -------------- | -------------- | ------------------ |
| `NOTE`      | `--bg-info`    | `--fg-info`    | `--border-info`    |
| `TIP`       | `--bg-success` | `--fg-success` | `--border-success` |
| `IMPORTANT` | `--bg-hint`    | `--fg-hint`    | `--border-hint`    |
| `WARNING`   | `--bg-warning` | `--fg-warning` | `--border-warning` |
| `CAUTION`   | `--bg-error`   | `--fg-error`   | `--border-error`   |

Inside a callout, these four are already set to those of its kind:

| Name               | What                     |
| ------------------ | ------------------------ |
| `--callout-bg`     | Its background           |
| `--callout-fg`     | The colour of its title  |
| `--callout-border` | Its line                 |
| `--callout-icon`   | The picture in its title |

## 🔣 Icons

| Name                          | Where                                           |
| ----------------------------- | ----------------------------------------------- |
| `--icon-search`               | The button for the search                       |
| `--icon-a-z`                  | The link to the A–Z page                        |
| `--icon-tags`                 | The link to the tags                            |
| `--icon-language`             | The other languages of the site                 |
| `--icon-settings`             | The one button for all settings                 |
| `--icon-style`                | The button for the style                        |
| `--icon-temperature`          | The button for the temperature: the thermometer |
| `--icon-temperature-fill`     | What fills the thermometer, from below          |
| `--icon-mode-system`          | The button for the mode, as the reader's system |
| `--icon-mode-light`           | The same, in light mode                         |
| `--icon-mode-dark`            | The same, in dark mode                          |
| `--icon-menu`                 | The button for the left part, on a phone        |
| `--icon-github`               | A [link of your own](../reference/configuration.md#-links) with `icon = "github"` |
| `--icon-gitlab`               | The same, with `icon = "gitlab"`                |
| `--icon-codeberg`             | The same, with `icon = "codeberg"`              |
| `--icon-forgejo`              | The same, with `icon = "forgejo"`               |
| `--icon-sourcehut`            | The same, with `icon = "sourcehut"`             |
| `--icon-git`                  | The same, with `icon = "git"`                   |
| `--icon-blog`                 | The same, with `icon = "blog"`                  |
| `--icon-size`                 | The size of those above; `1.3rem` at first      |
| `--icon-breadcrumb-separator` | Between the folders above the page              |
| `--icon-nav-previous`         | Before the name of the previous page            |
| `--icon-nav-next`             | After the name of the next page                 |
| `--icon-on-this-page`         | Above the headings of this page, at the right   |
| `--icon-linked-from`          | Above the pages that link here, at the right    |
| `--icon-collapse-all`         | The button that closes all headings there       |
| `--icon-expand-all`           | The same button, when all are closed            |
| `--icon-copy`                 | The button on a block of code or an equation    |
| `--icon-copied`               | The same button, once it is copied              |
| `--icon-full-screen`          | The button on a diagram                         |
| `--icon-zoom-in`              | A diagram in full screen: larger                |
| `--icon-zoom-out`             | The same: smaller                               |
| `--icon-fit`                  | The same: show all of it                        |
| `--icon-close`                | The same: back to the page                      |

The three arrows around the text are as large as the text beside them, and the
others after them have an `--icon-size` of their own, for `.aside-title`,
`.toc-toggle`, `.copy-code`, `.open-diagram`, and `.viewer-tools button`.

Those of callouts are `--callout-icon`, above. [CSS
examples](examples.md#-icons) shows how to change both.

Only the shape of a picture counts. Its colour comes from the button or the
callout, so one picture is right in light and in dark mode.

## 💻 Code

| Name                                        | What                      |
| ------------------------------------------- | ------------------------- |
| `--syntax-keyword`                          | `if`, `return`            |
| `--syntax-function`                         | Names of functions        |
| `--syntax-type`                             | Types and classes         |
| `--syntax-variable`, `--syntax-constant`    | Variables; `true`, `null` |
| `--syntax-string`, `--syntax-number`        | Values                    |
| `--syntax-comment`                          | Comments                  |
| `--syntax-operator`, `--syntax-punctuation` | Signs                     |
| `--syntax-tag`, `--syntax-attribute`        | HTML and XML              |
| `--syntax-inserted`, `--syntax-deleted`     | Lines of a `diff`         |

The palette also has `--syntax-property`, `--syntax-parameter`,
`--syntax-escape`, `--syntax-regexp`, and `--syntax-invalid`. sheaf does not use
them.

## 🌈 Single shades

Under all of these are the shades themselves: `--color-blue-50` is the lightest
blue, and `--color-blue-950` the darkest. Each colour has `50`, `100` to `900`,
and `950`. The greys are `cold`, `cool`, `neutral`, `warm`, and `hot`; there are
also `--color-white` and `--color-black`.

A shade is the same in both modes, so use two:

```css
body { background: light-dark(var(--color-blue-50), var(--color-blue-950)); }
```

> [!TIP]
> Prefer the names further up. They follow the mode, and the greys follow the
> temperature.
