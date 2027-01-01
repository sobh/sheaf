---
order: 5
tags: [diagrams, mermaid, flowchart, charts, svg, zoom, mmdc]
---

# 📊 Diagrams

A `mermaid` block becomes a picture when the site is built:

```mermaid
flowchart LR
	Markdown --> sheaf --> Website
```

````markdown
```mermaid
flowchart LR
	Markdown --> sheaf --> Website
```
````

This needs [`mmdc`](https://github.com/mermaid-js/mermaid-cli), the command of
Mermaid. Without it, or when a diagram has a mistake, the block stays as code
and sheaf warns. The build does not fail.

## 🔍 Large diagrams

A diagram is made as narrow as the text, so the words of a large one get small.
The button in its corner opens it over the whole window. It shows when the
reader points at the diagram, and always on a touch screen. There:

| To                | Mouse or fingers                        | Keys       |
| ----------------- | --------------------------------------- | ---------- |
| Zoom              | The wheel, two fingers, or `+` and `−`  | `+` `-`    |
| Move              | Drag                                    | The arrows |
| See all of it     | The button with four corners            | `0`        |
| Go back           | The button with a cross                 | `Esc`      |

The text stays sharp at any size. Without JavaScript there is no button, and the
diagram stays as it is in the page.

The buttons and their pictures [can be changed](../look/examples.md#-diagrams).

## ⚡ Speed

The first build of a diagram takes a few seconds. sheaf keeps the result in
`.sheaf/cache/` and draws it again only when it changes. The folder is safe to
delete.

```text
site/
├── sheaf.toml
├── content/
└── .sheaf/
    └── cache/
        ├── 3f9a….svg           # one file for each diagram
        └── sheaf-mermaid.json  # the settings given to mmdc
```

`sheaf check` does not draw diagrams, so it does not find mistakes in them.

## 🔧 Another program, or none

```toml
[mermaid]
command = "/opt/mermaid/bin/mmdc"    # or "" to leave diagrams as code
```

> [!WARNING]
> sheaf runs this command when it builds. Build only sites that you trust.

## 🌙 Dark mode

A diagram has no ground of its own: the page shows behind it. sheaf draws it once,
in light colours, and dark mode turns light and dark round. So do not give a
diagram the theme `dark`. For one without colours, write
`%%{init: {"theme": "neutral"}}%%` on its first line.

To change the ground, or keep the light colours in dark mode, see the
[examples](../look/examples.md#-diagrams).
