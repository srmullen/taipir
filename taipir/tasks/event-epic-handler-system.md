---
name: event-epic-handler-system
description: Design and implement a configurable handler system — TOML config mapping event kinds to built-in actions
lane: cancelled
tags: events, go, config, handlers
created-at: 2026-02-26
created-by: Claude
parent: event-epic
depends-on: event-epic-event-bus
---

# Goals

- Define a TOML schema for event handlers in `.taipir.toml`
- Implement two built-in handler types: `run-command` and `notify-webhook`
- Load handler config at startup and register handlers on the Bus

# Implementation

Extend `.taipir.toml` with an `[[on]]` array of handler definitions:

```toml
[[on]]
event   = "task.lane_changed"
when    = { new_lane = "review" }   # optional filter
action  = "run-command"
command = "notify-review.sh {{.TaskName}}"

[[on]]
event  = "task.created"
action = "notify-webhook"
url    = "https://hooks.example.com/taipir"
```

Create `pkg/handlers/` package:

**`config.go`** — Go types that mirror the TOML `[[on]]` config:
```go
type HandlerConfig struct {
    Event   string            `toml:"event"`
    When    map[string]string `toml:"when"`  // optional field filters
    Action  string            `toml:"action"`
    Command string            `toml:"command"` // for run-command
    URL     string            `toml:"url"`     // for notify-webhook
}
```

**`run_command.go`** — `RunCommandHandler`:
- Renders `command` as a `text/template` with the `events.Event` as data
- Executes the rendered command as a subprocess
- Logs stdout/stderr; does not block the event bus on failure

**`webhook.go`** — `WebhookHandler`:
- Marshals the `events.Event` to JSON
- HTTP POSTs to the configured URL with `Content-Type: application/json`
- Logs non-2xx responses as warnings; does not panic

**`register.go`** — `Register(bus events.Bus, configs []HandlerConfig)`:
- Iterates configs, instantiates the right handler type, and calls `bus.Subscribe`
- If the `When` filter is set, wraps the handler to skip events that don't match

Add unit tests:
- `RunCommandHandler` renders template variables correctly
- `WebhookHandler` sends the event JSON to the correct URL (use `httptest.Server`)
- `When` filter skips non-matching events

# Acceptance Criteria

- `go build ./...` succeeds
- `go test ./pkg/handlers/...` passes
- A handler configured in `.taipir.toml` fires when the matching event is published on the bus
- Template variables like `{{.TaskName}}` in command strings are rendered correctly
- An invalid action type in config produces a clear startup error
- A handler that fails (bad command, non-2xx webhook) does not crash the server
