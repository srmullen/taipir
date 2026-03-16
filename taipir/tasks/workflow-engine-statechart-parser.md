---
name: workflow-engine-statechart-parser
description: Parse and validate statechart YAML definition files into Go structs.
lane: done
status: complete
tags: statecharts, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
depends-on: workflow-engine-statechart-schema
---

# Goals

- Parse statechart YAML files (as specified in `workflow-engine-statechart-schema`) into Go structs
- Validate parsed statecharts: all transition targets must reference known states, parallel regions must have at least one sub-state
- Expose a `Load(path string) (*Statechart, error)` function

# Implementation

### `pkg/statechart/schema.go`

Go structs that map directly to the YAML schema:

```go
package statechart

type Statechart struct {
    Version string              `yaml:"version"`
    Display DisplayConfig       `yaml:"display"`
    States  map[string]*State   `yaml:"states"`
}

type DisplayConfig struct {
    Columns []string `yaml:"columns"`
}

type State struct {
    Type    string              `yaml:"type,omitempty"` // "parallel", "final", or ""
    Display string              `yaml:"display,omitempty"`
    Initial string              `yaml:"initial,omitempty"`
    States  map[string]*State   `yaml:"states,omitempty"`  // sub-states for parallel
    On      map[string]*Transition `yaml:"on,omitempty"`
}

type Transition struct {
    Target  string   `yaml:"target"`
    Guard   *Guard   `yaml:"guard,omitempty"`
    Actions []Action `yaml:"actions,omitempty"`
}

type Guard struct {
    Type    string `yaml:"type"`    // "command" or "event"
    Run     string `yaml:"run,omitempty"`     // for type: command
    Subject string `yaml:"subject,omitempty"` // for type: event
}

type Action struct {
    Type    string `yaml:"type"`    // "publish" or "run"
    Subject string `yaml:"subject,omitempty"`
    Payload string `yaml:"payload,omitempty"`
    Command string `yaml:"command,omitempty"`
}
```

### `pkg/statechart/loader.go`

```go
// Load reads a statechart YAML file and returns a validated Statechart.
func Load(path string) (*Statechart, error)

// Validate checks internal consistency of a parsed statechart.
func Validate(sc *Statechart) error
```

Validation rules:
- All `target` values in transitions must name a state that exists at the same level
- Parallel states must have `states` sub-map with at least two entries
- Final states must not have `on` transitions
- Guard `type` must be `"command"` or `"event"`; required sub-fields must be present
- Action `type` must be `"publish"` or `"run"`

### `pkg/statechart/loader_test.go`

Tests:
- Load `statecharts/story.yaml` (from the schema subtask) → no error
- Load a YAML with a transition targeting a non-existent state → returns error
- Load a YAML with an unsupported guard type → returns error
- Load a minimal valid single-state statechart (just a final state) → no error

# Acceptance Criteria

- `pkg/statechart` package compiles
- `Load("statecharts/story.yaml")` returns a non-nil `*Statechart` and nil error
- Invalid statecharts return descriptive errors from `Validate()`
- `go test ./pkg/statechart/...` passes
