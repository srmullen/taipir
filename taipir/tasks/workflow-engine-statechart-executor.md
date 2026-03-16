---
name: workflow-engine-statechart-executor
description: Implement the statechart execution engine — given a current state and an event, compute the next state(s), evaluate guards, and collect actions.
lane: done
status: complete
tags: statecharts, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
depends-on: workflow-engine-statechart-parser
---

# Goals

- Implement a `Machine` that holds a loaded `*Statechart` and drives state transitions
- Handle simple states, parallel states (fork/join), and final states
- Evaluate `command` guards by running shell commands and checking exit codes
- Return a `TransitionResult` describing what happened: new state, actions to run, or rejection reason
- Do not evaluate `event`-type guards here (those are handled by the server waiting for a NATS message)

# Implementation

### `pkg/statechart/machine.go`

```go
package statechart

import "context"

// Machine executes a statechart against a current state.
type Machine struct {
    sc *Statechart
}

func NewMachine(sc *Statechart) *Machine

// Send attempts the transition triggered by eventName from currentState.
// taskVars is a map of template variables (e.g. {"task.verify": "go test ./..."})
// used to interpolate guard commands and action payloads.
func (m *Machine) Send(ctx context.Context, currentState string, eventName string, taskVars map[string]string) TransitionResult
```

### `TransitionResult`

```go
type TransitionResult struct {
    Accepted   bool
    NextState  string   // compound path for parallel states, e.g. "review"
    Actions    []Action // actions to execute after the transition
    GuardError string   // non-empty if a guard rejected the transition
}
```

### State resolution

- `currentState` may be a top-level name (`"in-progress"`) or a compound path (`"review.code-review.pending"`).
- For parallel states, `Send` looks at all active leaf states. An event fires if *any* active region handles it. The machine tracks all active states internally.
- A parallel state is complete (all regions final) when all sub-regions are in a `final` state. When complete, it fires any `ALL_DONE` event defined on the parallel state itself.

### Guard evaluation — command type

Template-interpolate the `run` field using `taskVars`, then execute via `exec.CommandContext`. If exit code == 0, guard passes. Capture stderr for the `GuardError` field on failure.

Template syntax: replace `{{key}}` with the value from `taskVars`.

### `pkg/statechart/machine_test.go`

Tests:
- Simple linear transition: `backlog` + `START` → `in-progress`
- Transition to non-existent event → `Accepted: false`
- Command guard passes (mock with `true` command) → transition accepted
- Command guard fails (mock with `false` command) → `Accepted: false`, `GuardError` set
- Parallel state: both regions reach final → `ALL_DONE` fires

# Acceptance Criteria

- `Machine.Send` returns `Accepted: true` and correct `NextState` for valid transitions
- `Machine.Send` returns `Accepted: false` and a non-empty `GuardError` when a command guard exits non-zero
- Parallel state completion detection works for at least two parallel regions
- `go test ./pkg/statechart/...` passes
