---
name: frontend-task-forms
description: Create and edit task forms covering all frontmatter fields, wired to POST and PATCH endpoints.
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

- Build a single `TaskForm` component used for both create and edit modes
- Create mode calls `POST /api/tasks`; edit mode calls `PATCH /api/tasks/{name}`
- Validate required fields (`name`, `lane`) before submitting
- Emit a `saved` event with the returned `Task` on success

# Implementation

Create `web/src/lib/components/TaskForm.svelte`.

Props:
```ts
export let initial: Partial<Task> = {}   // pre-populated for edit mode; empty for create
export let lanes: string[] = []          // passed in from parent; used to populate lane <select>
export let mode: 'create' | 'edit' = 'create'
```

Events:
- `saved` — payload: `Task` (the response from the server)
- `cancel` — user clicked Cancel

**Fields to render**:

| Field        | Input type                          | Required |
|--------------|-------------------------------------|----------|
| name         | `<input type="text">`               | Yes (create only; read-only in edit mode) |
| lane         | `<select>` populated from `lanes`   | Yes      |
| description  | `<input type="text">`               | No       |
| status       | `<input type="text">`               | No       |
| priority     | `<select>`: '', high, medium, low   | No       |
| tags         | `<input type="text">`               | No       |
| assigned_to  | `<input type="text">`               | No       |
| estimate     | `<input type="text">`               | No       |
| due_date     | `<input type="date">`               | No       |
| parent       | `<input type="text">`               | No       |
| depends_on   | `<input type="text">`               | No       |
| related      | `<input type="text">`               | No       |
| body         | `<textarea>` (Markdown)             | No       |

**Submit logic**:
- In `create` mode: call `createTask(formData)`. `name` and `lane` must be non-empty.
- In `edit` mode: call `patchTask(initial.name, changedFields)` where `changedFields` contains only fields whose value differs from `initial`. This avoids unnecessary writes.

Show a `Spinner` inside the submit button while the request is in flight. Show a field-level error under `name` if it's blank on submit. Show a banner error if the API call fails.

# Acceptance Criteria

- Form renders all fields listed above
- In create mode, submitting with `name` empty shows a validation error without making an API call
- In create mode, submitting valid data calls `POST /api/tasks` with the correct body and emits `saved`
- In edit mode, `name` field is read-only
- In edit mode, only changed fields are included in the `PATCH` body
- API errors are displayed in a banner
- Cancel button emits `cancel` without making any API call
- `npm run build` completes without errors
