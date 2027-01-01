---
order: 2
tags: [درس, init, مثال, خطوات, serve, build, تحديث-تلقائي]
---

# 🌱 موقعك الأول

> [!TIP]
> ينشئ [`sheaf init garden`](../reference/commands.md#-init) موقعا فارغا فيه كل
> الإعدادات مشروحة. أما هنا فتنشئ كل ملف بنفسك، لتعرف فائدته.

## 📁 1. اصنع الملفات

```sh
mkdir -p garden/content/plants
cd garden
```

اكتب الصفحة الرئيسية، `content/index.md`:

```markdown
# حديقتي

ما ينمو هنا، وكيف. ابدأ من [النباتات](plants/index.md).
```

ثم صفحة المجلد، `content/plants/index.md`:

```markdown
# النباتات

- [النعناع](mint.md)
```

ثم صفحة بداخله، `content/plants/mint.md`:

```markdown
---
tags: [أعشاب]
---

# النعناع

> [!WARNING]
> ازرعه في أصيص، وإلا ملأ الحوض كله.

## الماء

كل يومين في الصيف.
```

## 🔧 2. أضف الإعدادات

اكتب `sheaf.toml` بجانب `content/`:

```toml
title = "حديقتي"
language = "ar"
content = "content"
tags = true
switches = ["mode", "style"]
```

أصبح المجلد هكذا:

```text
garden/
├── sheaf.toml
└── content/
    ├── index.md
    └── plants/
        ├── index.md
        └── mint.md
```

## 👀 3. شاهده

```sh
sheaf serve
```

افتح <http://127.0.0.1:8080>. غيّر `mint.md` واحفظه: تعيد الصفحة تحميل نفسها في
المتصفح. اضغط `Ctrl+C` في الطرفية للتوقف.

## 💔 4. اكسر رابطا

غيّر `mint.md` إلى `mnit.md` في `content/plants/index.md` ثم احفظ. تخبرك الطرفية
بمكان الخطأ، ويبقى في المتصفح آخر شكل سليم للصفحة:

```text
content/plants/index.md:3: link to mnit.md: no such page
```

أعده كما كان.

## 🔨 5. ابنِ الموقع

```sh
sheaf build
```

```text
garden/
├── sheaf.toml
├── content/
├── .sheaf/             # من العرض المحلي
└── public/             # من البناء
    ├── index.html
    ├── a-z.html
    ├── tags.html
    ├── tags/
    │   └── أعشاب.html
    ├── plants/
    │   ├── index.html
    │   └── mint.html
    └── …               # ملفات الأنماط والسكربتات
```

الموقع الآن في `public/`. افتح `public/index.html` في متصفح، أو
[ضعه على الإنترنت](../publish/index.md).

## 👉 التالي

- [الصفحات والمجلدات](../writing/pages.md)
- [كل الإعدادات](../reference/configuration.md)
- [تغيير المظهر](../look/index.md)
