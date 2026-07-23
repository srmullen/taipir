---
name: gh-50-task-detail-view-mode
description: TaskPage view mode + ?task= deep-linking
lane: review
tags: frontend
created-at: "2026-07-23"
created-by: Claude
priority: high
parent: gh-49-task-detail-page
---

Source: https://github.com/srmullen/taipir/issues/50

## What to build

Build the first vertical slice of the new `TaskPage` component: a wide overlay that opens on top of the board/list view in **view mode only**, addressable via a `?task=<name>` URL query param. This replaces `TaskDetail.svelte`'s viewing responsibility (editing/creating come in later slices).

Consolidate `App.svelte`'s separate `selectedTask` / `editingTask` / `showForm` state into a single state value describing what's open (target task name, and mode). For this slice only the "view" and "none" modes are wired up; later slices add edit/create.

Add `?task=<name>` URL sync mirroring the existing `?board=` pattern in `App.svelte` (read the param on mount to deep-link directly into view mode; `history.replaceState` when a task is opened/closed, coexisting with the `board` param on the same URL).

View mode renders:
- Metadata as a dense property-list layout (one row per field, label-left/value-right) instead of today's stacked panel content.
- The Markdown `body` via the existing `marked` + `DOMPurify` pipeline (unchanged rendering, just relaid out).
- Parent / Depends On / Related values as clickable links — clicking one navigates straight to that task's detail view (updates `?task=` and re-renders `TaskPage` for the new name).
- An inline two-step Delete confirmation (button label flips to confirm/cancel), same interaction TaskDetail has today.

Dismissal: Escape or an outside click closes the overlay and clears `?task=` from the URL. No confirmation dialog.

`TaskDetail.svelte` is deleted once `TaskPage` covers its behavior; `web/src/lib/components/index.ts` barrel exports are updated accordingly.

## Acceptance criteria

- [ ] Clicking a task in the board or list view opens `TaskPage` in view mode as an overlay on top of the board (board stays mounted underneath)
- [ ] Opening a task updates the URL to `?task=<name>`; closing it removes the param
- [ ] Loading a URL with `?task=<name>` already present opens `TaskPage` directly in view mode on that task (deep link)
- [ ] Browser back/forward works against the `?task=` history entries, coexisting with an existing `?board=` param
- [ ] Metadata (lane, status, priority, tags, assigned-to, estimate, due-date, parent, depends-on, related) renders as a single-row-per-field property list, not stacked blocks
- [ ] Body renders as formatted Markdown (headings, lists, code blocks) via the existing marked/DOMPurify pipeline
- [ ] Clicking a linked Parent/Depends On/Related task name navigates to that task's detail view
- [ ] A task is excluded from being clickable to itself (n/a for self, but self should never appear in its own link lists)
- [ ] Escape closes the overlay and clears `?task=` from the URL
- [ ] Clicking outside the overlay closes it and clears `?task=` from the URL
- [ ] Delete shows an inline confirm/cancel step before actually deleting
- [ ] `TaskDetail.svelte` is deleted and `components/index.ts` no longer exports it
- [ ] Existing `BoardView`/`ListView` browsing behavior is unchanged
- [ ] Playwright e2e coverage: opening a task into view mode, deep-link load via `?task=`, link-click navigation between tasks, Escape/outside-click dismissal, delete confirm

## Blocked by

None - can start immediately
