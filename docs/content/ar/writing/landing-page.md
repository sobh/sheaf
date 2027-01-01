---
order: 10
tags: [صفحة-هبوط, الرئيسية, أزرار, ترحيب, landing-page, layout]
---

# 🛬 صفحة الهبوط

صفحة ترحب بالقراء (landing page): عنوان كبير، وجملة عن الموقع، وأزرار. فيها الشريط
العلوي، وليس فيها شجرة الصفحات ولا قائمة العناوين ولا روابط السابق والتالي.

```markdown
---
layout: landing
description: ما ينمو هنا، وكيف.
buttons:
  - title: شاهد النباتات
    url: plants/index.md
  - title: الكود المصدري
    url: https://example.org/garden
---

# حديقتي

أهلا بك. هذا Markdown عادي تحت الأزرار.
```

أكثر ما تفيد في الصفحة الرئيسية، `content/index.md`، ويمكن لأي صفحة أن تستخدمها.

## 🧩 من أين يأتي كل جزء

| في الصفحة          | يأتي من                                                      |
| ------------------ | ------------------------------------------------------------ |
| العنوان الكبير     | أول عنوان `#`، وإلا فمن `title`                              |
| الجملة تحته        | `description`؛ وبدونه لا تظهر جملة                           |
| الأزرار            | `buttons`، ولكل زر `title` و`url`؛ والأول ملوّن               |
| الباقي             | نص Markdown                                                  |

- اكتب `url` كما تكتب أي [رابط](links.md): ملف Markdown، أو عنوان في الصفحة مثل
  `#more`، أو عنوان كامل. ويفحصه sheaf كما يفحص كل الروابط.
- على الهاتف، يظل زر القائمة يفتح شجرة الصفحات.
- على GitHub، تبقى الصفحة مقروءة، فالعنوان والنص Markdown.
- في [الملف الواحد](../publish/one-file.md) و[الكتاب](../publish/book.md) يظهر العنوان
  والجملة والأزرار أيضا. ويحتفظ الملف الواحد بشجرة الصفحات.
- في الموقع [متعدد اللغات](languages.md)، لكل ترجمة `layout` و`description`
  و`buttons` خاصة بها.

## 🎨 غيّر شكلها

في [`custom.css`](../look/custom-css.md) أو في [نمطك](../look/own-style.md):

```css
/* كل شيء يبدأ من الجانب، لا من الوسط */
main.landing .hero { text-align: start; }
main.landing .hero .tagline { margin-inline: 0; }
main.landing .hero .buttons { justify-content: start; }
```

في صفحة [أجزاء الصفحة](../look/parts.md#-صفحة-الهبوط) كل الأسماء.
