---
name: workflow-engine-epic
description: Replace lane-based task state with declarative statecharts, NATS messaging, and automated verification — making Taipir a configurable workflow engine for agents and humans.
lane: done
status: complete
tags: epic, architecture, statecharts, nats, workflow
created-at: 2026-03-16
created-by: srmullen
---

# Workflow Engine Epic

## Background

The current lane-based model is a flat, linear state machine with no support for parallel workstreams, guards on transitions, or distributed event delivery. As Taipir is used to coordinate multiple concurrent agents, this model breaks down in several ways:

- Moving a task through lanes requires git commits on specific branches, tying workflow state to VCS mechanics.
- There is no way to model parallel review tracks (e.g., code review and QA running simultaneously).
- Agents have no reliable way to be notified when a task is ready for them to pick up.
- Completion criteria are informal — there is no automated verification that a task is actually done.

This epic replaces that model with a declarative workflow engine built on statecharts and NATS.

## Goals

1. **Declarative workflows** — all workflow logic (states, transitions, guards, actions, parallel tracks) is expressed in YAML config files. No Go code changes required to add a new workflow shape.
2. **VCS-agnostic state** — task state is managed through the HTTP API and NATS, not git commits. Git stores task definitions and agent logs, not operational state.
3. **Parallel task paths** — statecharts with parallel states replace the single-lane model, enabling concurrent workstreams (e.g., code review and QA) as first-class concepts.
4. **Agent coordination via NATS** — agents subscribe to NATS subjects and receive events when tasks transition into states they care about. No polling, no VCS watching.
5. **Automated verification** — transitions to terminal states (e.g., `done`) can have guards that run a shell command or wait for an external NATS event. A task cannot complete unless its verification passes.
6. **Task markdown as artifact log** — markdown files carry task definitions and a structured agent log section. Lane/state is no longer the primary concern of the markdown file; the API and NATS are authoritative for current state.

## Architecture

### Statecharts replace lanes

Each task type references a statechart definition file. Statecharts support:

- Simple linear states
- Parallel states (fork/join semantics)
- Guards on transitions (command-based or event-based)
- Actions on entry/exit (publish to NATS, run a command)
- Final states

`lane` is retired as a frontmatter attribute. Tasks carry a `state` attribute reflecting their current statechart state (which may be a compound path like `review.code-review`). Display columns for Kanban views are derived from top-level state names or explicit display annotations in the statechart definition.

### Task types

Task types are declared in `.taipir.toml` and reference a statechart file:

```toml
[task_types.story]
statechart = "statecharts/story.yaml"

[task_types.bug]
statechart = "statecharts/bug.yaml"
```

### Statechart definition (YAML)

```yaml
# statecharts/story.yaml
display:
  columns: [backlog, in-progress, review, done]

states:
  backlog:
    display: backlog
    on:
      START: in-progress

  in-progress:
    display: in-progress
    on:
      SUBMIT: review

  review:
    display: review
    type: parallel
    states:
      code-review:
        on:
          APPROVE: done
          REJECT: in-progress
      qa:
        on:
          PASS: done
          FAIL: in-progress

  done:
    display: done
    type: final
    guard:
      type: command
      run: "{{task.verify}}"
```

### Verification as statechart guards

Tasks can declare a `verify` field in their frontmatter:

```yaml
verify: go test ./pkg/auth/... -run TestAuth
```

When a transition targets a state with a `command` guard, Taipir runs the command. If it exits non-zero, the transition is rejected and a failure event is published to NATS so the assigned agent can act on it.

For human-in-the-loop verification, a guard can instead wait for a specific NATS event:

```yaml
guard:
  type: event
  subject: "taipir.tasks.{{task.name}}.approved"
```

### NATS as event backbone

- Agents publish transition events to `taipir.tasks.{name}.events`
- Taipir evaluates the statechart and fires the transition
- Taipir publishes the result to `taipir.tasks.{name}.state`
- Agents subscribe to `taipir.tasks.*.state` filtered by the states they handle
- NATS JetStream provides persistence and replay; SQLite is a derived read model

### Task markdown structure

```markdown
---
name: implement-auth
type: story
state: review.code-review
verify: go test ./pkg/auth/... -run TestAuth
assigned: dev-agent-1
created-at: 2026-03-16
created-by: srmullen
---

## Description
...

## Acceptance Criteria
- [ ] Tokens expire after 24h
- [ ] Refresh works correctly

## Agent Log

### dev-agent-1 (2026-03-16T14:32Z)
Implemented JWT auth. Added refresh token support.
Files changed: pkg/auth/jwt.go, pkg/auth/refresh.go
```

Agents append to the Agent Log. They never overwrite prior entries. State transitions happen via NATS — agents do not directly edit the `state` frontmatter attribute.

## Open Questions

- Should statechart definitions live in the taipir repo itself, or in the project repo that uses taipir?
- How should the statechart engine handle a task that is already mid-workflow when its statechart definition is updated?
- What is the retry/dead-letter strategy when a NATS message is not acknowledged?
- Should verification failure auto-assign the task back to the original agent, or leave assignment unchanged?

# Child Tasks

| Task name                               | Description                                                                              |
|-----------------------------------------|------------------------------------------------------------------------------------------|
| `workflow-engine-statechart-schema`     | Define the YAML statechart definition format — states, transitions, guards, actions      |
| `workflow-engine-task-model`            | Replace `lane` with `state`, add `type`/`verify` fields, add Agent Log section           |
| `workflow-engine-task-types-config`     | Add task type declarations to `.taipir.toml` referencing statechart files                |
| `workflow-engine-event-bus`             | Define EventBus interface and in-memory implementation                                   |
| `workflow-engine-statechart-parser`     | Parse and validate statechart YAML files into Go structs                                 |
| `workflow-engine-statechart-executor`   | Evaluate state transitions including parallel states and command guards                  |
| `workflow-engine-nats-adapter`          | NATS + JetStream implementation of the EventBus interface                                |
| `workflow-engine-state-api`             | Wire statechart engine into HTTP API — new POST /api/tasks/{name}/events endpoint        |
| `workflow-engine-agent-subjects`        | NATS subject conventions, declarative agent subscription config, `taipir notify` command |

## Out of Scope

- Replacing Git as the storage mechanism for task definitions and agent logs
- A visual statechart editor (the YAML files are the authoring surface)
- Multi-tenancy or per-user NATS namespacing

---

## Execution Report

**Date:** 2026-03-16

### Changes

- `statecharts/story.yaml`: Canonical example statechart with parallel review states (code-review + QA) and a command guard on the done transition.
- `statecharts/default.yaml`: Simple linear default statechart (backlog → in-progress → review → done).
- `statecharts/README.md`: Full schema reference including state types, transitions, guards, actions, and NATS subject conventions.
- `pkg/task/task.go`: Added `Type`, `State`, and `Verify` fields to the `Task` struct. `Parse()` now back-fills `State` from `Lane` for legacy files. `Format()` writes `state:` for tasks with a statechart state, `lane:` as fallback for legacy files. `Validate()` accepts either `state` or `lane`.
- `pkg/config/config.go`: Added `TaskTypes map[string]string`, `NATSConfig`, `AgentConfig`, and `Agents []AgentConfig` to `Config`. Added `StatechartPath()` helper. Defaults include `"default" → "statecharts/default.yaml"` and NATS at `nats://localhost:4222`.
- `pkg/bus/bus.go`: `EventBus` interface (Publish/Subscribe with wildcard support).
- `pkg/bus/event.go`: `TaskEvent` struct and `EventType` constants; NATS subject scheme documented.
- `pkg/bus/memory.go`: `MemoryBus` in-memory implementation with NATS-style `*` / `>` wildcard matching.
- `pkg/bus/memory_test.go`: Tests for publish/subscribe, wildcard matching, and subscription cancellation.
- `pkg/bus/nats.go`: `NATSBus` NATS+JetStream adapter satisfying `EventBus`; auto-reconnect, `EnsureStream`, durable consumers.
- `pkg/bus/nats_test.go`: Integration test (build tag `integration`) for end-to-end NATS publish/receive.
- `pkg/statechart/schema.go`: Go structs mirroring the YAML statechart schema.
- `pkg/statechart/loader.go`: `Load()` reads and validates statechart YAML files; `Validate()` checks targets, guard types, action types, and structural invariants.
- `pkg/statechart/loader_test.go`: Tests covering story.yaml loading, unknown targets, unsupported guard types, and minimal final-state statecharts.
- `pkg/statechart/machine.go`: `Machine.Send()` drives state transitions for simple, parallel, and final states; evaluates command guards with template interpolation; collects actions.
- `pkg/statechart/machine_test.go`: Tests for linear transitions, unknown events, passing/failing command guards, parallel sub-state routing, and template interpolation.
- `pkg/server/server.go`: Added `Bus bus.EventBus`, `statechartCache sync.Map` to `Server`. `New()` accepts a bus (nil → MemoryBus). Added `StartAgents()` to subscribe declarative agents from config. Added `POST /api/tasks/{name}/events` route.
- `pkg/server/handlers.go`: Added `handleTaskEvent` handler — loads statechart, evaluates transition, persists new state, publishes TaskEvent, executes actions asynchronously.
- `pkg/server/types.go`: Added `Type`, `State`, `Verify` to `TaskResponse`; added `SendEventRequest` and `SendEventResponse`.
- `pkg/store/sqlite/sqlite.go`: `toUpsertParams` now uses `State` (falls back to `Lane`) for the DB lane column. `fromRow` populates both `Lane` and `State` from DB.
- `cmd/server.go`: Wires `NATSBus` (with fallback to `MemoryBus`) and calls `StartAgents()` on server startup.
- `cmd/notify.go`: New `taipir notify <task> <event>` command; publishes to NATS or falls back to HTTP API.
- `cmd/root.go`: Registered `newNotifyCmd()`.
- `go.mod` / `go.sum`: Added `github.com/nats-io/nats.go`; upgraded Go toolchain to 1.24.

### Decisions & Trade-offs

- **`Lane` kept in sync with `State`**: The DB schema still uses a `lane TEXT NOT NULL` column. Rather than a schema migration, `State` is written to the `lane` column and `fromRow` back-populates both fields. This avoids a breaking migration while keeping the existing `--lane` filter working.
- **Format() prefers `state:` over `lane:`**: For tasks that have a `State` set (new/updated via the workflow engine), `Format()` emits `state:` frontmatter. Legacy tasks with only `Lane` still get `lane:` so old tooling and file watchers continue to work.
- **Statechart cache per server process**: Statecharts are cached by file path in a `sync.Map`. This avoids re-reading on every request without requiring file-watching complexity.
- **Command guard only in executor; event guards deferred**: `machine.Send()` evaluates `command`-type guards synchronously. `event`-type guards (waiting for a NATS message) are not evaluated in the machine — the task description notes they are handled by the server layer waiting for a NATS message. This layer is not yet fully wired; event guards will silently pass through.
- **NATS `go.mod` upgrade**: `github.com/nats-io/nats.go@v1.49.0` requires Go ≥ 1.24; `go.mod` was upgraded from 1.23.4 → 1.24.0.

### Follow-up Tasks

- `workflow-engine-event-guard`: Implement event-type guards — server waits for a NATS acknowledgment before completing a transition to a guarded state.
- `workflow-engine-parallel-completion`: Implement full parallel state completion tracking — detect when all sub-regions are in final states and auto-fire `ALL_DONE` or `ANY_REJECT` events on the parent parallel state.
- `workflow-engine-db-migration`: Add `state` and `type` columns to the SQLite schema to avoid overloading the `lane` column; provide a migration path.
- `workflow-engine-server-test-events`: Add server integration tests covering the `POST /api/tasks/{name}/events` endpoint (state transition, guard failure, unknown task).
