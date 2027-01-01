---
order: 2
tags:
  - settings
  - configuration
  - config
  - options
  - preferences
  - sheaf-toml
  - toml
  - url
  - icons
  - links
---

# ⚙️ Configuration

Settings are in `sheaf.toml`, at the top of the site. The file and every key in
it are optional. A key that sheaf does not know is an error, so a typing mistake
does not go unseen.

Most sites need only a few:

```toml
title = "Notes"
content = "content"
style = "cards"
switches = ["mode", "style"]
```

The [full example](#-full-example) at the end of this page has every key, with
comments. [`sheaf config`](commands.md#-config) prints it, with every key off.

> [!IMPORTANT]
> Put `[[translations]]`, `[[links]]`, `[mermaid]`, and `[math]` last. In TOML, a
> key below one belongs to it.

| Key                                    | Without it                           |
| -------------------------------------- | ------------------------------------ |
| [`title`](#-title)                     | The title of the home page           |
| [`language`](#-language)               | `"en"`                               |
| [`translations`](#-translations)       | One language                         |
| [`content`](#-content)                 | The pages are at the top of the site |
| [`url`](#-url)                         | No `sitemap.xml`, no canonical links |
| [`sections`](#-sections)               | By `order`, then A–Z                 |
| [`dropdown-levels`](#-dropdown-levels) | `1`                                  |
| [`line-numbers`](#-line-numbers)       | `true`                               |
| [`pages-index`](#-pages-index)         | `true`                               |
| [`tags`](#-tags)                       | `false`                              |
| [`exclude`](#-exclude)                 | Nothing is left out                  |
| [`search`](#-search)                   | `"built-in"`                         |
| [`style`](#-style)                     | `cards`                              |
| [`temperature`](#-temperature)         | `neutral`                            |
| [`switches`](#-switches)               | No buttons                           |
| [`styles`](#-styles)                   | Every style                          |
| [`temperatures`](#-temperatures)       | All five                             |
| [`settings-button`](#-settings-button) | `false`                              |
| [`icon-order`](#-icon-order)           | The search first, then your links    |
| [`links`](#-links)                     | Only the icons of sheaf              |
| [`mermaid.command`](#-mermaidcommand)  | `mmdc`                               |
| [`math.command`](#-mathcommand)        | `pandoc`                             |

## 📛 title

The name in the top bar, and in the title of every page. Without a home page
either, it is the name of the folder.

## 💬 language

The language of the site: `"en"`, `"ar"`, `"pt-BR"`. The words of sheaf are in
it, and a site in Arabic, Hebrew, Persian, or Urdu is from right to left.
sheaf has its words in English and Arabic; [you can add a
language](../writing/languages.md#-add-a-language). A page can [have another
one](../writing/languages.md#-one-page-in-another-language).

## 🔀 translations

The other languages of the site, one `[[translations]]` for each:

```toml
[[translations]]
language = "ar"
title = "ملاحظاتي"
```

`language` is needed. Without `title`, it is the same as in the first language.
[The translation of `page.md`](../writing/languages.md#-the-same-page-in-two-languages)
is then `page.ar.md`, or `ar/page.md`.

## 📁 content

The folder of the pages, inside the site. Then only Markdown has to be in it,
and [the rest stays beside it](folders.md).

Paths in `sections` and `exclude` start in this folder. So do links that start
with `/`.

## 🌍 url

The address where the site will be. It starts with `http://` or `https://`, and
has no user name, query, or `#`. [Publish](../publish/index.md#-the-address)
says what it is for.

## 📚 sections

The order of the folders in the top bar. Folders that are not in the list come
after it. A name without pages gives a warning.

## 🔽 dropdown-levels

How much a section shows when readers point at it in the top bar:

| Value | The list has                                        |
| ----- | --------------------------------------------------- |
| `0`   | Nothing: there are no lists                         |
| `1`   | The pages and the folders in the section            |
| `2`   | Also what is in those folders, and so on for `3`    |

A phone has no lists, as there is nothing to point with. The menu button shows
the same pages.

## 🔢 line-numbers

`false` leaves the numbers beside the lines of code out. One block can [say
otherwise](../writing/markdown.md#line-numbers).

## 🔤 pages-index

`false` leaves the A–Z page, which lists every page and its headings, and its
button in the top bar out. Keep it for readers without JavaScript: they have no
search.

## 🔖 tags

`true` shows the [tags](../writing/tags.md) of the pages: below each page, on a
page for each tag, and with a button in the top bar. While no page has a tag,
there is nothing of this.

Search finds pages by their tags in any case.

## 🚫 exclude

Files and folders to leave out. A folder takes everything in it along. In a
name, `*` stands for any characters except `/`, and `?` for one:

```toml
exclude = ["README.md", "drafts", "*/old", "notes/2019-*.md"]
```

With that list:

```text
content/
├── README.md           # left out
├── drafts/             # left out, with all that is in it
├── guide/
│   ├── README.md       # stays
│   └── old/            # left out
└── notes/
    ├── 2019-trip.md    # left out
    └── 2020-trip.md    # stays
```

A path starts at the top of the pages: `README.md` is only the one there, and
`*/README.md` are those one folder down.

## 🔍 search

`"built-in"`, `"pagefind"`, or `""` for none. See [Search](../publish/search.md).

## 🎭 style

`"plain"`, `"airy"`, `"compact"`, `"cards"`, or [a style of your
own](../look/own-style.md). Without it: the first of [`styles`](#-styles), or else
`"cards"`.

## 🔥 temperature

`"cold"`, `"cool"`, `"neutral"`, `"warm"`, or `"hot"`. See
[Temperatures](../look/index.md#-temperatures).

## 🔘 switches

A list of `"mode"`, `"temperature"`, and `"style"`. Each one adds
[a button for readers](../look/index.md#-buttons-for-readers).

## 👗 styles

The styles that readers can choose, sheaf's and yours, in the order of the list:

```toml
styles = ["paper", "cards", "plain"]
```

Without it they can choose every style: sheaf's four, then yours from A to Z.
`style` has to be one of them. The list shows with `"style"` in `switches`.

## 🌈 temperatures

The same for the temperatures:

```toml
temperatures = ["cool", "neutral", "warm"]
```

Without it readers can choose all five. `temperature` has to be one of them;
without that, readers see `neutral` first, or the first one here when `neutral`
is not in the list. The list shows with `"temperature"` in `switches`.

## 🧰 settings-button

`true` puts all that readers can change behind
[one button](../look/index.md#one-button-for-all), ⚙️: what `switches` names,
and the languages of the site.

## 🔢 icon-order

The order of the icons at the end of the top bar. Each has the name of its key:

| Name           | What it is                                             |
| -------------- | ------------------------------------------------------ |
| `search`       | The search                                             |
| `links`        | Your links, in their own order                         |
| `pages-index`  | The A–Z page                                           |
| `tags`         | The tags                                               |
| `translations` | The languages                                          |
| `switches`     | The buttons for readers, or the one `settings-button`  |

That is the order without it. Name only those that you want first; the rest
follow in their usual order:

```toml
icon-order = ["switches", "search"]
```

It orders the icons and does not show them: each has its own key for that. With
`settings-button` the languages are behind that button, so `translations` does
nothing.

## 🧷 links

Links of your own at the right of the top bar, after the search. Write one
`[[links]]` for each, in the order that you want:

```toml
[[links]]
title = "GitHub"
url = "https://github.com/me/notes"
icon = "github"

[[links]]
title = "Forum"
url = "https://forum.example/"
```

| Key       | What                                                          |
| --------- | ------------------------------------------------------------- |
| `title`   | The name; with an icon, readers see it when they point at it  |
| `url`     | Starts with `https://`, `http://`, or `mailto:`               |
| `icon`    | Optional: a name or a picture, as below                       |
| `new-tab` | Optional: `true` opens the link in a new tab                  |

sheaf has a few icons of its own, and a picture of yours works too:

| `icon`             | What it shows                                              |
| ------------------ | ---------------------------------------------------------- |
| `"github"`         | The cat of GitHub                                          |
| `"gitlab"`         | The fox of GitLab                                          |
| `"codeberg"`       | The mountain of Codeberg                                   |
| `"forgejo"`        | The two branches of Forgejo                                |
| `"sourcehut"`      | The circle of SourceHut                                    |
| `"git"`            | A branch, for any other place with code                    |
| `"blog"`           | A quill, for a blog                                        |
| `"images/me.svg"`  | A picture of your own, in [`static/`](folders.md)          |

Only the shape of the picture counts: it takes the colour of the other icons, in
light and dark mode. Without `icon`, readers see the title. On a phone, such a
link is in the menu, below the pages.

### 🗃️ Several links behind one icon

When your code is in several places, one icon can open a list of them. Give the
link a `[[links.menu]]` for each, in the place of its `url`:

```toml
[[links]]
title = "Source"
icon = "git"

[[links.menu]]
title = "GitHub"
url = "https://github.com/me/notes"
icon = "github"

[[links.menu]]
title = "Codeberg"
url = "https://codeberg.org/me/notes"
icon = "codeberg"
```

The list opens when a reader points at the icon or presses it, without JavaScript.
The link itself needs an `icon`; for those in the list it is optional. A list
cannot have another list in it.

`new-tab = true` below `[[links]]` is for the whole list; below one
`[[links.menu]]` it is for that link only.

## 📊 mermaid.command

The program that draws [diagrams](../writing/diagrams.md). `""` leaves them as
code.

## 🧮 math.command

The program that converts [equations](../writing/mathematics.md). `""` turns
mathematics off, and dollars are only text.

## 📖 Full example

Every key, with what it does. Copy it, and delete what you do not need:

```toml
# sheaf.toml: the settings of this site. Every key is optional.

# The name of the site: in the top bar, and in the title of every page.
# Without it: the title of the home page, or else the name of this folder.
title = "Notes"

# The language of the site: "en", "ar", "pt-BR". The words of sheaf are in it, if
# sheaf or theme/languages/ has them, and Arabic and others are from right to
# left. A page can have another one, with "language" in its front matter.
# Without it: "en".
language = "en"

# The folder with the Markdown, from the folder of this file. static/, theme/
# and public/ stay next to this file.
# Without it: the Markdown is in the same folder as this file.
content = "content"

# The address where the site will be published, with http:// or https://.
# It is for search engines and link previews: canonical links and sitemap.xml,
# and robots.txt when the site is at the top of its domain.
# Without it: none of these. Links between pages work either way.
url = "https://example.org/notes/"

# The order of the sections in the top bar. A section is a folder at the top of
# the pages; use the folder's name, not its title. The rest come after these.
# Without it: by "order" in each folder's index.md, then A-Z.
sections = ["software", "trading"]

# The list below a section in the top bar, for readers who point at it: how many
# levels of pages and folders it has. 0 turns the lists off.
# Without it: 1, what is right in the section.
dropdown-levels = 1

# Numbers beside the lines of code, where the language is named.
# Without it: true.
line-numbers = true

# The A-Z page, with every page and its headings, and its button in the top bar.
# Without it: true.
pages-index = true

# The tags of the pages: below each page, on a page for each tag, and with a
# button in the top bar, once a page has a tag. Search knows them in any case.
# Without it: false.
tags = true

# Files and folders to leave out of the site, from the top of the pages.
# A folder takes all that is in it along. * is any text without a /, and ? is
# one character: "drafts", "*/old", "notes/2019-*.md".
# Without it: nothing is left out. Pages with "draft: true" always are.
exclude = ["lists/scripts"]

# The search, with a button in the top bar: "built-in", "pagefind", or "" for
# none. With "pagefind", run this after each build: pagefind --site public
# Without it: "built-in".
search = "built-in"

# The look: "plain", "airy", "compact", "cards", or a style of your own, which
# is the name of a file in theme/styles/ without .css, or of a folder there.
# Without it: "cards".
style = "cards"

# How warm the greys and the background are:
# "cold", "cool", "neutral", "warm" or "hot".
# Without it: "neutral".
temperature = "neutral"

# The buttons at the top right, for what readers can change themselves:
#   "mode"         light, dark, or as their system
#   "temperature"  those in "temperatures" below
#   "style"        those in "styles" below
# What is set above is what they see first. Their browser keeps the choice.
# Without it: no buttons, and no script for them.
switches = ["mode", "temperature", "style"]

# The styles that readers can choose, in this order. "style" above is one of them.
# Without it: all of them, sheaf's first, then yours.
styles = ["cards", "plain", "airy", "compact"]

# The temperatures that readers can choose, in this order. "temperature" above is
# one of them.
# Without it: all five.
temperatures = ["cool", "neutral", "warm"]

# One button for all of those and the languages, in place of one each.
# Without it: false.
settings-button = true

# The icons at the end of the top bar that come first, in this order. The names are
# search, links, pages-index, tags, translations, and switches.
# Without it: that order.
icon-order = ["search", "links", "switches"]

# The other languages of the site, one [[translations]] for each. The translation
# of page.md is page.ar.md or ar/page.md, and its site is in ar/. "title" is the name of the
# site in that language; without it, the one above.
# Keep them below all the keys above, which would belong to them otherwise.
# Without it: one language, and no button for others.
[[translations]]
language = "ar"
title = "ملاحظات"

# Links of your own at the right of the top bar, one [[links]] for each, in this
# order. "title" and "url" are needed; the url starts with https://, http:// or
# mailto:. "icon" is "github", "gitlab", "codeberg", "forgejo", "sourcehut",
# "git" (a branch, for any other place with code), "blog" (a quill), or a picture
# in static/, such as "images/me.svg". It takes the colour of the other icons.
# Without "icon", the title is shown, and on a phone it is in the menu.
# Keep them below all the keys above, which would belong to the link otherwise.
# A link with an "icon" can have a menu in the place of its url: one
# [[links.menu]] for each link in it, with the same keys. "new-tab" opens a link in
# a new tab, and on one with a menu it does so for all of it.
# Without it: only the icons of sheaf.
[[links]]
title = "Source"
icon = "git"
new-tab = true

[[links.menu]]
title = "GitHub"
url = "https://github.com/me/notes"
icon = "github"

[[links.menu]]
title = "Codeberg"
url = "https://codeberg.org/me/notes"
icon = "codeberg"

[[links]]
title = "Forum"
url = "https://forum.example/"

# Diagrams. Keep this part and the next last: a key below [mermaid] belongs to
# it.
[mermaid]

# The program that draws mermaid blocks when the site is built: a name on your
# PATH, or a full path. sheaf runs it, so build only sites that you trust.
# "" turns it off, and diagrams stay as code.
# Without it: "mmdc".
command = "mmdc"

# Mathematics: equations between dollars.
[math]

# The program that converts equations when the site is built, as above.
# "" turns mathematics off, and dollars are only text.
# Without it: "pandoc".
command = "pandoc"
```
