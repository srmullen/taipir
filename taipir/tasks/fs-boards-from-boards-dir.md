---
name: fs-boards-from-boards-dir
description: Boards and lanes come from boards_dir (CLI and API)
board: main
lane: done
tags: ready-for-agent
created-at: "2026-10-13"
created-by: seanmullen
parent: filesystem-defined-boards-and-lanes
depends-on: fs-boards-module,fs-boards-task-board-frontmatter
---

## Parent

`filesystem-defined-boards-and-lanes` (spec). Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md.

## What to build

The switch. **Board**s and **Lane**s stop being `taipir.toml` entries and are read from `boards_dir` through the boards module. Adding a board directory or a **Lane file** shows up on the next command or request. The default board and the `hidden` flag no longer exist. See docs/adr/0028-filesystem-defined-boards-and-lanes.md.

Constraint: this repo's own tracker (`taipir/`) stays on the legacy layout until `fs-boards-docs-and-dogfood`. Do not modify `taipir/` data, `taipir.toml`, or reinstall the installed `taipir` binary as part of this ticket.

## Acceptance criteria

- [ ] `taipir.toml` accepts `boards_dir` (default `boards`, relative to the project root); a `--boards-dir` global flag overrides it, winning over the file on every reload like `--tasks-dir`
- [ ] Loading a `taipir.toml` containing `lanes` or `boards` fails with an error that names `taipir migrate`
- [ ] The default lanes list, per-board `dir`, the default board and its `""` identifier are removed from config and from every caller
- [ ] `GET /api/boards` returns `[{name, prefix, description, lanes: [{name, order, completed}]}]` with no default-board entry and no `hidden` or `has_workflow` fields
- [ ] `GET /api/lanes/{name}/workflow?board=<board>` requires `board`, returns the Lane file body, 404 when the lane does not exist, and 200 with empty content when it exists and is empty
- [ ] `taipir lane workflow <lane> --board <board>` requires `--board` and returns the same body, for both Lane file forms
- [ ] `taipir create --board <board>` suggests a name from that board's prefix by scanning `tasks_dir`; with no board a name is required
- [ ] A task with no `board:` is on no board
- [ ] A board or Lane file added, edited or removed while the server runs is reflected on the next request, with no restart and no reload of `taipir.toml`
- [ ] `title`, `tasks_dir`, `boards_dir` and `users_dir` still hot-reload from `taipir.toml`
- [ ] The old lane-workflow reader and the `workflows/` path convention are removed
- [ ] A project with an empty or missing `boards_dir` works and has zero boards
- [ ] Covered at the CLI and HTTP seams; on-demand pickup follows the existing config-reload tests as prior art

## Blocked by

- `fs-boards-module`
- `fs-boards-task-board-frontmatter`
