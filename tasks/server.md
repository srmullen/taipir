---
name: server
lane: in-progress
status: planning
description: Create an http server for interacting with tasks
tags: plan
created-at: 2026-02-20
created-by: srmullen
---

# Goals

- Provide an HTTP API for managing tasks so a web frontend can interact with taipir
- Support full CRUD: Create, Read, Update (full and partial), Delete
- Keep markdown files as the source of truth; all writes go to disk first, then sync to the SQLite index
- Use only the Go standard library (`net/http` + `encoding/json`); no external HTTP framework

# API Design

## Endpoints

| Method | Path                   | Description                                                   |
|--------|------------------------|---------------------------------------------------------------|
| GET    | /health                | Health check — returns `{"ok": true}`                         |
| GET    | /api/lanes             | List configured lanes in order                                |
| GET    | /api/tasks             | List all tasks; supports `?lane=`, `?status=`, `?assigned=`   |
| GET    | /api/tasks/{name}      | Get a single task by name                                     |
| POST   | /api/tasks             | Create a new task (writes `.md` file + syncs DB)              |
| PUT    | /api/tasks/{name}      | Full replacement of a task's fields                           |
| PATCH  | /api/tasks/{name}      | Partial update — only supplied fields are changed             |
| DELETE | /api/tasks/{name}      | Delete a task (removes `.md` file + removes from DB)          |

## Request / Response Format

All bodies are JSON. Task objects use `snake_case` keys that mirror the frontmatter field names.

### Task JSON shape

```json
{
  "name":        "my-task",
  "description": "A task description",
  "lane":        "backlog",
  "status":      "",
  "tags":        "backend, api",
  "created_at":  "2026-02-20",
  "created_by":  "sean",
  "assigned_to": "",
  "priority":    "high",
  "estimate":    "3h",
  "due_date":    "",
  "updated_at":  "",
  "parent":      "",
  "depends_on":  "",
  "related":     "",
  "file_path":   "tasks/my-task.md",
  "body":        "\n# Details\n\n..."
}
```

### Error responses

```json
{ "error": "task \"foo\" not found" }
```

Standard HTTP status codes: 200, 201, 204, 400, 404, 500.

### POST /api/tasks

Request body: any task fields. `name` and `lane` are required. `created_at` defaults to today if omitted. `created_by` defaults to the server process username.

Response: `201 Created` with the full task JSON.

### PUT /api/tasks/{name}

Request body: full task fields (same shape as GET response). `name` in body must match URL param. Response: `200 OK` with the updated task JSON.

### PATCH /api/tasks/{name}

Request body: only the fields to change. Unset fields are left as-is. Response: `200 OK` with the updated task JSON.

### DELETE /api/tasks/{name}

No body. Response: `204 No Content`.

# Architecture

## Package structure

```
pkg/server/
    server.go    — Server struct, New(), ServeHTTP, CORS middleware, route wiring
    handlers.go  — Handler methods (one per logical group)
    types.go     — TaskResponse, CreateRequest, UpdateRequest, PatchRequest; taskToResponse(), requestToTask()
cmd/
    server.go    — `taipir server` Cobra command
```

## Server struct

```go
type Server struct {
    cfg   *config.Config
    store store.Store
    mux   *http.ServeMux
}

func New(cfg *config.Config, s store.Store) *Server
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request)
```

## Store changes

The `store.Store` interface and the SQLite implementation both need a new method:

```go
Delete(name string) error
```

Add it to the interface and implement it in `pkg/store/sqlite/sqlite.go` using a raw `conn.ExecContext` call — do not modify sqlc-generated files under `pkg/store/sqlite/db/`.

## Write path for all mutating operations

1. Validate the `task.Task` struct (name, lane required; lane in configured lanes)
2. Compute the file path: `<tasks-dir>/<name>.md`
3. Write / overwrite / delete the `.md` file
4. Call `store.Upsert()` or `store.Delete()` to sync the DB

## CORS

Set the following headers on every response so a separately-served frontend can call the API during development:

```
Access-Control-Allow-Origin: *
Access-Control-Allow-Methods: GET, POST, PUT, PATCH, DELETE, OPTIONS
Access-Control-Allow-Headers: Content-Type
```

Handle `OPTIONS` preflight requests with `200 OK`.

# CLI command

```
taipir server [--port PORT]
```

- Default port: `8080`
- Inherits `--tasks-dir` and `--db-path` persistent flags from the root command
- Logs each request (method, path, status, duration) to stderr

# Child Tasks

| Task name                | Description                                        |
|--------------------------|----------------------------------------------------|
| `server-store-delete`    | Add `Delete` to store interface + SQLite impl      |
| `server-scaffold`        | `pkg/server` package, Server struct, types, routes |
| `server-read-handlers`   | GET /health, /api/lanes, /api/tasks, /api/tasks/{name} |
| `server-write-handlers`  | POST, PUT, PATCH, DELETE handlers                  |
| `server-cmd`             | `cmd/server.go` + register in root.go              |
| `server-tests`           | httptest-based tests for all endpoints             |
