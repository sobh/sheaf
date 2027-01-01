---
order: 3
tags: [css, أنماط, قالب, أزرار]
---

# 🎭 أنماط متعددة

يمكن أن يكون في الموقع أي عدد من الأنماط: لكل نمط ملف أو مجلد في
`theme/styles/`. في هذا المثال ثلاثة.

```text
site/
├── sheaf.toml
├── content/
├── static/
│   └── fonts/
└── theme/
    ├── custom.css      # لكل الأنماط
    └── styles/
        ├── forest/     # نمط في عدة ملفات
        ├── ocean.css   # نمط في ملف واحد
        └── paper.css   # نمط في ملف واحد
```

## 🔧 الإعدادات

```toml
style = "paper"         # ما يراه القارئ أول مرة
switches = ["style"]    # زر لاختيار نمط آخر
```

في القائمة أنماط sheaf الأربعة أولا، ثم أنماطك بالترتيب الأبجدي: Plain، Airy،
Compact، Cards، Forest، Ocean، Paper. ويتذكر المتصفح ما اختاره القارئ.

بدون `"style"` في `switches` لا تظهر القائمة، وتأخذ كل الصفحات النمط المذكور في
`style`. يمكنك ترك الملفات الأخرى مكانها، وتغيير `style` لاستخدام نمط آخر.

> [!NOTE]
> لإخفاء بعضها أو تغيير الترتيب، اكتب ما تريده منها في
> [`styles`](../reference/configuration.md#-styles)، مثل
> `styles = ["paper", "ocean", "cards"]`.

## 📁 الملفات

تشرح صفحة [اصنع نمطك](own-style.md) الملف `ocean.css` خطوة بخطوة. والنمط `paper`
قصير مثله.

الملف `theme/styles/paper.css`، مثل صفحة من كتاب:

```css
/* مثل صفحة من كتاب: حروف بزوائد، وخطوط رفيعة */
:root {
	--font-sans: Georgia, "Noto Serif", serif;
	--text-width: 67ch;
	--text-size: 1.05rem;
	--radius: 0;
}

main {
	line-height: 1.75;
}

h1 {
	font-weight: 400;
	text-align: center;
}

h2 {
	border: 0;
	font-weight: 400;
}

.callout {
	padding-inline-start: 1rem;
	border-inline-start: var(--line-width) solid var(--callout-border);
}

:is(th, td) {
	border-bottom: var(--line-width) solid var(--border-primary);
}

pre {
	border-block: var(--line-width) solid var(--border-primary);
}
```

أما `theme/styles/forest/`، الأخضر المستدير الزوايا، فهو مجلد. ملفاته في صفحة
[نمط في مجلد](style-folder.md).

لا يعمل إلا نمط واحد في كل مرة. لا شيء في `forest/` يمكنه تغيير صفحة نمطها
`paper`، ولذلك يمكن أن تستخدم كل الأنماط الأسماء والمحدِّدات نفسها.

## 🔗 المشترك بين الأنماط

ما تريده واحدا في كل الأنماط، اكتبه مرة واحدة في `theme/custom.css`:

```css
/* في كل الأنماط، حتى الأنماط الجاهزة */
table {
	font-size: .9em;
}

/* في نمطين منها */
:root:is([data-style="ocean"], [data-style="forest"]) h1 {
	text-align: center;
}
```

> [!IMPORTANT]
> يغلب `custom.css` كل الأنماط. لا تضبط فيه شيئا تريد أن يستطيع النمط تغييره.

## 🔤 خط لنمط واحد

ضع الخط في `static/fonts/`، واذكره في النمط، وهو هنا `paper.css`:

```css
@font-face {
	font-family: "My Serif";
	src: url("../fonts/my-serif.woff2") format("woff2");
	font-display: swap;
}

:root {
	--font-sans: "My Serif", Georgia, serif;
}
```

نكتب `../` لأن النمط في `styles/`، بجانب `fonts/`، في الموقع الناتج. ولا يحمّل
المتصفح الملف إلا عندما تستخدم الصفحة الخط، فلا ينتظره قراء الأنماط الأخرى.

والنمط الذي في مجلد يمكنه أيضا أن [يحتوي على
خطوطه](style-folder.md#-الخطوط-والحركة).
