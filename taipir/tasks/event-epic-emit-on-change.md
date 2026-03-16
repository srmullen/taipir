---
name: event-epic-emit-on-change
description: Wire event emission into the sync command and HTTP handlers so events fire on every task change
lane: cancelled
tags: events, go, integration
created-at: 2026-02-26
created-by: Claude
parent: event-epic
depends-on: event-epic-event-bus, event-epic-state-machine
---

# Goals

- Inject an `events.Bus` into the sync command and HTTP server
- Emit the correct event kind after every successful task create/update/delete
- Include git branch context in each event

# Implementation

**Sync command** (`cmd/sync.go`):
- Accept an `events.Bus` (injected from `main.go`)
- After `store.Upsert` succeeds:
  - If the task did not previously exist → emit `task.created`
  - If the lane changed → emit `task.lane_changed` (with OldLane and NewLane set)
  - Otherwise → emit `task.updated`

**HTTP server** (`pkg/server/server.go`):

```go
type Server struct {
    store  store.Store
    config *config.Config
    bus    events.Bus   // add this field
}
```

Update `pkg/server/handlers.go` to emit after successful writes:
- `POST /api/tasks` → emit `task.created`
- `PUT/PATCH /api/tasks/{name}` → emit `task.updated` or `task.lane_changed`
- `DELETE /api/tasks/{name}` → emit `task.deleted`

**Git branch context**: at server/command startup, capture the current branch
with `git rev-parse --abbrev-ref HEAD` (run once, store the result). Pass it
as `Event.Branch` in all emitted events.

**Wiring in main.go**: create a `events.MemoryBus` and inject it into both the
sync command and the HTTP server. Attach a simple logging subscriber in
development mode (`--debug` flag or similar).

# Acceptance Criteria

- `go build ./...` succeeds
- `go test ./...` passes
- After `taipir sync` of a new task, a subscriber on the bus receives `task.created`
- After `taipir sync` of a task whose lane changed, subscriber receives `task.lane_changed`
- After `DELETE /api/tasks/{name}`, a subscriber receives `task.deleted`
- Every emitted event has a non-zero `Timestamp` and non-empty `TaskName`
