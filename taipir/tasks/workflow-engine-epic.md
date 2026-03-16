---
name: workflow-engine-epic
description: Replace lane-based task state with declarative statecharts, NATS messaging, and automated verification — making Taipir a configurable workflow engine for agents and humans.
lane: todo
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
