---
name: cli-list-by-arbitrary-flag-http
description: Add ?tags, ?priority, and ?parent query params to GET /api/tasks.
board: main
lane: done
status: complete
tags: enhancement, task
created-at: "2026-02-23"
created-by: Claude
parent: cli-list-by-arbitrary-flag
depends-on: cli-list-by-arbitrary-flag-filter-helper
---

# Goals

- Add `?tags=`, `?priority=`, and `?parent=` query parameters to the HTTP
  `GET /api/tasks` endpoint.
- Mirror the same filtering semantics as the CLI: `?tags=` is CSV-aware via
  `task.ContainsValue`; `?priority=` and `?parent=` are exact-match.

# Implementation

**File to change: `pkg/server/handlers.go`**

In `handleListTasks`, extend the existing query-param block:

```go
func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    lane           := q.Get("lane")
    statusFilter   := q.Get("status")
    assignedFilter := q.Get("assigned")
    tagsFilter     := q.Get("tags")
    priorityFilter := q.Get("priority")
    parentFilter   := q.Get("parent")

    // ... existing fetch by lane or all ...

    if statusFilter != "" || assignedFilter != "" ||
        tagsFilter != "" || priorityFilter != "" || parentFilter != "" {
        var filtered []*task.Task
        for _, t := range tasks {
            if statusFilter != "" && t.Status != statusFilter {
                continue
            }
            if assignedFilter != "" && t.AssignedTo != assignedFilter {
                continue
            }
            if tagsFilter != "" && !task.ContainsValue(t.Tags, tagsFilter) {
                continue
            }
            if priorityFilter != "" && t.Priority != priorityFilter {
                continue
            }
            if parentFilter != "" && t.Parent != parentFilter {
                continue
            }
            filtered = append(filtered, t)
        }
        tasks = filtered
    }
    // ... rest unchanged ...
}
```

**Tests**

Add test cases to `pkg/server/server_test.go` for each new query parameter.
The existing test helpers (httptest, seeded in-memory store) are already present.

Test cases to cover:
- `GET /api/tasks?tags=planning` returns only tasks whose tags contain "planning".
- `GET /api/tasks?tags=PLANNING` returns the same tasks (case-insensitive).
- `GET /api/tasks?tags=nonexistent` returns an empty `tasks` array (not null).
- `GET /api/tasks?priority=high` returns only high-priority tasks.
- `GET /api/tasks?parent=some-epic` returns only tasks with that parent.
- `GET /api/tasks?lane=backlog&tags=planning` combines lane and tag filters.

# Acceptance Criteria

- `go build ./...` succeeds.
- `go test ./pkg/server/...` passes, including new query-param filter tests.
- `GET /api/tasks?tags=planning` returns HTTP 200 with only matching tasks.
- `GET /api/tasks?tags=nonexistent` returns HTTP 200 with an empty `tasks` array.
- Existing `?lane=`, `?status=`, and `?assigned=` query params still work correctly.
