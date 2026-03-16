---
name: event-epic-distributed-transport
description: Research and implement a distributed event transport adapter behind the Bus interface
lane: cancelled
tags: events, go, distributed, nats
created-at: 2026-02-26
created-by: Claude
parent: event-epic
depends-on: event-epic-event-bus
---

# Goals

- Research distributed transport options suited to taipir's use case
- Implement the chosen adapter behind the `events.Bus` interface
- Document when to use in-memory vs. distributed transport

# Implementation

Evaluate these options and pick the best fit for taipir's constraints (small teams,
agents on multiple machines, no mandatory cloud dependency):

| Option | Pros | Cons |
|---|---|---|
| **NATS JetStream** | Lightweight, Go-first, self-hostable, persistent streams | Extra process to run |
| **Redis Streams** | Persistent, battle-tested | Heavier; needs Redis in the stack |
| **Outbound HTTP webhooks** | Zero infra, works anywhere | No fan-out, no persistence |
| **Polling `/api/tasks`** | Zero infra, branch-aware | Latency; not push-based |

Document the decision at `docs/adr/002-distributed-transport.md`.

For the recommended option (likely NATS given Go ecosystem fit), implement
`pkg/events/nats_bus.go`:

```go
type NATSBus struct {
    conn *nats.Conn
    subs []*nats.Subscription
    mu   sync.RWMutex
}

func NewNATSBus(url string) (*NATSBus, error) { ... }

func (b *NATSBus) Publish(e Event) { ... }   // marshal to JSON, publish to subject
func (b *NATSBus) Subscribe(kind Kind, h Handler) { ... } // subscribe to subject, unmarshal
```

Map event kinds to NATS subjects: `taipir.<kind>` (e.g. `taipir.task.created`).
Use `taipir.>` for wildcard subscriptions.

Add transport selection to `pkg/config`:

```toml
[events]
transport = "nats"
nats_url  = "nats://localhost:4222"
```

Default: `transport = "memory"` (uses `MemoryBus`).

Write an integration test guarded by an environment variable or build tag so it
skips cleanly when NATS is unavailable:

```go
func TestNATSBus(t *testing.T) {
    url := os.Getenv("TEST_NATS_URL")
    if url == "" {
        t.Skip("TEST_NATS_URL not set")
    }
    ...
}
```

# Acceptance Criteria

- `go build ./...` succeeds
- ADR document exists at `docs/adr/002-distributed-transport.md` with a clear decision and rationale
- The chosen adapter implements `events.Bus` (compile-time check)
- Integration test passes when NATS (or chosen transport) is available
- In-memory bus remains the default when `[events]` is absent from config
- `go test ./...` passes (skipping transport integration test is acceptable)
