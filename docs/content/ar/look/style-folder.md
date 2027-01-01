---
order: 4
tags: [css, أنماط, قالب, مجلدات, صور, خطوط]
---

# 📦 نمط في مجلد

النمط ملف واحد أو مجلد. ابدأ بملف. وإذا طال، أو احتاج إلى صور وخطوط خاصة به،
فحوّله إلى مجلد:

```text
theme/                      theme/
└── styles/                 └── styles/
    └── forest.css              └── forest/
                                    ├── names.css
                                    ├── text.css
                                    ├── parts/
                                    │   ├── callouts.css
                                    │   ├── code.css
                                    │   ├── menu.css
                                    │   ├── tables.css
                                    │   └── top-bar.css
                                    └── images/
                                        └── leaf.svg
```

كلاهما النمط `forest`. ولا يتغير شيء آخر: تختاره بالسطر `style = "forest"`، وله
سطر واحد في قائمة القراء. ويمكن أن يجمع الموقع الواحد بين النوعين.

## 📏 كيف يعمل

- يأخذ sheaf كل ملفات `.css` في المجلد وفي المجلدات التي داخله، ويجعلها ملفا
  واحدا. لا تحتاج إلى ذكرها في أي مكان.
- أسماء الملفات والمجلدات التي في الداخل من اختيارك.
- ترتيبها هو الترتيب الأبجدي لمساراتها. وإذا تساوت قاعدتان في القوة غلبت
  الأخيرة. إذا كان الترتيب مهما، فابدأ الأسماء بأرقام: `10-names.css` ثم
  `20-text.css`.
- كل ملف مكتمل بذاته: القوس `{` الذي يُفتح في ملف يُغلق في الملف نفسه.
- الملفات الأخرى، مثل الصور، تُنسخ. وأي ملف أو مجلد يبدأ اسمه بنقطة يُستبعد.

> [!IMPORTANT]
> أبقِ الملف أو المجلد، لا كليهما. وجود `forest.css` بجانب `forest/` خطأ.

## 🌲 المثال

هذه ملفات `forest`.

الملف `names.css`:

```css
/* أخضر مستدير الزوايا، بمربعات ملونة */
:root {
	--text-width: 89ch;
	--radius: 1rem;
	--accent-fg: var(--green-fg);
	--accent-solid: var(--green-solid);
	--accent-contrast: var(--green-contrast);
}
```

الملف `parts/callouts.css`:

```css
.callout {
	padding: .5rem 1.25rem;
	border-radius: var(--radius);
	background: var(--callout-bg);
}
```

الملف `parts/code.css`:

```css
pre {
	background: var(--bg-block);
}

:not(pre) > code {
	padding: .2em .5em;
	background: var(--bg-block);
}
```

الملف `parts/menu.css`:

```css
.menu a[aria-current="page"] {
	border-radius: var(--radius);
	background: var(--accent-solid);
	color: var(--accent-contrast);
}
```

الملف `parts/tables.css`:

```css
table {
	border-collapse: separate; /* لا تستدير الزوايا بدون هذا */
	border-spacing: 0;
	border-radius: var(--radius);
	background: var(--bg-block);
}

thead th {
	background: var(--accent-solid);
	color: var(--accent-contrast);
}
```

الملف `parts/top-bar.css`:

```css
.site-name::before {
	content: "";
	display: inline-block;
	width: .8em;
	height: .8em;
	margin-inline-end: .3em;
	background: url("../images/leaf.svg") center / contain no-repeat;
}
```

الملف `text.css`:

```css
h1 {
	color: var(--accent-fg);
}

h2 {
	border: 0;
}
```

## 📷 الصور

يضع `parts/top-bar.css` أعلاه ورقة شجر قبل اسم الموقع. والعنوان المكتوب في
`url(…)` يُحسب من الملف الذي كُتب فيه، كما في أي CSS:

| في الملف            | عنوان الورقة                |
| ------------------- | --------------------------- |
| `text.css`          | `url("images/leaf.svg")`    |
| `parts/top-bar.css` | `url("../images/leaf.svg")` |

يعدّل sheaf العناوين لتكون صحيحة في الموقع الناتج أيضا. لكنه لا يتحقق من وجود
الملف.

## 🔤 الخطوط والحركة

يمكن أن يحمل النمط خطوطه معه، فيكون كله في مجلد واحد:

```text
forest/
├── names.css
├── fonts.css
└── fonts/
    └── my-serif.woff2
```

```css
@font-face {
	font-family: "My Serif";
	src: url("fonts/my-serif.woff2") format("woff2");
	font-display: swap;
}

:root {
	--font-sans: "My Serif", Georgia, serif;
}
```

لا يحمّل المتصفح الخط إلا إذا كانت الصفحة بهذا النمط.

وتعمل `@keyframes` أيضا. أسماء الخطوط والحركات مشتركة بين كل الأنماط، فاختر لها
أسماء لا يستخدمها نمط آخر، مثل `forest-fade`.

## 🎁 انقل نمطا إلى موقع آخر

انسخ المجلد إلى `theme/styles/` في ذلك الموقع. هذا كل شيء.

> [!NOTE]
> النمط هو CSS وصور وخطوط. أما HTML فواحد لكل الأنماط، لأن القارئ يغيّر النمط
> دون تحميل الصفحة من جديد. لتغييره، استبدل [`page.html`](theme-files.md).
