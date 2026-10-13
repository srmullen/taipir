---
name: fs-boards-all-and-unassigned-views
description: All-tasks and unassigned views
board: main
lane: todo
tags: ready-for-agent
created-at: "2026-10-13"
created-by: seanmullen
parent: filesystem-defined-boards-and-lanes
depends-on: fs-boards-from-boards-dir,fs-boards-web-ui
---

## Parent

`filesystem-defined-boards-and-lanes` (spec). Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md.

## What to build

Every task can be found regardless of board or lane. With no board filter the CLI, API and web list view show all tasks. An unassigned filter finds tasks that are on no column: those with no board, no lane, or a board or lane that does not exist.

Constraint: this repo's own tracker (`taipir/`) stays on the legacy layout until `fs-boards-docs-and-dogfood`. Do not modify `taipir/` data, `taipir.toml`, or reinstall the installed `taipir` binary as part of this ticket.

## Acceptance criteria

- [ ] `taipir list` with no board filter lists every task; `--board <name>` lists one board's tasks; `--lane` filters as before
- [ ] `GET /api/tasks` with no `board` parameter returns every task; `board=<name>` and `lane=<name>` filter as before
- [ ] `taipir list --unassigned` and `GET /api/tasks?unassigned=true` return tasks with no board, tasks with no lane, and tasks whose board or (board, lane) pair does not exist in `boards_dir`
- [ ] The store's unassigned query takes the set of existing (board, lane) pairs as input and does not read the filesystem itself
- [ ] Deleting a Lane file makes its tasks appear in the unassigned results; restoring it removes them again, with task files unchanged
- [ ] The web list view has an "All tasks" scope, used when no board is selected, and an unassigned filter
- [ ] Covered at the CLI seam, the HTTP seam, the store contract tests, and Playwright with the mocked API

## Blocked by

- `fs-boards-from-boards-dir`
- `fs-boards-web-ui`
