---
nav: 🌊 Your own style
order: 2
tags: [css, styles, theme, customization, dark-mode]
---

# 🌊 Make your own style

A style is a CSS file in `theme/styles/`, or [a folder](style-folder.md) when
one file is not enough. Its name is the name of the style: `ocean.css` is the
style `ocean`.

This page makes `ocean` from nothing, step by step. For a file that is ready to
change, with everything explained in it, [start from a style of
sheaf's](#-start-from-a-style-of-sheafs).

Keep these two open while you write:

- [Names for sizes and colours](names.md): what you can set, such as `--radius`
- [Parts of a page](parts.md): what you can style, such as `.callout`

## 💡 How a style works

Three layers make the look of a page. Each one wins over those above it:

```text
colors.css          the colours: --bg-primary, --accent-fg, …
style.css           the layout that all styles share
styles/ocean.css    what makes this style different
```

So a style is short. Leave something out, and the page has the shared layout for
it. An empty file is a style too: the plain layout.

## 📁 1. Make the file and choose it

```text
site/
├── sheaf.toml
├── content/
└── theme/
    └── styles/
        └── ocean.css
```

In `sheaf.toml`:

```toml
style = "ocean"
switches = ["mode", "style"]    # optional: lets you compare styles on the page
```

Run `sheaf serve` and open the site. From here on, the page changes each time
you save `ocean.css`.

## 🎨 2. Set the sizes and colours

Start with names, not with parts. One name changes every place that uses it:

```css
/* Blue and square, with ruled headings */
:root {
	--text-width: 89ch;
	--radius: 0;
	--accent-fg: var(--blue-fg);
	--accent-solid: var(--blue-solid);
	--accent-contrast: var(--blue-contrast);
	--accent-subtle: var(--blue-subtle);
}
```

- `:root` is the page as a whole. Names go there.
- `--accent-…` is the colour of links and of filled areas. Here it takes the
  palette's blue, which is already right for light and dark mode.
- For a colour that is not in the palette, give both modes:
  `light-dark(#075985, #7dd3fc)`.

The links are now blue, and the corners square.

## 🧭 3. The bars

```css
body > header {
	border-bottom: .1875rem solid var(--accent-solid);
}

.menu a[aria-current="page"] {
	background: var(--accent-solid);
	color: var(--accent-contrast);
}
```

`body > header` is the top bar, and `.menu` is the left part.
`[aria-current="page"]` is the link of the page that is open. Text on
`--accent-solid` takes `--accent-contrast`, so that it can be read.

## 📝 4. Headings and text

```css
h1 {
	color: var(--accent-fg);
}

h2 {
	border-bottom-color: var(--accent-solid);
}
```

To style ordinary elements only in the text, and not in the bars, put `main` in
front: `main a`, `main ul`.

## 📣 5. Callouts

```css
.callout {
	padding: .25rem 1rem;
	border-inline-start: .5rem solid var(--callout-border);
	background: var(--callout-bg);
}
```

One rule is enough for all five kinds: each kind sets `--callout-border` and the
other two `--callout-…` names to its own colours. For one kind alone, write
`.callout.warning`.

## 📊 6. Tables and code

```css
:is(th, td) {
	border: var(--line-width) solid var(--border-primary);
}

thead th {
	background: var(--accent-solid);
	color: var(--accent-contrast);
}

:not(pre) > code {
	padding: .2em .5em;
	background: var(--bg-block);
}

pre {
	border-inline-start: .25rem solid var(--accent-solid);
	background: var(--bg-block);
}
```

`:not(pre) > code` is code inside a sentence, and `pre` is a block of code. The
shared layout gives neither of them a background, so a style should.

## 📱 7. Phones

Most styles need nothing here. To change something only on a narrow screen:

```css
@media not all and (min-width: 48rem) {
	pre {
		border-inline-start-width: .125rem;
	}
}
```

| Width of the screen | Layout                                                  |
| ------------------- | ------------------------------------------------------- |
| Below `48rem`       | One column; the left part opens with a button           |
| From `48rem`        | The left part is a column                               |
| From `72rem`        | The right part is a column too                          |

## 👀 8. Look at it everywhere

- In light and in dark mode
- On a narrow window
- On a page with a table, a callout, and code; the
  [Markdown](../writing/markdown.md) page here has all of them
- With each temperature, if readers can choose one

That is the whole style: put the CSS of steps 2 to 7 into one file.

## 📏 Rules

- The name has only `a-z`, `0-9`, and `-`.
- Write `:root`, not `html`. sheaf puts the whole file inside
  `:root[data-style="ocean"] { … }`, so that it applies only to this style, and
  `html` would find nothing in there.
- `@font-face` and `@keyframes` stand by themselves, not inside another rule.
- `@import` does not work in a style. Use [a folder](style-folder.md) for more
  than one file.
- Use `rem` and `em` for sizes, and names for colours. The style then follows
  the reader's text size, mode, and temperature.

sheaf stops and names the line when it finds an `@import`, or a missing bracket:

```text
sheaf: theme/styles/ocean.css:12: a { has no }
```

## 🎭 More than one

Each further file or folder in `theme/styles/` is a further style. [Several
styles](several-styles.md) has an example with three.

## 📋 Start from a style of sheaf's

To change a style of sheaf's instead of starting from nothing:

```sh
sheaf theme --style my-cards
```

This makes `theme/styles/my-cards.css`. It looks like `cards` until you change it.
For another start, name it:

```sh
sheaf theme --style my-airy --from airy
```

You can work in that file without these pages open. Comments in it explain:

1. each rule of the style that it starts from
2. every [size, colour, and icon](names.md), with its value
3. every [part of a page](parts.md)

The second and the third are in comments. Take the marks around a line off, and it
counts:

```css
/* --radius: .5rem; */      /* How round the corners of blocks are; 0 is square */
--radius: 0;                /* the same line, without its marks and changed */
```

## 🔧 Or only change a few things

When the change should count for every style, a style is the wrong place. Use
[`custom.css`](custom-css.md): it wins over all of them.
