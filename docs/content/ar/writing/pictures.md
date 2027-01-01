---
order: 4
tags: [صور, svg, ملفات, مرفقات, pdf, static, html, الوضع-الداكن]
---

# 🖼️ الصور والملفات

اكتب رابطا إلى ملف، فينسخه sheaf إلى الموقع:

```markdown
![A hill](hill.svg)

The [full report](report.pdf).
```

الملفان كلاهما بجوار الصفحة:

```text
content/
└── walks/
    ├── north.md        # الصفحة التي فيها الروابط
    ├── hill.svg        # يُنسخ
    ├── report.pdf      # يُنسخ
    └── hill-draft.svg  # لا تشير إليه أي صفحة: لا يُنسخ
```

الملف الذي لا تشير إليه أي صفحة لا يُنسخ، فتبقى المسودات والملفات الأصلية التي
بجوار صفحاتك خاصة بك.

## 📦 المجلد `static/`

يقع `static/` بجوار `sheaf.toml`. ويُنسخ كل ما فيه إلى أعلى الموقع، سواء أشار إليه
رابط أم لا. استخدمه من أجل:

- ملف `favicon.ico`، أو ملف `CNAME` لخدمة GitHub Pages
- الصور، إذا أردت ألا يحتوي `content/` إلا على Markdown
- [الخطوط](../look/custom-css.md#-الخطوط)، في `static/fonts/`

```text
site/                           public/
├── sheaf.toml                  ├── favicon.ico
├── content/                    ├── images/
│   └── walks/                  │   └── hill.svg
│       └── north.md            └── walks/
└── static/                         └── north.html
    ├── favicon.ico
    └── images/
        └── hill.svg
```

تجد الصفحة الملف الذي هناك كأنه بين الصفحات. فإذا كانت الصورة في
`static/images/hill.svg`، فاكتب:

```markdown
![A hill](/images/hill.svg)
```

## 🎨 صورة SVG تناسب القالب

اجعل صورة SVG التي ترسمها بلا خلفية، فتظهر الصفحة من خلفها في كل نمط وكل حرارة:
احذف عنصر `<rect>` الذي يملأ الصورة كلها.

وللخطوط والنصوص، اكتب مجموعة ألوان للوضع الفاتح وأخرى للداكن:

```svg
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 60" width="200" height="60">
  <style>
    svg { --ink: #27272a; }
    @media (prefers-color-scheme: dark) {
      svg { --ink: #e4e4e7; }
    }
    text { fill: var(--ink); }
    rect { fill: none; stroke: var(--ink); }
  </style>
  <rect x="10" y="10" width="180" height="40" rx="8"/>
  <text x="100" y="35" text-anchor="middle">A box</text>
</svg>
```

وللمساحة الرمادية، استخدم لون النص واجعله شبه شفاف، كما في
`fill: var(--ink); opacity: 0.07`. فالرمادي الثابت يبدو باردا على صفحة دافئة.

تتبع الصورة زر الوضع في الموقع أيضا، لا إعداد النظام وحده.

> [!NOTE]
> لا تستطيع الصورة استخدام ألوان القالب، مثل `var(--accent)`: فالمتصفح يعزل ملف SVG
> عن الصفحة. اختر ألوانا تسهل قراءتها على كل درجات الرمادي.

## 🌐 HTML خام

> [!WARNING]
> لا ينظر sheaf داخل HTML. الملف الذي لا يذكره إلا `<img src="…">` لا يُنسخ، ولا
> يظهر أي تحذير.

ضع مثل هذا الملف في `static/`، بالمسار الذي يتوقعه HTML.

## 🚫 ما لا يُنسخ أبدا

الملفات المخفية، والملفات التي خارج الموقع، حتى لو وصل إليها رابط رمزي (symbolic
link). يحذرك sheaf ويترك الرابط كما هو.
