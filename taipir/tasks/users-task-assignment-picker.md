---
name: users-task-assignment-picker
description: Task assignment field/filter becomes a picker sourced from Users
lane: backlog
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

- [ ] `TaskPage`'s "Assigned To" row is a grouped avatar-dropdown picker, not a text input
- [ ] `BoardView` and `ListView`'s "Assigned" filters use the same picker pattern
- [ ] Selecting "Unassigned" clears `assigned_to`
- [ ] Picker candidates come from a real `GET /api/users` call, grouped by `kind`
- [ ] Existing filter/assignment behavior (OR-match semantics elsewhere, other filters) is unaffected

## Blocked by

users-http-api
