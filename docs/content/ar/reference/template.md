---
order: 6
tags: [قالب, html, go, تخصيص, تخطيط]
---

# 🧩 قالب الصفحة

الملف `page.html` ينتج كل صفحة، ومنها صفحات sheaf نفسه. وهو قالب
[`html/template`](https://pkg.go.dev/html/template) بلغة Go. لتغييره، انسخه بالأمر
[`sheaf theme --all`](../look/theme-files.md) واحتفظ بـ `page.html`.

قالب صغير يعمل:

```html
<!DOCTYPE html>
<html lang="{{.Site.Words.Language}}" dir="{{.Site.Words.Direction}}">
<head>
<meta charset="utf-8">
<title>{{.Page.Title}}</title>
<link rel="stylesheet" href="{{.Root}}colors.css">
</head>
<body>
<nav>{{range .Menu}}{{with .Href}}<a href="{{.}}">{{end}}{{.Label}}{{if .Href}}</a>{{end}} {{end}}</nav>
<main>{{.Content}}</main>
</body>
</html>
```

## 📄 الصفحة

| الاسم                                 | معناه                                           |
| ------------------------------------- | ----------------------------------------------- |
| `.Content`                            | كود HTML للصفحة                                 |
| `.Pages`                              | كل الصفحات، من أجل [ملف واحد](../publish/one-file.md)، مكان `{{template "page" .}}`؛ وهو فارغ للموقع |
| `.Page.Title`, `.Page.Description`    | كما في بيانات الصفحة، أو ما يحل محلهما          |
| `.Root`                               | الطريق إلى أعلى الموقع: فارغ، أو `../`، أو `../../` |
| `.Canonical`                          | العنوان الكامل؛ فارغ بدون `url`                 |
| `.Language`, `.Direction`             | لغة الصفحة واتجاهها، مثل `ar` و`rtl`؛ فارغان إذا كانا مثل الموقع |
| `.Languages`                          | لغات الموقع الأخرى: `.Name` و`.Code`، و`.Href` إلى هذه الصفحة، وإلا فإلى الصفحة الرئيسية |
| `.Alternates`                         | الصفحة بكل لغة، مع `.Code` والعنوان الكامل `.URL`؛ فارغ بدون `url` أو بدون ترجمة |
| `.Generated`                          | صحيح (true) لصفحة أ–ي وصفحات الوسوم             |
| `.Landing`                            | صحيح (true) [لصفحة الهبوط](../writing/landing-page.md)؛ وعنوانها وجملتها وأزرارها في `.Content` |
| `.TOC`                                | العناوين، ولكل منها `.Level` و`.ID` و`.Text`، و`.Children` لما تحته |
| `.Nested`                             | هل تحت أحدها عناوين أخرى                        |
| `.Tags`                               | وسوم الصفحة، كروابط؛ ولا شيء بدون [`tags = true`](configuration.md#-tags) |
| `.Backlinks`                          | الصفحات التي تشير إلى هنا، كروابط               |
| `.Breadcrumbs`                        | المجلدات التي فوقها، كروابط                     |
| `.Prev`, `.Next`                      | رابط، أو لا شيء                                 |

ضع `.Root` قبل اسم أي ملف في أعلى الموقع، حتى تجده الصفحات من كل مجلد.

## 🌐 الموقع

| الاسم                           | معناه                                                  |
| ------------------------------- | ------------------------------------------------------ |
| `.Home`                         | الطريق إلى الصفحة الرئيسية                             |
| `.Sections`                     | الأقسام: روابط لها `.Children`، للقوائم المنسدلة       |
| `.Menu`                         | قائمة الصفحات: روابط لها أيضا `.Children` و`.Open`     |
| `.Links`                        | روابط [`links`](configuration.md#-links)، ولكل منها `.Label` و`.Href` أو `.Menu` (روابط أخرى)، و`.NewTab`، و`.IconName` أو `.Icon` |
| `.TextLinks`                    | ما ليس له أيقونة منها                                  |
| `.AZ`, `.TagIndex`              | الطريق إلى هاتين الصفحتين؛ و`.TagIndex` فارغ إذا لم تظهر وسوم، و`.AZ` مع [`pages-index = false`](configuration.md#-pages-index) |
| `.AZCurrent`, `.TagsCurrent`    | صحيح (true) في هاتين الصفحتين                          |
| `.Site.Title`, `.Site.URL`      | من `sheaf.toml`                                        |
| `.Site.Words.Language`          | قيمة [`language`](configuration.md#-language)               |
| `.Site.Words.Direction`         | `ltr` أو `rtl`                                         |
| `.Site.Words.Script`            | غير فارغ إذا كان للموقع `words.js`، من أجل السكربتات   |
| `.Words`, `.SearchIndex`        | الطريق إلى `words.js` و`search-index.js` لهذه اللغة    |
| `.Site.Search`                  | `"built-in"` أو `"pagefind"` أو فارغ                   |
| `.Site.Style`, `.Site.Styles`   | النمط، والأنماط التي تحمّلها الصفحة                    |
| `.Site.Temperature`             | درجة الحرارة، أو فارغ                                  |
| `.Site.Temperatures`            | الدرجات التي يمكن للقارئ اختيارها                      |
| `.Site.Switches`                | أسماء الأزرار، كما في `sheaf.toml`                     |
| `.Site.Menus`                   | الأزرار: لكل منها `.Name` و`.Label` و`.Choices`، ولكل اختيار `.Value` و`.Label` |
| `.Site.SettingsButton`          | صحيح (true) عندما يجمعها زر واحد                       |
| `.Site.Icons`                   | أسماء الأيقونات كلها، [بترتيبها](configuration.md#-icon-order) |
| `.Site.Custom`                  | صحيح (true) إذا وُجد `custom.css`                      |
| `.Site.Light`, `.Site.Dark`     | الخلفية في كل وضع                                      |

لكل **رابط** `.Label` و`.Href` و`.Current`. وتكون `.Href` فارغة لمجلد ليست له صفحة
خاصة به.

## 💬 الكلمات

تعطي `{{t "Search"}}` هذه الكلمة بلغة الموقع. وهي تقبل الكلمات الإنجليزية الموجودة
في [`languages/ar.toml`](../writing/languages.md#-إضافة-لغة)؛ وغيرها يبقى كما هو.

> [!NOTE]
> الاسم غير الموجود خطأ، ومعه رقم السطر في `page.html`.
