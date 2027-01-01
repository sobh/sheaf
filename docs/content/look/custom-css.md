---
order: 1
tags: [css, customization, colours, theme]
---

# 🔧 Change a few things

```sh
sheaf theme
```

This makes `theme/custom.css`, with the usual settings in comments:

```text
site/
├── sheaf.toml
├── content/
└── theme/
    └── custom.css
```

Take the comment marks off a line to use it, or write any CSS:

```css
:root {
	--text-width: 105ch;
	--radius: 0;
	--accent-fg: light-dark(#0057b7, #8ec5ff);
}

h1 { text-align: center; }
```

What you write here wins over sheaf's own rules, whichever style the page has.
You do not need `!important` or a longer selector.

> [!TIP]
> Run `sheaf serve` while you work. The page reloads each time you save.

## 📋 What you can change

- [Sizes and colours](names.md): all names, and what each one is for
- [CSS examples](examples.md), ready to copy: tables, callouts, code, and more
- [Parts of a page](parts.md): all elements and classes, in tables

## 🔤 Fonts

Put font files in `static/fonts/`. Like all of `static/`, the folder is copied
to the top of the site:

```text
site/                           public/
├── sheaf.toml                  ├── custom.css
├── content/                    └── fonts/
├── static/                         ├── my-font.woff2
│   └── fonts/                      └── my-font-bold.woff2
│       ├── my-font.woff2
│       └── my-font-bold.woff2
└── theme/
    └── custom.css
```

Name the files in `custom.css`, one `@font-face` for each, and then use the
font:

```css
@font-face {
	font-family: "My Font";
	src: url("fonts/my-font.woff2") format("woff2");
	font-weight: 400;
	font-display: swap;
}

@font-face {
	font-family: "My Font";
	src: url("fonts/my-font-bold.woff2") format("woff2");
	font-weight: 700;
	font-display: swap;
}

:root { --font-sans: "My Font", sans-serif; }
```

> [!IMPORTANT]
> Write `fonts/…`, without a `/` in front. The font is then found also when the
> site is in a folder of its domain, such as `example.org/notes/`.

- **For code:** `code, pre { font-family: "My Mono", monospace; }`
- **For headings:** `h1, h2, h3 { font-family: "My Serif", serif; }`
- **For one style only:** write both in the style, as in [Several
  styles](several-styles.md#-a-font-for-one-style).
- **For two scripts,** such as Latin and Arabic, name both fonts:
  `--font-sans: "My Latin", "My Arabic", sans-serif`. The browser takes each
  letter from the first font that has it.

sheaf does not check the addresses in CSS. If the font does not show, compare
the name of the file with the one in `url()`.
