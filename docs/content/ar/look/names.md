---
nav: 🎚️ المقاسات والألوان
order: 5
tags: [css, متغيرات, ألوان, لوحة-الألوان, مقاسات, خطوط, أيقونات, عرض-النص]
---

# 🎚️ أسماء المقاسات والألوان

هذه متغيرات في CSS (`custom properties`). غيّر قيمة أحدها في `:root`، في
[نمطك](own-style.md) أو في [`custom.css`](custom-css.md)، فيتغير في كل مكان
يُستخدم فيه:

```css
:root { --radius: 0; }
```

واستخدم أيا منها في أي قاعدة عن طريق `var()`:

```css
h1 { color: var(--accent-fg); }
```

## 📐 المقاسات والخطوط

| الاسم             | القيمة الأولى          | ما هو                     |
| ----------------- | ---------------------- | ------------------------- |
| `--font-sans`     | خط Inter، أو خط النظام | خط الصفحة                 |
| `--font-math`     | خط Latin Modern Math   | خط المعادلات              |
| `--text-size`     | `.9rem`                | حجم النص وعناوينه         |
| `--text-width`    | `94ch`                 | عرض النص مع الحشو حوله    |
| `--main-gap`      | `0rem`                 | المسافة فوق النص وتحته    |
| `--menu-width`    | `15rem`                | عرض قائمة الصفحات         |
| `--aside-width`   | `15rem`                | عرض شريط العناوين         |
| `--topbar-height` | `3.5rem`               | ارتفاع الشريط العلوي      |
| `--radius`        | `.5rem`                | مقدار استدارة زوايا الكتل |
| `--line-width`    | `.0625rem`             | سُمك الخط الرفيع           |

الوحدة `ch` هي عرض الرقم `0` في النص. والعرض المكتوب بوحدة `ch` يحافظ تقريبا على
عدد الحروف في السطر عندما يكبر النص أو يصغر.

تغيّر أنماط sheaf بعض هذه القيم. وعندما يسحب القارئ حافة قائمة الصفحات أو شريط
العناوين، يُستخدم العرض الذي اختاره بدلا من `--menu-width` أو `--aside-width`.

## 🧱 الخلفيات

| الاسم                    | أين يستخدمه sheaf                                        |
| ------------------------ | -------------------------------------------------------- |
| `--bg-primary`           | الصفحة                                                   |
| `--bg-panel`             | الأشرطة والقوائم                                         |
| `--bg-subtle`            | أغمق قليلا من الصفحة؛ للكتل                              |
| `--bg-muted`             | أغمق من السابق؛ للرابط المفتوح                           |
| `--bg-emphasized`        | أغمقها كلها؛ متاح لك                                     |
| `--bg-inverted`          | خلفية الوضع الآخر؛ متاح لك                               |
| `--bg-block`             | خلف الكود والصفوف؛ قيمته `--bg-subtle` ما لم يغيّره النمط |
| `--diagram-bg`           | خلف المخطط والكلمات التي على خطوطه؛ مثل الصفحة           |
| `--shadow`, `--backdrop` | الظلال، والستار خلف القائمة على الهاتف                   |

كلمة «أغمق» تخص الوضع الفاتح. أما في الوضع الداكن فهي أفتح، بالترتيب نفسه.

## 📝 النص

| الاسم           | أين يستخدمه sheaf                 |
| --------------- | --------------------------------- |
| `--fg-primary`  | النص                              |
| `--fg-muted`    | الروابط في الأشرطة، ومسار الصفحة  |
| `--fg-subtle`   | التعليقات في الكود                |
| `--fg-inverted` | النص على `--bg-inverted`؛ متاح لك |

## ➖ الخطوط الفاصلة

| الاسم                 | أين يستخدمه sheaf                 |
| --------------------- | --------------------------------- |
| `--border-primary`    | حول الأجزاء وبينها                |
| `--border-muted`      | أخفت؛ فوق رابطي السابق والتالي    |
| `--border-subtle`     | لا يكاد يُرى؛ متاح لك              |
| `--border-emphasized` | أقوى؛ تحت رؤوس الجداول في `plain` |
| `--border-inverted`   | على `--bg-inverted`؛ متاح لك      |

## 🎯 اللون المميز

هو اللون القوي الوحيد في الموقع:

| الاسم                 | ما هو                                      |
| --------------------- | ------------------------------------------ |
| `--accent-fg`         | نص: الروابط، والعنوان الذي أوصل إليه رابط  |
| `--accent-solid`      | مساحة ملونة، مثل رأس الجدول                |
| `--accent-contrast`   | النص على `--accent-solid`                  |
| `--accent-subtle`     | مساحة خافتة؛ الرابط المفتوح في `cards`     |
| `--accent-muted`      | مساحة أقوى؛ متاح لك                        |
| `--accent-emphasized` | أقوى من السابق؛ متاح لك                    |
| `--accent-border`     | خط فاصل؛ متاح لك                           |
| `--accent-focus-ring` | إطار حول العنصر الذي عليه التركيز؛ متاح لك |

### 🎨 لون مميز آخر من اللوحة

في لوحة الألوان عشرة ألوان، لكل منها الأسماء الثمانية نفسها: `gray` و`red`
و`orange` و`yellow` و`green` و`teal` و`cyan` و`blue` و`violet` و`pink`. واللون
المميز هو `teal`. لتجعله بنفسجيا:

```css
:root {
	--accent-fg: var(--violet-fg);
	--accent-solid: var(--violet-solid);
	--accent-contrast: var(--violet-contrast);
	--accent-subtle: var(--violet-subtle);
	--accent-muted: var(--violet-muted);
	--accent-emphasized: var(--violet-emphasized);
	--accent-border: var(--violet-border);
	--accent-focus-ring: var(--violet-focus-ring);
}
```

### ✨ لون مميز من عندك

اكتب كل لون للوضع الفاتح، ثم للوضع الداكن:

```css
:root {
	--accent-fg: light-dark(#075985, #7dd3fc);
	--accent-solid: light-dark(#0369a1, #0284c7);
	--accent-contrast: #ffffff;
}
```

### 🔥 اللون المميز والحرارة

يتبع اللون المميز درجات الرمادي، لأن `teal` يبدو باردا على الرمادي الدافئ:

| الحرارة   | اللون المميز           |
| --------- | ---------------------- |
| `cold`    | `cyan`                 |
| `cool`    | `cyan`                 |
| `neutral` | لون اللوحة، وهو `teal` |
| `warm`    | `yellow`               |
| `hot`     | `yellow`               |

ويتغير فورا عندما يضغط القارئ زر الحرارة.

المساحات الملونة، مثل رأس الجدول، تأخذ لون `-solid` من اللون نفسه. وهذا ساطع
أكثر من اللازم في الأصفر، لذلك تأخذ `--yellow-muted` في الوضع الفاتح
و`--yellow-border` في الوضع الداكن.

إذا حددت لونا مميزا في `:root` كما سبق، حلّ محل الألوان الخمسة كلها. ولتختار
لونا لدرجة حرارة واحدة، اذكرها بالاسم. هذا المثال يميز `hot` عن `warm`، و`cold`
عن `cool`:

```css
:root[data-temperature="hot"] {
	--accent-fg: var(--orange-fg);
	--accent-solid: var(--orange-solid);
	--accent-contrast: var(--orange-contrast);
	--accent-subtle: var(--orange-subtle);
}

:root[data-temperature="cold"] {
	--accent-fg: var(--blue-fg);
	--accent-solid: var(--blue-solid);
	--accent-contrast: var(--blue-contrast);
	--accent-subtle: var(--blue-subtle);
}
```

هذه الأسماء الأربعة هي كل ما تستخدمه أنماط sheaf. إذا كتبت هذا في
[نمط](own-style.md)، سرى على ذلك النمط؛ وإذا كتبته في
[`custom.css`](custom-css.md)، سرى على كل الأنماط.

وليبقى `teal` مع كل درجات الحرارة، اكتب الأسماء الأربعة نفسها في `:root` مع
`teal`.

## 📣 الرسائل والتنبيهات

| التنبيه     | الخلفية        | النص           | الخط الفاصل        |
| ----------- | -------------- | -------------- | ------------------ |
| `NOTE`      | `--bg-info`    | `--fg-info`    | `--border-info`    |
| `TIP`       | `--bg-success` | `--fg-success` | `--border-success` |
| `IMPORTANT` | `--bg-hint`    | `--fg-hint`    | `--border-hint`    |
| `WARNING`   | `--bg-warning` | `--fg-warning` | `--border-warning` |
| `CAUTION`   | `--bg-error`   | `--fg-error`   | `--border-error`   |

داخل التنبيه، تأخذ هذه الأسماء الأربعة قيم نوعه من البداية:

| الاسم              | ما هو                 |
| ------------------ | --------------------- |
| `--callout-bg`     | خلفيته                |
| `--callout-fg`     | لون عنوانه            |
| `--callout-border` | خطه الفاصل            |
| `--callout-icon`   | الصورة التي في عنوانه |

## 🔣 الأيقونات

| الاسم                         | أين                                                                   |
| ----------------------------- | --------------------------------------------------------------------- |
| `--icon-search`               | زر البحث                                                              |
| `--icon-a-z`                  | رابط صفحة أ–ي                                                         |
| `--icon-tags`                 | رابط الوسوم                                                           |
| `--icon-language`             | لغات الموقع الأخرى                                                    |
| `--icon-settings`             | الزر الواحد لكل الإعدادات                                             |
| `--icon-style`                | زر النمط                                                              |
| `--icon-temperature`          | زر الحرارة: الترمومتر                                                 |
| `--icon-temperature-fill`     | ما يملأ الترمومتر من أسفل                                             |
| `--icon-mode-system`          | زر الوضع، عندما يتبع نظام القارئ                                      |
| `--icon-mode-light`           | الزر نفسه في الوضع الفاتح                                             |
| `--icon-mode-dark`            | الزر نفسه في الوضع الداكن                                             |
| `--icon-menu`                 | زر قائمة الصفحات على الهاتف                                           |
| `--icon-github`               | [رابط من عندك](../reference/configuration.md#-links) فيه `icon = "github"` |
| `--icon-gitlab`               | مثله، مع `icon = "gitlab"`                                            |
| `--icon-codeberg`             | مثله، مع `icon = "codeberg"`                                          |
| `--icon-forgejo`              | مثله، مع `icon = "forgejo"`                                           |
| `--icon-sourcehut`            | مثله، مع `icon = "sourcehut"`                                         |
| `--icon-git`                  | مثله، مع `icon = "git"`                                               |
| `--icon-blog`                 | مثله، مع `icon = "blog"`                                              |
| `--icon-size`                 | حجم الأيقونات السابقة؛ قيمته الأولى `1.3rem`                          |
| `--icon-breadcrumb-separator` | بين المجلدات فوق الصفحة                                               |
| `--icon-nav-previous`         | قبل اسم الصفحة السابقة                                                |
| `--icon-nav-next`             | بعد اسم الصفحة التالية                                                |
| `--icon-on-this-page`         | فوق عناوين هذه الصفحة، في شريط العناوين                               |
| `--icon-linked-from`          | فوق الصفحات التي تشير إلى هنا، في شريط العناوين                       |
| `--icon-collapse-all`         | الزر الذي يطوي كل العناوين هناك                                       |
| `--icon-expand-all`           | الزر نفسه، عندما تكون كلها مطوية                                      |
| `--icon-copy`                 | الزر الذي على كتلة كود أو معادلة                                      |
| `--icon-copied`               | الزر نفسه، بعد النسخ                                                  |
| `--icon-full-screen`          | الزر الذي على المخطط                                                  |
| `--icon-zoom-in`              | المخطط في ملء الشاشة: تكبير                                           |
| `--icon-zoom-out`             | هناك أيضا: تصغير                                                      |
| `--icon-fit`                  | هناك أيضا: عرض الكل                                                   |
| `--icon-close`                | هناك أيضا: العودة إلى الصفحة                                          |

الأسهم الثلاثة حول النص حجمها من حجم النص المجاور لها. أما الأيقونات التي بعدها
في الجدول فلكل منها `--icon-size` خاص، في `.aside-title` و`.toc-toggle`
و`.copy-code` و`.open-diagram` و`.viewer-tools button`.

أيقونات التنبيهات هي `--callout-icon` المذكورة أعلاه. وفي
[أمثلة CSS](examples.md#-الأيقونات) طريقة تغيير النوعين.

المهم في الصورة شكلها فقط. لونها يأتي من الزر أو التنبيه، لذلك تصلح الصورة
الواحدة للوضعين الفاتح والداكن.

## 💻 الكود

| الاسم                                       | ما هو                      |
| ------------------------------------------- | -------------------------- |
| `--syntax-keyword`                          | كلمات مثل `if` و`return`   |
| `--syntax-function`                         | أسماء الدوال               |
| `--syntax-type`                             | الأنواع والأصناف           |
| `--syntax-variable`, `--syntax-constant`    | المتغيرات؛ و`true` و`null` |
| `--syntax-string`, `--syntax-number`        | القيم                      |
| `--syntax-comment`                          | التعليقات                  |
| `--syntax-operator`, `--syntax-punctuation` | الرموز                     |
| `--syntax-tag`, `--syntax-attribute`        | لغتا HTML وXML             |
| `--syntax-inserted`, `--syntax-deleted`     | سطور `diff`                |

في اللوحة أيضا `--syntax-property` و`--syntax-parameter` و`--syntax-escape`
و`--syntax-regexp` و`--syntax-invalid`، لكن sheaf لا يستخدمها.

## 🌈 الدرجات المفردة

تحت كل ما سبق توجد الدرجات نفسها: `--color-blue-50` أفتح درجات الأزرق،
و`--color-blue-950` أغمقها. لكل لون `50`، ومن `100` إلى `900`، و`950`. ودرجات
الرمادي هي `cold` و`cool` و`neutral` و`warm` و`hot`، وهناك أيضا `--color-white`
و`--color-black`.

الدرجة واحدة في الوضعين، لذلك استخدم اثنتين:

```css
body { background: light-dark(var(--color-blue-50), var(--color-blue-950)); }
```

> [!TIP]
> فضّل الأسماء المذكورة قبل هذا القسم. فهي تتبع الوضع، ودرجات الرمادي منها تتبع
> الحرارة.
