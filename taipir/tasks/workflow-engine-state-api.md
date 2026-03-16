---
name: workflow-engine-state-api
description: Wire the statechart engine into the HTTP API — accept transition events via a new endpoint, evaluate the statechart, persist the new state, and publish results to the EventBus.
lane: done
status: complete
tags: api, statecharts, events, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
depends-on: workflow-engine-task-model, workflow-engine-task-types-config, workflow-engine-statechart-executor, workflow-engine-event-bus
---

# Goals

- Add a `POST /api/tasks/{name}/events` endpoint that accepts a transition event
- Load the task's statechart (via its `type` field and config), evaluate the transition, and persist the new state
- Publish a `TaskEvent` to the EventBus on every transition attempt (accepted or rejected)
- Update the task's markdown file and SQLite index with the new state
- Wire `EventBus` into the `Server` struct

# Implementation

### New endpoint

```
POST /api/tasks/{name}/events
Content-Type: application/json

{ "event": "SUBMIT" }
```

Response on success (200):
```json
{ "task": "<name>", "from": "in-progress", "to": "review", "accepted": true }
```

Response on guard failure (422):
```json
{ "task": "<name>", "accepted": false, "error": "verify command failed: exit status 1" }
```

Response on unknown event (422):
```json
{ "task": "<name>", "accepted": false, "error": "no transition for event SUBMIT in state done" }
```

### `pkg/server/server.go`

Add `Bus bus.EventBus` to `Server`. Wire it in `cmd/server.go` — construct `NATSBus` if configured, otherwise `MemoryBus`.

### `pkg/server/handlers.go` — `handleTaskEvent`

```
1. Read task from store (return 404 if not found)
2. Resolve statechart path via config.StatechartPath(task.Type)
3. Load statechart (cache by path to avoid re-reading on every request)
4. Build taskVars from task frontmatter: {"task.verify": task.Verify, "task.name": task.Name, ...}
5. Call machine.Send(ctx, task.State, req.Event, taskVars)
6. If not accepted: publish EventTaskTransitionRejected, return 422
7. If accepted:
   a. Update task.State = result.NextState
   b. Write task markdown file
   c. store.Upsert(task)
   d. Publish EventTaskStateChanged to bus on subject "taipir.tasks.<name>.state"
   e. (Async) execute result.Actions
   f. Return 200
```

### Action execution

Actions returned by the machine are executed after state is persisted:
- `type: publish` → call `bus.Publish`
- `type: run` → `exec.CommandContext` (non-blocking, log errors, don't fail the request)

### Statechart cache

Add a simple `sync.Map`-based cache in the server keyed by statechart file path. Invalidate on server restart (no file-watching needed at this stage).

### `pkg/server/types.go`

Add:

```go
type SendEventRequest struct {
    Event string `json:"event"`
}

type SendEventResponse struct {
    Task     string `json:"task"`
    From     string `json:"from,omitempty"`
    To       string `json:"to,omitempty"`
    Accepted bool   `json:"accepted"`
    Error    string `json:"error,omitempty"`
}
```

### Route registration (`pkg/server/server.go`)

```go
mux.HandleFunc("POST /api/tasks/{name}/events", s.handleTaskEvent)
```

# Acceptance Criteria

- `POST /api/tasks/{name}/events` with a valid event returns 200 and updates the task state in the DB and markdown file
- `POST /api/tasks/{name}/events` with a guard-failing event returns 422 with an error message
- `POST /api/tasks/{name}/events` for an unknown task returns 404
- A `TaskEvent` is published to the EventBus on every call (accepted or not)
- `go test ./pkg/server/...` passes (use `MemoryBus` in tests)
