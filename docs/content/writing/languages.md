---
order: 9
tags: [languages, translation, multilingual, i18n, arabic, rtl]
---

# 🌍 Languages

A site is in English until you name another language in
[`sheaf.toml`](../reference/configuration.md#-language):

```toml
language = "ar"
```

Three things follow from it:

- The words of sheaf itself, such as "Search" and "On this page", and the names
  of callouts, are in that language. sheaf has them in English (`en`) and Arabic
  (`ar`).
- A language such as Arabic is written from right to left, and then the whole
  page is turned around: the pages are at the right, the headings at the left,
  and the arrows point the other way.
- Browsers and search engines know the language, for hyphens, fonts, and reading
  aloud.

Code, equations, and diagrams go from left to right in every language.

## 📄 One page in another language

Name the language in the page:

```markdown
---
language: ar
---

# مرحبا

> [!NOTE]
> هذه الصفحة بالعربية.
```

The text of this page goes from right to left, and its callouts are in Arabic.
The bars around it stay as in the rest of the site. In a site in Arabic, a page
with `language: en` is the other way round.

## 🔀 The same page in two languages

Name the site's other languages, each with the title of the site in it:

```toml
# sheaf.toml
title = "Notes"
language = "en"

[[translations]]
language = "ar"
title = "ملاحظاتي"
```

Then put the translations [beside the pages](#-beside-the-page), or [in a folder
for each language](#-in-a-folder-for-each-language). The site is the same.

### 📎 Beside the page

The translation of `page.md` is `page.ar.md`. What is not translated yet is easy
to see, so this is good for a few languages or a few translations:

```text
content/                    public/
├── index.md                ├── index.html
├── index.ar.md             ├── os/
└── os/                     │   ├── index.html
    ├── index.md            │   ├── arch.html
    ├── index.ar.md         │   └── void.html
    ├── arch.md             └── ar/
    ├── arch.ar.md              ├── index.html
    └── void.md                 └── os/
                                    ├── index.html
                                    └── arch.html
```

### 📁 In a folder for each language

The folder has the name of the language, and the same files in it. This is good
when everything is translated, or when each translator has a folder:

```text
content/
├── en/
│   ├── index.md
│   └── os/
│       ├── index.md
│       ├── arch.md
│       ├── void.md
│       └── disk.png
└── ar/
    ├── index.md
    └── os/
        ├── index.md
        └── arch.md
```

The pages of the first language are at the top of the site here too, not in
`en/`. They can also be at the top of `content/`, with only `ar/` as a folder.

- Links and `sections` are as if the folder were not there: in `ar/index.md`,
  `/os/arch.md` is `ar/os/arch.md`. So a page can be copied and translated without a
  change to its links.
- A translation uses the pictures and files of the first language, unless its own
  folder has them: `ar/os/arch.md` can show `disk.png` from `en/os/`.
- `exclude` takes the whole path, such as `ar/os/draft.md`.

You can use both ways in one site, but not for the same page: two files for one
page are an error.

### ⚙️ What sheaf does with them

The site in Arabic is in `ar/`, with navigation, an A–Z page, tags, and a search
of its own. A button in the top bar, 🌐, goes from a page to its translation. With
three languages or more it opens a list of them. With
[`settings-button`](../reference/configuration.md#-settings-button) the languages are in
the list with the other settings.

- **Links:** write them as always, to `arch.md`. In a translation they lead to the
  translation when there is one. A link to a heading needs the
  heading as it is in that language.
- **Pages that are not translated** are not in the navigation of that language.
  Links to them lead to the page in the site's first language, its search
  finds them too, and the button on them leads to the other home page.
- **Order:** a translation has the `order` and the `separator` of the page, unless
  it has its own. Its other front matter, such as `tags`, is only its own.
- **Folders:** translate `index.md` of a folder too, or the navigation shows the
  name of the folder.
- **Search engines:** with [`url`](../reference/configuration.md#-url), each page names
  its translations.

sheaf does not choose a language for a reader: the address decides it.

> [!NOTE]
> Only the languages in `sheaf.toml` count. Without `ar` there, `page.ar.md` is a
> page of its own, `page.ar.html`, and `ar/` is a folder like any other.

## ➕ Add a language

Put a file with the language's name in `theme/languages/`. Here it is French:

```text
notes/
├── sheaf.toml          # language = "fr"
├── content/
└── theme/
    └── languages/
        └── fr.toml
```

Each line has the English words, and then yours:

```toml
# theme/languages/fr.toml
"English" = "Français"
"Search" = "Recherche"
"On this page" = "Sur cette page"
"Note" = "Remarque"
"{n} results" = "{n} résultats"
```

sheaf fills in what is in braces, so keep it, in any place. The word for
`"English"` is what your language calls itself, for the button that leads to it.
Words that are not in the file stay in English.

[`sheaf theme --all`](../look/theme-files.md) copies `languages/ar.toml`, which
has all the words: give it another name, and translate it.

> [!NOTE]
> Words that sheaf does not know are an error, as they are often a typing mistake.

## ✏️ Change some words

The same works for a language that sheaf has. This calls the warnings of an
English site something else:

```toml
# theme/languages/en.toml
"Warning" = "Watch out"
```

## 🗺️ Names with a country

`language = "ar-EG"` has the words of `ar`. Those in
`theme/languages/ar-EG.toml`, if there is such a file, go first.
