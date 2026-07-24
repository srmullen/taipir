---
name: gh-54-link-pickers
description: Parent/Depends On/Related link pickers
lane: review
tags: frontend
created-at: "2026-07-23"
created-by: Claude
priority: medium
parent: gh-49-task-detail-page
depends-on: gh-51-task-detail-edit-mode
---

Source: https://github.com/srmullen/taipir/issues/54

## What to build

Replace the plain comma-separated text inputs for `parent`, `depends-on`, and `related` in `TaskPage` edit mode (from #51) with a shared task-picker component, backed by a single client-side fetch of the full task list.

- Fetch the full task list once via `listTasks()` (no filters) when `TaskPage` opens; filter candidates client-side by substring match on name (and description) as the user types. No new backend endpoint.
- Search spans all boards, not just the currently selected one — task names are globally unique (ADR-0002), so cross-board links are valid and already supported by the API.
- The task currently open in `TaskPage` is excluded from its own picker candidates.
- `parent` uses the picker in single-select mode: selecting a new value replaces any previous selection (a task has at most one parent).
- `depends-on` and `related` use the picker in multi-select mode: a chip-style input where multiple tasks can be added/removed.
- The picker component is responsible for joining/splitting these values to/from the comma-separated strings the API wire format expects (`CreateTaskRequest`/`PatchTaskRequest` already carry these as strings) — same boundary behavior `TaskForm` has today, just moved into the picker.

## Acceptance criteria

- [x] Typing into the Parent field shows matching existing task names as suggestions, filtered by substring match
- [x] Selecting a Parent suggestion replaces any previously selected parent (single-select)
- [x] Depends On and Related accept multiple selections via a chip-style multi-select with autocomplete
- [x] Suggestions for all three fields include tasks from every board, not just the current one
- [x] The task currently open in `TaskPage` never appears in its own picker suggestions
- [x] Saving joins picker selections back into the comma-separated string format the existing API expects, unchanged on the wire
- [x] Existing comma-separated values on a task load correctly into the picker as pre-selected chips/value when entering edit mode
- [x] Playwright e2e coverage: Parent/Depends On/Related picker filtering, cross-board candidates appearing, self-exclusion, single- vs multi-select behavior, round-trip save of selections as the correct comma-separated payload

## Blocked by

- #51 (gh-51-task-detail-edit-mode)
