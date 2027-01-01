---
order: 1
tags: [صفحات, مجلدات, أقسام, index, readme, مسودات, بيانات-الصفحة, عناوين-الويب]
---

# 📄 الصفحات والمجلدات

كل ملف `.md` هو صفحة، وعنوانها على الويب يتبع مسار الملف:

| الملف                 | الصفحة                  |
| --------------------- | ----------------------- |
| `index.md`            | `index.html`، الصفحة الرئيسية |
| `os/index.md`         | `os/index.html`، صفحة المجلد `os` |
| `os/arch.md`          | `os/arch.html`          |
| `bsd/README.md`       | `bsd/index.html`، لأن `bsd` ليس فيه `index.md` |

وهكذا تبدو المجلدات:

```text
content/                public/
├── index.md            ├── index.html
├── os/                 ├── os/
│   ├── index.md        │   ├── index.html
│   └── arch.md         │   └── arch.html
└── bsd/                └── bsd/
    └── README.md           └── index.html
```

## 🏠 صفحة المجلد

هي أول ما يوجد في المجلد من هذين:

1. ملف `index.md`
2. ملف `README.md`، بحروف كبيرة أو صغيرة، فالمجلد الذي يُقرأ جيدا على GitHub يعمل
   كما هو

إذا وُجد الاثنان، كان `README.md` صفحة عادية هي `README.html`. ولاستبعاده، اكتب
اسمه في [`exclude`](../reference/configuration.md#-exclude). ولا يُحسب `index.md` إذا كان
مسودة.

وقد لا يكون في المجلد أي منهما. يظهر عندئذ في التنقل اسما بلا رابط، مأخوذا من اسم
المجلد.

وحيث تقول هذه الصفحات `index.md`، فإن `README.md` في مكانه يؤدي الغرض نفسه.

## 📛 عنوان الصفحة

العنوان هو أول ما يوجد في الصفحة من هذه:

1. قيمة `title` في بيانات الصفحة (`front matter`)
2. أول عنوان `#`
3. اسم الملف: `my_first-page.md` يصبح «My first page»

لا يكتب sheaf العنوان داخل الصفحة مرة أخرى، فابدأ الصفحة بعنوان `#`.

## 📋 بيانات الصفحة

توضع إعدادات الصفحة الواحدة في أعلاها، بين سطرين من `---`. وكلها اختيارية:

```yaml
---
title: Install Arch Linux
nav: Arch
order: 2
description: From the first boot to a desktop.
tags: [linux, os]
draft: true
---
```

تشرح صفحة [بيانات الصفحة](../reference/front-matter.md) كل واحد منها.

## 🙈 ما يُستبعد

- الملفات والمجلدات التي يبدأ اسمها بنقطة
- مجلد `node_modules`
- الصفحات التي فيها `draft: true`
- ما يذكره [`exclude`](../reference/configuration.md#-exclude)
- نواتج البناء السابقة: أي مجلد كتبه sheaf
