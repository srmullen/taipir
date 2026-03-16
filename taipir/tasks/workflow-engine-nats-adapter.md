---
name: workflow-engine-nats-adapter
description: Implement the NATS + JetStream adapter for the EventBus interface.
lane: done
status: complete
tags: events, nats, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
depends-on: workflow-engine-event-bus
---

# Goals

- Implement `pkg/bus/nats.go`: a `NATSBus` that satisfies the `EventBus` interface using NATS + JetStream
- Add NATS connection config to `.taipir.toml`
- JetStream stream for `taipir.tasks.*` — durable, replay-capable
- Wildcard subject matching follows NATS conventions (`*` = single token, `>` = all remaining)

# Implementation

### `.taipir.toml` additions

```toml
[nats]
url = "nats://localhost:4222"
stream = "taipir"           # JetStream stream name
subjects = ["taipir.tasks.>"]  # subjects the stream captures
```

### `pkg/config/config.go`

Add:

```go
type NATSConfig struct {
    URL      string   `toml:"url"`
    Stream   string   `toml:"stream"`
    Subjects []string `toml:"subjects"`
}
```

Add `NATS NATSConfig` to `Config`. Default: URL `"nats://localhost:4222"`, Stream `"taipir"`, Subjects `["taipir.tasks.>"]`.

### `pkg/bus/nats.go`

```go
package bus

import "github.com/nats-io/nats.go"

type NATSBus struct {
    nc *nats.Conn
    js nats.JetStreamContext
}

func NewNATSBus(url string) (*NATSBus, error)

// EnsureStream creates or verifies the JetStream stream configuration.
func (b *NATSBus) EnsureStream(name string, subjects []string) error
```

`Publish` uses `js.Publish` for subjects captured by the stream, plain `nc.Publish` otherwise.

`Subscribe` uses `js.Subscribe` with a durable consumer name derived from the subject pattern (replace `.` and `*` with safe chars). Returns a cancel func that calls `sub.Unsubscribe()`.

Add `github.com/nats-io/nats.go` to `go.mod`.

### Connection lifecycle

`NATSBus` should reconnect automatically (use `nats.MaxReconnects(-1)` option). The `server` command should call `NewNATSBus` on startup if NATS URL is configured; if NATS is not configured or connection fails, fall back to `MemoryBus` and log a warning.

### Integration test (skipped by default)

Add `pkg/bus/nats_test.go` with a build tag `//go:build integration`. Tests connect to a real NATS server at `NATS_URL` env var. Skip with `go test ./pkg/bus/...` (no tag); run with `go test -tags integration ./pkg/bus/...`.

# Acceptance Criteria

- `NATSBus` compiles and satisfies the `EventBus` interface
- `go build ./...` passes with the new dependency
- If NATS is unavailable, the server falls back to `MemoryBus` without crashing
- Integration test (when run with tag) publishes and receives a message end-to-end
