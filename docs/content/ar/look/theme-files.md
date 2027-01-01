---
order: 8
tags: [قالب, css, لوحة-الألوان, ألوان, تخصيص]
---

# 🗂️ ملفات القالب

أي ملف في `theme/` يحل محل ملف sheaf الذي له الاسم نفسه. هكذا تغيّر HTML، أو
تستخدم لوحة ألوان أخرى.

> [!IMPORTANT]
> الملف الذي تستبدله لا يتغير بعد ذلك عند تحديث sheaf. استخدم
> [`custom.css`](custom-css.md) إذا كان كافيا.

```sh
sheaf theme --all    # ينسخ كل الملفات إلى مجلد القالب
```

```text
theme/
├── page.html
├── colors.css
├── epub.css
├── style.css
├── styles/
│   ├── airy.css
│   ├── cards.css
│   ├── compact.css
│   └── plain.css
├── fonts/
│   ├── latinmodern-math.woff2
│   ├── libertinus-math.woff2
│   ├── stix-two-math.woff2
│   └── *.txt            # رخصة كل خط
├── languages/
│   └── ar.toml
├── highlight.css
├── search.js
├── sheaf.js
└── switch.js
```

احذف الملفات التي لا تغيّرها.

| الملف           | محتواه                                                   |
| --------------- | -------------------------------------------------------- |
| `page.html`     | [قالب HTML](../reference/template.md) لكل الصفحات        |
| `colors.css`    | لوحة الألوان: كل الألوان، في الوضعين الفاتح والداكن      |
| `style.css`     | التخطيط وتنسيق النص، لكل الأنماط                         |
| `styles/*.css`  | ما يضيفه كل نمط                                          |
| `epub.css`      | مظهر [الكتاب](../publish/book.md)، وليس له نمط آخر       |
| `fonts/`        | خطوط المعادلات ورخصها                                    |
| `languages/*.toml` | كلمات sheaf [بلغات أخرى](../writing/languages.md#-إضافة-لغة) |
| `highlight.css` | الكود، بالألوان التي أسماؤها `--syntax-…`                |
| `search.js`     | البحث                                                    |
| `sheaf.js`      | تغيير عرض قائمة الصفحات وشريط العناوين بالسحب، ووسائل راحة أخرى |
| `switch.js`     | أزرار `switches`                                         |

لا يكتب `sheaf theme` فوق أي ملف. إذا وجد أحدها موجودا، توقف ولم ينسخ شيئا.

## 📎 ملفات أخرى

أي ملف آخر في `theme/`، مثل صورة خلفية يستخدمها CSS الذي كتبته، يُنسخ إلى أعلى
الموقع. أما الخطوط فمكانها [`static/fonts/`](custom-css.md#-الخطوط).

## 🎨 لوحة ألوان أخرى

استبدل `colors.css` بملف يعطي الأسماء نفسها ألوانا أخرى: الوضع الفاتح أولا، ثم
الداكن داخل `@media (prefers-color-scheme: dark)`.

لا تعمل درجات الحرارة إلا إذا كانت في اللوحة مجموعات الرمادي الخمس كلها،
بأسماء مثل `--color-cold-50` وهكذا. وبدونها يكون `temperature` في `sheaf.toml`
خطأ.
