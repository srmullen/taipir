---
name: frontend-board-view
description: Kanban board with one column per lane; task cards are drag-and-droppable between lanes.
board: main
lane: done
status: complete
tags: frontend, svelte
created-at: 2026-02-24
created-by: Claude
parent: frontend
depends-on: frontend-shared-components
---

# Goals

- Render one column per lane (fetched from `GET /api/lanes`)
- Each column shows `TaskCard` components for all tasks in that lane
- Dragging a card to a different column calls `PATCH /api/tasks/{name}` with the new lane
- Clicking a card emits a `select` event (for the detail panel)
- Show task count in each column header

# Implementation

Create `web/src/routes/BoardView.svelte`.

**Data loading**: On mount, fetch lanes from `getLanes()` then fetch all tasks from `listTasks()`. Group tasks by lane client-side: `Map<string, Task[]>`.

**Column component** (`web/src/lib/components/BoardColumn.svelte`):

Props:
```ts
export let lane: string
export let tasks: Task[]
```

Events:
- `cardclick` — payload: `Task`
- `cardmove` — payload: `{ task: Task, toLane: string }`

Implement drag-and-drop using the HTML5 Drag and Drop API (no external library):
- `draggable="true"` on each card wrapper
- `ondragstart`: store `task.name` in `dataTransfer` as `text/plain`
- Column wrapper handles `ondragover` (prevent default) and `ondrop`: read the task name, emit `cardmove` with the target lane

**In `BoardView.svelte`**, handle `cardmove`:
1. Call `patchTask(task.name, { lane: toLane })`
2. On success, move the task in the local `Map` (optimistic update)
3. On error, revert and show a toast/banner

**Events emitted from `BoardView`**:
- `select` — payload: `Task` (forwarded from `BoardColumn.cardclick`)

The board does **not** handle task creation or deletion.

# Acceptance Criteria

- Board renders one column per configured lane
- Each column header shows the lane name and task count
- `TaskCard` components render correctly inside columns
- Dragging a card and dropping it on a different column calls `patchTask` with `{ lane: targetLane }`
- After a successful move, the card appears in the target column without a full page reload
- On a failed move, the card stays in its original column and an error is shown
- Clicking a card dispatches a `select` event with the correct `Task`
- `npm run build` completes without errors
