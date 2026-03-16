---
name: event-epic-state-machine
description: Implement state machine validation in Go and integrate it into the task write path
lane: cancelled
tags: events, state-machine, go
created-at: 2026-02-26
created-by: Claude
parent: event-epic
depends-on: event-epic-state-design
---

# Goals

- Implement a `Validator` that checks lane transitions against the state machine config
- Integrate the validator into the `taipir sync` command and HTTP PATCH/PUT handlers
- Return clear errors when a transition is invalid

# Implementation

Create `pkg/fsm/` package with `pkg/fsm/fsm.go`:

```go
package fsm

import "fmt"

// Transitions maps each lane to the set of lanes it may transition to.
type Transitions map[string][]string

// Validator validates lane transitions.
type Validator struct {
    transitions Transitions
}

func New(transitions Transitions) *Validator { ... }

// Validate returns an error if moving from oldLane to newLane is not allowed.
// Returns nil if oldLane == newLane (no transition) or if transitions is empty
// (validation disabled).
func (v *Validator) Validate(oldLane, newLane string) error {
    if oldLane == newLane {
        return nil
    }
    allowed, ok := v.transitions[oldLane]
    if !ok {
        return fmt.Errorf("unknown lane %q", oldLane)
    }
    for _, a := range allowed {
        if a == newLane {
            return nil
        }
    }
    return fmt.Errorf("transition from %q to %q is not allowed", oldLane, newLane)
}
```

Load `Transitions` from the config designed in `event-epic-state-design`. Add a
`Transitions` field to the `pkg/config` struct and parse it from `.taipir.toml`.

Integrate into the write path:
- `cmd/sync.go`: when a task already exists in the DB with a different lane,
  call `validator.Validate(existingLane, newLane)` before `store.Upsert`.
- `pkg/server/handlers.go`: in PATCH and PUT handlers, validate the new lane
  before writing. Return HTTP 422 with an error JSON body for invalid transitions.

# Acceptance Criteria

- `go build ./...` succeeds
- `go test ./pkg/fsm/...` passes with tests for valid transitions, invalid transitions, and same-lane no-ops
- Syncing a task to an invalid lane returns a clear CLI error (non-zero exit code)
- PATCH/PUT to an invalid lane via the HTTP API returns 422 with a JSON error body
- Valid transitions still succeed (existing behavior is preserved)
- `go test ./...` passes
