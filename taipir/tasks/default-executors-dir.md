---
name: default-executors-dir
description: Default location for executors should be taipir/executors
board: main
lane: done
created-at: "2026-02-26"
created-by: srmullen
---

The expected use of taipir is that tasks and executors will be tracked in version control so they are easily shared and recreated. The sqlite db file created by taipir is not expected to be tracked because it can easily be recreated from the tasks. All files that a user will interact with directly (tasks, executors, maybe more in the future) should by default go in the `taipir` directory. All untracked files should go in `.taipir` directory.

---

## Execution Report

**Date:** 2026-02-26

### Changes

- `pkg/executor/local.go`: Changed the default `ScriptDir` from `.taipir/executors/local` to `taipir/executors/local`. User-managed executor scripts should live in the version-controlled `taipir/` directory, not the untracked `.taipir/` directory. Updated the corresponding doc comment as well.
