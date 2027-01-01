---
order: 6
tags: [template, html, go, theme, customization, layout]
---

# 🧩 Template

`page.html` makes every page, those of sheaf included. It is a Go
[`html/template`](https://pkg.go.dev/html/template). To change it, copy it with
[`sheaf theme --all`](../look/theme-files.md) and keep `page.html`.

A small one that works:

```html
<!DOCTYPE html>
<html lang="{{.Site.Words.Language}}" dir="{{.Site.Words.Direction}}">
<head>
<meta charset="utf-8">
<title>{{.Page.Title}}</title>
<link rel="stylesheet" href="{{.Root}}colors.css">
</head>
<body>
<nav>{{range .Menu}}{{with .Href}}<a href="{{.}}">{{end}}{{.Label}}{{if .Href}}</a>{{end}} {{end}}</nav>
<main>{{.Content}}</main>
</body>
</html>
```

## 📄 The page

| Name                                  | What                                            |
| ------------------------------------- | ----------------------------------------------- |
| `.Content`                            | The HTML of the page                            |
| `.Pages`                              | All pages, for [one file](../publish/one-file.md), in the place of `{{template "page" .}}`; empty for a site |
| `.Page.Title`, `.Page.Description`    | As in the front matter, or what stands for them |
| `.Root`                               | The way to the top of the site: empty, `../`, `../../` |
| `.Canonical`                          | The full address; empty without `url`           |
| `.Language`, `.Direction`             | The page's own, such as `ar` and `rtl`; empty when it is that of the site |
| `.Languages`                          | The site's other languages: `.Name`, `.Code`, and `.Href` to this page, or else to the home page |
| `.Alternates`                         | The page in every language, with `.Code` and the full address, `.URL`; empty without `url` or a translation |
| `.Generated`                          | True for the A–Z and the tag pages              |
| `.Landing`                            | True for a [landing page](../writing/landing-page.md); its title, line, and buttons are in `.Content` |
| `.TOC`                                | Headings, each with `.Level`, `.ID`, `.Text`, and the `.Children` under it |
| `.Nested`                             | Whether one of them has children                |
| `.Tags`                               | The page's tags, as links; none without [`tags = true`](configuration.md#-tags) |
| `.Backlinks`                          | The pages that link here, as links              |
| `.Breadcrumbs`                        | The folders above, as links                     |
| `.Prev`, `.Next`                      | A link, or nothing                              |

Put `.Root` in front of the name of a file at the top of the site, so that it is
found from every folder.

## 🌐 The site

| Name                            | What                                                   |
| ------------------------------- | ------------------------------------------------------ |
| `.Home`                         | The way to the home page                               |
| `.Sections`                     | The sections: links with `.Children`, for the dropdowns |
| `.Menu`                         | The left part: links that also have `.Children` and `.Open` |
| `.Links`                        | [`links`](configuration.md#-links), each with `.Label`, `.Href` or `.Menu` (more links), `.NewTab`, and `.IconName` or `.Icon` |
| `.TextLinks`                    | Those of them without an icon                          |
| `.AZ`, `.TagIndex`              | The way to those pages; `.TagIndex` is empty when no tags show, and `.AZ` with [`pages-index = false`](configuration.md#-pages-index) |
| `.AZCurrent`, `.TagsCurrent`    | True on those pages                                    |
| `.Site.Title`, `.Site.URL`      | From `sheaf.toml`                                      |
| `.Site.Words.Language`          | [`language`](configuration.md#-language)                    |
| `.Site.Words.Direction`         | `ltr` or `rtl`                                         |
| `.Site.Words.Script`            | Not empty when the site has a `words.js`, for the scripts |
| `.Words`, `.SearchIndex`        | The way to `words.js` and `search-index.js` of this language |
| `.Site.Search`                  | `"built-in"`, `"pagefind"`, or empty                   |
| `.Site.Style`, `.Site.Styles`   | The style, and those that the page loads               |
| `.Site.Temperature`             | The temperature, or empty                              |
| `.Site.Temperatures`            | Those that a reader can choose                         |
| `.Site.Switches`                | The names of the buttons, as in `sheaf.toml`          |
| `.Site.Menus`                   | The buttons: each has `.Name`, `.Label`, and `.Choices`, with a `.Value` and a `.Label` |
| `.Site.SettingsButton`          | True when one button has all of those                  |
| `.Site.Icons`                   | The names of the icons, all of them, [in order](configuration.md#-icon-order) |
| `.Site.Custom`                  | True when there is a `custom.css`                      |
| `.Site.Light`, `.Site.Dark`     | The background in each mode                            |

A **link** has `.Label`, `.Href`, and `.Current`. `.Href` is empty for a folder
without a page of its own.

## 💬 Words

`{{t "Search"}}` is that word in the language of the site. It takes the English
words that [`languages/ar.toml`](../writing/languages.md#-add-a-language) has;
others stay as they are.

> [!NOTE]
> A name that does not exist is an error, with the line in `page.html`.
