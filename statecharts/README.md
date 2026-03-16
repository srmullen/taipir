# Statechart Definition Format

Taipir statecharts describe the lifecycle of a task type — the states it can be in, the events
that drive transitions between states, guards that must pass before a transition fires, and
actions that run after a transition completes.

Statechart files are YAML and referenced from `.taipir.toml` via `[task_types]`.

---

## Top-level fields

| Field             | Required | Description                                              |
|-------------------|----------|----------------------------------------------------------|
| `version`         | yes      | Schema version. Currently `"1"`.                         |
| `display.columns` | no       | Ordered list of top-level state names for Kanban columns.|
| `states`          | yes      | Map of state name → state definition.                    |

---

## State definition

```yaml
states:
  <state-name>:
    type: parallel | final        # optional; omit for a normal state
    display: <column-name>        # optional; overrides column name in display
    initial: <sub-state-name>     # required for parallel sub-machines
    states:                       # sub-states (required when type: parallel)
      <sub-state-name>: ...
    on:                           # event → transition map
      <EVENT>:
        target: <state-name>
        guard: ...                # optional
        actions: [...]            # optional
```

### State types

| `type`     | Meaning                                                                 |
|------------|-------------------------------------------------------------------------|
| _(absent)_ | Normal state — has transitions, can receive events.                     |
| `parallel` | Fork/join state — all sub-machines run concurrently. The state is complete when every sub-machine is in a `final` sub-state. |
| `final`    | Terminal state — no outbound transitions allowed.                        |

---

## Transitions

```yaml
on:
  EVENT_NAME:
    target: destination-state
    guard:
      type: command          # or: event
      run: <shell command>   # for type: command
      subject: <nats-subj>  # for type: event
    actions:
      - type: publish
        subject: <nats-subject>
        payload: <string>
      - type: run
        command: <shell command>
```

### Guards

Guards are evaluated before the transition fires. If a guard fails, the transition is rejected.

| Guard `type` | Required fields        | Passes when                                      |
|--------------|------------------------|--------------------------------------------------|
| `command`    | `run`                  | The shell command exits with code 0.             |
| `event`      | `subject`              | A NATS message arrives on the given subject.     |

`command` guards are evaluated synchronously. `event` guards cause the transition to wait
asynchronously for a NATS message.

### Actions

Actions run after the transition succeeds (state has been updated).

| Action `type` | Required fields           | Effect                                           |
|---------------|---------------------------|--------------------------------------------------|
| `publish`     | `subject`, `payload`      | Publishes a message to the NATS subject.         |
| `run`         | `command`                 | Executes a shell command (non-blocking).         |

---

## Template interpolation

Guard `run` / `subject` fields and action `subject` / `payload` / `command` fields support
`{{task.field}}` syntax. At runtime Taipir substitutes values from the task's frontmatter:

| Template token      | Source                              |
|---------------------|-------------------------------------|
| `{{task.name}}`     | Task `name` field                   |
| `{{task.verify}}`   | Task `verify` field (shell command) |
| `{{task.type}}`     | Task `type` field                   |
| `{{task.state}}`    | Task current `state`                |
| `{{task.assigned}}` | Task `assigned-to` field            |

---

## NATS subject conventions

Taipir uses the following subject scheme for task lifecycle events:

| Direction | Subject pattern                         | Purpose                                              |
|-----------|-----------------------------------------|------------------------------------------------------|
| Inbound   | `taipir.tasks.<name>.events`            | Agent publishes a transition event for a task.       |
| Outbound  | `taipir.tasks.<name>.state`             | Engine publishes state change results.               |
| Outbound  | `taipir.tasks.<name>.state.<state>`     | Convenience per-destination-state subject.           |

Wildcard patterns for agent subscriptions:

| Pattern                              | Matches                                    |
|--------------------------------------|--------------------------------------------|
| `taipir.tasks.*.state.review`        | All tasks entering the `review` state.     |
| `taipir.tasks.*.state.>`             | All state changes across all tasks.        |

---

## Example: `story.yaml`

See [`story.yaml`](./story.yaml) for a full example that includes parallel states (code review
and QA running concurrently) and a command guard on the `done` transition.

---

## Example: minimal statechart

```yaml
version: "1"

display:
  columns: [open, done]

states:
  open:
    display: open
    on:
      CLOSE:
        target: done

  done:
    display: done
    type: final
```
