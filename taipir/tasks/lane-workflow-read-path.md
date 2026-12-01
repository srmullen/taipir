---
name: lane-workflow-read-path
description: Core pkg/laneworkflow package, GET /api/lanes/{name}/workflow endpoint, and has_workflow flag on GET /api/boards
board: main
lane: done
status: complete
tags: ready-for-agent
created-at: "2026-08-14"
created-by: Claude (grilling session)
parent: lane-workflow-docs
---

## Parent

lane-workflow-docs

## What to build

Add a new `pkg/laneworkflow` package with two pure functions operating on an already-resolved board directory: `Read(boardDir, lane string) (content string, ok bool, err error)`, which reads `<boardDir>/workflows/<lane>.md` and returns `ok=false, err=nil` when the file is absent (a real read error is distinct); and `Exists(boardDir, lane string) bool`, a cheap stat-only existence check. Wire this into two consumers, both in `pkg/server`:

- A new read-only `GET /api/lanes/{name}/workflow?board=<board>` endpoint: resolve the board via the existing board-resolution config helpers, reject an unconfigured board or a lane not present in that board's lane list with 400, return 404 when the board+lane is valid but no workflow file exists, and return 200 with the content when it does.
- `laneResponse` (used by `GET /api/boards`) gains a `has_workflow` boolean per lane, computed via `laneworkflow.Exists` at response-build time — a real-time check, not cached.

For the default (unnamed) board, the board directory is `tasks_dir`, so its lane workflows live at `<tasks_dir>/workflows/<lane-name>.md`. No new `taipir.toml` field — this is filesystem convention only, and workflow content is never indexed in SQLite. See docs/adr/0026-lane-workflow-docs.md for the full rationale.

## Acceptance criteria

- [x] `pkg/laneworkflow.Read` returns file content and `ok=true` when `<boardDir>/workflows/<lane>.md` exists, and `ok=false, err=nil` when it doesn't
- [x] `pkg/laneworkflow.Exists` returns a correct true/false without reading file content
- [x] `GET /api/lanes/{name}/workflow?board=<board>` returns 200 with content when the file exists, 404 when the board+lane are valid but no file exists, and 400 when the board or lane isn't configured
- [x] The endpoint works correctly for the default board (no `?board=` query param) as well as a named board
- [x] `GET /api/boards` includes `has_workflow` per lane, correctly reflecting current filesystem state
- [x] Unit tests for `pkg/laneworkflow` cover file-present, file-absent, and default-vs-named-board directory layouts, independent of any HTTP/CLI test, following `pkg/server/bundle_test.go`'s pattern of testing `loadSkills` in isolation
- [x] Handler-level tests cover the 200/404/400 cases and the `has_workflow` field, following the pattern of `TestHandleGetUserBundle_*` in `pkg/server/server_test.go`

## Blocked by

None - can start immediately
