---
name: gh-49-task-detail-page
description: Unify view/edit/create with a real Markdown editor and link pickers
lane: backlog
tags: frontend,epic
created-at: "2026-07-23"
created-by: Claude
priority: high
---

Source: https://github.com/srmullen/taipir/issues/49

## Problem Statement

Working with a task's full content in taipir's web UI is cramped and split
across two disconnected surfaces. Viewing a task shows it in a narrow
420px slide-out panel; editing or creating one opens a completely separate
modal form with eleven metadata fields stacked one-per-row, eating most of
the modal's height before you even reach the Markdown body — which is just
a plain `<textarea>` with no syntax highlighting. Task links (`parent`,
`depends-on`, `related`) and `tags` are free-typed comma-separated text,
so there's no way to know a linked task name is valid, or what tags
already exist, without leaving the field. There is no dedicated, shareable
URL for a single task, and no room to comfortably read or write a task's
body content.

## Solution

Replace the slide-out panel and the create/edit modal with a single task
detail page: a wide overlay that opens on top of the board/list view (not
a full navigation away from it), addressable by its own `?task=<name>` URL
so it can be bookmarked, shared, and reached with back/forward. The page
handles viewing, editing, and creating a task in one component, toggled
between an explicit view mode and edit mode. Metadata fields are laid out
as a dense, single-row-per-field property list instead of stacked blocks.
The Markdown body gets a real code editor (CodeMirror) with syntax
highlighting. `tags`, `parent`, `depends-on`, and `related` become
autocomplete pickers backed by the existing task list, instead of raw
comma-separated text.

## User Stories

1. As a taipir web UI user, I want to click a task and see its full details in a page-like view, so that I have enough room to read its content comfortably.
2. As a taipir web UI user, I want the task detail view to stay overlaid on top of the board, so that I don't lose my place when I close it.
3. As a taipir web UI user, I want each open task to have its own URL (`?task=<name>`), so that I can bookmark or share a link directly to it.
4. As a taipir web UI user, I want to open a URL with `?task=<name>` already in it and land directly on that task's detail view, so that shared links work.
5. As a taipir web UI user, I want an explicit "Edit" action that switches the page into an editable form, so that I don't accidentally modify a task while just reading it.
6. As a taipir web UI user, I want a "Save" action in edit mode that returns me to the (now updated) view mode, so that I can confirm my change was applied.
7. As a taipir web UI user, I want a "Cancel" action in edit mode that discards my in-progress changes and returns to view mode, so that I can back out of an edit without side effects.
8. As a taipir web UI user, I want to create a new task by opening the same detail page pre-filled blank in edit mode, so that creating and editing feel like the same action.
9. As a taipir web UI user, I want the page to flip into view mode (with the URL updated to the new task's name) immediately after a new task is created, so that I can see what I just made.
10. As a taipir web UI user, I want the task's Markdown body to be editable in a syntax-highlighted code editor, so that I can read the structure of my Markdown while writing it.
11. As a taipir web UI user, I want the rendered (non-editing) view of the body to keep showing formatted Markdown (headings, lists, code blocks), so that the read experience isn't degraded by the new editor.
12. As a taipir web UI user, I want the metadata fields (lane, status, priority, tags, assigned-to, estimate, due-date, parent, depends-on, related) laid out as a compact list of rows, so that they don't dominate the page before I even reach the body.
13. As a taipir web UI user, I want the view-mode metadata display and the edit-mode metadata form to share the same row-based layout, so that switching modes doesn't reflow the page.
14. As a taipir web UI user, I want to pick a task's Lane from a dropdown scoped to its board's configured lanes, so that I can't set an invalid lane.
15. As a taipir web UI user, I want to type a task name into the Parent field and see matching existing task names suggested, so that I don't have to remember exact task names.
16. As a taipir web UI user, I want the Parent field to accept only one task (replacing any previous selection), so that the UI matches the fact a task has at most one parent.
17. As a taipir web UI user, I want to add multiple tasks to Depends On and Related via a chip-style multi-select picker with autocomplete, so that I can build these lists without typing exact comma-separated names.
18. As a taipir web UI user, I want the autocomplete suggestions for Parent/Depends On/Related to include tasks from every board, not just the currently selected one, so that cross-board links (which taipir supports) are easy to create.
19. As a taipir web UI user, I want a task excluded from its own Parent/Depends On/Related suggestions, so that I can't accidentally link a task to itself.
20. As a taipir web UI user, I want the Tags field to suggest tag values already used on other tasks as I type, so that I converge on a consistent tag vocabulary.
21. As a taipir web UI user, I want to still be able to type a brand-new tag that doesn't match any suggestion, so that tags remain an open vocabulary, not a fixed list.
22. As a taipir web UI user, I want to click a linked task name (Parent/Depends On/Related) shown in view mode and navigate straight to that task's detail page, so that I can explore task relationships without leaving the detail view.
23. As a taipir web UI user, I want the `description` field to remain a simple single-line text input, so that its short-summary purpose stays visually distinct from the Markdown body.
24. As a taipir web UI user, I want the Board field to stay read-only when editing an existing task, so that I can't accidentally move a task's underlying file location through this form.
25. As a taipir web UI user, I want to choose a Board (and see its lanes update accordingly) when creating a new task, so that new tasks land in the right board from the start.
26. As a taipir web UI user, I want a Delete action with an inline confirmation step, so that I can remove a task without a disruptive separate dialog, but also without deleting by accident.
27. As a taipir web UI user, I want to press Escape once while editing to discard my changes and return to view mode, so that I have a fast way to back out without touching my mouse.
28. As a taipir web UI user, I want to press Escape a second time (from view mode, or once from create mode where there's no view mode to fall back to) to close the task overlay entirely, so that dismissing the whole page is still one predictable key away.
29. As a taipir web UI user, I want to click outside the overlay to get the same two-step dismiss behavior as Escape, so that mouse and keyboard dismissal behave consistently.
30. As a taipir web UI user, I want to press Cmd/Ctrl+Enter while in edit mode to save, so that I can save a task without reaching for the mouse, regardless of which field currently has focus.
31. As a taipir web UI user, I want name validation (required on create) and lane validation (always required) to still be enforced, so that I can't save an invalid task.
32. As a taipir web UI user, I want API errors during save to be shown inline on the page, so that I know a save failed and why, without losing my in-progress edits.
33. As a taipir web UI user, I want the existing board-scoped list/board views (BoardView, ListView) to keep working unchanged, so that this page replaces only the task-viewing/editing surface, not the task-browsing surfaces.
34. As a taipir web UI user, I want status and assigned-to to remain plain free-text fields (no picker), so that fields without a fixed vocabulary aren't forced into a picker UI they don't need.

## Implementation Decisions

- **Component replacement**: `web/src/lib/components/TaskDetail.svelte` and `web/src/lib/components/TaskForm.svelte` are deleted. A new `TaskPage.svelte` (name indicative) component handles view, edit, and create for a single task, replacing both. `web/src/lib/components/index.ts` barrel exports are updated accordingly.
- **Presentation**: `TaskPage` renders as a wide overlay/drawer layered on top of the board (the board stays mounted underneath, matching today's panel-backdrop pattern in `App.svelte`) — not a full route navigation. No new router library is introduced.
- **URL sync**: `App.svelte` gains `?task=<name>` query param handling, mirroring the existing `syncBoardToUrl`/`onMount` pattern already used for `?board=`. On mount, an existing `?task=` value opens `TaskPage` directly in view mode (deep-link support). While `TaskPage` is in create mode (blank, unsaved), no `?task=` value is set — nothing to point to yet; one is set once the create save succeeds.
- **App state**: `App.svelte`'s separate `selectedTask` / `editingTask` / `showForm` state is consolidated into a single state value describing what's open (target task name or none, and mode: view/edit/create).
- **Mode toggle**: `TaskPage` exposes an explicit view/edit mode (not inline-everywhere editing). View mode renders read-only content (metadata as static text rows, body rendered via the existing `marked` + `DOMPurify` pipeline). Edit mode swaps the same rows to input controls and swaps the body area to the CodeMirror editor.
- **Metadata layout**: a single "property list" layout — one table/row-list per field, label-left/control-right — shared structurally between view mode (static `<td>` text, as today's `meta-table`) and edit mode (input controls in the same rows), so switching modes doesn't reflow the page.
- **Body editor**: CodeMirror 6 is added as a new frontend dependency (`codemirror` plus `@codemirror/lang-markdown`) — the first dependency taken on purely for text editing. A reusable wrapper component mounts an `EditorView` with `basicSetup` + the Markdown language extension + line wrapping, exposes a bindable string value, and tears down the view on unmount. No formatting toolbar, no live split-preview pane — view mode's rendered Markdown already serves that purpose. Applies to the `body` field only; `description` stays a plain text input.
- **Link/tag pickers**: new picker components (a task picker usable in single-select mode for `parent` and multi-select mode for `depends-on`/`related`; a tag chip input for `tags`) replace the plain comma-separated text inputs for these four fields.
  - Candidate data comes from a single client-side fetch of the full task list (`listTasks()`, no filters) when `TaskPage` opens — no new backend endpoint. Fetched once, filtered client-side by substring match on name (and description) as the user types.
  - Search spans all boards, not just the current one — task names are globally unique (ADR-0002), so cross-board `parent`/`depends-on`/`related` links are valid and already supported by the API.
  - The task currently open in `TaskPage` is excluded from its own picker candidates.
  - `parent` is single-select (selecting a new value replaces the old one); `depends-on` and `related` are multi-select chip inputs.
  - `tags` suggestions are the set of distinct tag values found across the fetched task list (splitting each task's comma-separated `tags` field), but any typed value not matching a suggestion is still accepted — tags remain an open vocabulary, unlike task-name references.
- **Unchanged fields**: `status` and `assigned_to` remain plain free-text inputs (no fixed vocabulary exists for either in config or docs). `lane` remains a `<select>` scoped to the task's board's configured lanes. `board` remains read-only on edit, selectable on create (lane options update when board changes, as today). `description` remains a plain single-line text input.
- **Create flow**: "+ New Task" opens `TaskPage` directly in edit mode with blank fields (no modal survives). Save calls the existing `createTask` API, then `TaskPage` transitions to view mode for the newly created task and the URL updates to `?task=<new-name>`.
- **Dismissal / keyboard**:
  - Escape or an outside click while in edit mode reverts to view mode, discarding in-progress edits (or, in create mode where there's no prior view state, closes the overlay entirely).
  - A second Escape/outside-click (from view mode) closes the overlay and clears `?task=` from the URL.
  - No confirmation dialog is shown at either step.
  - `Cmd/Ctrl+Enter` triggers save while in edit mode, regardless of which field (including inside the CodeMirror editor) currently has focus.
- **Delete**: stays an inline two-step confirm (button label changes to a confirm/cancel pair), embedded in `TaskPage`'s header, same interaction as today's panel.
- **Validation**: unchanged rules — `name` required on create, `lane` always required, enforced client-side before submit exactly as `TaskForm` does today.
- **No backend/API changes**: `GET /api/tasks`, `POST /api/tasks`, `PATCH /api/tasks/{name}`, `PUT /api/tasks/{name}`, `DELETE /api/tasks/{name}` are all used as they exist today. `CreateTaskRequest`/`PatchTaskRequest` already carry `parent`/`depends_on`/`related`/`tags` as strings; the picker components are responsible for joining/splitting these to/from comma-separated strings at the UI boundary, same as the current form does.
- **Documented in**: `docs/adr/0013-task-detail-page-replaces-panel-and-modal.md` (already written and accepted), covering the page-replaces-panel+modal decision and the CodeMirror dependency choice.

## Testing Decisions

- Good tests here exercise the feature the way a user would: through real DOM interaction in a browser (clicks, typing, keyboard shortcuts) against the actual built app, asserting on rendered output and on outgoing HTTP requests to `/api/*` — not on Svelte component internals or store state. This repo has no component-level unit test framework (no vitest/testing-library in `web/package.json`); its only frontend test seam is Playwright e2e (`web/tests/*.test.ts`), and this feature is tested exclusively at that seam.
- Prior art / pattern to follow: `web/tests/board-forms-detail.test.ts` and `web/tests/forms.test.ts` (form field behavior, board/lane interactions, asserting on `page.waitForRequest` payloads for writes), `web/tests/url-board-sync.test.ts` (query-param URL sync pattern, to mirror for `?task=`), and `web/tests/helpers/api.ts` (`setupApiMocks` via `page.route`, to extend if new mocked response shapes are needed).
- Coverage to add: opening a task into view mode from the board/list; switching to edit mode and back via Cancel; full create-flow (blank edit mode → save → view mode → URL update); metadata property-list rendering in both modes; CodeMirror editor presence and that typing in it updates the saved `body`; Parent/Depends On/Related/Tags picker filtering, cross-board candidates, self-exclusion, and multi- vs single-select behavior; tag free-entry (typing a tag not in the suggestion list); clicking a linked task name navigates to that task; two-step Escape/outside-click dismissal in both edit and create mode; Cmd/Ctrl+Enter save from both a metadata field and from inside the editor; deep-link load via `?task=<name>` in the initial URL; inline delete confirmation; inline API error display on a failed save.
- No new test framework or backend test changes are needed — no backend contract changed.

## Out of Scope

- A server-side search/filter endpoint for the autocomplete pickers (deferred per ADR-0013; client-side filtering of the full task list is sufficient at current scale).
- Cycle detection or graph validation for `parent`/`depends-on` chains beyond excluding a task from its own picker candidates.
- A formatting toolbar or live split Markdown preview pane for the body editor.
- WYSIWYG editing of the body.
- Autocomplete/picker treatment for `status` or `assigned_to` (no fixed vocabulary exists for either).
- Mobile/responsive layout tuning beyond what the two-pane layout naturally provides.
- Wiring the Playwright e2e suite into `make ci` / the pre-push hook (pre-existing gap, explicitly left unaddressed here).
- Any change to `CONTEXT.md`'s glossary — this feature introduces no new domain vocabulary, only presentation.
- Real-time sync/collaboration between multiple browser tabs/users viewing or editing the same task simultaneously.

## Further Notes

- This PRD follows a `/grill-with-docs` design session; see `docs/adr/0013-task-detail-page-replaces-panel-and-modal.md` for the full rationale behind the page-vs-panel, routing, layout, editor, and picker decisions, including options considered and rejected.
- CodeMirror is a net-new frontend dependency for this codebase — worth a quick bundle-size sanity check during implementation, though it is not treated as a blocking gate here.
