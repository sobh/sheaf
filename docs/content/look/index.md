---
order: 3
tags: [appearance]
---

# 🎨 Look

There are four ways to change how a site looks, from the least work to the most:

1. **Choose** a style and a temperature in `sheaf.toml`. This page shows how.
2. **Change a few things** in [`custom.css`](custom-css.md).
3. **Make a style** [of your own](own-style.md), step by step: [one or
   several](several-styles.md), each a file or [a folder](style-folder.md).
4. **Replace whole files** [of the theme](theme-files.md).

For 2 and 3 there are two lists: the [sizes and colours](names.md) that you can
set, and the [parts of a page](parts.md) that you can style. The [CSS
examples](examples.md) are ready to copy.

## 🎭 Styles

A style is the set of rules for how a page looks: how wide the text is, how
headings, tables, and callouts are drawn, and what is filled or has a line. The
colours come from the palette, so every style works in light and dark mode and
with each temperature.

```toml
style = "airy"
```

| Style     | Look                                                                |
| --------- | ------------------------------------------------------------------- |
| `cards`   | The page on a rounded card, with filled colours; used when you choose none |
| `plain`   | Much space, and hardly any lines or boxes                           |
| `airy`    | Large headings, and tinted boxes with a border                      |
| `compact` | Closer together, with the first column of tables set apart          |

Press the button with a palette at the top right to try them on this page.

## 🔥 Temperatures

The greys, and the background, can be colder or warmer:

```toml
temperature = "cool"    # cold, cool, neutral, warm, hot
```

Without this, it is `neutral`. A [palette of your
own](theme-files.md#-another-palette) without temperatures keeps its own greys.

The colour of links and filled areas goes with it: cyan for `cold` and `cool`,
teal for `neutral`, and yellow for `warm` and `hot`. You can
[choose others](names.md#-the-accent-and-the-temperature).

## 🌗 Light and dark

Every style has both modes. A page follows the reader's system; there is nothing
to set.

## 🔘 Buttons for readers

```toml
switches = ["mode", "temperature", "style"]
```

Each name adds a button at the top right:

| Name          | The reader can choose                    |
| ------------- | ---------------------------------------- |
| `mode`        | Their system's mode, light, or dark      |
| `temperature` | One of the five temperatures, or of those in [`temperatures`](../reference/configuration.md#-temperatures) |
| `style`       | Any style, yours included, or those in [`styles`](../reference/configuration.md#-styles) |

Point at a button for the list of its choices. A press takes the next one right
away, which is also how it works on a phone. The button for the styles opens its
list instead.

The reader's browser remembers the choice. What you set in `sheaf.toml` is what
they see first. The buttons need JavaScript, and a site without `switches` gets
no script for them.

### One button for all

Many buttons fill the bar. One line puts them all behind one, ⚙️:

```toml
settings-button = true
```

It opens a list with the style, the temperature, the mode, and the
[languages](../writing/languages.md) of the site. The search, the A–Z page and the
tags keep their own places. Without JavaScript only the languages are in it, and a
site with one language does not show the button.

### The order of the icons

[`icon-order`](../reference/configuration.md#-icon-order) says which icons come
first in the bar:

```toml
icon-order = ["switches", "search"]
```
