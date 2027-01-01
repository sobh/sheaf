---
nav: 🚀 Start
order: 1
tags: [getting-started]
---

# 🚀 Get started

1. [Install sheaf](install.md).
2. [Make your first site](first-site.md), in about five minutes.
3. Or [bring notes that you already have](existing-notes.md).

## 💡 The idea

A site is a folder, called the **root**. sheaf reads the Markdown in it and
writes a finished website into `public/`.

- A file is a page: `arch.md` becomes `arch.html`.
- A folder is a group of pages, and its `index.md` is the folder's own page. A
  `README.md` does when there is none.
- A folder at the top is a section, with a link in the top bar.

```text
notes/                  # the root
├── index.md            # the home page
├── os/                 # a section
│   ├── index.md        # the section's own page
│   └── arch.md         # a page in it
└── public/             # what sheaf writes
    ├── index.html
    └── os/
        ├── index.html
        └── arch.html
```

There is nothing to register. Add a file, and it is in the navigation.
