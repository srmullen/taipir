---
name: frontend
description: Svelte+Vite frontend for taipir — Kanban board and list view, talking to the taipir HTTP API.
lane: todo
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
