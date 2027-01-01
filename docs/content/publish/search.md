---
order: 2
tags: [search, pagefind, fuzzy, typos, keyboard, shortcuts, privacy]
---

# 🔍 Search

Every site has a search for all its text. You set up nothing, and it works in
`sheaf serve` too.

Readers open it with the magnifying glass at the top right, with `/`, or with
Ctrl+K (⌘K on a Mac):

| Key           | Does                                   |
| ------------- | -------------------------------------- |
| Enter         | Opens the first result, or the chosen one |
| ↓ and ↑       | Go through the results                 |
| Esc           | Closes the search                      |

## 🎯 What it finds

- **All the words** that the reader types, in any order, also as part of a longer
  word. Titles come first, then tags, headings, and text.
- **The heading above them**, so that a result leads to the right part of a long
  page.
- **Tags,** also with a `#` in front. The result shows the tag.
- **Code, tables, and equations** too, but not the text inside diagrams.
- **Words in other forms:** capitals and accents make no difference, so `cafe`
  finds "Café". In Arabic, vowel signs make none either, and أ, إ, and آ are the
  same as ا.

- **Words with a mistake:** a word that is nowhere on the site stands for the
  words that are most like it, so `pacmn` finds "pacman". The number of results
  then says "for similar words".

| The word has     | Mistakes that it can have |
| ---------------- | ------------------------- |
| 1 to 3 letters   | None                      |
| 4 to 7 letters   | 1                         |
| 8 letters or more | 2                        |

A mistake is a letter that is missing, added, or wrong, or two that are swapped.

It does not know the forms of a word, such as "ran" for "run".

## 💡 Other words for a page

Readers may look for a word that you did not use. Give it to the page as a
[tag](../writing/tags.md):

```markdown
---
tags: [configuration, options]
---

# Settings
```

Now `configuration` finds "Settings", also when the page does not have that word.

## ⚙️ How it works

sheaf writes the text of all pages to `search-index.js`. A browser fetches it only
when the reader opens the search, and looks through it on its own: no server and
no other site hears what they type.

> [!NOTE]
> The index is about as large as your text, and most servers compress it. For
> thousands of pages, use Pagefind instead, whose index comes in small parts.

The search needs JavaScript. Without it there is no button, and the A–Z page,
which has all pages and their headings, is still there. On a phone, the button
takes the place of the one for the A–Z page.

## 🚫 Another search, or none

```toml
search = ""
```

With [Pagefind](https://pagefind.app), readers get its search box:

1. Ask for it in `sheaf.toml`:

   ```toml
   search = "pagefind"
   ```

2. Run Pagefind after each build. It reads the site and adds its index:

   ```sh
   sheaf build && pagefind --site public
   ```

Its box removes itself when there is no index, which is always so in
`sheaf serve`.

> [!NOTE]
> Does your server send a Content-Security-Policy? Pagefind needs
> `'wasm-unsafe-eval'` in its `script-src`. See
> [scripts and styles](../reference/output.md#-scripts-and-styles) for the rest.
