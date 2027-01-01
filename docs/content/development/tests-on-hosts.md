---
order: 3
tags: [ci, testing, git, github, gitlab, codeberg, openbsd]
---

# 🤖 Tests on each host

sheaf is on four Git hosts, and no one of them is needed. Three of them run the
tests after a push, so if one is gone, the others still do. This is called CI,
continuous integration.

## 💡 The idea

A host looks for a file with a name that it knows. The file says three things:

1. **When** to run: after a push to `main`, for example.
2. **Where**: a new machine, with a system and the programs that you name.
3. **What**: the commands. When one ends with an exit code other than 0, the run
   has failed.

Only the first two differ between hosts. So all of the commands are in one script,
and each file calls it:

```text
sheaf/
├── scripts/
│   └── ci.sh               # the checks themselves
├── .github/workflows/
│   └── ci.yaml             # GitHub
├── .forgejo/workflows/
│   └── ci.yaml             # Codeberg
└── .gitlab-ci.yaml         # GitLab
```

To add a check, change `scripts/ci.sh`. To see it pass before you push, run it:

```sh
scripts/ci.sh
```

## 🔤 The same things, by other names

|                | GitHub, Codeberg          | GitLab             |
| -------------- | ------------------------- | ------------------ |
| When           | `on`                      | `workflow: rules`  |
| Where          | `runs-on`                 | `image`            |
| Get the code   | `uses: actions/checkout`  | Done for you       |
| Install Go     | `uses: actions/setup-go`  | It is in the image |
| What           | `steps: run`              | `script`           |
| Results are in | The Actions tab           | Build → Pipelines  |

An _action_, after `uses`, is a step that somebody else wrote. GitLab has none
here, only commands.

## 🔌 Turn it on

- **GitHub:** nothing to do. It is free for public repositories.
- **Codeberg:** in the settings of the repository, open _Units_, then _Overview_, and
  turn on _Actions_. Its machines are small, and [have limits of time and
  memory](https://codeberg.org/actions/meta).
- **GitLab:** it looks for `.gitlab-ci.yml`. In the settings of the project, open
  _CI/CD_, then _General pipelines_, and write `.gitlab-ci.yaml` in _CI/CD
  configuration file_. A free account has [400 minutes each
  month](https://docs.gitlab.com/ci/pipelines/compute_minutes/).
- **SourceHut:** it has the code, but no tests: builds there need [a paid
  account](https://man.sr.ht/billing-faq.md).

All three run on Linux. They build sheaf for OpenBSD, and do not run it there.

## 🌍 These pages

The same hosts publish this documentation after each push to `main`, with
`scripts/site.sh`: a `pages.yaml` beside each `ci.yaml`, and a second job in
`.gitlab-ci.yaml`. [Your own site](../publish/git-hosts.md) can do so too.

## 🩺 When a run fails

GitHub has a summary on the page of the run: each check, its time, and the end of
what a failed one printed. Elsewhere, read the log: `==>` begins each check, and
the last lines name those that failed. Then run `scripts/ci.sh` on your own
machine. If it passes there, the difference is in the
machine: the version of Go, a program that is missing, or the system.
