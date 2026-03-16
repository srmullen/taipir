package bus

import "time"

// EventType identifies the kind of task lifecycle event.
type EventType string

const (
	// EventTaskStateChanged is published when a task successfully transitions to a new state.
	EventTaskStateChanged EventType = "task.state_changed"
	// EventTaskTransitionRejected is published when a transition event is received but
	// rejected (e.g. no matching transition or a failed guard).
	EventTaskTransitionRejected EventType = "task.transition_rejected"
	// EventTaskVerificationFailed is published when a command guard exits non-zero.
	EventTaskVerificationFailed EventType = "task.verification_failed"
)

// NATS subject conventions:
//
//   taipir.tasks.<name>.events        inbound: agents publish transition requests here
//   taipir.tasks.<name>.state         outbound: engine publishes state change results here
//   taipir.tasks.<name>.state.<state> outbound: per-destination-state convenience subject
//
// Wildcard patterns for agents:
//   taipir.tasks.*.state.review       all tasks entering the review state
//   taipir.tasks.*.state.>            all state changes across all tasks

// TaskEvent is the payload published by the engine on every transition attempt.
type TaskEvent struct {
	Type      EventType `json:"type"`
	TaskName  string    `json:"task"`
	FromState string    `json:"from,omitempty"`
	ToState   string    `json:"to,omitempty"`
	Trigger   string    `json:"trigger,omitempty"` // the event name that caused the transition
	Error     string    `json:"error,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}
