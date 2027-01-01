---
order: 1
tags: [css, تخصيص, ألوان, قالب]
---

# 🔧 تغييرات بسيطة

```sh
sheaf theme
```

ينشئ هذا الأمر الملف `theme/custom.css`، وفيه الإعدادات الشائعة داخل تعليقات:

```text
site/
├── sheaf.toml
├── content/
└── theme/
    └── custom.css
```

احذف علامتي التعليق من حول السطر لتستخدمه، أو اكتب أي CSS:

```css
:root {
	--text-width: 105ch;
	--radius: 0;
	--accent-fg: light-dark(#0057b7, #8ec5ff);
}

h1 { text-align: center; }
```

ما تكتبه هنا يغلب قواعد sheaf نفسها، أيا كان نمط الصفحة. ولا تحتاج إلى
`!important` ولا إلى محدِّد أطول.

> [!TIP]
> اترك `sheaf serve` يعمل أثناء التعديل. يُعاد تحميل الصفحة كلما حفظت.

## 📋 ما يمكنك تغييره

- [المقاسات والألوان](names.md): كل الأسماء، وفيم يُستخدم كل منها
- [أمثلة CSS](examples.md) جاهزة للنسخ: الجداول والتنبيهات والكود وغيرها
- [أجزاء الصفحة](parts.md): كل العناصر والأصناف (`class`)، في جداول

## 🔤 الخطوط

ضع ملفات الخطوط في `static/fonts/`. يُنسخ هذا المجلد، مثل كل ما في `static/`،
إلى أعلى الموقع:

```text
site/                           public/
├── sheaf.toml                  ├── custom.css
├── content/                    └── fonts/
├── static/                         ├── my-font.woff2
│   └── fonts/                      └── my-font-bold.woff2
│       ├── my-font.woff2
│       └── my-font-bold.woff2
└── theme/
    └── custom.css
```

اذكر الملفات في `custom.css`، لكل ملف `@font-face` واحد، ثم استخدم الخط:

```css
@font-face {
	font-family: "My Font";
	src: url("fonts/my-font.woff2") format("woff2");
	font-weight: 400;
	font-display: swap;
}

@font-face {
	font-family: "My Font";
	src: url("fonts/my-font-bold.woff2") format("woff2");
	font-weight: 700;
	font-display: swap;
}

:root { --font-sans: "My Font", sans-serif; }
```

> [!IMPORTANT]
> اكتب `fonts/…` بدون `/` في البداية. هكذا يجد المتصفح الخط حتى إن كان الموقع
> في مجلد من نطاقه، مثل `example.org/notes/`.

- **للكود:** `code, pre { font-family: "My Mono", monospace; }`
- **للعناوين:** `h1, h2, h3 { font-family: "My Serif", serif; }`
- **لنمط واحد فقط:** اكتب الاثنين في النمط، كما في [أنماط
  متعددة](several-styles.md#-خط-لنمط-واحد).
- **لكتابتين،** مثل اللاتينية والعربية، اذكر الخطين:
  `--font-sans: "My Latin", "My Arabic", sans-serif`. يأخذ المتصفح كل حرف من أول
  خط يحتوي عليه.

لا يفحص sheaf العناوين المكتوبة في CSS. إذا لم يظهر الخط، فقارن اسم الملف
بالاسم المكتوب في `url()`.
