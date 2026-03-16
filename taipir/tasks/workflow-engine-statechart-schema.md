---
name: workflow-engine-statechart-schema
description: Define the YAML statechart definition format — states, transitions, parallel regions, guards, and actions.
lane: done
status: complete
tags: architecture, statecharts, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
---

# Goals

- Produce a versioned YAML schema for statechart definition files
- Support simple linear states, parallel (forked) states, and final states
- Support transition guards of two kinds: `command` (shell exit code) and `event` (incoming NATS subject)
- Support transition actions: `publish` (emit a NATS message) and `run` (execute a shell command)
- Include a `display` block so the rendering layer can map states to Kanban columns without code changes
- Write a reference example statechart (`statecharts/story.yaml`) in the repo

# Implementation

Create a `statecharts/` directory at the repo root (or within `taipir/` if that better fits the project layout). Add `story.yaml` as the canonical example:

```yaml
version: "1"

display:
  columns: [backlog, in-progress, review, done]

states:
  backlog:
    display: backlog
    on:
      START:
        target: in-progress

  in-progress:
    display: in-progress
    on:
      SUBMIT:
        target: review

  review:
    display: review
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
      # Fires when all parallel regions reach a final state
      ALL_DONE:
        target: done
        guard:
          type: command
          run: "{{task.verify}}"
      ANY_REJECT:
        target: in-progress

  done:
    display: done
    type: final

  cancelled:
    display: done
    type: final
```

Document the schema fields in a short `statecharts/README.md`:

- `version` — schema version, currently `"1"`
- `display.columns` — ordered list of top-level state names to show as columns
- `states.<name>.type` — `parallel`, `final`, or omitted (normal)
- `states.<name>.on.<EVENT>.target` — destination state name
- `states.<name>.on.<EVENT>.guard` — optional guard that must pass for transition to fire
  - `type: command` + `run: <shell command>` — command must exit 0
  - `type: event` + `subject: <nats subject>` — wait for a NATS message on this subject
- `states.<name>.on.<EVENT>.actions` — optional list of actions after transition
  - `type: publish` + `subject:` + `payload:` — publish to NATS
  - `type: run` + `command:` — run a shell command

Template syntax `{{task.field}}` is interpolated at runtime from the task's frontmatter.

# Acceptance Criteria

- `statecharts/story.yaml` exists and is valid YAML
- The schema supports at minimum: simple states, parallel states, final states, command guards, event guards
- A `statecharts/README.md` documents every supported field
- The schema is self-consistent: no references to fields that aren't defined
