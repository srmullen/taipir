---
name: init-base-dir
description: taipir init --base-dir nests the entity directories
board: main
lane: review
tags: ready-for-agent
created-at: "2026-12-30"
created-by: seanmullen
---

## What to build

`taipir init --base-dir <path>` nests a new **Project**'s entity directories under one directory. For example, `taipir init --base-dir taipir` creates `taipir/tasks`, `taipir/boards` and `taipir/users`, with `taipir.toml` still at the Project root. Today that layout takes three separate flags.

The option is shorthand: it changes the defaults for `tasks_dir`, `boards_dir` and `users_dir`, and is expanded once into those existing `taipir.toml` keys. There is no new config key, and no other command learns about a base directory.

## Acceptance criteria

- [x] `--base-dir <path>` makes the defaults `<path>/tasks`, `<path>/boards` and `<path>/users`, both in the generated `taipir.toml` and on disk
- [x] Without `--base-dir`, the generated layout is unchanged
- [x] The flag exists on `init` only; it is not a global flag
- [x] An explicit `--tasks-dir`, `--boards-dir` or `--users-dir` is used exactly as given, not nested: `--base-dir taipir --tasks-dir work` puts tasks in `work`, and boards and users under `taipir`
- [x] `taipir.toml`, `.gitignore` and `.taipir/` (the index and the Execution skill) stay at the Project root; `--db-path` still moves the index
- [x] Nested, absolute and outside-the-root paths are accepted, as they are by the per-directory flags
- [x] The path is cleaned before being written: `./taipir/` gives `taipir/tasks`, and `.` gives the default layout
- [x] The starter Lane file and seed task refer to the board directory at its nested location
- [x] `taipir build` and `taipir list` work on the resulting Project, and the seed task is listed
- [x] The user docs and `CLAUDE.md` describe the option
- [x] Covered at the CLI seam

## Blocked by

None (can start immediately).
