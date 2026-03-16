---
name: event-epic-event-bus
description: Define the EventBus interface and implement an in-memory synchronous event bus
lane: cancelled
tags: events, go, interface
created-at: 2026-02-26
created-by: Claude
parent: event-epic
depends-on: event-epic-event-schema
---

# Goals

- Define a `Bus` interface in `pkg/events/` that all event bus implementations must satisfy
- Implement an in-memory, synchronous event bus as the default (and test) implementation
- Design the API to support future pluggable transports (NATS, Redis Streams, webhooks)

# Implementation

Add `pkg/events/bus.go`:

```go
package events

// Handler is a function that receives an event.
type Handler func(Event)

// Bus is the interface for publishing events and registering handlers.
type Bus interface {
    // Publish emits an event to all registered handlers for its Kind.
    Publish(e Event)
    // Subscribe registers a handler for the given event kind.
    // Use "*" to receive all event kinds.
    Subscribe(kind Kind, h Handler)
}
```

Implement `MemoryBus` in `pkg/events/memory_bus.go`:
- Stores handlers in a `map[Kind][]Handler`
- `Publish` iterates handlers for the event's `Kind` plus any wildcard `"*"` handlers
- Synchronous: handlers run in the same goroutine as `Publish`
- Thread-safe: protect the handler map with a `sync.RWMutex`

Add unit tests in `pkg/events/memory_bus_test.go`:
- Publishing to a subscribed handler calls it with the correct event
- Publishing with no subscribers is a no-op (no panic)
- Wildcard `"*"` subscription receives all event kinds
- Multiple handlers for the same kind all get called

# Acceptance Criteria

- `Bus` interface is exported from `pkg/events/`
- `MemoryBus` implements `Bus` (verified by a compile-time check: `var _ Bus = (*MemoryBus)(nil)`)
- All unit tests pass with `go test ./pkg/events/...`
- `go vet ./pkg/events/...` reports no issues
