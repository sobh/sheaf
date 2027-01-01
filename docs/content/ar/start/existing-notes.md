---
order: 3
tags: [نقل, استيراد, docusaurus, obsidian, readme, ملاحظات, مجلدات]
---

# 📚 أحضر ملاحظاتك

معظم مجلدات Markdown تُبنى كما هي. اسأل sheaf أولا، فهذا الأمر لا يكتب شيئا:

```sh
sheaf check ~/notes
```

ثم أصلح ما يذكره. تشرح صفحة [الرسائل](../reference/messages.md) كل رسالة.

للحصول على `sheaf.toml` فيه كل الإعدادات مشروحة، وعلى `.gitignore`، شغّل
[`sheaf init`](../reference/commands.md#-init) هناك. وتبقى ملاحظاتك كما هي:

```sh
sheaf init ~/notes
```

## 🔧 إصلاحات شائعة

| لديك                                          | افعل                                                 |
| --------------------------------------------- | ---------------------------------------------------- |
| ملف `README.md` هو صفحة المجلد                | لا شيء: [هذا يعمل](../writing/pages.md#-صفحة-المجلد) |
| رابط إلى مجلد ليست له صفحة                    | أضف صفحة له، أو اربط بصفحة بداخله                    |
| ملفات ليست للموقع                             | اذكرها في [`exclude`](../reference/configuration.md#-exclude) |
| صفحات لم تكتمل                                | ضع `draft: true` في بياناتها                         |
| روابط wiki، مثل `[[Page]]`                    | اكتب روابط Markdown: `[Page](page.md)`               |
| صور في HTML خام، مثل `<img src="…">`          | انقلها إلى [`static/`](../writing/pictures.md#-html-خام) |

## 🦖 من Docusaurus

غيّر اسمين في بيانات الصفحات (front matter):

| Docusaurus         | sheaf   |
| ------------------ | ------- |
| `sidebar_position` | `order` |
| `sidebar_label`    | `nav`   |

يتجاهل sheaf البيانات التي لا يعرفها، فيمكن أن يبقى الباقي. والروابط التي تبدأ من
أعلى الموقع، مثل `/general/vpn`، تعمل. أما MDX فلا يعمل.

## 📁 افصل ملفات Markdown

إن أردت مجلدا ليس فيه إلا Markdown، فانقل الملفات إلى `content/` واذكر ذلك في
`sheaf.toml`:

```toml
content = "content"
```

```text
before                  after

notes/                  notes/
├── index.md            ├── sheaf.toml
└── os/                 └── content/
    ├── index.md            ├── index.md
    └── arch.md             └── os/
                                ├── index.md
                                └── arch.md
```

تبيّن صفحة [مجلدات الموقع](../reference/folders.md) أين يذهب الباقي.
