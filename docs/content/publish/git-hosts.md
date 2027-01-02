---
order: 5
tags: [publishing, pages, git, github, gitlab, codeberg, ci]
---

# 🚀 On a Git host

GitHub, GitLab, and Codeberg can build your site after each push, and show it for
free. The site is in a repository, and one file there says what to do.

## 📄 The file

These are for a site at the top of its repository, on the branch `main`:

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

On Codeberg, write the name of your repository for `REPOSITORY`.

On GitHub, `sobh/sheaf` is an action that builds the site and uploads it. For a
site in a folder of its repository, such as `docs`, name the folder:

```yaml
      - uses: sobh/sheaf@v0
        with:
          path: docs
```

`v0` is the newest [release](https://github.com/sobh/sheaf/releases) that begins
with 0. To stay on one, write its whole version, such as `v0.1.0`.

## 🔌 Turn it on

Do this once, before the first push of the file:

| Host     | In the settings of the repository                                        | The site is at                     |
| -------- | ------------------------------------------------------------------------ | ---------------------------------- |
| GitHub   | _Pages_ → _Source_ → _GitHub Actions_                                    | `https://NAME.github.io/REPOSITORY/` |
| GitLab   | _CI/CD_ → _General pipelines_ → _CI/CD configuration file_: `.gitlab-ci.yaml` | In the menu: _Deploy_ → _Pages_    |
| Codeberg | _Units_ → _Overview_ → _Actions_                                         | `https://NAME.codeberg.page/REPOSITORY/` |

> [!WARNING]
> Anybody can read a published site. On some hosts that is so even when the
> repository is private.

## 📊 Diagrams and equations

The machine of the host has no `mmdc` and no `pandoc`, so [diagrams](../writing/diagrams.md)
and [equations](../writing/mathematics.md) stay as code. To have them drawn, install
both before the build. These pages do that with
[one script for all of the hosts](https://github.com/sobh/sheaf/blob/main/scripts/site.sh).

## 🪞 The same site on several hosts

It works as it is: links do not depend on the address. But search engines see it
more than once. Choose one address as the main one, and set it as
[`url`](../reference/configuration.md#-url).
