---
order: 7
tags:
  - css
  - examples
  - recipes
  - tables
  - callouts
  - code
  - links
  - icons
  - fonts
  - animation
---

# 🍳 CSS examples

Small changes, ready to copy. Put them in [`theme/custom.css`](custom-css.md),
and they count for every style. Put them in [your own style](own-style.md), and
they count for that style only.

Each one stands alone. If nothing changes, the style already looks like that. To
change one further, look up its names in [sizes and colours](names.md), and its
selectors in [parts of a page](parts.md).

## 📊 Tables

Make tables only as wide as their contents. At first they are as wide as the
text:

```css
table {
	width: fit-content;
}
```

The same, in the middle of the page:

```css
table {
	width: fit-content;
	margin-inline: auto;
}
```

Put the text in the middle of each cell:

```css
:is(th, td) {
	text-align: center;
}
```

> [!TIP]
> For one column only, you need no CSS. Write `:---:` under its heading in the
> Markdown. See [Tables](../writing/markdown.md#-tables). A column that has an
> alignment there keeps it, whatever the CSS says.

Give tables round corners. They need separate borders, without space between
them:

```css
table {
	border-collapse: separate;
	border-spacing: 0;
	border-radius: var(--radius);
}
```

Draw all the lines:

```css
:is(th, td) {
	border: var(--line-width) solid var(--border-primary);
}
```

Draw only a line under each row, with nothing filled:

```css
table {
	border: 0;
}

:is(th, td) {
	border: 0;
	border-bottom: var(--line-width) solid var(--border-primary);
}

:is(thead th, tbody tr, tbody td) {
	background: none;
}

thead th {
	color: inherit;
}
```

Fill every second row, or stop doing so with `none`:

```css
tbody tr:nth-child(even) {
	background: var(--bg-subtle);
}
```

Make tables smaller and tighter:

```css
table {
	font-size: .85em;
}

:is(th, td) {
	padding: .2rem .5rem;
}
```

Write the first column like the others, not bold:

```css
tbody td:first-child {
	font-weight: inherit;
}
```

## 📣 Callouts

A line at the left, and no fill:

```css
.callout {
	padding: .25rem 1rem;
	border: 0;
	border-inline-start: .25rem solid var(--callout-border);
	border-radius: 0;
	background: none;
	color: inherit;
}
```

A box with a line around it:

```css
.callout {
	padding: .25rem 1rem;
	border: var(--line-width) solid var(--callout-border);
	border-radius: var(--radius);
	background: none;
	color: inherit;
}
```

Filled with the colour of its kind:

```css
.callout {
	padding: .5rem 1.25rem;
	border: 0;
	border-radius: var(--radius);
	background: var(--callout-bg);
}
```

No icons:

```css
.callout-title::before {
	display: none;
}
```

Another ground for code in a callout. In `cards` it is a darker shade of the
callout at first:

```css
.callout :not(pre) > code {
	background: var(--bg-primary);
}
```

## 💻 Code

A line around blocks of code:

```css
pre {
	border: var(--line-width) solid var(--border-primary);
}
```

Break long lines instead of scrolling:

```css
pre {
	white-space: pre-wrap;
	overflow-wrap: anywhere;
}
```

Code in a sentence without a box:

```css
:not(pre) > code {
	padding: 0;
	background: none;
}
```

Another name for a language above its code. `data-language` is what you wrote after
the fence, and `data-name` is the name that shows:

```css
.code-box[data-language="sh"]::before {
	content: "Terminal";
}
```

A quieter language above the code, as you wrote it:

```css
.code-box[data-language]::before {
	content: attr(data-language);
	color: var(--fg-muted);
	font-weight: 400;
}
```

No language above the code:

```css
.code-box::before {
	display: none;
}

.code-box:not(:has(> .code-file)) > pre {
	padding-top: 1rem;
}
```

The name of a file in the colour of the accent:

```css
.code-file {
	color: var(--accent-fg);
}
```

A line below the open tab, instead of a colour behind it:

```css
.code-tabs > label {
	border-radius: 0;
}

.code-tabs > label:has(:checked) {
	background: none;
	box-shadow: 0 .125rem var(--accent-fg);
}
```

Fainter numbers beside the lines:

```css
.line-numbers .line::before {
	opacity: .6;
}
```

No button to copy a block of code or an equation. For only one of them, write
`.code-box > .copy-code` or `.math-box > .copy-code`:

```css
.copy-code {
	display: none;
}
```

Another colour for code in the text. In `airy` and `cards` it is pink at first;
`inherit` gives it the colour of the text:

```css
:not(pre, a) > code {
	color: var(--teal-fg);
}
```

Larger code:

```css
code, pre {
	font-size: 1em;
}

pre code {
	font-size: inherit;
}
```

## 📝 Text

Wider or narrower text. It never goes under the bars, so a large number shows
only in a wide window:

```css
:root {
	--text-width: 110ch;
}
```

Everything larger: the text, the bars, and the space around them. All sizes in
sheaf follow this one, and a reader's own font size in the browser still counts:

```css
:root {
	font-size: 112.5%;
}
```

Only the text larger, with its headings, and with more space between the lines:

```css
:root {
	--text-size: 1.1rem;
}

main {
	line-height: 1.8;
}
```

Letters with serifs, as in a book:

```css
:root {
	--font-sans: Georgia, "Noto Serif", serif;
}
```

The title in the middle:

```css
h1 {
	text-align: center;
}
```

No line under headings:

```css
h2 {
	padding-bottom: 0;
	border-bottom: 0;
}
```

Links without a line, until the pointer is on them:

```css
main a:not(:hover) {
	text-decoration: none;
}
```

## 📷 Pictures

In the middle, with round corners:

```css
main p > img {
	display: block;
	margin-inline: auto;
	border-radius: var(--radius);
}
```

## 📈 Diagrams

A ground of its own:

```css
:root {
	--diagram-bg: var(--bg-subtle);
}

.diagram {
	padding: 1rem;
	border-radius: var(--radius);
}
```

Light colours in dark mode too, on white:

```css
:root {
	--diagram-bg: white;
}

.diagram svg {
	filter: none;
	mix-blend-mode: normal;
}

.diagram :is(.edgeLabel, .labelBkg) {
	--label-bg: white;
}
```

The button for full screen always there, not only under the pointer:

```css
.diagram > .open-diagram {
	opacity: 1;
}
```

No such button:

```css
.open-diagram {
	display: none;
}
```

The buttons in full screen at the bottom, in the middle:

```css
.viewer-tools {
	order: 1;
	justify-content: center;
}
```

## 🧮 Mathematics

Another of [the fonts that come with sheaf](../writing/mathematics.md#-the-font):

```css
:root {
	--font-math: "Libertinus Math", math;
}
```

Your own font, here `static/fonts/math.woff2`. It must be one that is made for
mathematics:

```css
@font-face {
	font-family: "My Math";
	src: url("fonts/math.woff2") format("woff2");
}

:root {
	--font-math: "My Math", math;
}
```

Equations at the left:

```css
.math-block math {
	margin: 0;
}

.math-number {
	margin-inline-start: auto;
}
```

Larger equations:

```css
math {
	font-size: 1.3em;
}
```

## 🧭 Bars

A picture before the name of the site, here `static/images/logo.svg`:

```css
.site-name::before {
	content: "";
	display: inline-block;
	width: 1em;
	height: 1em;
	margin-inline-end: .3em;
	background: url("images/logo.svg") center / contain no-repeat;
}
```

For one after the name, write `::after` and `margin-inline-start`. This address is for
`custom.css`; in a style that is one file, it is `url("../images/logo.svg")`. A
style in a folder can [bring the picture along](style-folder.md#-pictures).

> [!TIP]
> An emoji needs no CSS. Write it in `sheaf.toml`: `title = "🌾 My site"`.

No right part:

```css
body > aside {
	display: none;
}
```

No left part on wide screens. On a phone, the menu button still opens it:

```css
@media (min-width: 48rem) {
	.menu[popover] {
		display: none;
	}
}
```

A top bar in the accent colour:

```css
body > header,
body > header :is(a, button):not(:hover, [aria-current]) {
	background: var(--accent-solid);
	color: var(--accent-contrast);
}
```

Breadcrumbs, and the previous and next links, as buttons, as `cards` and
`compact` have them:

```css
.breadcrumbs {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .35rem;
}

.breadcrumbs > :not(.icon) {
	padding: .1rem .6rem;
	border-radius: .5rem;
	background: var(--bg-block);
}

.pager a {
	padding: .35rem .85rem;
	border-radius: .5rem;
	background: var(--bg-block);
}
```

The same as plain text, as `airy` and `plain` have them:

```css
.breadcrumbs > :not(.icon),
.pager a {
	padding: 0;
	background: none;
}
```

No breadcrumbs, and no previous and next links:

```css
.breadcrumbs,
.pager {
	display: none;
}
```

Make the lists below the sections wider, with a dashed line between groups:

```css
.dropdown > ul {
	min-width: 16rem;
}

.dropdown li + .separator {
	border-top-style: dashed;
}
```

Put a line above an entry without touching its page, here the third of every
list:

```css
.dropdown > ul > li:nth-child(3) {
	border-top: var(--line-width) solid var(--border-primary);
}
```

## 🔣 Icons

These examples take pictures from `static/images/`. Use an SVG with one colour;
any colour will do, as [only the shape counts](names.md#-icons).

Other icons in the top bar:

```css
:root {
	--icon-tags: url("images/bookmark.svg");
	--icon-mode-light: url("images/lamp.svg");
	--icon-mode-dark: url("images/stars.svg");
}
```

Other arrows between the breadcrumbs, and for the previous and next pages:

```css
:root {
	--icon-breadcrumb-separator: url("images/slash.svg");
	--icon-nav-previous: url("images/back.svg");
	--icon-nav-next: url("images/forward.svg");
}
```

Other icons for callouts:

```css
.callout.tip {
	--callout-icon: url("images/star.svg");
}

.callout.warning {
	--callout-icon: url("images/flag.svg");
}
```

The kinds are `note`, `tip`, `important`, `warning`, and `caution`.

Another icon for the temperature. What fills the thermometer goes away, and the
icon itself takes the colour of each temperature:

```css
:root {
	--icon-temperature: url("images/flame.svg");
}

[data-name="temperature"] {
	color: var(--temperature-color);
}

[data-name="temperature"]::after {
	display: none;
}
```

A different icon for each temperature. The button has the one that the reader
chose in `data-value`, and each row of its list has its own:

```css
[data-name="temperature"][data-value="cold"]    { --icon-temperature: url("images/snowflake.svg"); }
[data-name="temperature"][data-value="cool"]    { --icon-temperature: url("images/drop.svg"); }
[data-name="temperature"][data-value="neutral"] { --icon-temperature: url("images/leaf.svg"); }
[data-name="temperature"][data-value="warm"]    { --icon-temperature: url("images/sun.svg"); }
[data-name="temperature"][data-value="hot"]     { --icon-temperature: url("images/flame.svg"); }

/* Each icon takes the colour of its temperature */
[data-name="temperature"] {
	color: var(--temperature-color);
}

/* Nothing to fill: this was for the thermometer */
[data-name="temperature"]::after {
	display: none;
}
```

Larger icons in the top bar:

```css
body > header {
	--icon-size: 1.6rem;
}
```

> [!NOTE]
> These addresses are for `custom.css`. In a style that is one file, write
> `url("../images/star.svg")`. A style in a folder can [bring its pictures
> along](style-folder.md#-pictures).

Change the icons above the lists at the right:

```css
:root {
	--icon-on-this-page: url("images/list.svg");
	--icon-linked-from: url("images/back.svg");
}
```

Do without the button that closes all headings:

```css
.toc-toggle {
	display: none;
}
```

Or have words there instead of icons. They are in the tooltip already:

```css
.aside-title .icon {
	display: none;
}

.aside-title::before {
	content: attr(title);
	font-size: .8rem;
	font-weight: 600;
}
```

## 🎯 Only in one place

Only one table, callout, or picture: put it in an element with a class of your
own. Leave an empty line after the first tag and before the last one, or the
Markdown between them is not read:

```markdown
<div class="centred">

| Fruit  | Price |
| ------ | ----: |
| Apples |     3 |

</div>
```

```css
.centred table {
	width: fit-content;
	margin-inline: auto;
}
```

Only while the page has one of the styles:

```css
:root[data-style="plain"] table {
	width: fit-content;
	margin-inline: auto;
}
```

Only with one of the temperatures, here [another
accent](names.md#-the-accent-and-the-temperature) on warm greys:

```css
:root[data-temperature="warm"] {
	--accent-fg: var(--pink-fg);
	--accent-solid: var(--pink-solid);
	--accent-contrast: var(--pink-contrast);
	--accent-subtle: var(--pink-subtle);
}
```

Only on a phone:

```css
@media not all and (min-width: 48rem) {
	table {
		font-size: .85em;
	}
}
```
