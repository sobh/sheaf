---
order: 5
tags: [نشر, pages, git, github, gitlab, codeberg, ci]
---

# 🚀 على موقع Git

يمكن لمواقع GitHub وGitLab وCodeberg أن تبني موقعك بعد كل رفع (push)، وأن تعرضه
مجانا. يكون الموقع في مستودع، وفيه ملف واحد يحدد ما يجب فعله.

## 📄 الملف

هذه الملفات لموقع في أعلى المستودع، على الفرع `main`:

```yaml tab="GitHub" title=".github/workflows/pages.yaml"
name: Pages
on:
  push:
    branches: [main]
permissions:
  contents: read
  pages: write
  id-token: write
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - uses: sobh/sheaf@v0
  deploy:
    needs: build
    runs-on: ubuntu-latest
    environment: github-pages
    steps:
      - uses: actions/deploy-pages@v5
```

```yaml tab="GitLab" title=".gitlab-ci.yaml"
pages-site:
  image: golang:latest
  rules:
    - if: $CI_COMMIT_BRANCH == $CI_DEFAULT_BRANCH
  script:
    - go run github.com/sobh/sheaf/cmd/sheaf@latest build
  pages:
    publish: public
```

```yaml tab="Codeberg" title=".forgejo/workflows/pages.yaml"
name: Pages
on:
  push:
    branches: [main]
jobs:
  pages:
    runs-on: codeberg-small
    steps:
      - uses: https://data.forgejo.org/actions/checkout@v4
      - uses: https://data.forgejo.org/actions/setup-go@v5
        with:
          go-version: stable
          cache: false
      - run: go run github.com/sobh/sheaf/cmd/sheaf@latest build
      - uses: https://codeberg.org/git-pages/action@v2
        with:
          site: https://${{ forge.repository_owner }}.codeberg.page/REPOSITORY/
          token: ${{ forge.token }}
          source: public
```

في Codeberg، اكتب اسم مستودعك بدلا من `REPOSITORY`.

على GitHub، يبني الإجراء `sobh/sheaf` الموقع ويرفعه. إن كان الموقع في مجلد داخل
المستودع، مثل `docs`، فاذكر اسم المجلد:

```yaml
      - uses: sobh/sheaf@v0
        with:
          path: docs
```

`v0` هو أحدث [إصدار](https://github.com/sobh/sheaf/releases) يبدأ بـ 0. وللبقاء على
إصدار واحد، اكتب رقمه كاملا، مثل `v0.1.0`.

## 🔌 التفعيل

افعل هذا مرة واحدة، قبل أول رفع للملف:

| الموقع   | في إعدادات المستودع                                                      | عنوان موقعك                        |
| -------- | ------------------------------------------------------------------------ | ---------------------------------- |
| GitHub   | _Pages_ → _Source_ → _GitHub Actions_                                    | `https://NAME.github.io/REPOSITORY/` |
| GitLab   | _CI/CD_ → _General pipelines_ → _CI/CD configuration file_: `.gitlab-ci.yaml` | في القائمة: _Deploy_ → _Pages_     |
| Codeberg | _Units_ → _Overview_ → _Actions_                                         | `https://NAME.codeberg.page/REPOSITORY/` |

> [!WARNING]
> يمكن لأي شخص أن يقرأ الموقع المنشور. وفي بعض المواقع يبقى هذا صحيحا حتى لو كان
> المستودع خاصا.

## 📊 المخططات والمعادلات

ليس في جهاز الموقع `mmdc` ولا `pandoc`، فتبقى [المخططات](../writing/diagrams.md)
و[المعادلات](../writing/mathematics.md) كودا كما هي. لتُرسم، ثبّت الاثنين قبل البناء.
وهذه الصفحات تفعل ذلك
[بسكربت واحد لكل المواقع](https://github.com/sobh/sheaf/blob/main/scripts/site.sh).

## 🪞 الموقع نفسه في أكثر من مكان

يعمل كما هو، فالروابط لا تعتمد على العنوان. لكن محركات البحث تراه أكثر من مرة. اختر
عنوانا واحدا ليكون الأساسي، واكتبه في
[`url`](../reference/configuration.md#-url).
