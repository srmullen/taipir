# Board and list views auto-refresh via silent client-side polling, not server push

Task changes made outside the currently-open tab — another browser tab, `taipir sync` from the CLI, or an agent editing a task file directly — didn't show up in the board or list view until the user manually toggled Board/List or reloaded the page. Since taipir is explicitly a tool for agents editing tasks while a human watches the UI, this staleness is a core-path annoyance, not an edge case.

Both `BoardView` and `ListView` now poll the existing `GET /api/tasks` endpoint every 5 seconds and swap in the result. No new server infrastructure was needed: the endpoint already reflects current DB state regardless of who wrote it, so the same mechanism transparently covers web-UI edits, other tabs, and CLI/agent writes alike.

Polling fetches are silent — they don't touch the existing `loading` flag, so there's no spinner flash every 5 seconds. `loading` still gates the real initial load and explicit actions (board switch, view toggle); the poll uses a separate background-refresh path that swaps data in without disturbing the UI.

Polling pauses in two situations and resumes (with an immediate catch-up refetch where relevant) otherwise:
- **Tab hidden** (Page Visibility API): no point polling a backgrounded tab; refetches immediately on regaining visibility so stale data is never shown on refocus.
- **Active drag in `BoardView`**: the board uses native HTML5 drag-and-drop; a poll landing mid-drag would let Svelte re-render the dragged card's DOM node out from under the browser's native drag state. A simple `isDragging` flag (set on `dragstart`, cleared on `dragend`/`drop`) skips poll ticks during a drag.

The task detail/edit overlay (`TaskPage`) is deliberately excluded from auto-refresh. Unlike board/list, it holds editable form state; a poll overwriting it mid-edit risks clobbering unsaved changes, and reconciling incoming server data against a dirty form is real complexity for a view that wasn't part of the original ask.

## Considered Options

- Server push via SSE or WebSocket (the Go server watching `tasks_dir` via fsnotify, or hooking `store.Upsert`/`Delete`, and broadcasting to open tabs) — rejected: no such infrastructure exists today, and building a watcher plus a broadcast/subscriber mechanism plus a new persistent connection type is disproportionate scope for a local, single-user tool where a few seconds of staleness is an acceptable tradeoff.
- Reusing the existing `loading` state for poll fetches — rejected: would flash/blank the board or list every 5 seconds even when nothing changed, which would read as broken.
- Polling unconditionally regardless of tab visibility — rejected: cheap and simple to pause, and avoids pointless background requests piling up across multiple idle taipir tabs.
- Polling through an active drag — rejected: risks a jarring bug where the card under the cursor disappears mid-drag if a poll lands at the wrong moment.
- Extending auto-refresh to the open task detail/edit overlay — rejected: introduces a real risk of overwriting in-progress unsaved edits, for a view that wasn't part of the original request.

## Status

accepted
