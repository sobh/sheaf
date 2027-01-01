---
order: 7
tags: [messages, errors, warnings, troubleshooting, problems, help]
---

# 💬 Messages

sheaf reports all problems at once, as `file:line: message`. Those with
`warning:` do not stop a build.

## 🔗 Links

| Message                                   | What to do                                          |
| ----------------------------------------- | --------------------------------------------------- |
| `no such page`                            | Correct the path. A draft or an excluded page also counts as missing |
| `no such file`                            | Correct the path, or put the file in `static/`      |
| `no heading with that ID`                 | The heading has other words; copy its address from the page |
| `no heading #… in …`                      | The same, on another page                           |
| `folder has no index.md or README.md`     | Add one, or link to a page in the folder            |
| `warning: … outside the root`             | The link leads out of the pages, and stays as it is |
| `warning: … not copied`                   | The file is hidden or outside the site; move it     |

## 📝 Front matter

| Message                          | What to do                                          |
| -------------------------------- | --------------------------------------------------- |
| `front matter: no closing ---`   | Add the second `---`. A page that starts with a line `---` always has front matter |
| `front matter: yaml: …`          | Correct that line; often text with `: ` needs quotes |
| `buttons: each one needs a title and a url` | Add what is missing to that [button](../writing/landing-page.md) |
| `layout: "…" is not one of landing` | A warning: correct it, or take it out. It may be from another generator |
| `buttons: they show only with layout: landing` | A warning: add `layout: landing` |
| `warning: tag … is empty once normalised` | The tag has no letter or digit             |

## 🔧 Settings

| Message                                 | What to do                                     |
| --------------------------------------- | ---------------------------------------------- |
| `unknown key "…"`                       | Correct the name, or [update sheaf](../start/install.md) |
| `unknown key "mermaid.…"`               | Move the key above `[mermaid]`                 |
| `"…" is not one of …`                   | Use one of the values in the message           |
| `links: … no such file in static/`      | Put the icon there, or use a name in the message |
| `links: url … must start with …`        | Write the full address, with `https://`        |
| `unknown key "links.…"`                 | Move the key above `[[links]]`                 |
| `content = "…": no such folder`         | Make the folder, or correct the name           |
| `warning: sections entry "…" names no top-level folder` | Correct the name in `sections` |

## 📊 Diagrams

| Message                                      | What to do                             |
| -------------------------------------------- | -------------------------------------- |
| `warning: diagram: mmdc not found`           | Install it, or set `command = ""`      |
| `warning: diagram: mmdc failed: …`           | Correct the diagram                    |
| `warning: diagram: … timed out after 1m0s`   | Make the diagram smaller               |

## 🧮 Mathematics

| Message                                       | What to do                                            |
| --------------------------------------------- | ----------------------------------------------------- |
| `warning: mathematics: pandoc: not found`     | Install it, or set `command = ""` below `[math]`      |
| `warning: mathematics: unexpected …`          | Correct the equation, or use a command pandoc knows   |

## 📤 Output and theme

| Message                                       | What to do                                  |
| --------------------------------------------- | ------------------------------------------- |
| `… is also made by …`                         | Two files want one place; rename one        |
| `is not empty and was not made by sheaf`      | Choose another folder for `-o`, or empty it yourself |
| `is there already and was not made by sheaf`  | Choose another file for `-o`, or remove that one |
| `theme/page.html: no {{.Pages}}`              | Copy [the new `page.html`](../look/theme-files.md), and change that |
| `is or holds the root`                        | Choose a folder inside or beside the site   |
| `theme/styles/…: a { has no }`                | Add the missing bracket                     |
| `… does not work in a style`                  | Move it to [`custom.css`](../look/custom-css.md) |
| `… does not work inside another rule`         | Move it out of the `{ }` around it          |
| `the style is both a file and a folder`       | Keep the file or [the folder](../look/style-folder.md) |
| `custom.css: file exists`                     | You have one already; change that one       |
| `already has …; nothing copied`               | Move your files away, then try again        |
| `the palette in colors.css has no temperatures` | Remove `temperature`, or use [a palette that has them](../look/theme-files.md#-another-palette) |

## 📡 The server

| Message                              | What to do                                          |
| ------------------------------------ | --------------------------------------------------- |
| `address already in use`             | Another program has the port; give another with `-a` |
| `warning: serving on …, reachable from other machines` | Use `127.0.0.1` if you did not mean to |
| `watch …: too many open files`       | Run `ulimit -n 4096`, then try again                |

## ⌨️ The command line

| Message                                 | What to do                                    |
| --------------------------------------- | --------------------------------------------- |
| `no such folder`                        | Correct the path of the site                  |
| `unknown command`, `unknown flag`       | `sheaf help` shows the commands, and `sheaf help build` the options of one |
| `accepts at most 1 arg(s)`              | Name one site; put a path with spaces in quotes |
| `the name must end in .html or .epub`   | `export` makes no other files                 |
