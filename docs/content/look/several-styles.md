---
order: 3
tags: [css, styles, theme, switches]
---

# 🎭 Several styles

A site can have as many styles as you like: one file or folder in
`theme/styles/` for each. This example has three.

```text
site/
├── sheaf.toml
├── content/
├── static/
│   └── fonts/
└── theme/
    ├── custom.css      # for all styles
    └── styles/
        ├── forest/     # the style "forest", in several files
        ├── ocean.css   # the style "ocean"
        └── paper.css   # the style "paper"
```

## 🔧 The settings

```toml
style = "paper"         # what a reader sees first
switches = ["style"]    # the button to choose another
```

The menu has the four styles of sheaf first, then yours from A to Z: Plain,
Airy, Compact, Cards, Forest, Ocean, Paper. The browser remembers what a reader
chose.

Without `"style"` in `switches` there is no menu, and every page has the one
style that `style` names. The other files can stay; change `style` to use
another.

> [!NOTE]
> To leave some out, or to change the order, list the ones you want in
> [`styles`](../reference/configuration.md#-styles), such as
> `styles = ["paper", "ocean", "cards"]`.

## 📁 The files

[Make your own style](own-style.md) explains `ocean.css`, step by step. `paper`
is just as short.

`theme/styles/paper.css`, like a page of a book:

```css
/* Like a page of a book: letters with serifs, and thin lines */
:root {
	--font-sans: Georgia, "Noto Serif", serif;
	--text-width: 67ch;
	--text-size: 1.05rem;
	--radius: 0;
}

main {
	line-height: 1.75;
}

h1 {
	font-weight: 400;
	text-align: center;
}

h2 {
	border: 0;
	font-weight: 400;
}

.callout {
	padding-inline-start: 1rem;
	border-inline-start: var(--line-width) solid var(--callout-border);
}

:is(th, td) {
	border-bottom: var(--line-width) solid var(--border-primary);
}

pre {
	border-block: var(--line-width) solid var(--border-primary);
}
```

`theme/styles/forest/`, green and round, is a folder. [A style in a
folder](style-folder.md) shows its files.

Only one of them counts at a time. Nothing in `forest/` can change a page
that has the style `paper`, so each style can use the same names and selectors.

## 🔗 What the styles share

What should be the same in all of them goes in `theme/custom.css`, once:

```css
/* In every style, also in sheaf's own */
table {
	font-size: .9em;
}

/* In two of them */
:root:is([data-style="ocean"], [data-style="forest"]) h1 {
	text-align: center;
}
```

> [!IMPORTANT]
> `custom.css` wins over every style. Do not set something there that a style
> should be able to change.

## 🔤 A font for one style

Put the font in `static/fonts/`, and name it in the style, here `paper.css`:

```css
@font-face {
	font-family: "My Serif";
	src: url("../fonts/my-serif.woff2") format("woff2");
	font-display: swap;
}

:root {
	--font-sans: "My Serif", Georgia, serif;
}
```

`../` is there because the style is in `styles/`, next to `fonts/`, in the
finished site. The browser loads the file only when a page uses the font.
Readers of the other styles do not wait for it.

A style that is a folder can also [hold its
fonts](style-folder.md#-fonts-and-animations).
