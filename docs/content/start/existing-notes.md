---
order: 3
tags: [migration, import, docusaurus, obsidian, readme, notes, folders]
---

# 📚 Bring your notes

Most folders of Markdown build as they are. Ask sheaf first; it writes nothing:

```sh
sheaf check ~/notes
```

Then correct what it lists. [Messages](../reference/messages.md) explains each
one.

To get a `sheaf.toml` with every setting explained, and a `.gitignore`, run
[`sheaf init`](../reference/commands.md#-init) there. Your notes stay as they are:

```sh
sheaf init ~/notes
```

## 🔧 Common repairs

| You have                                      | Do                                                   |
| --------------------------------------------- | ---------------------------------------------------- |
| A `README.md` as the page of a folder         | Nothing: [it works](../writing/pages.md#-the-page-of-a-folder) |
| A link to a folder without a page of its own  | Add one, or link to a page in the folder             |
| Files that are not for the site               | Name them in [`exclude`](../reference/configuration.md#-exclude) |
| Unfinished pages                              | Put `draft: true` in their front matter              |
| Wikilinks, `[[Page]]`                         | Write Markdown links: `[Page](page.md)`              |
| Pictures in raw HTML, `<img src="…">`         | Move them to [`static/`](../writing/pictures.md#-raw-html) |

## 🦖 From Docusaurus

Change two names in the front matter:

| Docusaurus         | sheaf   |
| ------------------ | ------- |
| `sidebar_position` | `order` |
| `sidebar_label`    | `nav`   |

sheaf ignores front matter that it does not know, so the rest can stay. Links
from the root, such as `/general/vpn`, work. MDX does not.

## 📁 Keep the Markdown apart

To have only Markdown in one folder, move it into `content/` and say so in
`sheaf.toml`:

```toml
content = "content"
```

```text
before                  after

notes/                  notes/
├── index.md            ├── sheaf.toml
└── os/                 └── content/
    ├── index.md            ├── index.md
    └── arch.md             └── os/
                                ├── index.md
                                └── arch.md
```

[Folders of a site](../reference/folders.md) shows where the rest goes.
