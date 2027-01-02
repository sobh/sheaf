---
order: 4
tags: [releases, versions, changelog, github, ci]
---

# 🔖 Releases

A push to `main` releases nothing, so push as often as you like. When you want a
release, open the Actions tab on GitHub, choose _Release_, and run it. Or:

```sh
gh workflow run release.yaml
```

When the commits since the last release have a feature or a fix,
[the release action](https://sobh.github.io/actions/release.html):

1. Works out the next version.
2. Writes what is new in `CHANGELOG.md`, and commits it.
3. Tags that commit, and makes the release, with sheaf for Linux and OpenBSD.

The checks run first, and when one fails there is no release.

## 🔢 The next version

The beginning of each commit's message decides it:

| Commit                               | The version        | In the changelog    |
| ------------------------------------ | ------------------ | ------------------- |
| `fix:`                               | `0.1.0` → `0.1.1`  | 🐞 Bug Fixes        |
| `perf:`                              | `0.1.0` → `0.1.1`  | ⚡️ Performance      |
| `feat:`                              | `0.1.0` → `0.2.0`  | ✨ Features         |
| `feat!:`, a change that breaks sites | `0.1.0` → `0.2.0`  | ⚠️ Breaking Changes |
| `refactor:`                          | No release         | Not there           |
| `docs:`                              | No release         | 📝 Documentation    |
| `ci:`                                | No release         | Not there           |
| `chore:`                             | No release         | Not there           |

A `docs:` is in the changelog of the next release. The rules are in
[sobh/actions](https://sobh.github.io/actions/versions.html). For 1.0.0, give its
action `stable: true`: a change that breaks sites then raises the first number.

The tag `v0` moves to each new release that begins with 0, so that
`sobh/sheaf@v0` in a workflow is always the newest of them.

## 🔄 After a release

`main` on GitHub has one commit more, with the changelog. Get it and the tags
before your next push, and the other hosts get them too:

```sh
git pull --tags --force
```

`--force` is for `v0`, which moves.

## ⚗️ Try it first

With `dry_run`, the log shows the next version and its changelog, and nothing is
released:

```sh
gh workflow run release.yaml -f dry_run=true
```
