---
name: server-scaffold
description: Create the pkg/server package with Server struct, JSON types, and route wiring.
board: main
lane: done
tags: server
created-at: 2026-02-20
created-by: Claude
parent: server
depends-on: server-store-delete
---

# Goals

Create the `pkg/server` package with three files:

- `pkg/server/server.go` — Server struct, constructor, route registration, CORS middleware, logging
- `pkg/server/types.go` — JSON request/response types and conversion helpers
- `pkg/server/handlers.go` — Placeholder handler methods (return `501 Not Implemented`) to be filled in by subsequent tasks

# Implementation

## pkg/server/types.go

Define the JSON wire types. Use `omitempty` on all optional fields.

```go
// TaskResponse is the JSON representation sent to clients.
type TaskResponse struct {
    Name        string `json:"name"`
    Description string `json:"description,omitempty"`
    Lane        string `json:"lane"`
    Status      string `json:"status,omitempty"`
    Tags        string `json:"tags,omitempty"`
    CreatedAt   string `json:"created_at,omitempty"`
    CreatedBy   string `json:"created_by,omitempty"`
    AssignedTo  string `json:"assigned_to,omitempty"`
    Priority    string `json:"priority,omitempty"`
    Estimate    string `json:"estimate,omitempty"`
    DueDate     string `json:"due_date,omitempty"`
    UpdatedAt   string `json:"updated_at,omitempty"`
    Parent      string `json:"parent,omitempty"`
    DependsOn   string `json:"depends_on,omitempty"`
    Related     string `json:"related,omitempty"`
    FilePath    string `json:"file_path,omitempty"`
    Body        string `json:"body,omitempty"`
}

// CreateRequest is the body for POST /api/tasks.
type CreateRequest struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    Lane        string `json:"lane"`
    Status      string `json:"status"`
    Tags        string `json:"tags"`
    CreatedAt   string `json:"created_at"`
    CreatedBy   string `json:"created_by"`
    AssignedTo  string `json:"assigned_to"`
    Priority    string `json:"priority"`
    Estimate    string `json:"estimate"`
    DueDate     string `json:"due_date"`
    Parent      string `json:"parent"`
    DependsOn   string `json:"depends_on"`
    Related     string `json:"related"`
    Body        string `json:"body"`
}

// UpdateRequest is the body for PUT /api/tasks/{name} (full replacement).
// Same shape as CreateRequest.
type UpdateRequest = CreateRequest

// PatchRequest is the body for PATCH /api/tasks/{name}.
// All fields are pointers so absent fields are distinguishable from empty strings.
type PatchRequest struct {
    Description *string `json:"description"`
    Lane        *string `json:"lane"`
    Status      *string `json:"status"`
    Tags        *string `json:"tags"`
    AssignedTo  *string `json:"assigned_to"`
    Priority    *string `json:"priority"`
    Estimate    *string `json:"estimate"`
    DueDate     *string `json:"due_date"`
    UpdatedAt   *string `json:"updated_at"`
    Parent      *string `json:"parent"`
    DependsOn   *string `json:"depends_on"`
    Related     *string `json:"related"`
    Body        *string `json:"body"`
}
```

Add helper functions:

```go
// taskToResponse converts a task.Task to its JSON representation.
func taskToResponse(t *task.Task) TaskResponse

// applyPatch applies non-nil fields from a PatchRequest onto a task.Task.
func applyPatch(t *task.Task, p PatchRequest)
```

## pkg/server/server.go

```go
type Server struct {
    cfg   *config.Config
    store store.Store
    mux   *http.ServeMux
}

// New creates a Server and registers all routes.
func New(cfg *config.Config, s store.Store) *Server

// ServeHTTP implements http.Handler. Wraps the mux with CORS and request logging.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request)
```

Route registration using Go 1.22 method+path patterns:

```go
mux.HandleFunc("GET /health",              srv.handleHealth)
mux.HandleFunc("GET /api/lanes",           srv.handleGetLanes)
mux.HandleFunc("GET /api/tasks",           srv.handleListTasks)
mux.HandleFunc("GET /api/tasks/{name}",    srv.handleGetTask)
mux.HandleFunc("POST /api/tasks",          srv.handleCreateTask)
mux.HandleFunc("PUT /api/tasks/{name}",    srv.handleUpdateTask)
mux.HandleFunc("PATCH /api/tasks/{name}",  srv.handlePatchTask)
mux.HandleFunc("DELETE /api/tasks/{name}", srv.handleDeleteTask)
```

CORS headers to set on every response (in the wrapping middleware):

```
Access-Control-Allow-Origin: *
Access-Control-Allow-Methods: GET, POST, PUT, PATCH, DELETE, OPTIONS
Access-Control-Allow-Headers: Content-Type
```

Return `200 OK` immediately for `OPTIONS` requests (preflight).

Request logging middleware writes to stderr:
```
2026-02-20T12:00:00Z  GET /api/tasks  200  1.23ms
```

Add two private helpers used by all handlers:

```go
// writeJSON encodes v as JSON and sets Content-Type: application/json.
func writeJSON(w http.ResponseWriter, status int, v any)

// writeError writes {"error": msg} with the given status code.
func writeError(w http.ResponseWriter, status int, msg string)
```

## pkg/server/handlers.go

Create one method per route, each returning `http.StatusNotImplemented` for now:

```go
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request)
func (s *Server) handleGetLanes(w http.ResponseWriter, r *http.Request)
func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request)
func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request)
func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request)
func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request)
func (s *Server) handlePatchTask(w http.ResponseWriter, r *http.Request)
func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request)
```

# Acceptance Criteria

- `go build ./...` succeeds with the new package
- `go vet ./...` is clean
- No external dependencies added
