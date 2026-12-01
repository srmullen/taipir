# GET /api/boards replaces GET /api/lanes; the default board is encoded as name: ""

The web frontend needs to enumerate all boards (not just fetch the default board's lanes) to build a board switcher, so `GET /api/lanes` — which only ever returned the top-level `Lanes` and had no `?board=` parameter — had to be superseded rather than extended. We added `GET /api/boards`, returning `[{name, lanes, prefix}]` for every board including the default, and retired `/api/lanes` outright since it had exactly one consumer (the web frontend) and `/api/boards` is a strict superset of what it provided.

The default board's `name` in that response is the empty string `""`, reusing the sentinel already used internally throughout the backend (`config.ResolveBoard("")`, `task.Board == ""`, the existing `?board=` query param) rather than inventing a new identifier like `"default"` or adding an `is_default` flag. This keeps exactly one convention for "the default board" across config, storage, the HTTP API, and now the frontend, instead of two conventions that could drift out of sync.

## Considered Options

- Keep `/api/lanes` alongside the new `/api/boards` for backward compatibility — rejected because `/api/lanes` has no consumers outside the frontend being rewritten, so keeping it would just be dead API surface.
- Represent the default board with an explicit `is_default: true` flag or a fixed name like `"default"` — rejected in favor of reusing the existing `""` sentinel, since introducing a second vocabulary for the same concept invites the two to disagree later.

## Status

accepted — the default board and its `""` sentinel are superseded by ADR-0028; `GET /api/boards` replacing `GET /api/lanes` stands
