---
order: 2
tags:
  - markdown
  - gfm
  - syntax
  - tables
  - lists
  - callouts
  - footnotes
  - code
  - syntax-highlighting
  - line-numbers
  - tabs
---

# 🖋️ Markdown

## 📝 Text and lists

Everything in GitHub Flavored Markdown works: **bold**, *italic*,
~~struck out~~, `code`, quotes, links, and bare addresses such as
<https://example.org>.

- [x] Task lists
- [ ] With boxes

## 📊 Tables

| Left | Centre | Right |
| :--- | :----: | ----: |
| one  |  two   |     3 |

```markdown
| Left | Centre | Right |
| :--- | :----: | ----: |
| one  |  two   |     3 |
```

A wide table scrolls sideways on a narrow screen.

## 📣 Callouts

There are five kinds:

> [!NOTE]
> Something good to know.

> [!TIP]
> A better way to do it.

> [!IMPORTANT]
> Something that must not be missed.

> [!WARNING]
> Something that can go wrong.

> [!CAUTION]
> Something that cannot be undone.

```markdown
> [!NOTE]
> Something good to know.
```

The marker stands alone on the first line. A callout inside a list or another
quote stays an ordinary quote, as on GitHub.

## 💻 Code

Name the language after the fence, and the code is coloured when the site is
built:

```go
func main() {
	fmt.Println("hello") // no script in the browser
}
```

Without a name, the code stays plain: sheaf does not guess. The names are those
of [Chroma](https://github.com/alecthomas/chroma#supported-languages).

The proper name stands above the code:

| You write            | Above the code |
| -------------------- | -------------- |
| `python`, `py`       | Python         |
| `js`                 | JavaScript     |
| `sh`, `shell`        | Shell          |
| `bash`               | Bash           |
| `crontab`            | Crontab        |
| `tmux.conf`          | tmux.conf      |
| `text`, `plain`      | Nothing        |

A word that sheaf does not know gets a capital, and the name of a file stays as
it is. To show another name, see the [examples](../look/examples.md).

Readers can copy a block with the button in its corner. It shows when they point
at the block, and always on a phone. What they copy ends with a new line, except
for a shell such as `sh`, `bash`, or `console`, and for code without a name: a
terminal would run the command as soon as it is pasted.

> [!NOTE]
> The button needs JavaScript, and a site on `https` or `localhost`: browsers
> have no clipboard for a plain `http` address. Otherwise it is not there.

### The name of a file

`filename` after the language shows the name of a file, or its path, above the
code:

````markdown
```ini filename="/etc/systemd/resolved.conf"
[Resolve]
DNSSEC=yes
```
````

```ini filename="/etc/systemd/resolved.conf"
[Resolve]
DNSSEC=yes
```

`title` does the same, and there are other ways to write it, so that code from
other programs works here too:

| You write                       | As in                | On GitHub, the code is |
| ------------------------------- | -------------------- | ---------------------- |
| `` ```ini filename="a.conf" ``  | Nextra               | Coloured               |
| `` ```ini title="a.conf" ``     | MkDocs, Docusaurus   | Coloured               |
| `` ```ini {filename="a.conf"} `` | Hugo's way for attributes | Coloured          |
| `` ```{.ini filename="a.conf"} `` | pandoc, Quarto     | Plain                  |

GitHub does not show the name. A name with spaces needs the quotes. The
[search](../publish/search.md) finds code by the name of its file too.

### Tabs

Blocks that follow each other become tabs when each has a `tab`. This is for the
same thing on several systems, or in several languages:

````markdown
```sh tab="Arch"
sudo pacman -S pandoc
```

```sh tab="Void"
sudo xbps-install -S pandoc-cli
```

```sh tab="OpenBSD"
doas pkg_add pandoc
```
````

```sh tab="Arch"
sudo pacman -S pandoc
```

```sh tab="Void"
sudo xbps-install -S pandoc-cli
```

```sh tab="OpenBSD"
doas pkg_add pandoc
```

- **One choice for all:** a reader who opens "Void" sees it in every set that has
  a tab of that name, also on other pages and the next time.
- **What can be in a tab:** a block of code, with a `filename` if you like, and
  also a diagram or an equation: `` ```mermaid tab="Diagram" ``.
- **Where a set ends:** at anything that is not a block with a `tab`, or at a name
  that the set already has.

GitHub shows the blocks below each other, without the names. On paper they are
below each other too, with the names.

> [!NOTE]
> Tabs work without JavaScript. Only the one choice for all needs it.

### Line numbers

Code with a language and more than one line has numbers beside it. They are not
copied with the code. `{linenos=false}` after the language leaves them out of
one block:

````markdown
```sh {linenos=false}
cd garden
sheaf serve
```
````

Both fit together: `` ```sh {linenos=false filename="build.sh"} ``.

`{linenos=true}` does the opposite: it numbers a block of `text`, or one on a
site that has [`line-numbers = false`](../reference/configuration.md#-line-numbers).

## 🔖 Headings and anchors

Each heading gets the same ID as on GitHub, so `#anchors` that work there work
here. A second heading with the same text gets `-1` at its end.

An emoji is left out of the ID, but the space after it becomes a `-`, as on
GitHub: the heading `## 🚀 Install` is `#-install`.

Headings of the second and third level make the list "On this page".

## 🌐 HTML

HTML in the Markdown goes into the page as it is: <kbd>Ctrl</kbd> +
<kbd>C</kbd>, H<sub>2</sub>O.

```html
<kbd>Ctrl</kbd> + <kbd>C</kbd>, H<sub>2</sub>O
```

For text from right to left, put it in an element with `dir`, with an empty line
on each side of the Markdown:

```html
<div dir="rtl" lang="ar">

هذه فقرة بالعربية.

</div>
```

> [!WARNING]
> sheaf does not clean HTML. Build only Markdown that you trust.

## 🚫 What is not supported

- Footnotes and definition lists
- `:emoji:` names; write the emoji itself
- Wikilinks, MDX, and inline `#tags`
