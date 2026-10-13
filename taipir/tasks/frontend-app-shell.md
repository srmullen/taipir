---
name: frontend-app-shell
description: App shell composing all views — header with board/list toggle, slide-in detail panel, create/edit modal, and delete wiring.
board: main
lane: done
status: complete
tags: frontend, svelte
created-at: 2026-02-24
created-by: Claude
parent: frontend
depends-on: frontend-list-view,frontend-board-view,frontend-task-detail,frontend-task-forms
---

# Goals

- Implement the root `App.svelte` that composes `BoardView`, `ListView`, `TaskDetail`, and `TaskForm`
- Header with toggle buttons to switch between board and list view
- Slide-in side panel to show `TaskDetail` when a task is selected
- Modal/drawer to show `TaskForm` for create and edit operations
- Wire up delete: call `deleteTask`, close panel, and refresh the active view

# Implementation

**`web/src/App.svelte`** — root component.

**State**:
```ts
let view: 'board' | 'list' = 'board'
let selectedTask: Task | null = null    // shown in detail panel
let editingTask: Task | null = null     // shown in form modal (null = create mode)
let showForm = false
let lanes: string[] = []
```

On mount: fetch `getLanes()` and store in `lanes`.

**Header**:
- App title ("taipir")
- Toggle buttons: Board | List (active style on current `view`)
- "+ New Task" button → sets `showForm = true`, `editingTask = null`

**Body layout**:
- When `view === 'board'`: render `<BoardView {lanes}>`
- When `view === 'list'`: render `<ListView>`
- When `selectedTask !== null`: render `<TaskDetail task={selectedTask}>` in a right-side panel (fixed or relative; choose what looks clean). Clicking outside the panel or pressing Escape closes it.

**Event wiring**:

| Source event | Action |
|---|---|
| `BoardView` or `ListView` `select` | Set `selectedTask` |
| `TaskDetail` `edit` | Set `editingTask = event.detail`, `showForm = true` |
| `TaskDetail` `delete` | Call `deleteTask(task.name)`, clear `selectedTask`, refresh active view |
| `TaskDetail` `navigate` | Fetch task by name via `getTask(name)`, set `selectedTask` |
| `TaskForm` `saved` | Close modal, set `selectedTask = savedTask`, refresh active view |
| `TaskForm` `cancel` | Close modal |

**Refresh strategy**: both `BoardView` and `ListView` should expose a `refresh()` method (using Svelte's `bind:this`). Call it after create, edit, or delete.

**Modal**: a simple overlay `<div>` with `position: fixed; inset: 0; background: rgba(0,0,0,0.4)` containing the `TaskForm`. Pressing Escape closes it.

Keep global styles minimal in `web/src/app.css`: reset, base font, CSS variables for the color palette.

# Acceptance Criteria

- Toggling board/list buttons switches the rendered view
- Clicking a task card or list row opens the detail panel with the correct task
- "+ New Task" opens the form with all fields blank
- Saving a new task closes the modal, shows the task in the detail panel, and adds it to the active view
- Clicking Edit in the detail panel opens the form pre-populated with the task's fields
- Saving an edit updates the detail panel and the active view
- Deleting a task (after confirmation in `TaskDetail`) removes it from the active view and closes the panel
- Clicking a linked task in the detail panel navigates to that task's detail
- `npm run build` completes without errors
- The app loads without console errors when `taipir server` is running
