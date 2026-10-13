---
name: fs-boards-execute-completed-lanes
description: execute uses completed lanes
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

`taipir execute` knows a task is finished from the `completed` flag on its **Lane file**, not from the lane's name.

Constraint: this repo's own tracker (`taipir/`) stays on the legacy layout until `fs-boards-docs-and-dogfood`. Do not modify `taipir/` data, `taipir.toml`, or reinstall the installed `taipir` binary as part of this ticket.

## Acceptance criteria

- [ ] A dependency counts as complete when its lane is marked `completed: true` on its own board
- [ ] A dependency with no lane, no board, or a lane that does not exist counts as not complete
- [ ] Dependencies on different boards are each judged by their own board's lanes
- [ ] After a successful execution the task moves to the first `completed` lane of its board in lane order
- [ ] When the task has no board, or its board has no `completed` lane, its lane is left unchanged
- [ ] The lane-name heuristic (`done`, `complete`, `finished`, `shipped`) and the second-to-last-lane fallback are removed
- [ ] The store's dependency-completion query takes completed (board, lane) pairs instead of lane names
- [ ] Covered at the CLI seam and the store contract tests

## Blocked by

- `fs-boards-from-boards-dir`
