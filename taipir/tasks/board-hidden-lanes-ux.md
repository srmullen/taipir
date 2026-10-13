---
name: board-hidden-lanes-ux
description: Hidden lanes stay editable, filterable, and discoverable off the board
board: main
lane: done
tags: ready-for-agent,enhancement
created-at: "2026-07-27"
created-by: Claude
parent: board-hidden-lanes
depends-on: board-hidden-lanes-config-columns
---

## Parent

board-hidden-lanes

## What to build

Make hidden lanes fully usable off the board: editable from the task detail page, filterable from the list view, and discoverable from the board itself via a count and a direct link.

The task detail page's lane selector and the list view's lane filter dropdown both already draw from a board's full lane list — extend them (and the underlying frontend lane-name derivation) to include hidden lanes as selectable options, using the same all-names derivation that sits alongside the visible-only derivation introduced for board columns. Moving a task's lane to or from a hidden lane via the task detail page must work exactly like any other lane change: the task disappears from the board's columns when moved into a hidden lane, and reappears when moved out.

The board view gains a small discoverability element near the board (e.g. "Backlog (12) · Done (48)") listing each hidden lane that has tasks and its count, computed from the same task fetch the board view already performs for its columns — no additional network request. Each entry links into the list view, pre-scoped to the current board and that specific lane; the list view gains the ability to open already scoped to a lane (in addition to its existing board scoping) to support this.

## Acceptance criteria

- [x] The task detail page's lane selector lists every lane configured for the task's board, hidden or not.
- [x] The list view's lane filter dropdown lists every lane configured for the board, hidden or not, and selecting a hidden lane correctly filters to just its tasks.
- [x] Changing a task's lane to a hidden lane via the task detail page succeeds, and the task no longer appears in any board column.
- [x] Changing a task's lane from a hidden lane back to a visible lane via the task detail page succeeds, and the task reappears in the correct board column.
- [x] The board view shows a count for each hidden lane that currently has at least one task, and shows nothing for a hidden lane with zero tasks.
- [x] Hidden-lane counts are scoped to the board currently being viewed and do not include another board's tasks.
- [x] Clicking a hidden-lane count opens the list view pre-filtered to the correct board and lane.

## Blocked by

- board-hidden-lanes-config-columns (needs the hidden/visible lane split, the updated Board wire shape, and the frontend lane derivations it introduces)
