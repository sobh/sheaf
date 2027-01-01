---
order: 1
tags: [check, ci, continuous-integration, git, hooks, pre-commit, broken-links]
---

# ✅ Automatic checks

`sheaf check` finds every error that a build would, and writes nothing. It ends
with exit code 1 when there are errors, so a script or a CI job stops there:

```sh
sheaf check docs
```

Warnings do not change the exit code.

## 📌 Before each commit

Save this as `.git/hooks/pre-commit`, and make it executable:

```sh
#!/bin/sh
exec sheaf check docs
```

It checks the files as they are in the folder, also those that you have not
staged.

## 🚫 What it does not check

- Diagrams: only a build draws them.
- Links to other sites.
- Links and pictures in raw HTML.
