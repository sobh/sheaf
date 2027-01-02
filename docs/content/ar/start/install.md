---
order: 1
tags:
  - تثبيت
  - تحديث
  - إعداد
  - linux
  - openbsd
  - go
  - صفحات-الدليل
  - الإكمال-التلقائي
  - zsh
  - bash
  - fish
---

# 📦 التثبيت

sheaf برنامج واحد، وقوالبه بداخله. نزّله، أو ابنه باستخدام Go.

## ⬇️ التنزيل

في كل [إصدار](https://github.com/sobh/sheaf/releases) نسخة لنظامي Linux وOpenBSD،
على `amd64` و`arm64`. على Linux:

```sh
file=sheaf-linux-amd64
url=https://github.com/sobh/sheaf/releases/latest/download
curl -fLO "$url/$file" -fLO "$url/SHA256SUMS"
grep " $file\$" SHA256SUMS | sha256sum -c
mkdir -p ~/.local/bin
install -m 755 "$file" ~/.local/bin/sheaf
```

يجب أن يكون `~/.local/bin` في `PATH` لديك.

## 🐹 باستخدام Go

مع Go 1.25 أو أحدث، لأحدث إصدار:

```sh
go install github.com/sobh/sheaf/cmd/sheaf@latest
```

أو من نسخة من المستودع على جهازك:

```sh
go install ./cmd/sheaf
```

يضع هذا الأمر `sheaf` في `~/go/bin`، أو في `$(go env GOPATH)/bin` إن كنت قد غيّرت
ذلك. يجب أن يكون المجلد في `PATH` لديك. تأكد:

```sh
sheaf version
```

> [!NOTE]
> بعد أن تعدّل كود sheaf أو تحدّثه، شغّل `go install` مرة أخرى. إن ظهرت رسالة مثل
> `unknown key "content"` لإعداد مذكور في هذه الصفحات، فنسخة sheaf المثبتة أقدم
> منها.

## 📘 صفحات الدليل

```sh
sheaf man
```

بعدها يعرض `man sheaf` الأوامر، و`man sheaf.toml` الإعدادات. شغّله مرة أخرى بعد كل
تحديث.

تذهب الصفحات إلى `~/.local/share/man`. إن لم يجدها `man` هناك، كما في OpenBSD، فأضف
ذلك المجلد في ملف بدء الصدفة (shell). النقطتان في آخر السطر تبقيان على المجلدات
المعتادة:

```sh
export MANPATH="$HOME/.local/share/man:"
```

لكل مستخدمي الجهاز، ثبّتها بحساب root بالأمر `sheaf man -o /usr/local/share/man`، أو
في `/usr/local/man` على OpenBSD.

## ⚡ الإكمال التلقائي

بهذا يكمل مفتاح Tab الأوامر والخيارات والمجلدات، والملفات التي يمكن أن يصنعها
`export -o`. افتح صدفة جديدة بعده:

```sh tab="zsh"
# في مجلد من fpath، قبل تشغيل compinit:
sheaf completion zsh > ~/.config/zsh/completions/_sheaf
```

```sh tab="bash"
# يحتاج إلى حزمة bash-completion:
mkdir -p ~/.local/share/bash-completion/completions
sheaf completion bash > ~/.local/share/bash-completion/completions/sheaf
```

```sh tab="fish"
mkdir -p ~/.config/fish/completions
sheaf completion fish > ~/.config/fish/completions/sheaf.fish
```

```sh tab="ksh في OpenBSD"
# ~/.kshrc
# يعرف أسماء الأوامر فقط:
set -A complete_sheaf_1 -- build serve check export theme man completion version help
```

شغّله مرة أخرى بعد تحديث فيه أوامر جديدة.

## 🧰 برامج اختيارية

| البرنامج                                               | فائدته                                     |
| ------------------------------------------------------ | ------------------------------------------ |
| [`mmdc`](https://github.com/mermaid-js/mermaid-cli)    | [مخططات Mermaid](../writing/diagrams.md)   |
| [`pandoc`](https://pandoc.org)                         | [المعادلات](../writing/mathematics.md)     |
| [`pagefind`](https://pagefind.app)                     | [البحث](../publish/search.md) في المواقع الكبيرة جدا |

يعمل sheaf من دونها. عندها تبقى المخططات والمعادلات كودا، مع تحذير.

## 💻 الأنظمة

صُنع sheaf لنظامي Linux وOpenBSD. تعمل اختباراته على Linux، ويُبنى كل تعديل لنظام
OpenBSD أيضا.
