---
order: 3
tags: [links, anchors, headings, backlinks, broken-links]
---

# 🔗 Links

Link to the Markdown file, not to the page that it becomes. The link then works
in your editor and on GitHub too:

| You write              | It means                                    |
| ---------------------- | ------------------------------------------- |
| `arch.md`              | A page in the same folder                   |
| `../os/arch.md`        | From this file, up and down the folders     |
| `/os/arch` or `/os/arch.md` | From the top of the pages              |
| `../os/`               | A folder: its `index.md` or `README.md`     |
| `#install`             | A heading on this page                      |
| `arch.md#install`      | A heading on another page                   |
| `https://example.org`  | Another site; sheaf does not check it       |

For example, with these pages:

```text
content/
├── index.md
├── general/
│   └── vpn.md          # you write here
└── os/
    ├── index.md
    └── arch.md
```

| In `general/vpn.md`, a link to | From this file  | From the top of the pages |
| ------------------------------ | --------------- | ------------------------- |
| `os/arch.md`                   | `../os/arch.md` | `/os/arch.md`             |
| `os/index.md`                  | `../os/`        | `/os/`                    |
| `index.md`                     | `../index.md`   | `/`                       |

Every link in the finished site is relative. It works at the top of a domain, in
a folder of one, and opened from a disk.

## ✅ What is checked

`sheaf check`, `sheaf build`, and `sheaf serve` all report a link whose page,
file, or heading does not exist:

```text
os/void.md:12: link to ../arch.md: no such page
os/void.md:20: link to arch.md#instal: no heading #instal in os/arch.md
```

Both are errors, so nothing is built until they are right. A link that leads out
of the site's pages is only a warning, and stays as you wrote it.

> [!NOTE]
> Links in raw HTML, such as `<a href="…">`, are not checked or changed.

## 👈 Linked from

When a page links to another, the other page shows it at the right, under the
icon of a chain. There is nothing to write for it.
