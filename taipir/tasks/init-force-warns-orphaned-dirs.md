---
name: init-force-warns-orphaned-dirs
description: taipir init --force warns about directories it stops referencing
board: main
lane: review
tags: ready-for-agent
created-at: "2026-12-30"
created-by: seanmullen
---

## What to build

Re-running `taipir init --force` with a different layout rewrites `taipir.toml` to point at new directories. The old ones stay on disk but are no longer part of the **Project**, so its tasks seem to vanish. `init` should warn about each directory left behind this way.

`--force` stays simple: it never moves or deletes anything. Moving existing entities to the new layout is out of scope.

## Acceptance criteria

- [x] `init --force` prints a warning naming each entity directory (tasks, boards, users) from the previous `taipir.toml` that still exists and that the new config no longer references
- [x] The previous config's defaults count: a `taipir.toml` that omits `tasks_dir` was using `tasks`
- [x] No warning is printed for a directory that is still referenced, including when the same path is merely spelt differently, or for one that does not exist
- [x] Nothing in the old directories is moved, changed or deleted
- [x] The warning does not make the command fail
- [x] If the previous `taipir.toml` is a **Pointer**, uses the legacy layout or cannot be parsed, no warning is printed and the file is overwritten, as today
- [x] Covered at the CLI seam

## Blocked by

None (can start immediately).
