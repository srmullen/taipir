---
name: web-ui-path-based-routing
description: Move web UI from query-param-only state to real path-based routing so refreshing/deep-linking preserves view, board, task/user, and list filters.
board: main
lane: done
tags: ready-for-agent
created-at: "2026-08-12"
created-by: seanmullen
assigned-to: Claude
priority: medium
---

## Problem Statement

Refreshing the browser, or sharing/bookmarking a link, loses your place in
the taipir web UI. Only `?board=` and `?task=` currently round-trip through
the URL (added ad hoc for the board switcher and the task detail overlay);
switching to List or Users view, opening a user's detail pane, or setting
any List filter/sort isn't reflected in the URL at all. A refresh always
lands back on the default board's Board view with every filter cleared, no
matter what you were looking at. There's no way to send someone a link to
"this specific task," "this board's list filtered to `in-progress`," or "this
user's edit form" — every such link just resolves to the same generic
landing page.

## Solution

The web UI gets real path-based routing: every view (Board, List, Users),
board selection, task/user detail page, and List's filters/sort live in the
URL, so a refresh or a shared link reproduces exactly what was on screen.
Task and user detail pages become full-page navigations (no longer an
overlay on top of a mounted board/list), with the app header persisting
across every route so Board/List/Users and the board switcher stay reachable
everywhere. See `docs/adr/0024-path-based-routing.md` for the full
architectural decision (this supersedes the overlay-routing rationale in
`docs/adr/0013-task-detail-page-replaces-panel-and-modal.md`, which
otherwise stands) and `docs/adr/0009-web-ui-embedded-in-binary.md` for why
the server needs an SPA fallback to support this.

## User Stories

1. As a user, I want refreshing the browser while viewing the default board to keep me on the default Board view, so that a refresh never loses my place.
2. As a user, I want refreshing while viewing a named board to keep me on that board, so that switching boards survives a refresh.
3. As a user, I want refreshing while in List view to keep me in List view (not bounce back to Board view), so that List is a real destination, not a transient toggle.
4. As a user, I want refreshing while in List view scoped to a specific board to stay on that board's list, so that board + view both survive together.
5. As a user, I want refreshing while List view is scoped to "All boards" to stay on "All boards", so that the aggregate view is also a real, refreshable destination.
6. As a user, I want refreshing while List's lane filter is set to keep that filter applied, so that I don't have to reapply it after every refresh.
7. As a user, I want refreshing while List's status, assigned, priority, or tags filters are set to keep those filters applied, so that a narrowed-down list survives a refresh.
8. As a user, I want refreshing while List is sorted by a specific column/direction to keep that sort, so that my chosen ordering survives a refresh.
9. As a user, I want refreshing while viewing Users view (no user selected) to keep me on Users view, so that Users is a real destination like Board and List.
10. As a user, I want refreshing while viewing a specific user's detail to keep that user's detail open, so that I don't lose my place drilling into a user record.
11. As a user, I want refreshing while editing a user to keep me on that user's edit form, so that in-progress navigation context isn't lost (the edit's unsaved field values are not expected to survive — only which user/mode I was on).
12. As a user, I want refreshing while creating a new user to keep me on the create-user form, so that the create flow survives a refresh (again, only the destination, not unsaved field values).
13. As a user, I want refreshing while viewing a task's detail page to keep me on that task, so that I don't lose my place after a refresh.
14. As a user, I want refreshing while on the create-task page to keep me on the create-task form, so that the create flow survives a refresh.
15. As a user, I want to copy the URL while viewing a task and send it to someone, so that they land directly on that task's detail page.
16. As a user, I want to copy the URL while viewing a specific user and send it to someone, so that they land directly on that user's detail.
17. As a user, I want to copy the URL of a filtered/sorted List view and send it to someone, so that they see the same filtered results I see.
18. As a user, I want to click Board, List, or Users in the header and have the URL change to reflect the new view, so that the URL always matches what's on screen.
19. As a user, I want to click the board switcher and have the URL change to reflect the new board, so the URL stays accurate across board changes too.
20. As a user, I want the browser Back button, after navigating between Board/List/Users/task/user, to step back through those views in order, so Back behaves the way it does on any other website.
21. As a user, I want the browser Back button, after tweaking several List filters or sort clicks in a row, to not require me to click Back through every intermediate filter tweak, so Back stays useful rather than tedious.
22. As a user, I want the Forward button to work symmetrically with Back, so redoing an undone navigation works as expected.
23. As a user, opening a task from Board or List, I want a way to get back to where I was (a Close/Back action, or the browser Back button), so I'm not stuck on the task page.
24. As a user, if I land directly on a task's detail page via a shared link (no prior in-app navigation), I want the Close/Back action to take me somewhere sensible (the default board) instead of leaving the app or doing nothing, so I'm never stranded.
25. As a user, I want the Escape key to close a task or user detail page the same way it does today, so existing muscle memory keeps working.
26. As a user, I want the header (title, board switcher, Board/List/Users toggle, +New Task) to stay visible and usable while I'm viewing a task or user detail page, so I can navigate away without first going back.
27. As a user, I want visiting a URL for a task that no longer exists (e.g. a stale bookmark) to show a clear "not found" message instead of a blank page, silent redirect, or crash, so I understand what happened.
28. As a user, I want visiting a URL for a user that no longer exists to show the same kind of clear "not found" message, so the behavior is consistent between tasks and users.
29. As a user, I want visiting a URL for a board that doesn't exist (e.g. renamed or removed) to show a clear "not found" message instead of a silent fallback to the default board, so a bad/stale board link doesn't quietly show me the wrong thing.
30. As a user, I want clicking "+ New Task" to take me to a create-task page with its own URL, so the create flow is a real, refreshable, linkable destination like everything else.
31. As a user, I want clicking "+ New User" (or equivalent) to take me to a create-user page with its own URL, for the same reason.
32. As a developer maintaining this UI, I want the server to correctly distinguish "this path is an app route" from "this path is a missing static asset," so a typo'd or genuinely missing built asset still 404s instead of silently returning the SPA shell.
33. As a developer maintaining this UI, I want the API routes (`/api/*`, `/health`) to be completely unaffected by the new SPA fallback, so this change can't accidentally start serving `index.html` for a broken or misspelled API call.

## Implementation Decisions

- **Router**: adopt `svelte-routing` as the client-side router, replacing the hand-rolled `URLSearchParams`/`history.pushState`/`popstate` logic currently in `App.svelte`. `App.svelte` becomes the route table (declarative `<Router>`/`<Route>` components); per-route components (`BoardView`, `ListView`, `UsersView`, the task/user detail views) read their own route params/query instead of receiving `view`/`taskPageState` as ad hoc app-level state.
- **Route table**:
  - `/` — Board view, default board
  - `/b/:board` — Board view, named board
  - `/list` — List view, default board
  - `/b/:board/list` — List view, named board
  - `/all/list` — List view, all boards
  - `/users` — Users view, no detail selected
  - `/users/new` — Users view, create-user form
  - `/users/:name` — Users view, viewing that user
  - `/users/:name/edit` — Users view, editing that user
  - `/tasks/new` — task create page (full page, not an overlay)
  - `/tasks/:name` — task detail page (full page, not an overlay)
- **Default board in the path**: the default board (canonical empty-string identifier, per `CONTEXT.md`'s **Default board** entry) is represented by *omitting* the `/b/:board` segment entirely (`/`, `/list`), not by a literal segment like `/b/`.
- **List filters and sort as query params**: `lane`, `status`, `assigned`, `priority`, `tags` (mirroring the existing `TaskListFilters` shape and `ListView.svelte`'s filter-bar fields), plus `sort` (column key) and `dir` (`asc`/`desc`) for `sortCol`/`sortAsc`. These layer on top of any `/list`-family path as query params; they are not part of the path itself.
- **Task/user detail become full-page navigations**: `TaskPage`'s overlay wrapper (`.task-page-overlay`/`.task-page-panel` in `App.svelte`) is removed. The task page (and the user detail pane's view/edit/create states) render as the main content for their route, same component internals as today (view/edit mode toggle, CodeMirror editor, link/tag pickers — all unaffected, per ADR-0013's non-superseded parts).
- **Header persists across all routes**: the header (title, board switcher, Board/List/Users toggle, +New Task) lives outside the routed content area in `App.svelte`, same as today, and is never hidden by a detail-page route.
- **Close/Back behavior**: a Close action (button and/or Escape) on a task/user detail page calls `history.back()`. If there's no in-app history to go back to (deep link or hard refresh landing directly on the page — detectable via e.g. an app-level "have I navigated within this session" flag, since `history.length` isn't a reliable cross-origin signal), it falls back to navigating to `/` instead.
- **History push vs. replace**: view switches (Board/List/Users), board switches, and task/user detail open/close all call `navigate(path)` (pushes a new entry). Changes to List's filters or sort call `navigate(path, { replace: true })` (replaces the current entry) so repeated filter/sort tweaks don't flood browser history — mirroring the existing distinction between `pushState`/`replaceState` calls in today's `App.svelte`.
- **"New" reserved route keyword**: `/tasks/new` and `/users/new` are always the create form, never a lookup for a task/user literally named "new" — accepted as a rare, undesigned-around edge case (a task/user named "new" is simply unreachable by direct URL; it remains reachable by clicking through from Board/List/Users).
- **Not-found handling**: a route naming a task, user, or board that doesn't resolve renders the normal page shell (header, nav) with an inline "not found" message in the content area — no redirect. This replaces today's silent fallback-to-default behavior for an unrecognized `?board=` value (see `App.svelte`'s current `getUrlParam('board')` handling and its accompanying comment) — that silent-fallback code path is removed.
- **Server-side SPA fallback**: `pkg/server/static.go`'s `staticHandler()` changes from a bare `http.FileServer` to one that, on a miss, serves `index.html` instead of a 404 — but only when the requested path's last segment has no file extension (Vite's built assets are always emitted with a hash and an extension, so this reliably distinguishes an app route from a missing/misspelled built asset). Paths with an extension that don't match a file in `web/dist` still 404. This handler continues to run only for paths not already claimed by `/api` and `/health` (unchanged routing precedence in `pkg/server/server.go`).
- **`App.svelte` state removal**: the manual `getUrlParam`, `syncParamToUrl`, `syncBoardToUrl`, `openTaskView`, `closeTaskPage`, and the `popstate` `$effect` are all removed/replaced by the router's own navigation and route-param reading. The `view`/`taskPageState` app-level `$state` variables are removed in favor of route params.

## Testing Decisions

Good tests here assert on user-observable behavior — the resulting URL, what's rendered on screen, and what a refresh/back/forward does — never on router-internal state or component internals.

- **`pkg/server` (Go, `httptest`-based, existing `do()` helper in `server_test.go`)**:
  - Rewrite `TestHandleStatic_notFound` (currently asserts `/does-not-exist` 404s) to reflect the new rule: an extensionless unmatched path serves `index.html` (200, SPA shell), not 404.
  - Add a new test asserting an extension-bearing unmatched path (e.g. `/assets/does-not-exist.js`) still 404s, so a genuinely missing/misspelled build asset doesn't silently succeed.
  - Add a test confirming `/api/*` and `/health` are untouched by the fallback (still routed/404 by their own handlers, never served `index.html`).
  - `TestHandleStatic_indexHTML` (root path) is unaffected and should keep passing unchanged.
- **`web/tests/*.test.ts` (Playwright, existing `setupApiMocks`/fixtures seam)**:
  - Rewrite `url-board-sync.test.ts` in full — its `'the view toggle is not reflected in the URL'` test asserts the exact opposite of the new behavior and every other test in the file needs its URL assertions updated for the new path scheme (`/b/:board` instead of `?board=`, etc).
  - Add coverage (new test files or extensions of existing view-specific ones, e.g. `list-view.test.ts`, `users-view.test.ts`, `task-page.test.ts`) for: refresh preserving each route (Board/named board/List/List+board/All-boards-list/Users/user-detail/user-edit/user-create/task-detail/task-create); List filter and sort state surviving a refresh; header staying visible and usable from a task/user detail page; Close/Escape behavior both from an in-app navigation (Back-like) and from a direct-load deep link (falls back to `/`); push vs. replace history semantics (Back after several filter tweaks lands before all of them, not one-by-one); not-found rendering for a bad task name, user name, and board name.
  - Prior art: `url-board-sync.test.ts` is the direct precedent for URL-assertion style (`page.goto()`, `expect(page).toHaveURL(...)`); `task-page.test.ts` and `users-view.test.ts` are precedent for detail-page interaction tests that now need to account for full-page navigation instead of an overlay.

## Out of Scope

- Preserving in-progress *unsaved form field values* (as opposed to which task/user and which mode — view/edit/create) across a refresh. Refreshing mid-edit returns to a clean edit form for the same task/user, not your unsaved keystrokes.
- Any change to the task detail page's internals (view/edit mode toggle, CodeMirror editor, link/tag pickers) beyond removing the overlay wrapper — those are covered by ADR-0013 and stay as-is.
- Any change to `taipir`'s CLI, HTTP API, or the Markdown/SQLite task model — this is entirely a web UI (`web/`) and static-file-serving (`pkg/server/static.go`) change.
- Scroll-position restoration on Back/Forward (browser default scroll-restoration behavior is not being overridden either way).
- Any new backend search/filter endpoint — List's filters continue to hit the existing `GET /api/tasks` query params exactly as today; only *where the filter values are stored client-side* (URL vs. local component state) changes.

## Further Notes

- `docs/adr/0024-path-based-routing.md` records the full architectural decision and its rejected alternatives (hand-rolled matcher, query-params-only, full-viewport detail pages, silent not-found redirects) — read it for the "why," not just the "what."
- `docs/adr/0013-task-detail-page-replaces-panel-and-modal.md` has been annotated to note its overlay-routing rationale is superseded by ADR-0024; its other decisions (view/edit split, CodeMirror, pickers) are unaffected and don't need to change.
- Playwright's `webServer` (`web/playwright.config.ts`) runs `npm run dev` (Vite dev server), which has its own built-in SPA fallback — so the Playwright suite exercises the client-side router correctly but cannot catch a regression in the *Go* server's fallback logic specifically. That's what the `pkg/server` test additions are for; don't treat one seam as covering the other.

## Comments

Implemented in full: `svelte-routing` adopted, full route table (`/`, `/b/:board`,
`/list`, `/b/:board/list`, `/all/list`, `/users` + `/new`/`:name`/`:name/edit`,
`/tasks/new` + `/tasks/:name`), List filters/sort as query params, task/user
detail as full-page navigations with a persistent header, push/replace
history semantics, inline not-found states, and the Go server's
extension-based SPA fallback. `pkg/server`, `web` (svelte-check), and the
full Playwright suite (174 tests, including new coverage for List
filter/sort persistence, Users route persistence, and not-found states) all
pass; also manually verified against the real `taipir server` binary (not
just the Vite dev server) that a hard refresh on `/list` stays on List view.

A `/code-review` pass (Standards + Spec axes against the PRD and
docs/adr/0024) caught and fixed two real bugs before commit: the board
switcher was wrongly hidden on task/user detail pages (contradicted the
PRD's header-persistence requirement), and `/health/*` sub-paths weren't
excluded from the SPA fallback (contradicted the code's own doc comment and
would have served the SPA shell for e.g. `/health/foo`). Also added the
PRD-required `/tasks/new` refresh-persistence test that was initially
missed, and collapsed `ListRoute`'s six separate `initial*` props into one
`ListQuery`-shaped prop per the Standards review's Data Clump note.
