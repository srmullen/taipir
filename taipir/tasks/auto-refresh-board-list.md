---
name: auto-refresh-board-list
description: Board and list views silently poll for changes and auto-refresh
board: main
lane: done
tags: ready-for-agent,enhancement
created-at: "2026-07-28"
created-by: Claude
---

## What to build

Add silent client-side polling (every 5 seconds) to both `BoardView.svelte` and `ListView.svelte`, re-fetching `GET /api/tasks` and swapping the result in without disturbing the existing `loading` spinner state (introduce a separate background-refresh path so poll fetches don't flash the UI).

Pause polling when the browser tab is hidden (Page Visibility API's `visibilitychange` event), and refetch immediately on regaining visibility. In `BoardView`, additionally pause polling while a drag-and-drop is in progress (track via `dragstart`/`dragend` on the existing native HTML5 DnD handlers), since a poll mid-drag could cause Svelte to re-render the dragged card's DOM node out from under the browser's native drag state.

The task detail/edit overlay (`TaskPage`) is explicitly out of scope — it should keep its current one-time-load behavior, not participate in polling, to avoid overwriting in-progress unsaved edits.

See docs/adr/0015-board-list-auto-refresh.md for the full rationale and rejected alternatives (SSE/WebSocket push, reusing the existing spinner, unconditional always-on polling).

## Acceptance criteria

- [x] BoardView polls GET /api/tasks every 5s and silently updates its columns without showing the loading spinner
- [x] ListView polls GET /api/tasks every 5s and silently updates its table without showing the loading spinner
- [x] Polling pauses when the tab is hidden and resumes with an immediate refetch when the tab becomes visible again
- [x] BoardView polling pauses during an active card drag and resumes after drop
- [x] TaskPage (task detail/edit overlay) does not participate in polling
- [x] Existing initial-load and explicit-action (board switch, view toggle) spinner behavior is unchanged

## Blocked by

None - can start immediately
