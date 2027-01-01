---
order: 2
tags: [tutorial, init, example, serve, build, live-reload]
---

# 🌱 Your first site

> [!TIP]
> [`sheaf init garden`](../reference/commands.md#-init) makes an empty site with
> every setting explained. Here you make each file yourself, to see what it is
> for.

## 📁 1. Make the files

```sh
mkdir -p garden/content/plants
cd garden
```

Write the home page, `content/index.md`:

```markdown
# My garden

What grows here, and how. Start with the [plants](plants/index.md).
```

Write the page of the folder, `content/plants/index.md`:

```markdown
# Plants

- [Mint](mint.md)
```

And a page in it, `content/plants/mint.md`:

```markdown
---
tags: [herbs]
---

# Mint

> [!WARNING]
> Keep it in a pot. It takes over a bed.

## Water

Every second day in summer.
```

## 🔧 2. Add the settings

Write `sheaf.toml`, next to `content/`:

```toml
title = "My garden"
content = "content"
tags = true
switches = ["mode", "style"]
```

The folder is now:

```text
garden/
├── sheaf.toml
└── content/
    ├── index.md
    └── plants/
        ├── index.md
        └── mint.md
```

## 👀 3. Look at it

```sh
sheaf serve
```

Open <http://127.0.0.1:8080>. Change `mint.md` and save it: the page in the
browser reloads itself. Press `Ctrl+C` in the terminal to stop.

## 💔 4. Break a link

Change `mint.md` to `mnit.md` in `content/plants/index.md`, and save. The
terminal says where the mistake is, and the browser keeps the last good page:

```text
content/plants/index.md:3: link to mnit.md: no such page
```

Put it right again.

## 🔨 5. Build it

```sh
sheaf build
```

```text
garden/
├── sheaf.toml
├── content/
├── .sheaf/             # made by sheaf serve
└── public/             # made by sheaf build
    ├── index.html
    ├── a-z.html
    ├── tags.html
    ├── tags/
    │   └── herbs.html
    ├── plants/
    │   ├── index.html
    │   └── mint.html
    └── …               # style sheets and scripts
```

The website is in `public/`. Open `public/index.html` in a browser, or
[put it online](../publish/index.md).

## 👉 Next

- [Pages and folders](../writing/pages.md)
- [Every setting](../reference/configuration.md)
- [Change the look](../look/index.md)
