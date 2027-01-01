---
order: 4
tags: [folders, directories, structure, static, theme, content]
---

# 📁 Folders of a site

With `content = "content"`:

```text
site/
├── sheaf.toml      # the settings
├── content/        # the pages
├── static/         # copied to the top of the site
│   ├── fonts/
│   └── images/
├── theme/          # your changes to the look
│   ├── custom.css
│   └── styles/     # a file or a folder for each style
├── public/         # the finished site
└── .sheaf/         # finished diagrams and equations, and the build of serve
```

| Folder     | You write it | In git |
| ---------- | ------------ | ------ |
| `content/` | Yes          | Yes    |
| `static/`  | Optional     | Yes    |
| `theme/`   | Optional     | Yes    |
| `public/`  | No           | No     |
| `.sheaf/`  | No           | No     |

Without `content`, the pages are at the top of the site, next to `static/` and
`theme/`. Those two are then never read as pages.

## 💥 Two files for one place

A page, a file that a page links to, and a file in `static/` can want the same
place in the site. sheaf does not choose: it is an error that names the files.
Only `sitemap.xml` and `robots.txt` in `static/` replace those of sheaf.
