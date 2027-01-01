---
order: 7
tags: [css, أمثلة, وصفات, جداول, تنبيهات, كود, روابط, أيقونات, خطوط, حركة]
---

# 🍳 أمثلة CSS

تغييرات صغيرة جاهزة للنسخ. ضعها في [`theme/custom.css`](custom-css.md) لتسري على
كل الأنماط، أو في [نمطك](own-style.md) لتسري على ذلك النمط وحده.

كل مثال مستقل بذاته. إذا لم يتغير شيء، فالنمط يبدو هكذا من الأصل. ولتعدّل مثالا
أكثر، ابحث عن أسمائه في [المقاسات والألوان](names.md)، وعن محدِّداته في
[أجزاء الصفحة](parts.md).

## 📊 الجداول

اجعل عرض الجدول على قدر محتواه. ففي الأصل يكون بعرض النص:

```css
table {
	width: fit-content;
}
```

المثال نفسه، مع وضع الجدول في وسط الصفحة:

```css
table {
	width: fit-content;
	margin-inline: auto;
}
```

ضع النص في وسط كل خلية:

```css
:is(th, td) {
	text-align: center;
}
```

> [!TIP]
> إذا أردت عمودا واحدا فقط، فلا تحتاج إلى CSS. اكتب `:---:` تحت عنوانه في
> Markdown. انظر [الجداول](../writing/markdown.md#-الجداول). والعمود الذي له محاذاة
> هناك يحتفظ بها، مهما كان المكتوب في CSS.

اجعل زوايا الجداول مستديرة. يحتاج هذا إلى حدود منفصلة، بلا مسافة بينها:

```css
table {
	border-collapse: separate;
	border-spacing: 0;
	border-radius: var(--radius);
}
```

ارسم كل الخطوط:

```css
:is(th, td) {
	border: var(--line-width) solid var(--border-primary);
}
```

ارسم خطا تحت كل صف فقط، بلا أي خلفية ملونة:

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

لوّن صفا واترك صفا، أو أوقف ذلك بالقيمة `none`:

```css
tbody tr:nth-child(even) {
	background: var(--bg-subtle);
}
```

اجعل الجداول أصغر وأضيق:

```css
table {
	font-size: .85em;
}

:is(th, td) {
	padding: .2rem .5rem;
}
```

اكتب العمود الأول مثل غيره، لا بخط عريض:

```css
tbody td:first-child {
	font-weight: inherit;
}
```

## 📣 التنبيهات

خط عند بداية السطر، بلا خلفية:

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

صندوق حوله خط:

```css
.callout {
	padding: .25rem 1rem;
	border: var(--line-width) solid var(--callout-border);
	border-radius: var(--radius);
	background: none;
	color: inherit;
}
```

خلفية بلون نوع التنبيه:

```css
.callout {
	padding: .5rem 1.25rem;
	border: 0;
	border-radius: var(--radius);
	background: var(--callout-bg);
}
```

بلا أيقونات:

```css
.callout-title::before {
	display: none;
}
```

خلفية أخرى للكود داخل التنبيه. في `cards` تكون في الأصل درجة أغمق من لون التنبيه:

```css
.callout :not(pre) > code {
	background: var(--bg-primary);
}
```

## 💻 الكود

خط حول كتل الكود:

```css
pre {
	border: var(--line-width) solid var(--border-primary);
}
```

اكسر السطور الطويلة بدلا من التمرير:

```css
pre {
	white-space: pre-wrap;
	overflow-wrap: anywhere;
}
```

كود داخل السطر بلا صندوق:

```css
:not(pre) > code {
	padding: 0;
	background: none;
}
```

اسم آخر للغة فوق الكود. `data-language` هو ما كتبته بعد علامات بداية الكتلة،
و`data-name` هو الاسم الذي يظهر:

```css
.code-box[data-language="sh"]::before {
	content: "Terminal";
}
```

لغة أهدأ فوق الكود، كما كتبتها:

```css
.code-box[data-language]::before {
	content: attr(data-language);
	color: var(--fg-muted);
	font-weight: 400;
}
```

بلا اسم لغة فوق الكود:

```css
.code-box::before {
	display: none;
}

.code-box:not(:has(> .code-file)) > pre {
	padding-top: 1rem;
}
```

اسم الملف باللون المميز:

```css
.code-file {
	color: var(--accent-fg);
}
```

خط تحت التبويب المفتوح، بدلا من لون خلفه:

```css
.code-tabs > label {
	border-radius: 0;
}

.code-tabs > label:has(:checked) {
	background: none;
	box-shadow: 0 .125rem var(--accent-fg);
}
```

أرقام أخفت بجانب السطور:

```css
.line-numbers .line::before {
	opacity: .6;
}
```

بلا زر لنسخ كتلة الكود أو المعادلة. ولتزيله من أحدهما فقط، اكتب
`.code-box > .copy-code` أو `.math-box > .copy-code`:

```css
.copy-code {
	display: none;
}
```

لون آخر للكود داخل النص. في `airy` و`cards` يكون ورديا في الأصل، والقيمة `inherit`
تعطيه لون النص:

```css
:not(pre, a) > code {
	color: var(--teal-fg);
}
```

كود أكبر:

```css
code, pre {
	font-size: 1em;
}

pre code {
	font-size: inherit;
}
```

## 📝 النص

نص أعرض أو أضيق. لا يدخل النص تحت الأشرطة أبدا، لذلك لا يظهر أثر الرقم الكبير إلا
في نافذة عريضة:

```css
:root {
	--text-width: 110ch;
}
```

كل شيء أكبر: النص والأشرطة والمسافات حولها. كل المقاسات في sheaf تتبع هذا المقاس،
ويبقى حجم الخط الذي اختاره القارئ في متصفحه محسوبا:

```css
:root {
	font-size: 112.5%;
}
```

النص وحده أكبر، مع عناوينه، ومع مسافة أكبر بين السطور:

```css
:root {
	--text-size: 1.1rem;
}

main {
	line-height: 1.8;
}
```

حروف بزوائد (serif)، كما في الكتب:

```css
:root {
	--font-sans: Georgia, "Noto Serif", serif;
}
```

عنوان الصفحة في الوسط:

```css
h1 {
	text-align: center;
}
```

بلا خط تحت العناوين:

```css
h2 {
	padding-bottom: 0;
	border-bottom: 0;
}
```

روابط بلا خط تحتها، حتى يقف المؤشر عليها:

```css
main a:not(:hover) {
	text-decoration: none;
}
```

## 📷 الصور

في الوسط، بزوايا مستديرة:

```css
main p > img {
	display: block;
	margin-inline: auto;
	border-radius: var(--radius);
}
```

## 📈 المخططات

خلفية خاصة بها:

```css
:root {
	--diagram-bg: var(--bg-subtle);
}

.diagram {
	padding: 1rem;
	border-radius: var(--radius);
}
```

ألوان فاتحة في الوضع الداكن أيضا، على خلفية بيضاء:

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

زر ملء الشاشة ظاهر دائما، لا عند مرور المؤشر فقط:

```css
.diagram > .open-diagram {
	opacity: 1;
}
```

بلا هذا الزر:

```css
.open-diagram {
	display: none;
}
```

الأزرار في ملء الشاشة أسفل المخطط، في الوسط:

```css
.viewer-tools {
	order: 1;
	justify-content: center;
}
```

## 🧮 المعادلات

خط آخر من [الخطوط التي تأتي مع sheaf](../writing/mathematics.md#-الخط):

```css
:root {
	--font-math: "Libertinus Math", math;
}
```

خط من عندك، وهو هنا `static/fonts/math.woff2`. يجب أن يكون خطا مصنوعا للرياضيات:

```css
@font-face {
	font-family: "My Math";
	src: url("fonts/math.woff2") format("woff2");
}

:root {
	--font-math: "My Math", math;
}
```

معادلات على اليسار:

```css
.math-block math {
	margin: 0;
}

.math-number {
	margin-inline-start: auto;
}
```

معادلات أكبر:

```css
math {
	font-size: 1.3em;
}
```

## 🧭 الأشرطة

صورة قبل اسم الموقع، وهي هنا `static/images/logo.svg`:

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

ولتضع الصورة بعد الاسم، اكتب `::after` و`margin-inline-start`. هذا المسار يصلح
في `custom.css`؛ أما في نمط من ملف واحد فهو `url("../images/logo.svg")`. والنمط
الذي في مجلد يمكنه أن [يحمل الصورة معه](style-folder.md#-الصور).

> [!TIP]
> الرمز التعبيري (emoji) لا يحتاج إلى CSS. اكتبه في `sheaf.toml`:
> `title = "🌾 My site"`.

بلا شريط العناوين:

```css
body > aside {
	display: none;
}
```

بلا قائمة الصفحات على الشاشات العريضة. وعلى الهاتف يظل زر القائمة يفتحها:

```css
@media (min-width: 48rem) {
	.menu[popover] {
		display: none;
	}
}
```

شريط علوي باللون المميز:

```css
body > header,
body > header :is(a, button):not(:hover, [aria-current]) {
	background: var(--accent-solid);
	color: var(--accent-contrast);
}
```

مسار الصفحة ورابطا السابق والتالي على شكل أزرار، كما في `cards` و`compact`:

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

الروابط نفسها نصا عاديا، كما في `airy` و`plain`:

```css
.breadcrumbs > :not(.icon),
.pager a {
	padding: 0;
	background: none;
}
```

بلا مسار الصفحة، وبلا رابطي السابق والتالي:

```css
.breadcrumbs,
.pager {
	display: none;
}
```

اجعل القوائم تحت الأقسام أعرض، مع خط متقطع بين المجموعات:

```css
.dropdown > ul {
	min-width: 16rem;
}

.dropdown li + .separator {
	border-top-style: dashed;
}
```

ضع خطا فوق أحد العناصر دون تعديل صفحته، وهو هنا الثالث في كل قائمة:

```css
.dropdown > ul > li:nth-child(3) {
	border-top: var(--line-width) solid var(--border-primary);
}
```

## 🔣 الأيقونات

تأخذ هذه الأمثلة الصور من `static/images/`. استخدم ملف SVG بلون واحد، أي لون كان،
لأن [المهم هو الشكل فقط](names.md#-الأيقونات).

أيقونات أخرى في الشريط العلوي:

```css
:root {
	--icon-tags: url("images/bookmark.svg");
	--icon-mode-light: url("images/lamp.svg");
	--icon-mode-dark: url("images/stars.svg");
}
```

أسهم أخرى في مسار الصفحة، وللصفحتين السابقة والتالية:

```css
:root {
	--icon-breadcrumb-separator: url("images/slash.svg");
	--icon-nav-previous: url("images/back.svg");
	--icon-nav-next: url("images/forward.svg");
}
```

أيقونات أخرى للتنبيهات:

```css
.callout.tip {
	--callout-icon: url("images/star.svg");
}

.callout.warning {
	--callout-icon: url("images/flag.svg");
}
```

الأنواع هي `note` و`tip` و`important` و`warning` و`caution`.

أيقونة أخرى للحرارة. يختفي ما يملأ الترمومتر، وتأخذ الأيقونة نفسها لون كل درجة
حرارة:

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

أيقونة مختلفة لكل درجة حرارة. يحمل الزر الدرجة التي اختارها القارئ في `data-value`،
ويحمل كل صف في قائمته درجته:

```css
[data-name="temperature"][data-value="cold"]    { --icon-temperature: url("images/snowflake.svg"); }
[data-name="temperature"][data-value="cool"]    { --icon-temperature: url("images/drop.svg"); }
[data-name="temperature"][data-value="neutral"] { --icon-temperature: url("images/leaf.svg"); }
[data-name="temperature"][data-value="warm"]    { --icon-temperature: url("images/sun.svg"); }
[data-name="temperature"][data-value="hot"]     { --icon-temperature: url("images/flame.svg"); }

/* تأخذ كل أيقونة لون درجتها */
[data-name="temperature"] {
	color: var(--temperature-color);
}

/* لا شيء يُملأ: كان هذا للترمومتر */
[data-name="temperature"]::after {
	display: none;
}
```

أيقونات أكبر في الشريط العلوي:

```css
body > header {
	--icon-size: 1.6rem;
}
```

> [!NOTE]
> هذه المسارات تصلح في `custom.css`. أما في نمط من ملف واحد، فاكتب
> `url("../images/star.svg")`. والنمط الذي في مجلد يمكنه أن
> [يحمل صوره معه](style-folder.md#-الصور).

غيّر الأيقونات فوق القوائم في شريط العناوين:

```css
:root {
	--icon-on-this-page: url("images/list.svg");
	--icon-linked-from: url("images/back.svg");
}
```

استغنِ عن الزر الذي يطوي كل العناوين:

```css
.toc-toggle {
	display: none;
}
```

أو ضع هناك كلمات بدلا من الأيقونات. هي موجودة من قبل في النص الذي يظهر عند الوقوف
على الأيقونة:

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

## 🎯 في مكان واحد فقط

جدول واحد فقط، أو تنبيه أو صورة: ضعه في عنصر له صنف (`class`) من عندك. اترك سطرا
فارغا بعد سطر الفتح وقبل سطر الإغلاق، وإلا فلن يُقرأ Markdown الذي بينهما:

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

فقط عندما تكون الصفحة بأحد الأنماط:

```css
:root[data-style="plain"] table {
	width: fit-content;
	margin-inline: auto;
}
```

فقط مع إحدى درجات الحرارة، وهو هنا
[لون مميز آخر](names.md#-اللون-المميز-والحرارة) على الرمادي الدافئ:

```css
:root[data-temperature="warm"] {
	--accent-fg: var(--pink-fg);
	--accent-solid: var(--pink-solid);
	--accent-contrast: var(--pink-contrast);
	--accent-subtle: var(--pink-subtle);
}
```

على الهاتف فقط:

```css
@media not all and (min-width: 48rem) {
	table {
		font-size: .85em;
	}
}
```
