---
order: 3
tags: [front-matter, metadata, yaml, title, order, drafts]
---

# 🏷️ Front matter

Front matter is YAML between two `---` lines, at the very top of a page. Every
key is optional, and keys that sheaf does not know are ignored.

| Key           | Value          | Meaning                                                    |
| ------------- | -------------- | ---------------------------------------------------------- |
| `title`       | Text           | The title; otherwise the first `#` heading, then the file's name |
| `nav`         | Text           | A shorter name for the navigation                          |
| `order`       | A whole number | The place among its neighbours; low numbers first          |
| `description` | Text           | For search engines, link previews, and tag pages; otherwise the first paragraph |
| `tags`        | A list, or one | [Tags](../writing/tags.md)                                 |
| `language`    | `ar`, `en`     | [The language of the page](../writing/languages.md#-one-page-in-another-language), when it is not that of the site |
| `draft`       | `true`         | Leave the page out                                         |
| `separator`   | `true`         | A line above it in the [list of its section](../writing/navigation.md#-lists-in-the-top-bar) |
| `layout`      | `landing`      | A [landing page](../writing/landing-page.md)               |
| `buttons`     | A list         | Its buttons, each with a `title` and a `url`               |

[Translations](../writing/languages.md#-the-same-page-in-two-languages), such as
`page.ar.md` or `ar/page.md`, take `order` and `separator` from `page.md` when they have none.

In a folder's `index.md`, `nav`, `order`, and `separator` are for the folder, and
`tags` are for every page in it.

> [!NOTE]
> A link to a draft is an error, as the page does not exist.

Put quotes around text that has `: ` in it:

```yaml
---
title: "Arch: from the start"
---
```
