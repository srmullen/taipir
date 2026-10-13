---
name: fs-boards-web-ui
description: Web UI follows the new board model
board: main
lane: todo
tags: ready-for-agent
created-at: "2026-10-13"
created-by: seanmullen
parent: filesystem-defined-boards-and-lanes
depends-on: fs-boards-from-boards-dir
---

## Parent

`filesystem-defined-boards-and-lanes` (spec). Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md.

## What to build

The web UI renders boards as the filesystem defines them. Every **Lane** is a column, there is no unnamed default board, and a task's board and lane can be cleared from the task page.

Constraint: this repo's own tracker (`taipir/`) stays on the legacy layout until `fs-boards-docs-and-dogfood`. Do not modify `taipir/` data, `taipir.toml`, or reinstall the installed `taipir` binary as part of this ticket.

## Acceptance criteria

- [ ] The board view shows one column per lane in the order `GET /api/boards` returns them
- [ ] All hidden-lane handling and UI is removed, and the hidden-lane test files are deleted
- [ ] The board switcher lists only real boards, with no default entry
- [ ] The task page lets a task's board and its lane each be set to none
- [ ] The task page's lane selector offers the lanes of the task's board, and still shows a current `lane` value that matches none of them without replacing it
- [ ] A task with a board but no lane, or with a lane its board does not have, appears in no column and causes no error
- [ ] The task create flow lets board and lane be left empty
- [ ] Board selection in the URL keeps working for named boards
- [ ] Covered by Playwright tests using the existing mocked-API helper, updated to the new `/api/boards` shape

## Blocked by

- `fs-boards-from-boards-dir`
