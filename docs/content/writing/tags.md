---
order: 7
tags: [tags, labels, categories, keywords, search]
---

# 🏷️ Tags

Write tags in the front matter of a page:

```yaml
---
tags: [linux, network]
---
```

For one tag, `tags: linux` is enough.

To show them, turn them on in `sheaf.toml`:

```toml
tags = true
```

sheaf then shows the tags at the end of the page, makes a page for each tag, and
lists all of them on `tags.html`. The label in the top bar leads there; it
appears once a page has a tag.

On that page, readers can type a part of a name to see only the tags that have
it. The field needs JavaScript; without it, all tags are there.

The [search](../publish/search.md#-other-words-for-a-page) finds a page by its
tags too, so a tag can be another word for what the page is about. That works
without the setting as well.

## 📁 A whole folder

Tags in a folder's `index.md` count for every page in the folder, and in the
folders below it. A page cannot refuse them.

```text
content/
└── os/
    ├── index.md        # tags: [os]
    ├── arch.md         # tags: [linux]      it has: linux, os
    └── bsd/
        └── openbsd.md  # no tags            it has: os
```

## 📏 How a tag is written

Case, spaces, and signs do not matter: `Open BSD` and `open-bsd` are the same
tag, shown as `open-bsd`. Letters, digits, `+`, and `_` stay, and everything
else becomes `-`. So `c++` is a tag of its own, and `c#` is the same tag as `c`.

A `#word` in the text is not a tag.
