// Package statechart provides parsing, validation, and execution of statechart
// definition files (YAML). Statecharts describe the lifecycle of a task type —
// the states it can be in, the events that drive transitions, guards that must
// pass before a transition fires, and actions that run after it completes.
package statechart

// Statechart is the top-level structure parsed from a statechart YAML file.
type Statechart struct {
	Version string            `yaml:"version"`
	Display DisplayConfig     `yaml:"display"`
	States  map[string]*State `yaml:"states"`
}

// DisplayConfig controls how states map to Kanban columns.
type DisplayConfig struct {
	Columns []string `yaml:"columns"`
}

// State is a single node in the statechart.
type State struct {
	// Type is "parallel", "final", or empty (normal).
	Type string `yaml:"type,omitempty"`
	// Display is the Kanban column name for this state.
	Display string `yaml:"display,omitempty"`
	// Initial is the default sub-state for a parallel region.
	Initial string `yaml:"initial,omitempty"`
	// States contains sub-states (required when Type is "parallel").
	States map[string]*State `yaml:"states,omitempty"`
	// On maps event names to outbound transitions.
	On map[string]*Transition `yaml:"on,omitempty"`
}

// Transition describes a single outbound edge from a state.
type Transition struct {
	Target  string   `yaml:"target"`
	Guard   *Guard   `yaml:"guard,omitempty"`
	Actions []Action `yaml:"actions,omitempty"`
}

// Guard is an optional condition that must pass before a transition fires.
type Guard struct {
	// Type is "command" (exit-code check) or "event" (NATS message wait).
	Type string `yaml:"type"`
	// Run is the shell command to execute (type: command).
	Run string `yaml:"run,omitempty"`
	// Subject is the NATS subject to wait for (type: event).
	Subject string `yaml:"subject,omitempty"`
}

// Action is an effect that runs after a transition completes.
type Action struct {
	// Type is "publish" (emit a NATS message) or "run" (execute a shell command).
	Type    string `yaml:"type"`
	Subject string `yaml:"subject,omitempty"`
	Payload string `yaml:"payload,omitempty"`
	Command string `yaml:"command,omitempty"`
}
