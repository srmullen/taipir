---
name: frontend-bug-moving-tasks
description: Unable to move a task back to previous column.
board: main
lane: done
status: complete
created-at: "2026-02-25"
created-by: srmullen
---

Currently unable to move a task back to a previous column that it has been moved fron on the frontend.

# Steps to reproduce
1. Have a task in the backlog lane.
2. Drag the task to the todo lane. (Moves successfully)
3. Drag the task back to the lane. (Does not move.)

I also see this error on the dev console.

Uncaught Svelte error: each_key_duplicate
Keyed each block has duplicate key `server-openapi-spec` at indexes 4 and 5
https://svelte.dev/e/each_key_duplicate

---

## Execution Report

**Date:** 2026-02-25

### Changes

- `web/src/lib/components/BoardColumn.svelte`: Removed the `if (task.lane !== lane)` guard from `onDrop`. The guard used `task.lane` from serialized drag data, which becomes stale after an optimistic update. Always calling `oncardmove` and delegating the no-op check to `BoardView` is the correct approach.
- `web/src/routes/BoardView.svelte`: Rewrote `handleCardMove` to determine `fromLane` by searching `taskMap` for the task's current position, instead of relying on `task.lane` from the drag data. Added an early return when the task is not found or `fromLane === toLane`.

### Decisions & Trade-offs

- The stale `task.lane` guard in `BoardColumn` was the root cause of both reported symptoms: (1) the no-op drop to backlog was blocked because `task.lane` was still `'backlog'` after the optimistic move to `todo`; (2) dropping on `todo` with `fromLane = 'backlog'` (stale) caused `moveCard` to append the task to `todo` a second time, producing the `each_key_duplicate` error.
- Searching `taskMap` in O(n) is acceptable for typical board sizes. An alternative would be embedding the source lane in the drag data via a separate MIME type; the `taskMap` search is simpler and avoids coupling `BoardColumn` to lane metadata.
