---
order: 5
tags: [ناتج, public, ملفات, سكربتات, javascript, csp, أمان, استضافة, sitemap]
---

# 📤 الناتج

| في `public/`                 | المصدر                                      |
| ---------------------------- | ------------------------------------------- |
| `*.html`                     | صفحاتك، في المجلدات نفسها                   |
| `a-z.html`                   | من sheaf: كل الصفحات وعناوينها، إلا مع [`pages-index = false`](configuration.md#-pages-index) |
| `tags.html`, `tags/*.html`   | من sheaf، مع [`tags = true`](configuration.md#-tags)، إذا كان في صفحة وسم |
| `ar/`                        | الصفحات [بلغة أخرى](../writing/languages.md#-الصفحة-نفسها-بلغتين)، ولها `a-z.html` ووسوم و`words.js` و`search-index.js` خاصة بها |
| `sitemap.xml`, `robots.txt`  | من sheaf، مع [`url`](configuration.md#-url)      |
| `colors.css`, `style.css`, `styles/`, `highlight.css` | القالب             |
| `temperature.css`            | من sheaf، مع درجة حرارة                     |
| `sheaf.js`, `switch.js`      | القالب                                      |
| `search.js`, `search-index.js` | القالب وsheaf، من أجل [البحث](../publish/search.md) المدمج |
| `words.js`                   | من sheaf: كلماته للسكربتات، إذا لم تكن بالإنجليزية |
| `fonts/*-math.*`             | القالب، إذا كانت في صفحة معادلة             |
| ملفات أخرى                   | `static/` و`theme/` والروابط في صفحاتك      |
| `.sheaf-build`               | العلامة التي يعرف بها sheaf مجلده           |

```text
public/
├── index.html
├── os/
│   ├── index.html
│   └── arch.html
├── a-z.html
├── tags.html
├── tags/
│   └── linux.html
├── sitemap.xml
├── images/             # from static/images/
│   └── hill.svg
├── colors.css
├── temperature.css
├── style.css
├── styles/
│   └── cards.css
├── highlight.css
├── custom.css          # from theme/custom.css
├── search.js
├── search-index.js     # نص كل الصفحات
├── sheaf.js
├── switch.js
└── .sheaf-build
```

لا يستبدل sheaf ولا يفرغ إلا مجلدا فيه هذه العلامة. ولا يقرأ ما في مثل هذا المجلد
كصفحات أبدا.

## 📜 السكربتات والأنماط

لا تحتاج الصفحة إلى أي من السكربتات كي تعمل:

| السكربت     | في أي صفحات          | عمله                                         |
| ----------- | -------------------- | -------------------------------------------- |
| `sheaf.js`  | كلها                 | يتذكر عرض قائمة الصفحات وشريط العناوين؛ ويصفّي الوسوم؛ ويطوي كل العناوين مرة واحدة؛ ويميز العنوان الذي يُقرأ الآن؛ وينسخ الكود؛ ويعرض المخططات بملء الشاشة؛ ويحمّل Pagefind |
| `search.js` | كلها، مع البحث المدمج | البحث. يجلب `search-index.js` عندما يفتحه القارئ |
| `words.js`  | كلها، [بلغة أخرى](../writing/languages.md) | يعطي السكربتات الأخرى كلماتها |
| `switch.js` | التي فيها `switches` | الأزرار في نهاية الشريط العلوي               |

لا تحمّل السكربتات شيئا من مواقع أخرى، ولا تحفظ اختيارات القارئ إلا في متصفحه.

إذا كان خادمك يرسل Content-Security-Policy، فاسمح بالأنماط داخل الصفحة:
`style-src 'self' 'unsafe-inline'`. ففي الصفحات عناصر `<style>` قصيرة تحمّل ملفات
CSS، وفي المخططات أنماط داخلها.

## 👴 المتصفحات القديمة

تستخدم الصفحات CSS حديثا: التداخل (nesting)، والطبقات (cascade layers)،
و`light-dark()`. والمتصفح الذي لا يدعمها يعرض النص والروابط، لكن بدون المظهر.
