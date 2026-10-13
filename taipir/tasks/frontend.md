---
name: frontend
description: Svelte+Vite frontend for taipir — Kanban board and list view, talking to the taipir HTTP API.
board: main
lane: done
status: complete
tags: frontend, svelte
created-at: 2026-02-24
created-by: Claude
---

# Goals

- Build a standalone Svelte+Vite web app in `web/` that connects to `taipir server`
- Provide both a Kanban board view (columns per lane) and a list view (filterable table)
- Support full CRUD: view, create, edit, delete tasks
- Toggle between board and list views

# Child Tasks

| Task name                       | Description                                               |
|---------------------------------|-----------------------------------------------------------|
| `frontend-scaffold`             | Svelte+Vite project setup in `web/`, dev proxy config     |
| `frontend-api-client`           | TypeScript API client for all taipir REST endpoints       |
| `frontend-shared-components`    | TaskCard and shared UI primitives                         |
| `frontend-list-view`            | Filterable list/table view of tasks                       |
| `frontend-board-view`           | Kanban board with columns per lane and drag-to-move       |
| `frontend-task-detail`          | Read-only task detail panel/modal                         |
| `frontend-task-forms`           | Create and edit task forms                                |
| `frontend-app-shell`            | App shell: view toggle, layout, compose all views         |

---

## Execution Report

**Date:** 2026-02-24

### Changes

- `web/` (scaffolded): Svelte+Vite project created via `npm create vite@latest web -- --template svelte-ts`; `npm install` run; folder structure (`lib/api/`, `lib/components/`, `lib/stores/`, `routes/`) created inside `src/`
- `web/vite.config.ts`: Added Vite dev server proxy config forwarding `/api` and `/health` to `http://localhost:8080`
- `web/README.md`: Replaced boilerplate with project-specific dev/build instructions
- `web/src/lib/api/types.ts`: TypeScript types for `Task`, `CreateTaskRequest`, `UpdateTaskRequest`, `PatchTaskRequest`, and `TaskListFilters` mirroring server wire types
- `web/src/lib/api/client.ts`: Typed Fetch-based functions for all 7 REST endpoints (`getLanes`, `listTasks`, `getTask`, `createTask`, `updateTask`, `patchTask`, `deleteTask`); non-2xx responses throw with server error message
- `web/src/lib/api/index.ts`: Re-exports everything from types and client
- `web/src/lib/components/Badge.svelte`: Pill chip with 5 color variants (default, red, yellow, green, blue)
- `web/src/lib/components/Button.svelte`: Button with primary/secondary/danger variants, forwards click events
- `web/src/lib/components/Spinner.svelte`: CSS-only loading spinner
- `web/src/lib/components/TaskCard.svelte`: Compact task card showing name, description, lane badge, priority badge (color-coded), status badge, and assignee
- `web/src/lib/components/BoardColumn.svelte`: Kanban column with HTML5 drag-and-drop; emits `cardclick` and `cardmove` events
- `web/src/lib/components/TaskDetail.svelte`: Read-only task detail panel with `marked`+`DOMPurify` Markdown rendering, metadata grid, linked-task navigation buttons, and inline delete confirmation
- `web/src/lib/components/TaskForm.svelte`: Unified create/edit form; create mode calls `POST`, edit mode sends only changed fields via `PATCH`; client-side required-field validation
- `web/src/lib/components/index.ts`: Barrel export for all components
- `web/src/routes/ListView.svelte`: Filterable table with lane/priority dropdowns and text filters for status/assigned; client-side multi-column sort; exposes `refresh()` method
- `web/src/routes/BoardView.svelte`: Kanban board fetching lanes then tasks, grouping by lane, handling optimistic card-move with error revert; exposes `refresh()` method
- `web/src/App.svelte`: Root app shell with header (title, board/list toggle, "+ New Task" button), slide-in detail panel, modal form overlay, Escape key handling, and full CRUD event wiring
- `web/src/app.css`: Minimal global reset and CSS variables replacing Vite boilerplate

### Decisions & Trade-offs

- Used HTML5 native Drag and Drop API for board card moves instead of a third-party DnD library to keep the bundle small and avoid external dependencies
- Optimistic updates on card moves (revert on error) give instant visual feedback without waiting for the server
- `marked` + `DOMPurify` chosen for Markdown rendering — marked is fast and well-maintained; DOMPurify prevents XSS from user-authored task bodies
- Edit form uses a diff-only PATCH strategy (only changed fields sent) to avoid overwriting concurrent edits from other clients
- `bind:this` + exported `refresh()` on view components avoids prop-drilling a shared reactive store; simple and sufficient for the current scope

### Follow-up Tasks

- `frontend-keyboard-shortcuts`: Add keyboard shortcuts (e.g., `n` to create, `/` to focus filter, `Escape` to close panel) for power-user efficiency
- `frontend-optimistic-list-updates`: Apply optimistic updates to ListView on create/edit/delete (currently requires a full re-fetch)
- `frontend-dark-mode`: Add dark mode support using CSS variables already wired in `app.css`
