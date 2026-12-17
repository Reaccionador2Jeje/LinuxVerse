# LDE 1.3 — GitHub Contribution Bridge

LDE 1.3 adds an opt-in export path for independently accepted contribution artifacts.

## CLI

```sh
export GITHUB_TOKEN="github_fine_grained_token"
linuxverse lde contribution export --repo OWNER/REPOSITORY --base main CONTRIBUTION_ID
```

The token is read from the environment and is never written to the LDE database. Use a fine-grained token scoped only to the target repository, with **Contents: read/write** and **Pull requests: read/write** permissions.

## Export behavior

1. The contribution must already have status `accepted`.
2. LinuxVerse creates a branch named `lde/contribution-CONTRIBUTION_ID`.
3. It writes a Markdown snapshot under `docs/lde/exports/`.
4. It opens a pull request against the selected base branch.

The exporter deliberately treats every contribution—including kind `patch`—as text. It does not apply diffs, run code, alter existing source files, merge pull requests, or deploy services. Human maintainers review and merge through GitHub.

A failed export may leave a review branch or artifact behind if GitHub accepted an earlier step. Inspect the repository before retrying.
