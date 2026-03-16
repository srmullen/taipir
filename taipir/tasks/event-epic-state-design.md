---
name: event-epic-state-design
description: Design the task state machine — valid states, valid transitions, and how the config is persisted in version control
lane: cancelled
tags: events, state-machine, design
created-at: 2026-02-26
created-by: Claude
parent: event-epic
---

# Goals

- Define all valid task states (lanes) and the allowed transitions between them
- Research Go FSM patterns and decide on an approach (library vs. hand-rolled)
- Document the state machine configuration in a TOML file that lives in version control
- Define what constitutes a "bad state" that must be prevented

# Implementation

The state machine config should live at `.taipir/state-machine.toml` (or as a
`[state_machine]` section in `.taipir.toml`). Structure it so lanes are nodes
and transitions are directed edges:

```toml
[transitions]
backlog     = ["todo", "cancelled"]
todo        = ["in-progress", "cancelled"]
in-progress = ["review", "todo", "cancelled"]
review      = ["done", "in-progress", "cancelled"]
done        = []
cancelled   = []
```

Consider these questions and document decisions:
- Should terminal states (`done`, `cancelled`) have no outgoing transitions?
- Can tasks move backwards (e.g. `review` → `in-progress`)? If so, under what conditions?
- Should the config live inside `.taipir.toml` or a separate sidecar file?

Research Go FSM options:
- **Hand-rolled** with a `map[string][]string` of transitions (simplest, no new dep)
- **`github.com/looplab/fsm`** (mature Go FSM library)
- **XState-inspired statechart** in YAML/JSON (most expressive, highest complexity)

Output a decision document at `docs/state-machine-design.md`.

# Acceptance Criteria

- A state machine config file exists in the repository documenting valid transitions
- The design document explains what "bad state" means and gives at least 3 concrete examples
- The chosen Go implementation approach is documented with rationale
- All existing lanes from `.taipir.toml` appear in the state machine config
- `go build ./...` still passes (this task produces config + docs, not code)
