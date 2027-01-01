---
order: 3
tags: [export, single-file, html, offline, sharing, pdf, print]
---

# 📦 One file

Send the whole site to somebody, or keep it to read offline:

```sh
sheaf export
```

This makes one HTML file with the name of the site's folder. Every page is in it,
with the pictures, the styles, and the search. It opens in any recent browser with
a double click, and needs neither the internet nor sheaf.

```text
notes/
├── sheaf.toml
├── content/
└── notes.html          # the whole site
```

For another name or place, use `-o`:

```sh
sheaf export -o ~/Documents/my-notes.html
```

> [!CAUTION]
> Everybody who gets the file can read all pages. Look at what is in the site
> before you send it: [`exclude`](../reference/configuration.md#-exclude) and
> [drafts](../writing/pages.md) keep pages out.

For a Kindle, make [a book](book.md) instead.

## 🔍 What is the same

- One page shows at a time, with its menus, and the browser's Back button works.
- The search, the tags, the tabs, the diagrams, and the buttons for the look work
  as on the site.
- Your own style and `custom.css` are in the file.
- Without JavaScript, as in the preview of a mail program, links between pages
  still work. The search and the buttons are not there then.

## 🔀 What is different

| On the site                 | In the file                                           |
| --------------------------- | ----------------------------------------------------- |
| `os/arch.html#disks`        | `#os/arch:disks`                                      |
| A link to a PDF             | Saves the PDF, which is in the file                   |
| `search = "pagefind"`       | sheaf's own search, as Pagefind needs a server        |
| Files that no page names    | Not there, even from `static/`                        |
| Pictures from other sites   | Still come from there, and need the internet          |

A file grows with its pictures, which take a third more room than on disk.

## 🌍 Several languages

Each [language](../writing/languages.md) gets a file: `notes.html` and
`notes.ar.html`. A page without a translation is in both, so that no link is dead.
There is no button to change the language.

## 🖨️ On paper

Printing the file prints every page of the site, each from a new sheet, without
the menus. Choose "Save as PDF" in the print window to get a PDF.

## 🙈 In git

Ignore the file, as it is made from the rest:

```text
/notes.html
```
