---
name: gh-51-task-detail-edit-mode
description: TaskPage edit mode with plain fields (Save/Cancel/Escape)
lane: review
tags: frontend
created-at: "2026-07-23"
created-by: Claude
priority: high
parent: gh-49-task-detail-page
depends-on: gh-50-task-detail-view-mode
---

Source: https://github.com/srmullen/taipir/issues/51

## What to build

Add an explicit edit mode to `TaskPage` (built in #50), reusing the same property-list row layout from view mode so switching modes doesn't reflow the page. This slice keeps all fields as plain inputs/textarea (no CodeMirror, no link/tag pickers yet — those are later slices) — it's purely about the view/edit mode toggle, Save/Cancel/Escape mechanics, and validation/error handling, for **editing an existing task only** (create flow is a later slice).

- An explicit "Edit" button in view mode switches to edit mode.
- Edit mode swaps metadata rows to input controls in place (same rows, same layout as view mode).
- `lane` remains a `<select>` scoped to the task's board's configured lanes. `board` is read-only when editing an existing task. `status` and `assigned_to` remain plain free-text inputs. `description` remains a plain single-line text input. `tags`/`parent`/`depends-on`/`related` remain plain comma-separated text inputs for now (pickers land in later slices). `body` remains a plain `<textarea>` for now (CodeMirror lands in a later slice).
- "Save" calls the existing `patchTask`/`updateTask` API, then returns to view mode showing the updated task.
- "Cancel" discards in-progress edits and returns to view mode unchanged.
- Escape while in edit mode reverts to view mode, discarding in-progress edits (first Escape only reverts; a second Escape, now in view mode, closes the overlay per #50's dismissal behavior).
- Cmd/Ctrl+Enter triggers save while in edit mode, regardless of which field currently has focus.
- Client-side validation: `lane` is always required. API errors during save are displayed inline on the page (not lost, in-progress edits preserved).
- Remove `TaskForm.svelte`'s usage in `App.svelte` for the edit path (create still goes through `TaskForm` until a later slice retires it).

## Acceptance criteria

- [ ] "Edit" button in `TaskPage` view mode switches to edit mode in place (no navigation, no modal)
- [ ] Edit mode uses the same row-based layout as view mode for each field
- [ ] Saving calls the existing PATCH/PUT task API and returns to view mode showing the saved changes
- [ ] Cancel discards in-progress edits and returns to view mode with the original (pre-edit) values
- [ ] Escape while editing reverts to view mode and discards in-progress edits
- [ ] Cmd/Ctrl+Enter saves while in edit mode regardless of which field has focus
- [ ] Lane is a `<select>` scoped to the task's board's lanes; saving without a lane is blocked client-side
- [ ] Board field is read-only/disabled in edit mode for an existing task
- [ ] A failed save shows an inline error on the page without discarding the user's in-progress edits
- [ ] `App.svelte` no longer opens `TaskForm` for editing an existing task (edit now goes through `TaskPage`)
- [ ] Playwright e2e coverage: edit → save → view mode reflects change; edit → cancel discards; edit → Escape reverts; Cmd/Ctrl+Enter save from a metadata field; inline error display on a simulated failed save; lane-required validation blocks save

## Blocked by

- #50 (gh-50-task-detail-view-mode)
