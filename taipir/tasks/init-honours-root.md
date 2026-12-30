---
name: init-honours-root
description: taipir init --root creates the Project there
board: main
lane: review
tags: ready-for-agent
created-at: "2026-12-30"
created-by: seanmullen
---

## What to build

`taipir init --root <dir>` creates the **Project** in `<dir>`. Today `init` accepts the global `--root` flag but silently ignores it and scaffolds into the current directory.

For other commands `--root` is where the search for `taipir.toml` starts. For `init` it is the exact Project root: there is no walking up, and no **Pointer** is followed.

## Acceptance criteria

- [x] `init --root <dir>` creates everything `init` scaffolds in `<dir>` (`taipir.toml`, entity directories, `.taipir/`, `.gitignore`) and writes nothing to the current directory
- [x] `<dir>` is created, including missing parents, if it does not exist
- [x] A relative `<dir>` resolves against the current directory
- [x] An existing `taipir.toml` in a parent of `<dir>` does not affect where the Project is created
- [x] Relative paths in the other `init` flags are relative to `<dir>`, not to the current directory
- [x] The "already initialized" check and `--force` apply to the `taipir.toml` in `<dir>`
- [x] Without `--root`, `init` still uses the current directory
- [x] The flag's help text and the user docs describe what `--root` means for `init`
- [x] Covered at the CLI seam

## Blocked by

None (can start immediately).
