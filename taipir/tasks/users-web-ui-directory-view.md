---
name: users-web-ui-directory-view
description: New Users page in the web UI (directory sidebar + detail pane)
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

Add a new top-level "Users" view to the web app (alongside Board/List in `App.svelte`'s view toggle), per the chosen Variant A design in `docs/adr/0023-user-web-ui.md`: a persistent sidebar list grouped by kind (Humans/Agents), each row an avatar (initials, colored by kind — blue for human, purple for agent) + name, with a detail pane showing the selected user's description, metadata, and (for agent-kind users) a read-only Skills list. Creating a user opens the detail pane in create mode from a "+ New" affordance in the sidebar header; editing toggles the detail pane's fields inline (no separate modal/overlay, unlike `TaskPage`). Wire it to the real `/api/users` CRUD from `users-http-api` (list/get/create/patch) via a new client module mirroring `web/src/lib/api/client.ts`'s existing conventions. Skills are read-only from this view — not editable from the web UI, matching the CLI's stance (`docs/adr/0021-user-cli-surface.md`).

## Acceptance criteria

- [x] A "Users" entry appears in the app's view toggle and renders the grouped sidebar + detail pane
- [x] Selecting a user shows its description, metadata, and (for agents) its skills as a read-only list
- [x] Creating a user via the sidebar's "+ New" affordance persists it through `/api/users` and appears in the list
- [x] Editing a user's description/kind persists via `PATCH /api/users/{name}`
- [x] Basic component/e2e test coverage following this repo's existing Playwright conventions

## Blocked by

users-http-api

## Comments

Added `web/src/routes/UsersView.svelte`, a top-level route mounted alongside
`BoardView`/`ListView` in `App.svelte`'s `view` toggle (now `'board' |
'list' | 'users'`). Follows `TaskPage.svelte`'s local conventions for the
detail pane (`.meta-table`/`.error-banner`/`.field-error` vocabulary, a
capture-phase Escape listener scoped to an `$effect` that only attaches
during create/edit) but keeps editing inline within the mounted view rather
than an overlay, per ADR-0023's explicit contrast with `TaskPage`. A `+ New
Task` button and the board switcher are hidden while on the Users view,
since neither applies to users.

`DetailState` (`empty | create | view | edit`) drives the sidebar-selection
+ detail-pane state. Selecting a user calls `getUser()` for its
description/metadata, then — only for `kind === 'agent'` — `getUserBundle()`
(the `GET /api/users/{name}/bundle` endpoint added in a prior commit) for
its skills, rendered as read-only chips with no add/remove affordance
anywhere, matching ADR-0021's CLI stance. Editing is scoped to
description/kind only (`name` stays immutable, matching the backend's
`PatchUserRequest`), diffed against the loaded user before sending a
minimal `PATCH`.

Added `getUser`/`createUser`/`patchUser`/`getUserBundle` to the existing
`web/src/lib/api/client.ts` (alongside the `listUsers` added for
users-task-assignment-picker) rather than a separate client module, since
client.ts already holds every other entity's API functions in one file —
splitting users out now would be the inconsistency, not the fix. Added
`CreateUserRequest`/`PatchUserRequest`/`Skill`/`UserBundle` to
`web/src/lib/api/types.ts`, mirroring the task wire types' shape.

Extended `web/tests/helpers/api.ts` with mocked `POST /api/users`, `GET`/
`PATCH /api/users/{name}`, and `GET /api/users/{name}/bundle` routes (plus a
`mockUserBundles` fixture keyed by user name), following the same
`page.route` pattern already used for `/api/tasks`. Added `web/tests/
users-view.test.ts` (11 tests: grouped rendering, selection, human-vs-agent
Skills section, create validation/persistence, edit persistence, Cancel/
Escape revert).

Manually verified the full CRUD + bundle flow against a real `taipir server`
instance in a scratch project (`taipir user create`, a hand-built
`skills/triage/SKILL.md`, then `curl` against `/api/users` and `/api/users/
{name}/bundle`) — the Chrome extension needed for an interactive
browser click-through wasn't connected in this session, so UI verification
relied on that curl-confirmed API contract plus the full Playwright suite
running against real rendered Svelte components in headless Chromium (this
repo's own UI-testing convention).

Full suite green: `go build/vet/test ./...`, `npm run check` (svelte-check),
`npm run build`, and all 156 Playwright tests. Reviewed via `/code-review`
(Standards and Spec both clean — no hard findings on either axis; two minor
Standards judgement calls, both about small code duplication in
`UsersView.svelte`, were addressed by extracting a shared `loadSkillsFor`
helper for the agent-skills refetch used by both `select()` and
`submitEdit()`).
