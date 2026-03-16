---
name: workflow-engine-event-bus
description: Define the EventBus Go interface and an in-memory implementation for use in tests and single-process deployments.
lane: done
status: complete
tags: events, nats, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
---

# Goals

- Define a `EventBus` Go interface in `pkg/bus` covering publish and subscribe
- Define Go types for task lifecycle events (`TaskEvent`, subtypes)
- Implement an in-memory `EventBus` for testing and local single-process use
- Keep the interface minimal so the NATS adapter can satisfy it without impedance mismatch

# Implementation

### `pkg/bus/bus.go`

```go
package bus

import "context"

// Handler is called when a message arrives on a subscribed subject.
// subject is the exact subject the message arrived on.
type Handler func(ctx context.Context, subject string, data []byte) error

// EventBus is the messaging abstraction used by the statechart engine and HTTP
// server. Implementations must be safe for concurrent use.
type EventBus interface {
    // Publish sends data to the given subject.
    Publish(ctx context.Context, subject string, data []byte) error

    // Subscribe registers a handler for messages matching subject.
    // subject may include wildcards (implementation-defined syntax).
    // Returns a function that cancels the subscription.
    Subscribe(subject string, handler Handler) (cancel func(), err error)
}
```

### `pkg/bus/event.go` — event types

```go
package bus

import "time"

type EventType string

const (
    EventTaskStateChanged      EventType = "task.state_changed"
    EventTaskTransitionRejected EventType = "task.transition_rejected"
    EventTaskVerificationFailed EventType = "task.verification_failed"
)

type TaskEvent struct {
    Type      EventType `json:"type"`
    TaskName  string    `json:"task"`
    FromState string    `json:"from,omitempty"`
    ToState   string    `json:"to,omitempty"`
    Trigger   string    `json:"trigger,omitempty"` // the event name that caused the transition
    Error     string    `json:"error,omitempty"`
    Timestamp time.Time `json:"timestamp"`
}
```

NATS subject convention:
- `taipir.tasks.<name>.events` — inbound: agents publish transition requests here
- `taipir.tasks.<name>.state` — outbound: engine publishes state change results here
- `taipir.tasks.*` — wildcard for agents that handle any task

### `pkg/bus/memory.go` — in-memory implementation

Implement `MemoryBus` using a mutex-protected slice of subscriptions. Match subjects with a simple prefix/wildcard strategy (`*` matches a single segment, `>` matches all remaining segments — same as NATS convention, so the interface is wire-compatible).

### `pkg/bus/memory_test.go`

Tests:
- Publish to a subject with a matching subscriber → handler called
- Publish to a subject with no subscriber → no error
- Cancel a subscription → handler not called after cancel
- Wildcard subscription matches multiple subjects

# Acceptance Criteria

- `pkg/bus` package compiles
- `MemoryBus` satisfies the `EventBus` interface
- `go test ./pkg/bus/...` passes with the listed test cases
- The interface has no NATS-specific types in its signature
