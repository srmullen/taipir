---
name: server-tests
description: Write httptest-based tests for all HTTP server endpoints.
board: main
lane: done
tags: server
created-at: 2026-02-20
created-by: Claude
parent: server
depends-on: server-read-handlers, server-write-handlers
---

# Goals

Create `pkg/server/server_test.go` with table-driven tests covering every endpoint. Use `net/http/httptest` — no real network or database files are needed.

# Test Setup

Use an in-memory SQLite store (`sqlite.Open(":memory:")`) and a temp directory for task files. A helper creates a ready-to-use `*Server`:

```go
func newTestServer(t *testing.T) (*Server, string) {
    t.Helper()
    dir := t.TempDir()
    store, err := sqlite.Open(":memory:")
    // ...
    cfg := &config.Config{
        TasksDir: dir,
        DBPath:   ":memory:",
        Lanes:    config.DefaultLanes,
    }
    return New(cfg, store), dir
}
```

# Test Cases

## GET /health

- `200 OK` with `{"ok":true}`

## GET /api/lanes

- `200 OK` body contains the default lanes

## GET /api/tasks

- Empty store returns `200 OK` with `{"tasks":[]}`
- After upserting two tasks, returns both
- `?lane=backlog` filters to only backlog tasks
- `?status=blocked` filters by status

## GET /api/tasks/{name}

- `200 OK` returns the correct task JSON
- `404` for a name that does not exist

## POST /api/tasks

- `201 Created` returns the task; file appears on disk
- `400` when `name` is missing
- `400` when `lane` is missing
- `400` when `lane` is not in configured lanes
- `409 Conflict` when the file already exists

## PUT /api/tasks/{name}

- `200 OK` updates the task; file is rewritten on disk
- `400` when name in body does not match URL
- `404` when task does not exist

## PATCH /api/tasks/{name}

- `200 OK` with only the patched field changed; other fields preserved
- `404` when task does not exist

## DELETE /api/tasks/{name}

- `204 No Content`; file removed from disk; subsequent GET returns `404`
- `404` when task does not exist

# Implementation Notes

- Use `httptest.NewRecorder()` and call `srv.ServeHTTP(w, r)` directly — no `httptest.NewServer` needed
- Build request bodies with `strings.NewReader(...)` and set `Content-Type: application/json`
- For PATCH tests, create a task file on disk (so the handler can read `BodyMD`) before sending the request
- Check both the HTTP status code and the JSON response body

# Acceptance Criteria

- `go test ./pkg/server/...` passes with all cases
- `go test ./...` passes
- `go vet ./...` is clean
