---
order: 4
tags: [export, epub, ebook, kindle, kobo, offline, css]
---

# 📖 A book

Read the site on a Kindle, or in any other reader of EPUB books:

```sh
sheaf export -o notes.epub
```

Every page is a chapter, in the order of the menu. The contents have the pages in
their folders.

## 📲 On a Kindle

1. Open [Send to Kindle](https://www.amazon.com/sendtokindle) and sign in.
2. Drop the file there. It comes to the device in some minutes.

Amazon gets the book then. For private notes, use a reader that opens EPUB files
from a cable, such as a Kobo, or a program on your computer or phone.

Send the file again after you change the site. A reader knows it as the same book by
the [`url`](../reference/configuration.md#-url) of the site, or else its title.

## 🔀 What is different

| On the site              | In the book                                            |
| ------------------------ | ------------------------------------------------------ |
| Styles and colours       | The letters and colours that the reader chooses        |
| Tabs for code            | All of them, one below the other, with their names     |
| Long lines of code       | Go on in the next line                                 |
| Mermaid diagrams         | Pictures on white                                      |
| Equations                | The same, if the device knows MathML                   |
| A link to a PDF          | Leads to the published site, if `url` is set           |
| Pictures from other sites | A link to the picture                                 |
| Search, tags, A–Z        | Not there; the device has its own search               |
| HTML of your own         | Stays, without scripts and forms                       |

Each [language](../writing/languages.md) gets a book: `notes.epub` and
`notes.ar.epub`. Pages turn from right to left in an Arabic one.

## 🎨 Change the look

Put an `epub.css` in the [theme folder](../look/theme-files.md). It takes the place
of the built-in one; copy that with `sheaf theme --all` to start from it.

```css
/* theme/epub.css */
pre {
	border: none;
	border-left: .2em solid;
}
```

Keep it short, as each device knows other CSS. If you have
[`epubcheck`](https://www.w3.org/publishing/epubcheck/), `epubcheck notes.epub`
finds what a book may not have.
