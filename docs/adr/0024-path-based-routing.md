# Client-side routing moves from query params on `/` to real paths

Refreshing the browser on List view, Users view, a task detail page, a user
detail page, or with active List filters/sort all silently reset to the
default Board view — none of that state lived in the URL. ADR-0013
deliberately kept the task detail page as a `?task=` query param overlay
(board/list mounted underneath) specifically to avoid path-based routing,
since the server's static file handler (ADR-0009) had no SPA fallback and
adding one wasn't justified for a single route.

That calculus changes once every view needs a URL: board (`/`, `/b/:board`),
list (`/list`, `/b/:board/list`, `/all/list`, with filters/sort as query
params), users (`/users`), and detail pages for both tasks and users. With
that many routes, we adopted `svelte-routing` for path matching instead of
hand-rolling it, and gave `pkg/server/static.go` an SPA fallback: a request
path with no file extension in its last segment that doesn't match a file in
`web/dist` serves `index.html` instead of 404 (extensionless is how Vite's
hashed asset output is reliably distinguished from an app route).

Task and user detail pages become full-page navigations instead of
overlays — this supersedes that part of ADR-0013 (its view/edit-mode,
CodeMirror, and picker decisions are unaffected). The app header (title,
board switcher, Board/List/Users toggle, +New Task) persists across every
route, detail pages included, so it was never actually coupled to the
overlay. Close/Escape on a detail page calls `history.back()`, falling back
to a fixed default route only when there's no in-app history to return to
(a deep link or a refresh landing directly on the page). `/tasks/new` and
`/users/new` are reserved route keywords — a task or user literally named
"new" would be unreachable by direct URL, accepted as a rare edge case
rather than designing around it. A URL naming a task, user, or board that
doesn't exist renders an inline "not found" state rather than redirecting,
which replaces the previous silent fallback-to-default behavior for an
unrecognized `?board=` value.

View, board, and task/user navigation push a new history entry; filter and
sort changes within List replace the current entry, so tweaking a filter
repeatedly doesn't fill Back with intermediate states.

## Considered Options

- Keep query params on `/`, just add more of them (`?view=`, `?lane=`, etc.) — rejected: extending the existing pattern was the smaller diff, but the number of independent axes (view, board, task, list filters, users detail) made a flat query-param bag harder to reason about than a real route tree.
- Hand-rolled path matcher (no new dependency), consistent with ADR-0013's reasoning for avoiding a router over one route — considered, but with 9+ routes a library was preferred over hand-written matching/edge-case code.
- Full-viewport detail pages with no persistent header — rejected: bigger visual departure from today's layout than the routing change itself calls for.
- Silent redirect-to-default for not-found tasks/boards/users (matching today's silent `?board=` fallback) — rejected in favor of an inline not-found state, so a stale link fails visibly instead of silently landing somewhere else.

## Status

accepted
