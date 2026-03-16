---
name: event-epic-event-schema
description: Define the Go event types and schema for task lifecycle events
lane: cancelled
tags: events, go, schema
created-at: 2026-02-26
created-by: Claude
parent: event-epic
---

# Goals

- Create a new `pkg/events/` package with Go types for all task lifecycle events
- Define the core `Event` type and all supported event kinds
- Include enough context in each event for distributed handlers to act without extra DB queries

# Implementation

Create `pkg/events/events.go`:

```go
package events

import "time"

// Kind identifies the type of event.
type Kind string

const (
    KindTaskCreated     Kind = "task.created"
    KindTaskUpdated     Kind = "task.updated"
    KindTaskLaneChanged Kind = "task.lane_changed"
    KindTaskDeleted     Kind = "task.deleted"
)

// Event carries all information about a change to a task.
type Event struct {
    Kind      Kind           `json:"kind"`
    TaskName  string         `json:"task_name"`
    OldLane   string         `json:"old_lane,omitempty"`
    NewLane   string         `json:"new_lane,omitempty"`
    Actor     string         `json:"actor,omitempty"`  // who/what triggered the change
    Branch    string         `json:"branch,omitempty"` // git branch context
    Timestamp time.Time      `json:"timestamp"`
    Payload   map[string]any `json:"payload,omitempty"` // full task state after the change
}
```

Add unit tests in `pkg/events/events_test.go` verifying:
- `Event` structs round-trip through JSON without data loss
- All `Kind` constants are defined and non-empty

# Acceptance Criteria

- `pkg/events/` package compiles with `go build ./...`
- All four event kinds are defined as typed constants
- `Event` struct includes: Kind, TaskName, OldLane, NewLane, Actor, Branch, Timestamp
- Unit tests pass with `go test ./pkg/events/...`
- No other packages are modified — this is a pure addition
