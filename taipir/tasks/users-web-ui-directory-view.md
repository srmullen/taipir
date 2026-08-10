---
name: users-web-ui-directory-view
description: New Users page in the web UI (directory sidebar + detail pane)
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

Add a new top-level "Users" view to the web app (alongside Board/List in `App.svelte`'s view toggle), per the chosen Variant A design in `docs/adr/0023-user-web-ui.md`: a persistent sidebar list grouped by kind (Humans/Agents), each row an avatar (initials, colored by kind — blue for human, purple for agent) + name, with a detail pane showing the selected user's description, metadata, and (for agent-kind users) a read-only Skills list. Creating a user opens the detail pane in create mode from a "+ New" affordance in the sidebar header; editing toggles the detail pane's fields inline (no separate modal/overlay, unlike `TaskPage`). Wire it to the real `/api/users` CRUD from `users-http-api` (list/get/create/patch) via a new client module mirroring `web/src/lib/api/client.ts`'s existing conventions. Skills are read-only from this view — not editable from the web UI, matching the CLI's stance (`docs/adr/0021-user-cli-surface.md`).

## Acceptance criteria

- [ ] A "Users" entry appears in the app's view toggle and renders the grouped sidebar + detail pane
- [ ] Selecting a user shows its description, metadata, and (for agents) its skills as a read-only list
- [ ] Creating a user via the sidebar's "+ New" affordance persists it through `/api/users` and appears in the list
- [ ] Editing a user's description/kind persists via `PATCH /api/users/{name}`
- [ ] Basic component/e2e test coverage following this repo's existing Playwright conventions

## Blocked by

users-http-api
