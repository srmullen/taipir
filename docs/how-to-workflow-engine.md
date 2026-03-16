## How to Use the Workflow Engine

Drive tasks through declarative, event-based state machines instead of manually editing lane fields.

### Prerequisites

- Taipir server running (`taipir server`)
- `.taipir.toml` in your project root
- (Optional) NATS server running at `nats://localhost:4222` for agent coordination

---

## How to Define a Statechart

Create a YAML file under `statecharts/` that describes the states and events for a task type.

**`statecharts/default.yaml`** — minimal linear workflow:

```yaml
version: "1"

display:
  columns: [backlog, in-progress, review, done]

states:
  backlog:
    on:
      START:
        target: in-progress

  in-progress:
    on:
      SUBMIT:
        target: review

  review:
    on:
      APPROVE:
        target: done
      REJECT:
        target: in-progress

  done:
    type: final

  cancelled:
    type: final
```

Each key under `on:` is an event name (conventionally uppercase). `target` is the destination state. See `statecharts/README.md` for the full schema reference.

---

## How to Register a Task Type

Map a task type name to its statechart file in `.taipir.toml`:

```toml
tasks_dir = "tasks"
db_path   = ".taipir/index.db"

[task_types]
default = "statecharts/default.yaml"
story   = "statecharts/story.yaml"
```

The key (`default`, `story`) is what you set in a task's `type` frontmatter field.

---

## How to Create a Task with a Workflow State

Add `type` and `state` fields to the task frontmatter. `state` must be a valid state name from the referenced statechart.

```markdown
---
name: implement-auth
type: story
state: backlog
verify: go test ./pkg/auth/...
assigned-to: dev-agent-1
created-at: 2026-03-16
created-by: srmullen
---

Implement JWT authentication with refresh tokens.
```

Sync it to the index:

```bash
taipir sync tasks/implement-auth.md
```

---

## How to Advance a Task's State

Send an event to a task using the CLI or HTTP API. The engine evaluates the transition against the current state and statechart, runs any guards, and persists the new state.

### Using the CLI

```bash
taipir notify implement-auth START
```

### Using the HTTP API

```bash
curl -X POST http://localhost:8080/api/tasks/implement-auth/events \
  -H "Content-Type: application/json" \
  -d '{"event": "START"}'
```

Expected response:

```json
{"task": "implement-auth", "from": "backlog", "to": "in-progress", "accepted": true}
```

If the transition is rejected (guard failed or event not valid in current state):

```json
{"task": "implement-auth", "accepted": false, "error": "guard command failed"}
```

### Verify

```bash
taipir show implement-auth
```

The `state` field should reflect the new state.

---

## How to Use a Guard to Gate a Transition

Add a `guard` block to a transition. The guard's shell command must exit `0` for the transition to fire.

```yaml
states:
  review:
    on:
      APPROVE:
        target: done
        guard:
          type: command
          run: "{{task.verify}}"
```

`{{task.verify}}` expands to the `verify` field from the task frontmatter at runtime. Use any shell command — a non-zero exit rejects the transition.

---

## How to Use Parallel States (Fork/Join)

Set `type: parallel` on a state to run sub-machines concurrently. Each sub-machine tracks its own state; the parent state is complete when all sub-machines reach a `final` sub-state.

```yaml
states:
  review:
    type: parallel
    states:
      code-review:
        initial: pending
        states:
          pending:
            on:
              APPROVE:
                target: approved
              REJECT:
                target: rejected
          approved:
            type: final
          rejected:
            type: final
      qa:
        initial: pending
        states:
          pending:
            on:
              PASS:
                target: passed
              FAIL:
                target: failed
          passed:
            type: final
          failed:
            type: final
    on:
      ALL_DONE:
        target: done
        guard:
          type: command
          run: "{{task.verify}}"
      ANY_REJECT:
        target: in-progress
```

Send sub-machine events using dotted state paths. To approve the code-review leg while in `review`:

```bash
taipir notify my-task APPROVE   # targets review.code-review.pending
taipir notify my-task PASS      # targets review.qa.pending
```

Once all sub-machines are final, fire `ALL_DONE` to complete the parallel state:

```bash
taipir notify my-task ALL_DONE
```

---

## How to Configure Agents to React to State Changes

Add `[[agents]]` entries in `.taipir.toml`. Each agent subscribes to a NATS subject and runs a command when a matching message arrives.

```toml
[nats]
url     = "nats://localhost:4222"
stream  = "taipir"
subjects = ["taipir.tasks.>"]

[[agents]]
name      = "review-agent"
subscribe = "taipir.tasks.*.state.review"
command   = "/opt/agents/review --task {{task.name}}"

[[agents]]
name      = "qa-agent"
subscribe = "taipir.tasks.*.state.review.qa.pending"
command   = "/opt/agents/qa --task {{task.name}}"
```

Start the server — agents start automatically alongside it:

```bash
taipir server
```

Template tokens available in `command`: `{{task.name}}`, `{{task.type}}`, `{{task.state}}`, `{{task.assigned}}`, `{{task.verify}}`.

### NATS subject conventions

| Pattern | Matches |
|---------|---------|
| `taipir.tasks.*.state.review` | All tasks entering `review` |
| `taipir.tasks.my-task.state` | All state changes on `my-task` |
| `taipir.tasks.*.state.>` | All state changes across all tasks |

---

## How to Run Without NATS

If no `[nats]` section is present in `.taipir.toml`, the server uses an in-memory event bus. Events work the same way — state transitions fire and persist — but agents cannot subscribe and no messages leave the process.

This is sufficient for local development and testing without a NATS server.

---

## Troubleshooting

**`"accepted": false` with no error message**
The event name does not exist as a transition from the task's current state. Check the statechart file and verify the task's `state` value with `taipir show <name>`.

**`"accepted": false, "error": "guard command failed"`**
The guard's shell command exited non-zero. Run the command manually to inspect its output. If the task has a `verify` field, that is the command being run.

**Task `type` not found**
The value in the task's `type` field has no entry in `[task_types]` in `.taipir.toml`. Add the mapping or fix the task frontmatter.

**State not persisted after transition**
The markdown file is the source of truth. Check that the server has write permission to the `tasks/` directory and that the task file was updated on disk.
