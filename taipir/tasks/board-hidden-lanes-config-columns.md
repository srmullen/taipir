---
name: board-hidden-lanes-config-columns
description: Per-lane hidden config flag; board stops rendering hidden lanes as columns
board: main
lane: done
tags: ready-for-agent,enhancement
created-at: "2026-07-27"
created-by: Claude
parent: board-hidden-lanes
---

## Parent

board-hidden-lanes

## What to build

Add a per-lane `hidden` flag to board lane configuration, and make the board view stop rendering hidden lanes as columns.

Config: `Config.Lanes` / `BoardConfig.Lanes` change from a flat `[]string` to a list of per-lane entries carrying a name and a `hidden` boolean. Parsing must accept both the legacy flat-string-array shape (every lane defaults to not-hidden) and the new per-lane-table shape, so existing `taipir.toml` files parse unchanged. `DefaultLanes` is updated to the new shape with every lane not-hidden.

The existing `LanesForBoard(board) []string` accessor keeps returning the plain ordered list of lane names exactly as today — every current consumer of lane order/names (`taipir execute`'s positional lane conventions, `taipir build`'s validation, `taipir config`'s display output, `taipir create`'s lane prompt/validation) needs zero code changes, since hidden lanes are flagged, never removed or reordered.

A new accessor exposing each lane's name and hidden flag, scoped to a board, is added for the HTTP boards endpoint. `GET /api/boards`'s per-board lane list changes from a flat array of strings to a list of `{name, hidden}` entries — no other endpoint's contract changes.

On the frontend, the `Board` type's `lanes` field is updated to the new wire shape, with a visible-only derivation added alongside the existing all-names derivation. The board view uses the visible-only derivation to decide which columns to render.

## Acceptance criteria

- [x] A `taipir.toml` using the legacy flat-string `lanes = [...]` list still parses correctly, with every lane treated as not-hidden.
- [x] A `taipir.toml` using the new per-lane shape parses each lane's `hidden` flag correctly, for both the default board and named boards independently.
- [x] `taipir init` and configless projects produce lanes that are all visible, identical to today's behavior.
- [x] `GET /api/boards` returns each lane's `hidden` flag alongside its name, for the default board and named boards.
- [x] `taipir execute`, `taipir build`, `taipir config`, and `taipir create` behave identically to before this change, including `taipir execute`'s positional lane conventions (e.g. "third lane is in-progress") — verified by existing tests continuing to pass unmodified, plus a regression test asserting positional behavior still holds with a hidden lane present.
- [x] A lane marked `hidden` in a board's config does not render as a column in that board's view; a board with no hidden lanes renders exactly as it does today.
- [x] Marking a lane hidden on one board has no effect on any other board's rendered columns.

## Blocked by

None - can start immediately.
