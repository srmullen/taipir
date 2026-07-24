---
name: gh-52-task-detail-create-flow
description: Create flow via TaskPage, retire TaskForm
lane: review
tags: frontend
created-at: "2026-07-23"
created-by: Claude
priority: medium
parent: gh-49-task-detail-page
depends-on: gh-51-task-detail-edit-mode
---

Source: https://github.com/srmullen/taipir/issues/52

## What to build

Wire "+ New Task" to open `TaskPage` (from #50/#51) directly in edit mode with blank fields, instead of the separate `TaskForm` quick-create modal. Creating and editing now feel like the same action, sharing the exact same field rendering built in #51.

- "+ New Task" opens `TaskPage` in edit mode, blank, with no prior view state.
- A Board selector is shown (selectable, unlike the read-only board field when editing an existing task); changing the board updates the available lane options, same behavior `TaskForm` has today.
- `name` is required to save (client-side validation, blocking save if empty).
- On save, the existing `createTask` API is called; on success, `TaskPage` transitions to view mode for the newly created task and the URL updates to `?task=<new-name>`.
- Escape or an outside click while in create mode (no prior view state to fall back to) closes the overlay entirely, since there's no view mode to revert to.
- `TaskForm.svelte` is deleted once nothing references it; `components/index.ts` barrel exports are updated accordingly.

## Acceptance criteria

- [ ] "+ New Task" opens `TaskPage` directly in edit mode with blank fields (no modal)
- [ ] A Board selector is available only in create mode; changing it updates the lane options shown
- [ ] Saving without a `name` is blocked client-side with a validation message
- [ ] Saving calls the existing create task API and, on success, transitions to view mode showing the new task
- [ ] The URL updates to `?task=<new-name>` immediately after a successful create
- [ ] Escape or outside-click while creating (before any save) closes the overlay entirely, with no `?task=` param set
- [ ] `TaskForm.svelte` is deleted and `components/index.ts` no longer exports it
- [ ] Playwright e2e coverage: full create flow (blank edit mode → fill fields → save → view mode → URL updated to new name), board/lane interaction on create, name-required validation, Escape/outside-click from create mode closing the overlay entirely

## Blocked by

- #51 (gh-51-task-detail-edit-mode)
