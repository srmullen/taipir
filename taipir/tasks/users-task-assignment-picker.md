---
name: users-task-assignment-picker
description: Task assignment field/filter becomes a picker sourced from Users
board: main
lane: done
tags: ready-for-agent,enhancement
created-at: "2026-08-10"
created-by: Claude
parent: users-and-agents-implementation
depends-on: users-http-api
---

## Parent

users-and-agents-implementation

## What to build

Per the chosen Variant A design in `docs/adr/0023-user-web-ui.md`, replace `TaskPage.svelte`'s free-text "Assigned To" `<input>` with a button that opens a grouped (Humans/Agents) dropdown of avatar+name rows sourced from `GET /api/users`; selecting one sets `assigned_to` to that User's `name`, with an explicit "Unassigned" option to clear it. Apply the same dropdown (in a more compact form) to the `assigned` filter inputs on `BoardView.svelte` and `ListView.svelte`, replacing their free-text filter boxes. No free-text fallback on any of the three surfaces — the picker is the only way to set `assigned-to` from the web UI (the CLI and direct file edits are unaffected, per the soft-reference validation in `docs/adr/0019-assigned-to-references-user.md`).

## Acceptance criteria

- [x] `TaskPage`'s "Assigned To" row is a grouped avatar-dropdown picker, not a text input
- [x] `BoardView` and `ListView`'s "Assigned" filters use the same picker pattern
- [x] Selecting "Unassigned" clears `assigned_to`
- [x] Picker candidates come from a real `GET /api/users` call, grouped by `kind`
- [x] Existing filter/assignment behavior (OR-match semantics elsewhere, other filters) is unaffected

## Blocked by

users-http-api

## Comments

Added `web/src/lib/components/UserPicker.svelte`, a button-triggered dropdown
following the `LinkPicker`/`TagInput` local conventions (Svelte 5 runes,
`onmousedown` preventDefault + `tabindex="-1"` on menu buttons to survive
blur-before-click, an `onchange` escape hatch for filter callers). Candidates
are grouped into Humans/Agents by `kind`, each row showing a colored-circle
avatar (blue/human, purple/agent) with initials, per ADR-0023's "Avatar
identity" bullet. A `clearLabel` prop lets each surface phrase the clear
option appropriately ("Unassigned" on `TaskPage`, "All assigned" on the two
filter bars) while both just set the bound value to `''`.

Added `User` to `web/src/lib/api/types.ts` and `listUsers()` to
`web/src/lib/api/client.ts` (hits `GET /api/users`, unwraps `{users: [...]}`
the same way `listTasks` unwraps `{tasks: [...]}`). `TaskPage.svelte`,
`BoardView.svelte`, and `ListView.svelte` each fetch the full user list once
via `onMount`, mirroring the existing `listTasks`-for-tags fetch pattern
already present in all three files. `TaskPage`'s "Assigned To" `<input>` is
replaced outright in edit mode; `BoardView`/`ListView`'s free-text "Assigned…"
inputs are replaced with `<UserPicker compact ... />`.

Updated three pre-existing Playwright tests that referenced the old
`input[placeholder="Assigned…"]`/`.task-page` assigned-to `<input>` directly
(`tag-input.test.ts`'s Tab-order test, `task-page-edit.test.ts`'s Cmd+Enter
test — repointed at the `Status` field instead, since `Assigned To` no longer
has a fillable input — and `board-view-filters.test.ts`/`list-view.test.ts`'s
assigned-filter tests) to drive the picker instead. Added
`web/tests/user-picker.test.ts` (9 new tests: grouped-menu rendering,
selection, Unassigned-clears, save-payload correctness, pre-population, and
both filter bars' select/clear behavior) plus a `mockUsers` fixture and
`GET /api/users` mocking in `web/tests/helpers/api.ts`.

Full suite green: `go build/vet/test ./...`, `npm run check` (svelte-check),
`npm run build`, and all 145 Playwright tests. Reviewed via `/code-review`
(Standards and Spec both clean — no hard findings on either axis; the one
judgement call, a `listUsers()`-fetch block duplicated across the three
files, mirrors this codebase's pre-existing `listTasks`-for-tags duplication
in the same files, so it's consistent with local precedent rather than a
new smell).
