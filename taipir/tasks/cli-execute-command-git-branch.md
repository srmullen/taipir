---
name: cli-execute-command-git-branch
description: Automatically checkout a git branch named after the task before executing it.
board: main
lane: cancelled
tags: cli
created-at: "2026-02-24"
created-by: Claude
parent: cli-execute-command
---

# Goals

- Before running the executor, `taipir execute` should create and checkout a git branch with the same name as the task (e.g. `git checkout -b my-task`).
- If the branch already exists, check it out without creating it.
- Make this behavior opt-in via a `--git-branch` flag or a config option.
