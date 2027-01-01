---
order: 4
tags: [publishing]
---

# 🌍 Publish

```sh
sheaf build
```

```text
site/
├── sheaf.toml
├── content/
└── public/             # copy what is in here to your host
    ├── index.html
    └── …
```

`public/` now holds the whole website: HTML, CSS, and your files. It needs no
server program, so any host of static files will do. Copy the folder there:

```sh
rsync -a --delete public/ me@example.org:/var/www/notes/
```

> [!CAUTION]
> `--delete` removes files on the server that are not in `public/`. Check the
> path before you run it.

## 📍 The address

Tell sheaf where the site will be:

```toml
url = "https://example.org/notes/"
```

With this, pages name their own address for search engines and link previews,
and sheaf writes `sitemap.xml`. It also writes `robots.txt`, if the site is at
the top of its domain; elsewhere nothing reads one. Your own file of either name
in `static/` is used instead.

Links do not depend on `url`. The same build works at any address.

## 🔨 What the build does

- It writes `public/` only when there are no errors. A failed build leaves the
  last one as it was.
- It replaces the whole folder, so nothing old stays behind. Do not keep files
  of your own in there.
- It refuses a folder that has files and was not made by sheaf.

## 🙈 In git

Ignore what sheaf makes:

```text
/public/
/.sheaf/
```

They are at the top of the site. When the site is in a folder of a repository,
as `docs/`, write `/docs/public/` and `/docs/.sheaf/`:

```text
project/
├── .gitignore
├── src/
└── docs/
    ├── sheaf.toml
    ├── content/
    ├── public/         # ignored
    └── .sheaf/         # ignored
```

## 📚 More

- [Publish on GitHub, GitLab, or Codeberg](git-hosts.md) after each push
- [Check a site automatically](automatic-checks.md)
- [Add a search box](search.md)
- [Put the site in one file](one-file.md), to send it or to read it offline
- [Make a book of it](book.md), for a Kindle or another reader
