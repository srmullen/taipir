---
name: workflow-engine-agent-subjects
description: Define NATS subject conventions for agent subscriptions and add a declarative agent subscription config to .taipir.toml.
lane: done
status: complete
tags: events, nats, agents, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
depends-on: workflow-engine-state-api, workflow-engine-nats-adapter
---

# Goals

- Document the canonical NATS subject scheme for all task events
- Add a declarative `[[agents]]` config block to `.taipir.toml` so agent subscriptions and trigger conditions are defined without code
- Implement a `taipir notify` command (or extend the server) to publish a transition event to NATS on behalf of an agent — allowing agents that can't speak NATS to still trigger transitions via CLI

# Implementation

### NATS subject scheme (document in `statecharts/README.md` and code comments)

| Direction | Subject pattern                        | Purpose                                      |
|-----------|----------------------------------------|----------------------------------------------|
| Inbound   | `taipir.tasks.<name>.events`           | Agent sends a transition event for a task    |
| Outbound  | `taipir.tasks.<name>.state`            | Engine publishes state change results        |
| Outbound  | `taipir.tasks.<name>.state.<state>`    | Convenience subject per destination state    |

Wildcards for agents:
- `taipir.tasks.*.state.review` — subscribe to all tasks entering `review`
- `taipir.tasks.*.state.>` — subscribe to all state changes

### `[[agents]]` config block

```toml
[[agents]]
name        = "review-agent"
subscribe   = "taipir.tasks.*.state.review"
command     = "/usr/local/bin/review-agent --task {{task.name}}"

[[agents]]
name        = "qa-agent"
subscribe   = "taipir.tasks.*.state.review.qa.pending"
command     = "/usr/local/bin/qa-agent --task {{task.name}}"
```

When Taipir server receives a matching state event, it spawns the configured command. `{{task.name}}` and other `{{task.*}}` tokens are interpolated from the event payload.

### `pkg/config/config.go`

```go
type AgentConfig struct {
    Name      string `toml:"name"`
    Subscribe string `toml:"subscribe"`  // NATS subject pattern
    Command   string `toml:"command"`    // shell command to run on match
}
```

Add `Agents []AgentConfig` to `Config`.

### Agent dispatch in the server

On startup, for each configured agent, call `bus.Subscribe(agent.Subscribe, ...)`. In the handler, interpolate `agent.Command` with values from the incoming `TaskEvent` JSON payload and run it via `exec.Command` in a goroutine. Log stdout/stderr. Do not block the NATS handler.

### `taipir notify` CLI command

For agents that can't use NATS directly (e.g., a shell script completing a task):

```bash
taipir notify <task-name> <event>
# e.g. taipir notify implement-auth SUBMIT
```

This publishes `{"event": "SUBMIT"}` to `taipir.tasks.implement-auth.events` via NATS (or falls back to the HTTP API if NATS is not configured).

# Acceptance Criteria

- `[[agents]]` section in `.taipir.toml` is parsed into `Config.Agents` without error
- Server subscribes to each agent's NATS subject on startup
- When a matching state event arrives, the configured command is spawned with interpolated args
- `taipir notify <task> <event>` triggers a state transition (verifiable via `taipir show <task>`)
- NATS subject scheme is documented in `statecharts/README.md`
