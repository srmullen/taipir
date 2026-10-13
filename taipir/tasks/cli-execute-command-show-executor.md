---
name: cli-execute-command-show-executor
description: Display the executor field in taipir show and taipir list output.
board: main
lane: cancelled
tags: cli
created-at: "2026-02-24"
created-by: Claude
parent: cli-execute-command
---

# Goals

- Update `taipir show` to display the `executor` field when it is set.
- Optionally display `executor` as a column in `taipir list` output (perhaps behind a flag or only when set).
