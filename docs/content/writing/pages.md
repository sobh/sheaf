---
order: 1
tags: [pages, folders, sections, index, readme, drafts, front-matter, urls]
---

# 📄 Pages and folders

Every `.md` file is a page. The address follows the path:

| File                  | Page                    |
| --------------------- | ----------------------- |
| `index.md`            | `index.html`, the home page |
| `os/index.md`         | `os/index.html`, the page of the folder `os` |
| `os/arch.md`          | `os/arch.html`          |
| `bsd/README.md`       | `bsd/index.html`, as `bsd` has no `index.md` |

As folders:

```text
content/                public/
├── index.md            ├── index.html
├── os/                 ├── os/
│   ├── index.md        │   ├── index.html
│   └── arch.md         │   └── arch.html
└── bsd/                └── bsd/
    └── README.md           └── index.html
```

## 🏠 The page of a folder

It is the first of these that the folder has:

1. `index.md`
2. `README.md`, in capitals or not, so a folder that reads well on GitHub works
   as it is

With both, `README.md` is an ordinary page, `README.html`. To leave it out, name
it in [`exclude`](../reference/configuration.md#-exclude). An `index.md` that is a
draft does not count.

A folder can also have neither. It is then a name in the navigation, made from
the folder's name, that is not a link.

Where these pages say `index.md`, a `README.md` in its place does the same.

## 📛 The title

The title is the first of these that the page has:

1. `title` in the front matter
2. The first `#` heading
3. The file's name: `my_first-page.md` is "My first page"

sheaf does not write the title on the page again, so start a page with a `#`
heading.

## 📋 Front matter

Settings for one page go at its top, between two `---` lines. All are optional:

```yaml
---
title: Install Arch Linux
nav: Arch
order: 2
description: From the first boot to a desktop.
tags: [linux, os]
draft: true
---
```

[Front matter](../reference/front-matter.md) explains each one.

## 🙈 What is left out

- Files and folders whose name starts with a dot
- `node_modules`
- Pages with `draft: true`
- What [`exclude`](../reference/configuration.md#-exclude) names
- Earlier builds: any folder that sheaf wrote
