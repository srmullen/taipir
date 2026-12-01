---
name: server-read-handlers
description: Implement GET handlers for /health, /api/lanes, /api/tasks, and /api/tasks/{name}.
board: main
lane: done
tags: server
created-at: 2026-02-20
created-by: Claude
parent: server
depends-on: server-scaffold
---

# Goals

Fill in the four read (GET) handler methods in `pkg/server/handlers.go`. All handlers were stubbed with `501 Not Implemented` by `server-scaffold`; replace each stub with a real implementation.

# Handlers

## handleHealth

```
GET /health
```

Response `200 OK`:
```json
{"ok": true}
```

## handleGetLanes

```
GET /api/lanes
```

Response `200 OK`:
```json
{"lanes": ["backlog", "todo", "in-progress", "review", "done", "cancelled"]}
```

Source: `s.cfg.Lanes`

## handleListTasks

```
GET /api/tasks
GET /api/tasks?lane=backlog
GET /api/tasks?status=blocked
GET /api/tasks?assigned=agent-1
```

Logic:
1. If `lane` query param is present, call `s.store.QueryByLane(lane)`; otherwise call `s.store.QueryAll()`
2. Apply in-memory filters for `status` and `assigned` (same logic as `cmd/list.go`)
3. Return `200 OK` with `{"tasks": [...]}` — an array of `TaskResponse` objects

## handleGetTask

```
GET /api/tasks/{name}
```

Logic:
1. Extract `name` from the URL using `r.PathValue("name")` (Go 1.22+)
2. Call `s.store.QueryByName(name)`
3. On not-found: `404` with `{"error": "task \"<name>\" not found"}`
4. On success: `200 OK` with the `TaskResponse`

# Implementation Notes

- Use the `taskToResponse()` helper from `types.go` for all conversions
- Use `writeJSON()` and `writeError()` from `server.go` for all responses
- Do not read markdown files directly — serve data from the SQLite store only
- `r.PathValue("name")` requires Go 1.22+; the project uses Go 1.23.4 so this is safe

# Acceptance Criteria

- `go build ./...` succeeds
- `go test ./...` passes (tests will be added by `server-tests`)
- `go vet ./...` is clean
