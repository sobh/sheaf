---
order: 4
tags: [إصدارات, github, ci, changelog]
---

# 🔖 الإصدارات

الرفع (push) إلى `main` لا يصنع إصدارا، فارفع متى شئت. وحين تريد إصدارا، افتح صفحة
Actions على GitHub، واختر _Release_، وشغّله. أو:

```sh
gh workflow run release.yaml
```

إن كان بين رسائل commit منذ آخر إصدار ميزة أو إصلاح، فإن
[أداة الإصدار](https://sobh.github.io/actions/release.html):

1. يحدد رقم الإصدار التالي.
2. يكتب الجديد في `CHANGELOG.md`، ويحفظه في commit.
3. يضع عليه وسم الإصدار (tag)، وينشئ الإصدار، ومعه sheaf لنظامي Linux وOpenBSD.

تعمل الاختبارات أولا، وإن فشل أحدها فلا إصدار.

## 🔢 رقم الإصدار التالي

تحدده بداية رسالة كل commit:

| الرسالة | الإصدار | في `CHANGELOG.md` |
| ------- | ------- | ----------------- |
| `fix:` | من `0.1.0` إلى `0.1.1` | 🐞 Bug Fixes |
| `perf:` | من `0.1.0` إلى `0.1.1` | ⚡️ Performance |
| `feat:` | من `0.1.0` إلى `0.2.0` | ✨ Features |
| `feat!:`، أي تغيير يكسر المواقع | من `0.1.0` إلى `0.2.0` | ⚠️ Breaking Changes |
| `refactor:` | لا إصدار | لا يظهر |
| `docs:` | لا إصدار | 📝 Documentation |
| `ci:` | لا إصدار | لا يظهر |
| `chore:` | لا إصدار | لا يظهر |

وما يبدأ بـ `docs:` يظهر في الإصدار الذي يليه. القواعد في
[sobh/actions](https://sobh.github.io/actions/versions.html). وللوصول إلى 1.0.0، أضف
`stable: true` في `release.yaml`، فيرفع التغيير الذي يكسر المواقع الرقم الأول.

ينتقل الوسم `v0` إلى كل إصدار جديد يبدأ بـ 0، فيكون `sobh/sheaf@v0` في أي ملف نشر
هو أحدثها دائما.

## 🔄 بعد الإصدار

يزيد `main` على GitHub بـ commit واحد فيه `CHANGELOG.md`. اجلبه مع الوسوم قبل الرفع
التالي، فتصل إلى المواقع الأخرى أيضا:

```sh
git pull --tags --force
```

الخيار `--force` من أجل `v0`، لأنه ينتقل.

## ⚗️ جرّبه أولا

مع `dry_run`، يعرض السجل الإصدار التالي وما فيه، ولا يصدر شيء:

```sh
gh workflow run release.yaml -f dry_run=true
```
