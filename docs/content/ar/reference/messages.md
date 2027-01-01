---
order: 7
tags: [رسائل, أخطاء, تحذيرات, حل-المشكلات, مساعدة]
---

# 💬 الرسائل

يعرض sheaf كل المشكلات مرة واحدة، بالشكل `file:line: message`. والرسائل التي فيها
`warning:` لا توقف البناء.

## 🔗 الروابط

| الرسالة                                   | ماذا تفعل                                           |
| ----------------------------------------- | --------------------------------------------------- |
| `no such page`                            | صحح المسار. والمسودة والصفحة المستبعدة تُعدان أيضا غير موجودتين |
| `no such file`                            | صحح المسار، أو ضع الملف في `static/`                |
| `no heading with that ID`                 | كلمات العنوان مختلفة؛ انسخ رابطه من الصفحة          |
| `no heading #… in …`                      | الأمر نفسه، في صفحة أخرى                            |
| `folder has no index.md or README.md`     | أضف أحدهما، أو اجعل الرابط إلى صفحة في المجلد       |
| `warning: … outside the root`             | الرابط يؤدي إلى خارج الصفحات، ويبقى كما هو          |
| `warning: … not copied`                   | الملف مخفي أو خارج الموقع؛ انقله                    |

## 📝 بيانات الصفحة

| الرسالة                          | ماذا تفعل                                           |
| -------------------------------- | --------------------------------------------------- |
| `front matter: no closing ---`   | أضف `---` الثانية. فالصفحة التي تبدأ بسطر `---` لها بيانات دائما |
| `front matter: yaml: …`          | صحح ذلك السطر؛ وكثيرا ما يحتاج النص الذي فيه `: ` إلى علامتي اقتباس |
| `buttons: each one needs a title and a url` | أضف ما ينقص ذلك [الزر](../writing/landing-page.md) |
| `layout: "…" is not one of landing` | تحذير: صححه أو احذفه. فقد يكون من مولّد آخر |
| `buttons: they show only with layout: landing` | تحذير: أضف `layout: landing` |
| `warning: tag … is empty once normalised` | ليس في الوسم حرف ولا رقم                   |

## 🔧 الإعدادات

| الرسالة                                 | ماذا تفعل                                      |
| --------------------------------------- | ---------------------------------------------- |
| `unknown key "…"`                       | صحح الاسم، أو [حدّث sheaf](../start/install.md) |
| `unknown key "mermaid.…"`               | انقل المفتاح فوق `[mermaid]`                   |
| `"…" is not one of …`                   | استخدم إحدى القيم التي في الرسالة              |
| `links: … no such file in static/`      | ضع الأيقونة هناك، أو استخدم اسما من الرسالة    |
| `links: url … must start with …`        | اكتب العنوان الكامل، مع `https://`             |
| `unknown key "links.…"`                 | انقل المفتاح فوق `[[links]]`                   |
| `content = "…": no such folder`         | أنشئ المجلد، أو صحح الاسم                      |
| `warning: sections entry "…" names no top-level folder` | صحح الاسم في `sections`        |

## 📊 المخططات

| الرسالة                                      | ماذا تفعل                              |
| -------------------------------------------- | -------------------------------------- |
| `warning: diagram: mmdc not found`           | ثبّته، أو اكتب `command = ""`          |
| `warning: diagram: mmdc failed: …`           | صحح المخطط                             |
| `warning: diagram: … timed out after 1m0s`   | صغّر المخطط                            |

## 🧮 الرياضيات

| الرسالة                                       | ماذا تفعل                                             |
| --------------------------------------------- | ----------------------------------------------------- |
| `warning: mathematics: pandoc: not found`     | ثبّته، أو اكتب `command = ""` تحت `[math]`            |
| `warning: mathematics: unexpected …`          | صحح المعادلة، أو استخدم أمرا يعرفه pandoc             |

## 📤 الناتج والقالب

| الرسالة                                       | ماذا تفعل                                   |
| --------------------------------------------- | ------------------------------------------- |
| `… is also made by …`                         | ملفان يطلبان مكانا واحدا؛ غيّر اسم أحدهما   |
| `is not empty and was not made by sheaf`      | اختر مجلدا آخر مع `-o`، أو أفرغه بنفسك      |
| `is there already and was not made by sheaf`  | اختر ملفا آخر مع `-o`، أو احذف ذلك الملف    |
| `theme/page.html: no {{.Pages}}`              | انسخ [ملف `page.html` الجديد](../look/theme-files.md)، وعدّله هو |
| `is or holds the root`                        | اختر مجلدا داخل الموقع أو بجانبه            |
| `theme/styles/…: a { has no }`                | أضف القوس الناقص                            |
| `… does not work in a style`                  | انقله إلى [`custom.css`](../look/custom-css.md) |
| `… does not work inside another rule`         | أخرجه من `{ }` التي حوله                    |
| `the style is both a file and a folder`       | أبق الملف أو [المجلد](../look/style-folder.md) |
| `custom.css: file exists`                     | لديك واحد بالفعل؛ عدّله هو                  |
| `already has …; nothing copied`               | انقل ملفاتك إلى مكان آخر، ثم حاول من جديد   |
| `the palette in colors.css has no temperatures` | احذف `temperature`، أو استخدم [لوحة ألوان فيها درجات حرارة](../look/theme-files.md#-لوحة-ألوان-أخرى) |

## 📡 العرض المحلي

| الرسالة                              | ماذا تفعل                                           |
| ------------------------------------ | --------------------------------------------------- |
| `address already in use`             | برنامج آخر يستخدم المنفذ؛ حدد منفذا آخر بـ `-a`     |
| `warning: serving on …, reachable from other machines` | استخدم `127.0.0.1` إن لم تقصد ذلك |
| `watch …: too many open files`       | شغّل `ulimit -n 4096`، ثم حاول من جديد              |

## ⌨️ سطر الأوامر

| الرسالة                                 | ماذا تفعل                                     |
| --------------------------------------- | --------------------------------------------- |
| `no such folder`                        | صحح مسار الموقع                               |
| `unknown command`, `unknown flag`       | يعرض `sheaf help` الأوامر، ويعرض `sheaf help build` خيارات أمر واحد |
| `accepts at most 1 arg(s)`              | اكتب موقعا واحدا؛ وضع المسار الذي فيه مسافات بين علامتي اقتباس |
| `the name must end in .html or .epub`   | لا ينتج `export` ملفات من نوع آخر             |
