---
order: 4
tags: [pictures, images, svg, files, attachments, pdf, static, html, dark-mode]
---

# 🖼️ Pictures and files

Link to a file, and sheaf copies it into the site:

```markdown
![A hill](hill.svg)

The [full report](report.pdf).
```

Both files are next to the page:

```text
content/
└── walks/
    ├── north.md        # the page with the links
    ├── hill.svg        # copied
    ├── report.pdf      # copied
    └── hill-draft.svg  # no page links to it: not copied
```

A file that no page links to is not copied, so drafts and sources next to your
pages stay private.

## 📦 The `static/` folder

`static/` is next to `sheaf.toml`. All of it is copied to the top of the site,
linked or not. Use it for:

- A `favicon.ico`, or a `CNAME` for GitHub Pages
- Pictures, when `content/` should hold only Markdown
- [Fonts](../look/custom-css.md#-fonts), in `static/fonts/`

```text
site/                           public/
├── sheaf.toml                  ├── favicon.ico
├── content/                    ├── images/
│   └── walks/                  │   └── hill.svg
│       └── north.md            └── walks/
└── static/                         └── north.html
    ├── favicon.ico
    └── images/
        └── hill.svg
```

A page finds a file there as if it were among the pages. With the picture in
`static/images/hill.svg`, write:

```markdown
![A hill](/images/hill.svg)
```

## 🎨 An SVG that suits the theme

Give your own SVG no background, and the page shows through in every style and
temperature: leave out the `<rect>` that fills the whole picture.

For lines and text, write one set of colours for light and one for dark:

```svg
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 60" width="200" height="60">
  <style>
    svg { --ink: #27272a; }
    @media (prefers-color-scheme: dark) {
      svg { --ink: #e4e4e7; }
    }
    text { fill: var(--ink); }
    rect { fill: none; stroke: var(--ink); }
  </style>
  <rect x="10" y="10" width="180" height="40" rx="8"/>
  <text x="100" y="35" text-anchor="middle">A box</text>
</svg>
```

For a grey area, use the colour of the text and make it mostly transparent, as in
`fill: var(--ink); opacity: 0.07`. A fixed grey looks cold on a warm page.

The picture follows the mode button of the site too, not only the system.

> [!NOTE]
> A picture cannot use the colours of the theme, such as `var(--accent)`: a
> browser keeps an SVG file apart from the page. Choose colours that are easy to
> read on all the greys.

## 🌐 Raw HTML

> [!WARNING]
> sheaf does not look into HTML. A file that only `<img src="…">` names is not
> copied, and there is no warning.

Put such a file in `static/`, with the path that the HTML expects.

## 🚫 What is never copied

Hidden files, and files outside the site, even through a symbolic link. sheaf
warns and leaves the link as it is.
