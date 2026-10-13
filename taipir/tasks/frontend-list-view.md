---
name: frontend-list-view
description: Filterable list/table view of tasks with lane, status, assigned, priority, and tags filters.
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

- Render all tasks in a sortable table
- Provide a filter bar for lane, status, assigned, and priority
- Clicking a row opens the task detail panel (emit an event to the parent; the detail panel is built in `frontend-task-detail`)
- Show a loading spinner while tasks are fetching and an error message on failure

# Implementation

Create `web/src/routes/ListView.svelte`.

**Filter state** (reactive `let` variables):
```ts
let laneFilter = ''
let statusFilter = ''
let assignedFilter = ''
let priorityFilter = ''
```

On mount, call `listTasks()` to populate. When any filter changes, call `listTasks({ lane, status, assigned, priority })` with the non-empty values. Debounce text inputs by 300ms.

**Filter bar**: `<select>` dropdowns for lane (populated from `getLanes()`) and priority (hardcoded: '', 'high', 'medium', 'low'). Text `<input>` fields for status and assigned.

**Table columns**: Name | Lane | Status | Priority | Assigned | Created

Rows are sorted by `created_at` descending by default. Clicking a column header toggles ascending/descending sort for that column (client-side).

**Events emitted** (use Svelte's `createEventDispatcher`):
- `select` — payload is the `Task` object when a row is clicked

**Error and loading states**:
- While loading: replace table body with `<Spinner />`
- On error: show a red error banner with the message

The component does **not** handle task creation or deletion itself — those are handled by the app shell.

# Acceptance Criteria

- Table renders all tasks returned by `listTasks()`
- Selecting a lane in the filter dropdown re-fetches with `?lane=<value>`
- Clearing a filter re-fetches without that query param
- Clicking a row dispatches a `select` event with the correct `Task` payload
- Spinner shown while fetching; error banner shown on network failure
- Column header click toggles sort direction for that column
- `npm run build` completes without errors
