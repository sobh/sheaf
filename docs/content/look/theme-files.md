---
order: 8
tags: [theme, css, template, palette, colours, customization]
---

# 🗂️ Theme files

A file in `theme/` takes the place of sheaf's file with the same name. This is
how to change the HTML, or to use another palette.

> [!IMPORTANT]
> A file that you replace no longer changes when you update sheaf. Use
> [`custom.css`](custom-css.md) when it is enough.

```sh
sheaf theme --all    # copies every file into theme/
```

```text
theme/
├── page.html
├── colors.css
├── epub.css
├── style.css
├── styles/
│   ├── airy.css
│   ├── cards.css
│   ├── compact.css
│   └── plain.css
├── fonts/
│   ├── latinmodern-math.woff2
│   ├── libertinus-math.woff2
│   ├── stix-two-math.woff2
│   └── *.txt            # the licence of each
├── languages/
│   └── ar.toml
├── highlight.css
├── search.js
├── sheaf.js
└── switch.js
```

Delete the files that you do not change.

| File            | What                                                     |
| --------------- | -------------------------------------------------------- |
| `page.html`     | The [template](../reference/template.md) of every page   |
| `colors.css`    | The palette: every colour, in light and dark mode        |
| `style.css`     | The layout and the type, for all styles                  |
| `styles/*.css`  | What each style adds                                     |
| `epub.css`      | The look of [a book](../publish/book.md), which has no other style |
| `fonts/`        | The fonts of equations, and their licences               |
| `languages/*.toml` | The words of sheaf in [other languages](../writing/languages.md#-add-a-language) |
| `highlight.css` | Code, in the colours named `--syntax-…`                  |
| `search.js`     | The search                                               |
| `sheaf.js`      | The dragged widths of the left and right parts, and other comforts |
| `switch.js`     | The buttons of `switches`                                |

`sheaf theme` never writes over a file. If one is already there, it stops and
copies nothing.

## 📎 Other files

Any other file in `theme/`, such as a texture that your CSS uses, is copied to
the top of the site. Fonts go in [`static/fonts/`](custom-css.md#-fonts).

## 🎨 Another palette

Replace `colors.css` with a file that gives the same names other colours: light
mode first, then dark mode in `@media (prefers-color-scheme: dark)`.

Temperatures work only when the palette has all five greys, as
`--color-cold-50` and so on. Without them, `temperature` in `sheaf.toml` is an
error.
