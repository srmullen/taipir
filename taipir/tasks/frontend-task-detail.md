---
name: frontend-task-detail
description: Read-only task detail panel showing all task fields, rendered Markdown body, and links to parent/related tasks.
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

- Show all frontmatter fields of a task in a structured panel
- Render the `body` field as formatted Markdown
- Display links to parent, depends-on, and related tasks as clickable names
- Emit events to open edit form and trigger delete (actions are wired in the app shell)

# Implementation

Create `web/src/lib/components/TaskDetail.svelte`.

Props:
```ts
export let task: Task
```

Events:
- `edit` — user clicked the Edit button; payload: `Task`
- `delete` — user clicked the Delete button; payload: `Task`
- `navigate` — user clicked a linked task name; payload: `string` (task name)

**Layout**:
- Header: task `name` (h1), `description` (subtitle), Edit and Delete buttons
- Metadata grid: two-column table showing all non-empty fields (lane, status, priority, tags, assigned_to, estimate, due_date, created_at, created_by, updated_at)
- Links section: parent, depends_on (comma-separated), related (comma-separated) — each rendered as a `<button>` that emits `navigate`
- Body section: render `task.body` Markdown using a library. Use [`marked`](https://github.com/markedjs/marked) (`npm install marked`). Sanitize output with [`DOMPurify`](https://github.com/cure53/DOMPurify) (`npm install dompurify @types/dompurify`) before setting `innerHTML`.

**Delete confirmation**: clicking Delete shows an inline confirmation ("Are you sure? This cannot be undone") with Confirm/Cancel buttons before emitting `delete`.

# Acceptance Criteria

- All non-empty task fields are displayed
- `body` Markdown is rendered as HTML (headings, lists, code blocks)
- Clicking a linked task name emits `navigate` with that task's name
- Edit button emits `edit` event with the full `Task` payload
- Delete button shows a confirmation step before emitting `delete`
- Component renders without errors when `task.body` is empty/undefined
- `npm run build` completes without errors
