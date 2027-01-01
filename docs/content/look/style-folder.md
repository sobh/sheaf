---
order: 4
tags: [css, styles, theme, folders, images, fonts]
---

# 📦 A style in a folder

A style is one file, or a folder. Begin with a file. When it grows too long, or
needs pictures and fonts of its own, make it a folder:

```text
theme/                      theme/
└── styles/                 └── styles/
    └── forest.css              └── forest/
                                    ├── names.css
                                    ├── text.css
                                    ├── parts/
                                    │   ├── callouts.css
                                    │   ├── code.css
                                    │   ├── menu.css
                                    │   ├── tables.css
                                    │   └── top-bar.css
                                    └── images/
                                        └── leaf.svg
```

Both are the style `forest`. Nothing else changes: `style = "forest"` chooses
it, and it has one line in the readers' menu. One site can have styles of both
kinds.

## 📏 How it works

- sheaf takes every `.css` file in the folder, also in the folders inside it,
  and makes one file of them. You do not list them anywhere.
- The names of the files and folders inside are yours to choose.
- They come in the order of their paths, from A to Z. Of two rules that are
  equally strong, the later one wins. When the order matters, begin the names
  with numbers: `10-names.css`, `20-text.css`.
- Each file is whole: a `{` that opens in one closes in the same one.
- Other files, such as pictures, are copied. A file or folder that begins with a
  dot is left out.

> [!IMPORTANT]
> Keep the file or the folder, not both. `forest.css` next to `forest/` is an
> error.

## 🌲 The example

These are the files of `forest`.

`names.css`:

```css
/* Green and round, with filled boxes */
:root {
	--text-width: 89ch;
	--radius: 1rem;
	--accent-fg: var(--green-fg);
	--accent-solid: var(--green-solid);
	--accent-contrast: var(--green-contrast);
}
```

`parts/callouts.css`:

```css
.callout {
	padding: .5rem 1.25rem;
	border-radius: var(--radius);
	background: var(--callout-bg);
}
```

`parts/code.css`:

```css
pre {
	background: var(--bg-block);
}

:not(pre) > code {
	padding: .2em .5em;
	background: var(--bg-block);
}
```

`parts/menu.css`:

```css
.menu a[aria-current="page"] {
	border-radius: var(--radius);
	background: var(--accent-solid);
	color: var(--accent-contrast);
}
```

`parts/tables.css`:

```css
table {
	border-collapse: separate; /* corners are only round with this */
	border-spacing: 0;
	border-radius: var(--radius);
	background: var(--bg-block);
}

thead th {
	background: var(--accent-solid);
	color: var(--accent-contrast);
}
```

`parts/top-bar.css`:

```css
.site-name::before {
	content: "";
	display: inline-block;
	width: .8em;
	height: .8em;
	margin-inline-end: .3em;
	background: url("../images/leaf.svg") center / contain no-repeat;
}
```

`text.css`:

```css
h1 {
	color: var(--accent-fg);
}

h2 {
	border: 0;
}
```

## 📷 Pictures

`parts/top-bar.css` above puts a leaf before the name of the site. An address in
`url(…)` counts from the file that it is written in, as in any CSS:

| In the file         | The leaf is                 |
| ------------------- | --------------------------- |
| `text.css`          | `url("images/leaf.svg")`    |
| `parts/top-bar.css` | `url("../images/leaf.svg")` |

sheaf changes the addresses so that they are also right in the finished site. It
does not check that the file is there.

## 🔤 Fonts and animations

A style can bring its own fonts, so that all of it is in one folder:

```text
forest/
├── names.css
├── fonts.css
└── fonts/
    └── my-serif.woff2
```

```css
@font-face {
	font-family: "My Serif";
	src: url("fonts/my-serif.woff2") format("woff2");
	font-display: swap;
}

:root {
	--font-sans: "My Serif", Georgia, serif;
}
```

The browser loads the font only while the page has this style.

`@keyframes` works too. All styles share the names of fonts and animations, so
give them names that no other style uses, such as `forest-fade`.

## 🎁 Give a style to another site

Copy the folder into `theme/styles/` of that site. That is all.

> [!NOTE]
> A style is CSS, pictures, and fonts. The HTML is the same for all styles, as
> readers change style without loading the page again. To change it, replace
> [`page.html`](theme-files.md).
